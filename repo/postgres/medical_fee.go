package postgres

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	config "gitlab.cept.gov.in/it-2.0-common/api-config"
	dblib "gitlab.cept.gov.in/it-2.0-common/n-api-db"
	log "gitlab.cept.gov.in/it-2.0-common/n-api-log"
	"policy-issue-service/core/domain"
)

type MedicalFeeRepository struct {
	db  *dblib.DB
	cfg *config.Config
}

func NewMedicalFeeRepository(db *dblib.DB, cfg *config.Config) *MedicalFeeRepository {
	return &MedicalFeeRepository{
		db:  db,
		cfg: cfg,
	}
}

const medicalFeeTable = "medical_fee_record"

// CalculateFee calculates medical fee based on sum assured and case type
// Business Rules: MA_BR_031, MA_BR_032, MA_BR_033, MA_BR_034
func (r *MedicalFeeRepository) CalculateFee(ctx context.Context, sumAssured float64, caseType string) (float64, string, error) {
	// Revival cases: Rs. 150 irrespective of SA (MA_BR_034)
	if caseType == "revival" {
		return 150.0, "revival", nil
	}

	// New cases with tiered structure
	if sumAssured <= 1000000 { // Up to 10 Lakhs (MA_BR_031)
		return 50.0, "0-10L", nil
	} else if sumAssured <= 2000000 { // 10-20 Lakhs (MA_BR_032)
		return 70.0, "10-20L", nil
	} else { // Above 20 Lakhs (MA_BR_033)
		return 120.0, "20L+", nil
	}
}

// Create inserts a new medical fee record
func (r *MedicalFeeRepository) Create(ctx context.Context, data domain.MedicalFeeRecord) (domain.MedicalFeeRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.Insert(medicalFeeTable).
		Columns(
			"fee_id", "appointment_id", "proposal_id", "policy_number", "doctor_id",
			"case_type", "sum_assured", "fee_amount", "fee_band",
			"payment_status", "fund_source", "account_head",
			"deducted_in_refund", "created_at", "updated_at", "created_by",
		).
		Values(
			data.ID, data.AppointmentID, data.ProposalID, data.PolicyNumber, data.DoctorID,
			data.CaseType, data.SumAssured, data.FeeAmount, data.FeeBand,
			data.PaymentStatus, data.FundSource, data.AccountHead,
			data.DeductedInRefund, data.CreatedAt, data.UpdatedAt, data.CreatedBy,
		).
		Suffix("RETURNING *")

	result, err := dblib.InsertReturning(ctx, r.db, query, pgx.RowToStructByName[domain.MedicalFeeRecord])
	if err != nil {
		log.Error(ctx, "Error creating medical fee record: %v", err)
		return domain.MedicalFeeRecord{}, err
	}

	if result.ID == "" {
		log.Error(ctx, "No medical fee record returned after insert")
		return domain.MedicalFeeRecord{}, pgx.ErrNoRows
	}

	return result, nil
}

// FindByID retrieves a medical fee record by payment ID
func (r *MedicalFeeRepository) FindByID(ctx context.Context, paymentID string) (domain.MedicalFeeRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.Select("*").
		From(medicalFeeTable).
		Where(sq.Eq{"fee_id": paymentID})

	record, err := dblib.SelectOne(ctx, r.db, query, pgx.RowToStructByName[domain.MedicalFeeRecord])
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Info(ctx, "Medical fee record not found: %s", paymentID)
		} else {
			log.Error(ctx, "Error finding medical fee record by ID: %v", err)
		}
		return domain.MedicalFeeRecord{}, err
	}

	return record, nil
}

// FindByAppointmentID retrieves a medical fee record by appointment ID
func (r *MedicalFeeRepository) FindByAppointmentID(ctx context.Context, appointmentID string) (domain.MedicalFeeRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.Select("*").
		From(medicalFeeTable).
		Where(sq.Eq{"appointment_id": appointmentID})

	record, err := dblib.SelectOne(ctx, r.db, query, pgx.RowToStructByName[domain.MedicalFeeRecord])
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Info(ctx, "Medical fee record not found for appointment: %s", appointmentID)
		} else {
			log.Error(ctx, "Error finding medical fee record by appointment ID: %v", err)
		}
		return domain.MedicalFeeRecord{}, err
	}

	return record, nil
}

