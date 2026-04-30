package postgres

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	config "gitlab.cept.gov.in/it-2.0-common/api-config"
	dblib "gitlab.cept.gov.in/it-2.0-common/n-api-db"
	log "gitlab.cept.gov.in/it-2.0-common/n-api-log"

	"policy-issue-service/core/domain"
)

type DoctorRepository struct {
	db  *dblib.DB
	cfg *config.Config
}

func NewDoctorRepository(db *dblib.DB, cfg *config.Config) *DoctorRepository {
	return &DoctorRepository{
		db:  db,
		cfg: cfg,
	}
}

const doctorTable = "medical_examiner_master"
const medicalOfficerTypeTable = "medical_officer_type"

// Create inserts a new doctor
// Business Rules: BR-001 (Allow onboarding), BR-002 (Verified credentials required)
// Functional Requirements: FR_MA_001, FR_MA_002
// Validation Rules: VAL-001 to VAL-006
func (r *DoctorRepository) Create(ctx context.Context, data domain.Doctor) (domain.Doctor, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.
		Insert(doctorTable).
		Columns("examiner_name", "license_number", "specialization", "medical_officer_type",
			"officer_group", "location", "location_id", "contact_number", "email", "status", "examiner_profile_code", "created_by", "updated_by", "remarks").
		Values(data.DoctorName, data.LicenseNumber, data.Specialization,
			data.MedicalOfficerType, data.OfficerGroup, data.Location, data.LocationID,
			data.ContactNumber, data.Email, "PENDING_VERIFICATION", data.ExaminerProfileCode, data.CreatedBy, data.UpdatedBy, data.Remarks).
		Suffix("RETURNING *")

	result, err := dblib.InsertReturning(ctx, r.db, query, pgx.RowToStructByNameLax[domain.Doctor])
	if err != nil {
		log.Error(ctx, "Failed to create doctor: %v", err)
		return domain.Doctor{}, err
	}

	return result, nil
}

// FindByID retrieves a doctor by ID
// Functional Requirements: FR_MA_004
func (r *DoctorRepository) FindByID(ctx context.Context, id int64) (domain.Doctor, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.
		Select("*").
		From(doctorTable).
		Where(sq.Eq{"examiner_id": id})

	doctor, err := dblib.SelectOne(ctx, r.db, query, pgx.RowToStructByNameLax[domain.Doctor])
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Info(ctx, "Doctor not found with ID: %d", id)
		} else {
			log.Error(ctx, "Failed to find doctor by ID %d: %v", id, err)
		}
		return domain.Doctor{}, err
	}

	return doctor, nil
}

func (r *DoctorRepository) FindByLocationID(ctx context.Context, locationID int64) ([]domain.Doctor, error) {

	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.
		Select(
			"mem.*",
			"mot.type_name",
			"mot.description",
		).
		From(doctorTable + " mem").
		Join(medicalOfficerTypeTable + " mot ON mem.officer_group = mot.officer_group AND mem.medical_officer_type = mot.examiner_type_code").
		Where(sq.Eq{"mem.location_id": locationID})

	doctors, err := dblib.SelectRows(ctx, r.db, query, pgx.RowToStructByNameLax[domain.Doctor])
	if err != nil {
		log.Error(ctx, "Failed to find doctors by Location ID %d: %v", locationID, err)
		return nil, err
	}

	if len(doctors) == 0 {
		log.Info(ctx, "No doctors found with Location ID: %d", locationID)
	}

	return doctors, nil
}

// FindByLicenseNumber retrieves a doctor by license number
// Validation Rules: VAL-002
func (r *DoctorRepository) FindByLicenseNumber(ctx context.Context, licenseNumber string) (domain.Doctor, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.
		Select("*").
		From(doctorTable).
		Where(sq.Eq{"license_number": licenseNumber})

	doctor, err := dblib.SelectOne(ctx, r.db, query, pgx.RowToStructByNameLax[domain.Doctor])
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.Doctor{}, false, nil
		}
		log.Error(ctx, "Failed to find doctor by license number %s: %v", licenseNumber, err)
		return domain.Doctor{}, false, err
	}

	return doctor, true, nil
}