// ProcessPayment marks a fee record as processed with payment reference
// Business Rules: MA_BR_039
func (r *MedicalFeeRepository) ProcessPayment(ctx context.Context, paymentID string, paymentRef string) (domain.MedicalFeeRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	now := time.Now()
	query := dblib.Psql.Update(medicalFeeTable).
		Set("payment_status", "processed").
		Set("payment_reference", paymentRef).
		Set("payment_date", now).
		Set("updated_at", now).
		Where(sq.Eq{"fee_id": paymentID}).
		Suffix("RETURNING *")

	result, err := dblib.UpdateReturning(ctx, r.db, query, pgx.RowToStructByName[domain.MedicalFeeRecord])
	if err != nil {
		log.Error(ctx, "Error processing payment: %v", err)
		return domain.MedicalFeeRecord{}, err
	}

	if result.ID == "" {
		log.Error(ctx, "No medical fee record found to process payment: %s", paymentID)
		return domain.MedicalFeeRecord{}, pgx.ErrNoRows
	}

	return result, nil
}

// MarkPaymentFailed marks a fee record as failed with reason
func (r *MedicalFeeRepository) MarkPaymentFailed(ctx context.Context, paymentID string, reason string) (domain.MedicalFeeRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.Update(medicalFeeTable).
		Set("payment_status", "failed").
		Set("payment_fail_reason", reason).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"fee_id": paymentID}).
		Suffix("RETURNING *")

	result, err := dblib.UpdateReturning(ctx, r.db, query, pgx.RowToStructByName[domain.MedicalFeeRecord])
	if err != nil {
		log.Error(ctx, "Error marking payment as failed: %v", err)
		return domain.MedicalFeeRecord{}, err
	}

	if result.ID == "" {
		log.Error(ctx, "No medical fee record found to mark as failed: %s", paymentID)
		return domain.MedicalFeeRecord{}, pgx.ErrNoRows
	}

	return result, nil
}

// MarkDeductedInRefund marks a fee as deducted in FLC or rejection refund
// Business Rules: MA_BR_038
func (r *MedicalFeeRepository) MarkDeductedInRefund(ctx context.Context, paymentID string, refundType string) error {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.Update(medicalFeeTable).
		Set("deducted_in_refund", true).
		Set("refund_type", refundType).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"fee_id": paymentID})

	_, err := dblib.Update(ctx, r.db, query)
	if err != nil {
		log.Error(ctx, "Error marking fee as deducted in refund: %v", err)
		return err
	}

	return nil
}

// GetFeeStructure returns the fee bands configuration
func (r *MedicalFeeRepository) GetFeeStructure(ctx context.Context) ([]map[string]interface{}, error) {
	feeBands := []map[string]interface{}{
		{
			"band":       "0-10L",
			"min_sa":     0.0,
			"max_sa":     1000000.0,
			"fee_amount": 50.0,
			"case_type":  "new",
		},
		{
			"band":       "10-20L",
			"min_sa":     1000001.0,
			"max_sa":     2000000.0,
			"fee_amount": 70.0,
			"case_type":  "new",
		},
		{
			"band":       "20L+",
			"min_sa":     2000001.0,
			"max_sa":     999999999.0,
			"fee_amount": 120.0,
			"case_type":  "new",
		},
		{
			"band":       "revival",
			"min_sa":     0.0,
			"max_sa":     999999999.0,
			"fee_amount": 150.0,
			"case_type":  "revival",
		},
	}

	return feeBands, nil
}

// List retrieves all medical fee records with pagination
func (r *MedicalFeeRepository) List(ctx context.Context, skip, limit int64, orderBy, sortType string) ([]domain.MedicalFeeRecord, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
	defer cancel()

	// Build base query for records
	recordsQuery := dblib.Psql.Select("*").
		From(medicalFeeTable).
		OrderBy(orderBy + " " + sortType).
		Limit(uint64(limit)).
		Offset(uint64(skip))

	// Build count query
	countQuery := dblib.Psql.Select("COUNT(*)").
		From(medicalFeeTable)

	// Execute queries in batch
	batch := &pgx.Batch{}
	var records []domain.MedicalFeeRecord
	var totalCount int64

	err := dblib.QueueReturn(batch, recordsQuery, pgx.RowToStructByName[domain.MedicalFeeRecord], &records)
	if err != nil {
		log.Error(ctx, "Error queuing records query: %v", err)
		return nil, 0, err
	}

	err = dblib.QueueReturnRow(batch, countQuery, pgx.RowTo[int64], &totalCount)
	if err != nil {
		log.Error(ctx, "Error queuing count query: %v", err)
		return nil, 0, err
	}

	br := r.db.SendBatch(ctx, batch)
	defer br.Close()

	err = br.Close()
	if err != nil {
		log.Error(ctx, "Error executing batch queries: %v", err)
		return nil, 0, err
	}

	return records, totalCount, nil
}