// ListEligible retrieves eligible doctors based on sum assured and officer group
// Business Rules: BR-021, BR-022, BR-023
// Functional Requirements: FR_MA_003
func (r *DoctorRepository) ListEligible(ctx context.Context, sumAssured int64, location string) ([]domain.Doctor, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
	defer cancel()

	// Determine officer group based on sum assured
	// BR-021: Group A for up to 5 Lakhs
	// BR-022: Group B for 5-10 Lakhs
	// BR-023: Group C for above 10 Lakhs
	var officerGroups []string
	if sumAssured <= 500000 {
		officerGroups = []string{"A", "B", "C"}
	} else if sumAssured <= 1000000 {
		officerGroups = []string{"B", "C"}
	} else {
		officerGroups = []string{"C"}
	}

	query := dblib.Psql.
		Select("*").
		From(doctorTable).
		Where(sq.Eq{
			"status":        "ACTIVE",
			"officer_group": officerGroups,
		})

	if location != "" {
		query = query.Where(sq.Eq{"location": location})
	}

	query = query.OrderBy("examiner_name ASC")

	doctors, err := dblib.SelectRows(ctx, r.db, query, pgx.RowToStructByNameLax[domain.Doctor])
	if err != nil {
		log.Error(ctx, "Failed to list eligible doctors for sum assured %d: %v", sumAssured, err)
		return nil, err
	}

	return doctors, nil
}

// List retrieves all doctors with pagination
// Functional Requirements: FR_MA_004
func (r *DoctorRepository) List(ctx context.Context, skip, limit uint64, orderBy, sortType, status string) ([]domain.Doctor, uint64, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
	defer cancel()

	// Defaults
	if orderBy == "" {
		orderBy = "created_at"
	}
	if sortType == "" || (sortType != "ASC" && sortType != "DESC") {
		sortType = "DESC"
	}
	if limit == 0 {
		limit = 10
	}
	// Build base query
	baseQuery := dblib.Psql.Select("*").From(doctorTable)
	countQuery := dblib.Psql.Select("COUNT(*)").From(doctorTable)

	if status != "" {
		baseQuery = baseQuery.Where(sq.Eq{"status": status})
		countQuery = countQuery.Where(sq.Eq{"status": status})
	}

	// Use batch for parallel execution
	batch := &pgx.Batch{}

	// Add count query
	countSQL, countArgs, _ := countQuery.ToSql()
	batch.Queue(countSQL, countArgs...)

	// Add list query
	listSQL, listArgs, _ := baseQuery.
		OrderBy(fmt.Sprintf("%s %s", orderBy, sortType)).
		Limit(limit).
		Offset(skip).
		ToSql()
	batch.Queue(listSQL, listArgs...)

	// Execute batch
	br := r.db.SendBatch(ctx, batch)
	defer br.Close()

	// Get count
	var totalCount int64
	err := br.QueryRow().Scan(&totalCount)
	if err != nil {
		log.Error(ctx, "Failed to get doctor count: %v", err)
		return nil, 0, err
	}

	// Get doctors
	rows, err := br.Query()
	if err != nil {
		log.Error(ctx, "Failed to query doctors: %v", err)
		return nil, 0, err
	}
	defer rows.Close()

	doctors, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[domain.Doctor])
	if err != nil {
		log.Error(ctx, "Failed to collect doctors: %v", err)
		return nil, 0, err
	}

	return doctors, uint64(totalCount), nil
}

// VerifyDoctor verifies a doctor after credential check
// Business Rules: BR-002, BR-003
// Functional Requirements: FR_MA_002
// Workflow: TW-MA-001 (Doctor Onboarding), TW-MA-002 (License Verification)
func (r *DoctorRepository) VerifyDoctor(ctx context.Context, id int64, verifiedBy int64, remarks string) (domain.Doctor, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	now := time.Now()
	query := dblib.Psql.
		Update(doctorTable).
		Set("status", "ACTIVE").
		Set("verified_at", now).
		Set("verified_by", verifiedBy).
		Set("remarks", remarks).
		Set("updated_at", now).
		Where(sq.Eq{"examiner_id": id}).
		Suffix("RETURNING *")

	result, err := dblib.UpdateReturning(ctx, r.db, query, pgx.RowToStructByNameLax[domain.Doctor])
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Info(ctx, "Doctor not found for verification with ID: %d", id)
		} else {
			log.Error(ctx, "Failed to verify doctor %d: %v", id, err)
		}
		return domain.Doctor{}, err
	}

	if result.ID == 0 {
		return domain.Doctor{}, pgx.ErrNoRows
	}

	return result, nil
}

// RejectDoctor rejects a doctor with reason
// Business Rules: BR-003
// Functional Requirements: FR_MA_002
func (r *DoctorRepository) RejectDoctor(ctx context.Context, id int64, rejectionReason string, verifiedBy int64) (domain.Doctor, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.
		Update(doctorTable).
		Set("status", "REJECTED").
		Set("remarks", rejectionReason).
		Set("verified_by", verifiedBy).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"examiner_id": id}).
		Suffix("RETURNING *")

	result, err := dblib.UpdateReturning(ctx, r.db, query, pgx.RowToStructByNameLax[domain.Doctor])
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Info(ctx, "Doctor not found for rejection with ID: %d", id)
		} else {
			log.Error(ctx, "Failed to reject doctor %d: %v", id, err)
		}
		return domain.Doctor{}, err
	}

	if result.ID == 0 {
		return domain.Doctor{}, pgx.ErrNoRows
	}

	return result, nil
}

// UpdateLoginCredentials updates doctor's login credentials
// Functional Requirements: FR_MA_006
func (r *DoctorRepository) UpdateLoginCredentials(ctx context.Context, id int64, loginID, passwordHash string) error {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.
		Update(doctorTable).
		Set("login_id", loginID).
		Set("password_hash", passwordHash).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"examiner_id": id})

	_, err := dblib.Update(ctx, r.db, query)
	if err != nil {
		log.Error(ctx, "Failed to update login credentials for doctor %d: %v", id, err)
		return err
	}

	return nil
}

// UpdateLastLogin updates doctor's last login timestamp
// Functional Requirements: FR_MA_006
func (r *DoctorRepository) UpdateLastLogin(ctx context.Context, id int64) error {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.
		Update(doctorTable).
		Set("last_login_at", time.Now()).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"examiner_id": id})

	_, err := dblib.Update(ctx, r.db, query)
	if err != nil {
		log.Error(ctx, "Failed to update last login for doctor %d: %v", id, err)
		return err
	}

	return nil
}

// FindByLoginID retrieves a doctor by login ID
// Functional Requirements: FR_MA_006
func (r *DoctorRepository) FindByLoginID(ctx context.Context, loginID string) (domain.Doctor, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.
		Select("*").
		From(doctorTable).
		Where(sq.Eq{"login_id": loginID})

	doctor, err := dblib.SelectOne(ctx, r.db, query, pgx.RowToStructByNameLax[domain.Doctor])
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Info(ctx, "Doctor not found with login ID: %s", loginID)
		} else {
			log.Error(ctx, "Failed to find doctor by login ID %s: %v", loginID, err)
		}
		return domain.Doctor{}, err
	}

	return doctor, nil
}

// GetDashboardStats retrieves dashboard statistics for a doctor
// Functional Requirements: FR_MA_007
// Uses batch operations for multiple parallel queries
func (r *DoctorRepository) GetDashboardStats(ctx context.Context, doctorID int64) (map[string]int64, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
	defer cancel()

	batch := &pgx.Batch{}

	// Query 1: Pending appointments count
	pendingSQL, pendingArgs, _ := dblib.Psql.
		Select("COUNT(*)").
		From("appointment_master").
		Where(sq.Eq{
			"examiner_id": doctorID,
			"status":      "scheduled",
		}).ToSql()
	batch.Queue(pendingSQL, pendingArgs...)

	// Query 2: Completed appointments count
	completedSQL, completedArgs, _ := dblib.Psql.
		Select("COUNT(*)").
		From("appointment_master").
		Where(sq.Eq{
			"doctor_id": doctorID,
			"status":    "completed",
		}).ToSql()
	batch.Queue(completedSQL, completedArgs...)

	// Query 3: Approved reports count
	approvedSQL, approvedArgs, _ := dblib.Psql.
		Select("COUNT(*)").
		From("medical_report_master").
		Where(sq.Eq{
			"doctor_id":     doctorID,
			"review_status": "approved",
		}).ToSql()
	batch.Queue(approvedSQL, approvedArgs...)

	// Execute batch
	br := r.db.SendBatch(ctx, batch)
	defer br.Close()

	var pendingCount, completedCount, approvedCount int64

	if err := br.QueryRow().Scan(&pendingCount); err != nil {
		log.Error(ctx, "Failed to get pending count: %v", err)
		return nil, err
	}
	if err := br.QueryRow().Scan(&completedCount); err != nil {
		log.Error(ctx, "Failed to get completed count: %v", err)
		return nil, err
	}
	if err := br.QueryRow().Scan(&approvedCount); err != nil {
		log.Error(ctx, "Failed to get approved count: %v", err)
		return nil, err
	}

	stats := make(map[string]int64)
	stats["pending_appointments"] = pendingCount
	stats["completed_appointments"] = completedCount
	stats["approved_reports"] = approvedCount

	return stats, nil
}

// UpdateStatus updates doctor status
// Business Rules: BR-001, BR-002, BR-003
func (r *DoctorRepository) UpdateStatus(ctx context.Context, id int64, status string) (domain.Doctor, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.
		Update(doctorTable).
		Set("status", status).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"examiner_id": id}).
		Suffix("RETURNING *")

	result, err := dblib.UpdateReturning(ctx, r.db, query, pgx.RowToStructByNameLax[domain.Doctor])
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Info(ctx, "Doctor not found for status update with ID: %d", id)
		} else {
			log.Error(ctx, "Failed to update doctor status %d: %v", id, err)
		}
		return domain.Doctor{}, err
	}

	if result.ID == 0 {
		return domain.Doctor{}, pgx.ErrNoRows
	}

	return result, nil
}

// Update updates doctor profile fields
// Functional Requirements: FR_MA_005
func (r *DoctorRepository) Update(ctx context.Context, id int64, contactNumber, email, location *string) (domain.Doctor, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.Update(doctorTable).
		Set("updated_at", time.Now())

	if contactNumber != nil && *contactNumber != "" {
		query = query.Set("contact_number", *contactNumber)
	}
	if email != nil && *email != "" {
		query = query.Set("email", *email)
	}
	if location != nil && *location != "" {
		query = query.Set("location", *location)
	}

	query = query.Where(sq.Eq{"examiner_id": id}).Suffix("RETURNING *")

	result, err := dblib.UpdateReturning(ctx, r.db, query, pgx.RowToStructByNameLax[domain.Doctor])
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Info(ctx, "Doctor not found for update with ID: %d", id)
		} else {
			log.Error(ctx, "Failed to update doctor %d: %v", id, err)
		}
		return domain.Doctor{}, err
	}

	if result.ID == 0 {
		return domain.Doctor{}, pgx.ErrNoRows
	}

	return result, nil
}
