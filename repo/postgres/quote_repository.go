package postgres

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"policy-issue-service/core/domain"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	config "gitlab.cept.gov.in/it-2.0-common/api-config"
	dblib "gitlab.cept.gov.in/it-2.0-common/n-api-db"
)

// QuoteRepository handles quote-related database operations
type QuoteRepository struct {
	db  *dblib.DB
	cfg *config.Config
}

// NewQuoteRepository creates a new QuoteRepository instance
func NewQuoteRepository(db *dblib.DB, cfg *config.Config) *QuoteRepository {
	return &QuoteRepository{db: db, cfg: cfg}
}

// GetProducts retrieves products from the catalog
// func (r *QuoteRepository) GetProducts(ctx context.Context, policyType string, isActive *bool) ([]domain.Product, error) {
// 	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
// 	defer cancel()

// 	query := dblib.Psql.Select(
// 		"product_code", "product_name", "product_type", "product_category",
// 		"min_sum_assured", "max_sum_assured", "min_entry_age", "max_entry_age",
// 		"max_maturity_age", "min_term", "premium_ceasing_age_options", "available_frequencies",
// 		"medical_sa_threshold", "is_sa_decrease_allowed", "is_active",
// 		"effective_from", "effective_to", "description", "created_at", "updated_at", "deleted_at",
// 	).From("product_catalog")

// 	if policyType != "" {
// 		query = query.Where(sq.Eq{"product_type": policyType})
// 	}

// 	if isActive != nil {
// 		query = query.Where(sq.Eq{"is_active": *isActive})
// 	} else {
// 		query = query.Where(sq.Eq{"is_active": true})
// 	}

// 	query = query.Where(sq.Or{
// 		sq.Expr("effective_to IS NULL"),
// 		sq.GtOrEq{"effective_to": time.Now()},
// 	})

// 	query = query.OrderBy("product_name")

// 	return dblib.SelectRows(ctx, r.db, query, pgx.RowToStructByNameLax[domain.Product])
// }

// GetProductByCode retrieves a single product by code
// func (r *QuoteRepository) GetProductByCode(ctx context.Context, productCode int) (domain.Product, error) {
// 	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
// 	defer cancel()

// 	query := dblib.Psql.Select(
// 		"product_code", "product_name", "product_type", "product_category",
// 		"min_sum_assured", "max_sum_assured", "min_entry_age", "max_entry_age",
// 		"max_maturity_age", "min_term", "premium_ceasing_age_options",
// 		"available_frequencies", "medical_sa_threshold", "is_sa_decrease_allowed",
// 		"is_active", "effective_from", "effective_to", "description", "created_at", "updated_at", "deleted_at",
// 	).From("product_catalog").Where(sq.Eq{"product_code": productCode})

// 	return dblib.SelectOne(ctx, r.db, query, pgx.RowToStructByNameLax[domain.Product])
// }

// GetPremiumRate retrieves premium rate from Sankalan table
// func (r *QuoteRepository) GetPremiumRate(ctx context.Context, productCode int, productCategory string,
// 	age int, gender string, periodicity string, lookupField string, // "term" or "premium_ceasing_age"
// 	lookupValue int) (float64, int, error) {
// 	switch strings.ToUpper(strings.TrimSpace(gender)) {
// 	case "MALE", "FEMALE", "OTHER", "ALL":
// 		gender = strings.ToUpper(strings.TrimSpace(gender))
// 	default:
// 		gender = "ALL"
// 	}
// 	log.Info(ctx, "age is: %d", age)
// 	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
// 	defer cancel()

// 	// -----------------------------
// 	// SAFETY CHECK (prevent SQL injection)
// 	// -----------------------------
// 	if lookupField != "term" && lookupField != "premium_ceasing_age" {
// 		return 0, 0, fmt.Errorf("invalid lookup field")
// 	}

// 	// -----------------------------
// 	// DYNAMIC QUERY
// 	// -----------------------------
// 	query := fmt.Sprintf(`
// 		SELECT 
// 			sum_assd::int,
// 			premium_per_sumassd
// 		FROM policy_issue.premium_rate_master
// 		WHERE product_code = $1
// 		AND product_category = $2
// 		AND age_at_entry = $3
// 		AND (gender = $4 OR gender = 'ALL')
// 		AND periodicity = $5
// 		AND is_active = true
// 		AND %s = $6
// 		ORDER BY created_at DESC
// 		LIMIT 1
// 	`, lookupField)

// 	var sumAssd int
// 	var rate float64

// 	err := r.db.QueryRow(
// 		ctx,
// 		query,
// 		productCode,
// 		productCategory,
// 		age,
// 		gender,
// 		periodicity,
// 		lookupValue,
// 	).Scan(&sumAssd, &rate)

// 	if err != nil {

// 		if errors.Is(err, pgx.ErrNoRows) {
// 			return 0, 0, fmt.Errorf(
// 				"premium rate not found for product=%s category=%s age=%d gender=%s periodicity=%s %s=%d",
// 				productCode,
// 				productCategory,
// 				age,
// 				gender,
// 				periodicity,
// 				lookupField,
// 				lookupValue,
// 			)
// 		}

// 		return 0, 0, fmt.Errorf("querying premium rate: %w", err)
// 	}

// 	// -----------------------------
// 	// VALIDATE RESULT
// 	// -----------------------------
// 	if sumAssd <= 0 {
// 		return 0, 0, fmt.Errorf("invalid sum_assd configuration in database")
// 	}

// 	if rate <= 0 {
// 		return 0, 0, fmt.Errorf("invalid premium rate configuration in database")
// 	}

// 	return rate, sumAssd, nil
// }
// func (r *QuoteRepository) GetJointLifeAgeAddition(ctx context.Context, ageDiff int) (int, error) {

// 	var ageAddition int

// 	query := `
//         SELECT age_addition_to_lower_age
//         FROM policy_issue.ys_average_age
//         WHERE age_difference = $1
//           AND status = 'ACTIVE'
//         LIMIT 1
//     `

// 	err := r.db.QueryRow(ctx, query, ageDiff).Scan(&ageAddition)
// 	if err != nil {
// 		return 0, err
// 	}

// 	return ageAddition, nil
// }

// func (r *QuoteRepository) GetPremiumRate(ctx context.Context, productCode string, age int, gender domain.Gender, term int) (float64, string, error) {
// 	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
// 	defer cancel()

// 	// Use raw SQL for scalar value retrieval
// 	sql := `SELECT sum_assd,premium_per_sumassd FROM policy_issue.premium_rates
// 		WHERE product_code = $1 AND age_at_entry = $2 AND (gender = $3 OR gender = 'ALL') AND term = $4
// 		AND effective_from <= $5
// 		AND (effective_to IS NULL OR effective_to > $5)
// 		ORDER BY effective_from DESC LIMIT 1`

// 	type rateResult struct {
// 		Rate    float64 `db:"premium_per_sumassd"`
// 		SumAssd string  `db:"sum_assd"`
// 	}

// 	result, err := dblib.ExecReturn(ctx, r.db, sql, []any{productCode, age, gender, term, time.Now()}, pgx.RowToStructByName[rateResult])
// 	if err != nil {
// 		if err == pgx.ErrNoRows {
// 			return 0, "", fmt.Errorf("premium rate not found for product %s, age %d, gender %s, term %d", productCode, age, gender, term)
// 		}
// 		return 0, "", err
// 	}

// 	return result.Rate, result.SumAssd, nil
// }

// CreateQuote inserts a new quote into the database and hydrates the quote with generated fields

type quoteInsertResult struct {
	QuoteID        int64     `db:"quote_id"`
	QuoteRefNumber string    `db:"quote_ref_number"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

func (r *QuoteRepository) CreateQuote(
	ctx context.Context,
	quote *domain.Quote,
) error {

	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
	defer cancel()

	quoteRef, err := r.generateQuoteRefNumber(ctx, quote.PolicyType)
	if err != nil {
		return fmt.Errorf("generate ref: %w", err)
	}

	query := dblib.Psql.Insert("policy_issue.quote").
		Columns(
			"quote_ref_number", "product_code", "policy_type",
			"proposer_name", "proposer_dob", "proposer_gender",
			"proposer_mobile", "proposer_email",
			"sum_assured", "policy_ceasing_age_term", "payment_frequency",
			"base_premium", "gst_amount", "total_payable",
			// "rebate",
			"channel", "status", "created_by",
			"expires_at", "spouse_dob",
		).
		Values(
			quoteRef, quote.ProductCode, quote.PolicyType,
			quote.ProposerName, quote.ProposerDOB, quote.ProposerGender,
			quote.ProposerMobile, quote.ProposerEmail,
			quote.SumAssured, quote.PolicyCeasingAgeTerm, quote.PaymentFrequency,
			quote.BasePremium, quote.GSTAmount, quote.TotalPayable,
			// quote.Rebate,
			quote.Channel, quote.Status, quote.CreatedBy,
			quote.ExpiresAt, quote.SpouseDOB,
		).
		Suffix("RETURNING quote_id, quote_ref_number, created_at, updated_at")

	result, err := dblib.InsertReturning(
		ctx, r.db, query,
		pgx.RowToStructByName[quoteInsertResult],
	)
	if err != nil {
		return fmt.Errorf("insert quote: %w", err)
	}

	quote.QuoteID = result.QuoteID
	quote.QuoteRefNumber = result.QuoteRefNumber
	quote.CreatedAt = result.CreatedAt
	quote.UpdatedAt = result.UpdatedAt

	return nil
}

// GetQuoteByID retrieves a quote by its ID
// func (r *QuoteRepository) GetQuoteByID(ctx context.Context, quoteID int64) (*domain.Quote, error) {
// 	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
// 	defer cancel()

// 	query := dblib.Psql.Select("quote_id", "quote_ref_number", "product_code", "policy_type", "customer_id",
// 		"proposer_name", "proposer_dob", "proposer_gender", "proposer_mobile", "proposer_email",
// 		"sum_assured", "policy_term", "payment_frequency", "base_premium", "gst_amount", "total_payable",
// 		"maturity_value", "bonus_rate", "channel", "status", "created_by", "created_at", "expires_at", "spouse_dob",
// 	).From("quote").Where(sq.Eq{"quote_id": quoteID})

// 	quote, err := dblib.SelectOne(
// 		ctx,
// 		r.db,
// 		query,
// 		pgx.RowToStructByNameLax[domain.Quote], // ✅ struct type only
// 	)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return &quote, nil
// }

// GetQuoteByRefNumber retrieves a quote by reference number
func (r *QuoteRepository) GetQuoteByRefNumber(ctx context.Context, refNumber string) (domain.Quote, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	query := dblib.Psql.Select("*").From("quote").Where(sq.Eq{"quote_ref_number": refNumber})

	return dblib.SelectOne(ctx, r.db, query, pgx.RowToStructByName[domain.Quote])
}

// UpdateQuoteStatus updates the status of a quote
func (r *QuoteRepository) UpdateQuoteStatus(ctx context.Context, quoteID int64, status domain.QuoteStatus, proposalID *int64) error {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	updateMap := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	if proposalID != nil {
		updateMap["converted_proposal_id"] = *proposalID
	}

	query := dblib.Psql.Update("quote").SetMap(updateMap).Where(sq.Eq{"quote_id": quoteID})

	_, err := dblib.Update(ctx, r.db, query)
	return err
}

// generateQuoteRefNumber generates a unique quote reference number
func (r *QuoteRepository) generateQuoteRefNumber(ctx context.Context, policyType domain.PolicyType) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
	defer cancel()

	// Use raw SQL for sequence generation
	sql := "SELECT nextval('policy_issue.policy_issue_seq') as seq"

	type seqResult struct {
		Seq int64 `db:"seq"`
	}

	result, err := dblib.ExecReturn(ctx, r.db, sql, []any{}, pgx.RowToStructByName[seqResult])
	if err != nil {
		return "", err
	}

	refNumber := fmt.Sprintf("QT-%s-%d-%08d", policyType, time.Now().Year(), result.Seq)
	return refNumber, nil
}

// func (r *QuoteRepository) GetRebate(ctx context.Context, productCode int, sumAssured int,
// ) (float64, error) {

// 	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutLow"))
// 	defer cancel()

// 	query := dblib.Psql.
// 		Select("min_sum_assd", "multiples_of_sum_assd", "rebate_amount").
// 		From("policy_issue.rebate_master").
// 		Where(sq.Eq{
// 			"product_code": productCode,
// 			"status":       "ACTIVE",
// 		}).
// 		OrderBy("min_sum_assd DESC").
// 		Limit(1)

// 	type rebateRow struct {
// 		MinSumAssd         float64 `db:"min_sum_assd"`
// 		MultiplesOfSumAssd float64 `db:"multiples_of_sum_assd"`
// 		RebateAmount       float64 `db:"rebate_amount"`
// 	}

// 	row, err := dblib.SelectOne(ctx, r.db, query, pgx.RowToStructByNameLax[rebateRow])
// 	if err != nil {

// 		// No rebate config found
// 		if errors.Is(err, pgx.ErrNoRows) {
// 			return 0, nil
// 		}

// 		return 0, err
// 	}

// 	if float64(sumAssured) < row.MinSumAssd {
// 		return 0, nil
// 	}

// 	if productCode == 1005 {

// 		extraUnits := (float64(sumAssured) - row.MinSumAssd) / row.MultiplesOfSumAssd
// 		return row.RebateAmount + (extraUnits * row.RebateAmount), nil
// 	}

// 	// For other products (₹1 per ₹multiple)
// 	units := float64(sumAssured) / row.MultiplesOfSumAssd
// 	return units * row.RebateAmount, nil
// }

// func (r *QuoteRepository) GetAvailableTerms(ctx context.Context, productCode int, ageAtEntry int,
// ) ([]int, error) {
// 	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
// 	defer cancel()

// 	query := sq.Select("DISTINCT term").
// 		From("policy_issue.premium_rate_master").
// 		Where(sq.Eq{
// 			"product_code": productCode,
// 			"age_at_entry": ageAtEntry,
// 			"is_active":    true,
// 		}).
// 		Where("term IS NOT NULL").
// 		OrderBy("term ASC").
// 		PlaceholderFormat(sq.Dollar)

// 	return dblib.SelectRows(ctx, r.db, query, pgx.RowTo[int])
// }
// func (r *QuoteRepository) GetAvailablePremiumCeasingAges(ctx context.Context, productCode int, ageAtEntry int,
// ) ([]int, error) {
// 	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
// 	defer cancel()
// 	query := sq.Select("DISTINCT premium_ceasing_age").
// 		From("policy_issue.premium_rate_master").
// 		Where(sq.Eq{
// 			"product_code": productCode,
// 			"age_at_entry": ageAtEntry,
// 			"is_active":    true,
// 		}).
// 		Where("premium_ceasing_age IS NOT NULL").
// 		OrderBy("premium_ceasing_age ASC").
// 		PlaceholderFormat(sq.Dollar)

// 	sql, args, _ := query.ToSql()
// 	log.Info(ctx, "SQL: %s, args: %v", sql, args)

// 	results, err := dblib.SelectRows(ctx, r.db, query, pgx.RowTo[int])
// 	if err != nil {
// 		log.Error(ctx, "GetAvailablePremiumCeasingAges error: %v", err)
// 		return nil, err
// 	}

// 	log.Info(ctx, "Results: %v", results)
// 	return results, nil

// }

// func (r *QuoteRepository) CalculatePremiumAndEligibility(
// 	ctx context.Context,
// 	productCode int,
// 	sumAssured float64,
// 	dateOfBirth string,
// 	spouseDOB *string,
// 	dateOfCalculation string,
// 	gender string,
// 	frequency string,
// 	ageProofType string,
// 	insuredState string,
// 	providerState string,
// 	premiumCeasingAge int,
// ) (*domain.PremiumResult, error) {
// 	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
// 	defer cancel()

// 	// Normalize gender
// 	gender = strings.ToUpper(strings.TrimSpace(gender))
// 	if gender != "MALE" && gender != "FEMALE" && gender != "OTHER" {
// 		gender = "ALL"
// 	}

// 	// Normalize frequency
// 	frequency = strings.ToUpper(strings.TrimSpace(frequency))

// 	// Normalize providerState
// 	if strings.TrimSpace(providerState) == "" {
// 		providerState = "MH"
// 	}

// 	// ANB calculation in Go
// 	layout := "2006-01-02"
// 	calcDate, err := time.Parse(layout, dateOfCalculation)
// 	if err != nil {
// 		return nil, fmt.Errorf("invalid date_of_calculation: %w", err)
// 	}
// 	dobDate, err := time.Parse(layout, dateOfBirth)
// 	if err != nil {
// 		return nil, fmt.Errorf("invalid date_of_birth: %w", err)
// 	}

// 	calculateANB := func(dob time.Time) int {
// 		years := calcDate.Year() - dob.Year()
// 		if calcDate.Month() < dob.Month() ||
// 			(calcDate.Month() == dob.Month() && calcDate.Day() < dob.Day()) {
// 			years--
// 		}
// 		return years + 1
// 	}

// 	ageAtEntry := calculateANB(dobDate)

// 	// Calculate spouse age (only for Yugal Suraksha - product 1005)
// 	spouseAge := 0
// 	if spouseDOB != nil && *spouseDOB != "" && productCode == 1005 {
// 		spouseDobDate, err := time.Parse(layout, *spouseDOB)
// 		if err != nil {
// 			return nil, fmt.Errorf("invalid spouse_dob: %w", err)
// 		}
// 		spouseAge = calculateANB(spouseDobDate)
// 	}

// 	log.Info(ctx, "CalculatePremiumAndEligibility | productCode=%d ageAtEntry=%d spouseAge=%d premiumCeasingAge=%d gender=%s frequency=%s sumAssured=%.2f",
// 		productCode, ageAtEntry, spouseAge, premiumCeasingAge, gender, frequency, sumAssured)

// 	query := `
// 	WITH input AS (
// 		SELECT
// 			$1::int     AS product_code,
// 			$2::numeric AS sum_assured,
// 			$3::int     AS age,
// 			$4::int     AS ceasing_age,
// 			$5::text    AS gender,
// 			$6::text    AS frequency,
// 			$7::int     AS spouse_age
// 	),
// 	ys_age AS (
// 		SELECT age_addition_to_lower_age
// 		FROM policy_issue.ys_average_age y, input i
// 		WHERE y.age_difference = ABS(i.age - i.spouse_age)
// 		  AND y.status = 'ACTIVE'
// 		LIMIT 1
// 	),
// 	effective_age AS (
// 		SELECT
// 			CASE
// 				WHEN i.spouse_age > 0
// 					THEN LEAST(i.age, i.spouse_age) + COALESCE(y.age_addition_to_lower_age, 0)
// 				ELSE i.age
// 			END AS age,
// 			i.product_code, i.sum_assured, i.ceasing_age, i.gender, i.frequency
// 		FROM input i
// 		LEFT JOIN ys_age y ON TRUE
// 	),
// 	product_config AS (
// 		SELECT e.*
// 		FROM policy_issue.product_eligibility e
// 		JOIN effective_age ea ON e.product_code = ea.product_code
// 		WHERE e.isactive = true
// 		LIMIT 1
// 	),
// 	eligibility_result AS (
// 		SELECT
// 			ea.age, ea.sum_assured, ea.ceasing_age, ea.gender, ea.frequency, ea.product_code,
// 			pc.eligibility_id,
// 			CASE
// 				WHEN pc.eligibility_id IS NULL                               THEN 'PRODUCT_INACTIVE'
// 				WHEN pc.min_age IS NOT NULL AND ea.age < pc.min_age          THEN 'AGE_BELOW_MIN'
// 				WHEN pc.max_age IS NOT NULL AND ea.age > pc.max_age          THEN 'AGE_ABOVE_MAX'
// 				WHEN pc.min_sum_assured IS NOT NULL
// 					 AND ea.sum_assured < pc.min_sum_assured                 THEN 'SUM_BELOW_MIN'
// 				WHEN pc.max_sum_assured IS NOT NULL
// 					 AND ea.sum_assured > pc.max_sum_assured                 THEN 'SUM_ABOVE_MAX'
// 				WHEN pc.gender_allowed IS NOT NULL
// 					 AND pc.gender_allowed <> 'ALL'::gender_enum
// 					 AND pc.gender_allowed <> ea.gender::gender_enum         THEN 'GENDER_NOT_ALLOWED'
// 				WHEN pc.maturity_age_term IS NOT NULL
// 					 AND NOT (ea.ceasing_age = ANY(pc.maturity_age_term))    THEN 'CEASING_AGE_INVALID'
// 				WHEN pc.periodicity IS NOT NULL
// 					 AND NOT (ea.frequency = ANY(pc.periodicity::text[]))    THEN 'FREQUENCY_INVALID'
// 				ELSE 'ELIGIBLE'
// 			END AS eligibility_status
// 		FROM effective_age ea
// 		LEFT JOIN product_config pc ON TRUE
// 	),
// 	rate AS (
// 		SELECT r.periodicity, r.premium_per_sumassured, r.sum_assured AS rate_sa
// 		FROM policy_issue.product_premium_rate r
// 		JOIN eligibility_result er ON er.eligibility_status = 'ELIGIBLE'
// 		WHERE r.isactive = true
// 		  AND r.product_code = er.product_code
// 		  AND r.age_at_entry = er.age
// 		  AND (r.gender = er.gender::gender_enum OR r.gender = 'ALL'::gender_enum)
// 		  AND r.periodicity::text = er.frequency
// 		  AND r.ceasing_age_term = er.ceasing_age
// 		ORDER BY (r.gender = er.gender::gender_enum) DESC
// 		LIMIT 1
// 	),
// 	rebate AS (
// 		SELECT rb.rebate_amount, rb.multiples_of_sum_assured, rb.min_sum_assured
// 		FROM policy_issue.product_rebate_master rb
// 		JOIN eligibility_result er ON er.eligibility_status = 'ELIGIBLE'
// 		WHERE rb.isactive = true
// 		  AND rb.product_code = er.product_code
// 		  AND (rb.min_sum_assured IS NULL OR er.sum_assured >= rb.min_sum_assured)
// 		ORDER BY rb.min_sum_assured DESC NULLS LAST
// 		LIMIT 1
// 	)
// 	SELECT
// 		er.age,
// 		er.eligibility_status,
// 		(er.eligibility_status = 'ELIGIBLE') AS is_eligible,
// 		r.periodicity,
// 		r.premium_per_sumassured,
// 		r.rate_sa,
// 		COALESCE(rb.rebate_amount, 0)                AS rebate_amount,
// 		COALESCE(rb.multiples_of_sum_assured, 0)     AS multiples_of_sum_assured,
// 		COALESCE(rb.min_sum_assured, 0)              AS min_sum_assured
// 	FROM eligibility_result er
// 	LEFT JOIN rate r   ON TRUE
// 	LEFT JOIN rebate rb ON TRUE;
// 	`

// 	type resultRow struct {
// 		Age               int      `db:"age"`
// 		EligibilityStatus string   `db:"eligibility_status"`
// 		IsEligible        bool     `db:"is_eligible"`
// 		Periodicity       *string  `db:"periodicity"`
// 		Rate              *float64 `db:"premium_per_sumassured"`
// 		RateSA            *float64 `db:"rate_sa"`
// 		RebateAmount      float64  `db:"rebate_amount"`
// 		RebateMultiple    float64  `db:"multiples_of_sum_assured"`
// 		MinSumAssured     float64  `db:"min_sum_assured"`
// 	}

// 	var res resultRow
// 	err = r.db.QueryRow(
// 		ctx,
// 		query,
// 		productCode,
// 		sumAssured,
// 		ageAtEntry,
// 		premiumCeasingAge,
// 		gender,
// 		frequency,
// 		spouseAge,
// 	).Scan(
// 		&res.Age,
// 		&res.EligibilityStatus,
// 		&res.IsEligible,
// 		&res.Periodicity,
// 		&res.Rate,
// 		&res.RateSA,
// 		&res.RebateAmount,
// 		&res.RebateMultiple,
// 		&res.MinSumAssured,
// 	)
// 	if err != nil {
// 		return nil, fmt.Errorf("querying premium and eligibility: %w", err)
// 	}

// 	if !res.IsEligible {
// 		errorMessage := mapEligibilityStatusToMessage(res.EligibilityStatus)
// 		return nil, fmt.Errorf("%s", errorMessage)
// 	}

// 	if res.Rate == nil || *res.Rate == 0 {
// 		return nil, fmt.Errorf("premium rate not configured for product=%d age=%d", productCode, res.Age)
// 	}

// 	if res.RateSA == nil || *res.RateSA <= 0 {
// 		return nil, fmt.Errorf("invalid sum assured in rate table for product=%d", productCode)
// 	}

// 	// ---------------------------------
// 	// PREMIUM CALCULATION
// 	// ---------------------------------
// 	basePremium := math.Round((sumAssured / *res.RateSA) * *res.Rate)

// 	// Loading for non-standard age proof
// 	if strings.ToUpper(ageProofType) == "NON_STANDARD" {
// 		basePremium = math.Round(basePremium * 1.05)
// 	}

// 	// Rebate
// 	var rebate float64
// 	if res.RebateMultiple > 0 && res.RebateAmount > 0 {
// 		if res.MinSumAssured > 0 {
// 			rebate = res.RebateAmount
// 			excess := sumAssured - res.MinSumAssured
// 			if excess > 0 {
// 				rebate += (excess / res.RebateMultiple) * res.RebateAmount
// 			}
// 		} else {
// 			rebate = (sumAssured / res.RebateMultiple) * res.RebateAmount
// 		}
// 	}
// 	if rebate > basePremium {
// 		rebate = 0
// 	}

// 	// Scale rebate by periodicity
// 	switch frequency {
// 	case "QUARTERLY":
// 		rebate *= 3
// 	case "HALF_YEARLY":
// 		rebate *= 6
// 	case "YEARLY":
// 		rebate *= 12
// 	}
// 	if rebate > basePremium {
// 		rebate = basePremium
// 	}

// 	finalPremium := math.Round(basePremium - rebate)

// 	log.Info(ctx, "Premium Calc | Product=%d | Age=%d | SA=%.2f | Premium=%.2f",
// 		productCode, res.Age, sumAssured, finalPremium)

// 	return &domain.PremiumResult{
// 		Eligible:     true,
// 		Age:          res.Age,
// 		Periodicity:  *res.Periodicity,
// 		BasePremium:  basePremium,
// 		Rebate:       rebate,
// 		FinalPremium: finalPremium,
// 	}, nil
// }


// ------------------------------------------------------------
// Helpers (package-level, single copy)
// ------------------------------------------------------------


// func normalizeGender(g domain.Gender) domain.Gender {
// 	normalized := strings.ToUpper(strings.TrimSpace(string(g)))

// 	switch normalized {
// 	case "MALE", "FEMALE", "OTHER":
// 		return domain.Gender(normalized)
// 	default:
// 		return "ALL"
// 	}
// }

// Age Next Birthday (ANB)
// func calculateANB(calcDate, dob time.Time) int {
// 	years := calcDate.Year() - dob.Year()
// 	if calcDate.Month() < dob.Month() ||
// 		(calcDate.Month() == dob.Month() && calcDate.Day() < dob.Day()) {
// 		years--
// 	}
// 	return years + 1
// }

// ============================================================
// Eligibility
// ============================================================

func (r *QuoteRepository) CheckEligibility(
	ctx context.Context,
	productCode int,
	sumAssured float64,
	dateOfBirth string,
	spouseDOB *string,
	dateOfCalculation string,
	gender domain.Gender,
	premiumCeasingAge int,
) (bool, string, int, error) {

	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
	defer cancel()

	gender = domain.Gender(normalizeGender(string(gender)))

	const layout = "2006-01-02"
	calcDate, err := time.Parse(layout, dateOfCalculation)
	if err != nil {
		return false, "", 0, fmt.Errorf("invalid date_of_calculation: %w", err)
	}
	dobDate, err := time.Parse(layout, dateOfBirth)
	if err != nil {
		return false, "", 0, fmt.Errorf("invalid date_of_birth: %w", err)
	}

	age := domain.CalculateANB(calcDate, dobDate)

	// Spouse age (only for joint-life product 1005)
	spouseAge := 0
	if spouseDOB != nil && *spouseDOB != "" && productCode == 1005 {
		sd, sdErr := time.Parse(layout, *spouseDOB)
		if sdErr != nil {
			return false, "", 0, fmt.Errorf("invalid spouse_dob: %w", sdErr)
		}
		spouseAge = domain.CalculateANB(calcDate, sd)
	}

	// Joint-life age adjustment: lower age + addition from ys_average_age
	if spouseAge > 0 {
		var add int
		lookupErr := r.db.QueryRow(ctx, `
			SELECT age_addition_to_lower_age
			FROM policy_issue.ys_average_age
			WHERE age_difference = ABS($1 - $2)
			  AND status = 'ACTIVE'
			LIMIT 1
		`, age, spouseAge).Scan(&add)

		if lookupErr == nil {
			if age < spouseAge {
				age = age + add
			} else {
				age = spouseAge + add
			}
		}
	}

	// Params:
	// $1 = product_code, $2 = sum_assured, $3 = age,
	// $4 = ceasing_age, $5 = gender (text)
	query := `
	SELECT
		CASE
			WHEN e.min_age IS NOT NULL AND $3 < e.min_age THEN false
			WHEN e.max_age IS NOT NULL AND $3 > e.max_age THEN false
			WHEN e.min_sum_assured IS NOT NULL AND $2 < e.min_sum_assured THEN false
			WHEN e.max_sum_assured IS NOT NULL AND $2 > e.max_sum_assured THEN false
			WHEN e.gender_allowed IS NOT NULL
				AND $5 <> 'ALL'
				AND e.gender_allowed::text <> $5
				AND e.gender_allowed::text <> 'ALL' THEN false
			WHEN e.maturity_age_term IS NOT NULL
				AND NOT ($4 = ANY(e.maturity_age_term)) THEN false
			ELSE true
		END AS is_eligible,

		CASE
			WHEN e.min_age IS NOT NULL AND $3 < e.min_age THEN 'AGE_BELOW_MIN'
			WHEN e.max_age IS NOT NULL AND $3 > e.max_age THEN 'AGE_ABOVE_MAX'
			WHEN e.min_sum_assured IS NOT NULL AND $2 < e.min_sum_assured THEN 'SA_BELOW_MIN'
			WHEN e.max_sum_assured IS NOT NULL AND $2 > e.max_sum_assured THEN 'SA_ABOVE_MAX'
			WHEN e.gender_allowed IS NOT NULL
				AND $5 <> 'ALL'
				AND e.gender_allowed::text <> $5
				AND e.gender_allowed::text <> 'ALL' THEN 'GENDER_NOT_ALLOWED'
			WHEN e.maturity_age_term IS NOT NULL
				AND NOT ($4 = ANY(e.maturity_age_term)) THEN 'INVALID_TERM'
			ELSE 'ELIGIBLE'
		END AS reason
	FROM policy_issue.product_eligibility e
	WHERE e.product_code = $1
	  AND e.isactive = true
	LIMIT 1;
	`

	var isEligible bool
	var reason string

	err = r.db.QueryRow(ctx, query,
		productCode,
		sumAssured,
		age,
		premiumCeasingAge,
		gender,
	).Scan(&isEligible, &reason)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, "PRODUCT_NOT_FOUND", age, nil
		}
		return false, "", 0, fmt.Errorf("checking eligibility: %w", err)
	}

	return isEligible, reason, age, nil
}

// ============================================================
// Premium calculation
// ============================================================
func (r *QuoteRepository) CalculatePremium(
	ctx context.Context,
	productCode int,
	sumAssured float64,
	age int,
	spouseAge int,
	frequency string,
	premiumCeasingAge int,
	ageProofType string,
	gender string,
	mode string,
) ([]domain.PremiumRow, error) {

	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
	defer cancel()

	mode = strings.ToUpper(strings.TrimSpace(mode))
	if mode == "" {
		mode = "SINGLE"
	}
	frequency = strings.ToUpper(strings.TrimSpace(frequency))
	gender = normalizeGender(gender)

	// Params:
	// $1 = product_code, $2 = base_sa, $3 = age, $4 = spouse_age,
	// $5 = frequency (text), $6 = ceasing_age,
	// $7 = gender (text), $8 = mode (text)
	query := `
WITH input AS (
    SELECT
        $1::int     AS product_code,
        $2::numeric AS base_sa,
        $3::int     AS age,
        $4::int     AS spouse_age,
        $5::text    AS frequency,
        $6::int     AS ceasing_age,
        $7::text    AS gender,
        $8::text    AS mode
),
product_info AS (
    SELECT 
        pm.product_code,
        pm.product_category
    FROM policy_issue.product_master pm
    JOIN input i ON pm.product_code = i.product_code
),
product_limits AS (
    SELECT pe.max_sum_assured
    FROM policy_issue.product_eligibility pe, input i
    WHERE pe.product_code = i.product_code
      AND pe.isactive = true
      AND pe.effective_from <= CURRENT_DATE
      AND (pe.effective_upto IS NULL OR pe.effective_upto >= CURRENT_DATE)
    LIMIT 1
),
sa_options AS (
    SELECT
        CASE
            WHEN i.mode = 'QUOTE' THEN i.base_sa + (gs - 1) * 100000
            ELSE i.base_sa
        END AS sum_assured,
        i.product_code,
        i.age,
        i.spouse_age,
        i.frequency,
        i.ceasing_age,
        i.gender,
        i.mode
    FROM input i,
         generate_series(1, CASE WHEN i.mode = 'QUOTE' THEN 5 ELSE 1 END) AS gs
),
sa_filtered AS (
    SELECT s.*
    FROM sa_options s
    LEFT JOIN product_limits pl ON TRUE
    WHERE s.mode <> 'QUOTE'
       OR pl.max_sum_assured IS NULL
       OR s.sum_assured <= pl.max_sum_assured
),
ys_age AS (
    SELECT y.age_addition_to_lower_age
    FROM policy_issue.ys_average_age y, input i
    WHERE y.age_difference = ABS(i.age - i.spouse_age)
      AND y.status = 'ACTIVE'
    LIMIT 1
),
effective_age AS (
    SELECT
        CASE
            WHEN s.spouse_age > 0
                THEN LEAST(s.age, s.spouse_age) + COALESCE(y.age_addition_to_lower_age, 0)
            ELSE s.age
        END AS age,
        s.sum_assured,
        s.product_code,
        s.frequency,
        s.ceasing_age,
        s.gender,
        s.mode
    FROM sa_filtered s
    LEFT JOIN ys_age y ON TRUE
),
policy_data AS (
    SELECT
        e.age,
        e.sum_assured,
        e.product_code,
        e.frequency,
        e.ceasing_age,
        e.gender,
        e.mode,
        pi.product_category,

        CASE
            WHEN pi.product_category IN ('AEA','JLA') 
                THEN e.ceasing_age
            ELSE (e.ceasing_age - e.age)
        END AS policy_term

    FROM effective_age e
    JOIN product_info pi 
        ON pi.product_code = e.product_code
),
rate AS (
    SELECT
        pd.sum_assured,
        pd.age,
        pd.product_code,
        pd.policy_term,
        r.periodicity,
        r.premium_per_sumassured,
        r.sum_assured AS rate_sa
    FROM policy_data pd
    JOIN policy_issue.product_premium_rate r
      ON r.product_code = pd.product_code
    WHERE
        r.isactive = true
        AND r.sum_assured IS NOT NULL
        AND r.sum_assured > 0
        AND r.age_at_entry = pd.age
        AND (pd.gender = 'ALL' OR r.gender::text = pd.gender OR r.gender::text = 'ALL')
        AND r.ceasing_age_term = pd.ceasing_age
        AND (pd.mode = 'QUOTE' OR r.periodicity::text = pd.frequency)
),
bonus AS (
    SELECT DISTINCT ON (pd.sum_assured)
        pd.sum_assured,

        CASE
            WHEN i.mode = 'QUOTE' THEN
                (pd.sum_assured / 1000.0)
                * COALESCE(b.bonus_rate_per_sum_assured, 0)
                * pd.policy_term
            ELSE 0
        END AS tentative_bonus

    FROM policy_data pd
    JOIN input i ON TRUE

    LEFT JOIN LATERAL (
    SELECT b.bonus_rate_per_sum_assured
    FROM policy_issue.product_bonus_rate b
    WHERE b.product_code = i.product_code
      AND b.bonus_type = 'NORMAL'
      AND b.isactive = true
    ORDER BY b.bonus_declaration_year DESC
    LIMIT 1
) b ON TRUE
)

SELECT
    r.sum_assured,
    r.age,
    r.periodicity,
    r.premium_per_sumassured,
    r.rate_sa,
    COALESCE(rb.computed_rebate, 0)  AS rebate_amount,
    COALESCE(bn.tentative_bonus, 0)  AS tentative_bonus
FROM rate r
LEFT JOIN bonus bn
    ON bn.sum_assured = r.sum_assured
LEFT JOIN LATERAL (
    SELECT
        CASE
            WHEN rb.min_sum_assured IS NOT NULL
                 AND rb.min_sum_assured > 0
                 AND r.sum_assured >= rb.min_sum_assured
                 AND rb.multiples_of_sum_assured > 0
            THEN rb.rebate_amount
                 + FLOOR((r.sum_assured - rb.min_sum_assured) / rb.multiples_of_sum_assured)
                   * rb.rebate_amount
            WHEN rb.multiples_of_sum_assured > 0
            THEN FLOOR(r.sum_assured / rb.multiples_of_sum_assured) * rb.rebate_amount

            ELSE 0
        END AS computed_rebate
    FROM policy_issue.product_rebate_master rb
    WHERE rb.product_code = r.product_code
      AND rb.isactive = true
      AND (rb.min_sum_assured IS NULL OR r.sum_assured >= rb.min_sum_assured)
    ORDER BY rb.min_sum_assured DESC NULLS LAST
    LIMIT 1
) rb ON TRUE
ORDER BY r.sum_assured, r.periodicity;
`
	rows, err := r.db.Query(ctx, query,
		productCode,
		sumAssured,
		age,
		spouseAge,
		frequency,
		premiumCeasingAge,
		gender,
		mode,
	)
	if err != nil {
		return nil, fmt.Errorf("querying premium rates: %w", err)
	}
	defer rows.Close()

	var results []domain.PremiumRow
	for rows.Next() {
		var (
			sa, rate, rateSA float64
			rebateAmount     float64 // pre-computed monthly rebate from SQL
			periodicity      string
			rowAge           int
			tentativeBonus   float64
		)
		if err := rows.Scan(
			&sa,
			&rowAge,
			&periodicity,
			&rate,
			&rateSA,
			&rebateAmount,
			&tentativeBonus,
		); err != nil {
			return nil, fmt.Errorf("scanning premium row: %w", err)
		}
		if rateSA <= 0 {
			return nil, fmt.Errorf("invalid rate_sa=%v for product=%d", rateSA, productCode)
		}

		// Base & loaded premium
		basePremium := math.Round((sa / rateSA) * rate)
		loadedPremium := basePremium
		if strings.ToUpper(ageProofType) == "NON_STANDARD" {
			loadedPremium = math.Round(basePremium * 1.05)
		}

		// Monthly rebate already computed by SQL.
		// Sanity guard: if monthly rebate exceeds loaded premium, drop it.
		rebate := rebateAmount
		if rebate > loadedPremium {
			rebate = 0
		}

		// Scale monthly rebate by periodicity
		switch periodicity {
		case "MONTHLY":
			// × 1
		case "QUARTERLY":
			rebate *= 3
		case "HALF_YEARLY":
			rebate *= 6
		case "YEARLY":
			rebate *= 12
		}

		// Cap final rebate at loaded premium
		if rebate > loadedPremium {
			rebate = loadedPremium
		}

		netPremium := math.Round(loadedPremium - rebate)

		results = append(results, domain.PremiumRow{
			SumAssured:     sa,
			Periodicity:    periodicity,
			Age:            rowAge,
			BasePremium:    basePremium,
			LoadedPremium:  loadedPremium,
			Rebate:         rebate,
			NetPremium:     netPremium,
			FinalPremium:   netPremium,
			TentativeBonus: tentativeBonus,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating premium rows: %w", err)
	}

	return results, nil
}

func normalizeGender(g string) string {
	g = strings.ToUpper(strings.TrimSpace(g))
	switch g {
	case "MALE", "FEMALE", "OTHER":
		return g
	default:
		return "ALL"
	}
}

// Age Next Birthday (ANB)
func calculateANB(calcDate, dob time.Time) int {
	years := calcDate.Year() - dob.Year()
	if calcDate.Month() < dob.Month() ||
		(calcDate.Month() == dob.Month() && calcDate.Day() < dob.Day()) {
		years--
	}
	return years + 1
}
// func (r *QuoteRepository) CalculatePremium(
// 	ctx context.Context,
// 	productCode int,
// 	sumAssured float64,
// 	age int,
// 	spouseAge int,
// 	frequency domain.PremiumFrequency,
// 	premiumCeasingAge int,
// 	ageProofType domain.AgeProofType,
// 	gender domain.Gender,
// 	mode string,
// ) ([]domain.PremiumRow, error) {

// 	ctx, cancel := context.WithTimeout(ctx, r.cfg.GetDuration("db.QueryTimeoutMed"))
// 	defer cancel()

// 	mode = strings.ToUpper(strings.TrimSpace(mode))
// 	if mode == "" {
// 		mode = "SINGLE"
// 	}
// 	frequency = domain.PremiumFrequency(strings.ToUpper(strings.TrimSpace(string(frequency))))
// 	gender = normalizeGender(gender)

// 	// Params:
// 	// $1 = product_code, $2 = base_sa, $3 = age, $4 = spouse_age,
// 	// $5 = frequency (text), $6 = ceasing_age,
// 	// $7 = gender (text), $8 = mode (text)
// 	query := `
// WITH input AS (
//     SELECT
//         $1::int     AS product_code,
//         $2::numeric AS base_sa,
//         $3::int     AS age,
//         $4::int     AS spouse_age,
//         $5::text    AS frequency,
//         $6::int     AS ceasing_age,
//         $7::text    AS gender,
//         $8::text    AS mode
// ),
// product_limits AS (
//     SELECT pe.max_sum_assured
//     FROM policy_issue.product_eligibility pe, input i
//     WHERE pe.product_code = i.product_code
//       AND pe.isactive = true
//       AND CURRENT_DATE BETWEEN pe.effective_from
//                            AND COALESCE(pe.effective_upto, CURRENT_DATE)
//     LIMIT 1
// ),
// sa_options AS (
//     SELECT
//         CASE
//             WHEN i.mode = 'QUOTE' THEN i.base_sa + (gs - 1) * 100000
//             ELSE i.base_sa
//         END AS sum_assured,
//         i.product_code,
//         i.age,
//         i.spouse_age,
//         i.frequency,
//         i.ceasing_age,
//         i.gender,
//         i.mode
//     FROM input i,
//          generate_series(1, CASE WHEN i.mode = 'QUOTE' THEN 5 ELSE 1 END) AS gs
// ),
// sa_filtered AS (
//     SELECT s.*
//     FROM sa_options s, product_limits pl
//     WHERE s.mode <> 'QUOTE'
//        OR s.sum_assured <= pl.max_sum_assured
// ),
// ys_age AS (
//     SELECT y.age_addition_to_lower_age
//     FROM policy_issue.ys_average_age y, input i
//     WHERE y.age_difference = ABS(i.age - i.spouse_age)
//       AND y.status = 'ACTIVE'
//     LIMIT 1
// ),
// effective_age AS (
//     SELECT
//         CASE
//             WHEN s.spouse_age > 0
//                 THEN LEAST(s.age, s.spouse_age) + COALESCE(y.age_addition_to_lower_age, 0)
//             ELSE s.age
//         END AS age,
//         s.sum_assured,
//         s.product_code,
//         s.frequency,
//         s.ceasing_age,
//         s.gender,
//         s.mode
//     FROM sa_filtered s
//     LEFT JOIN ys_age y ON TRUE
// ),
// rate AS (
//     SELECT
//         e.sum_assured,
//         e.age,
//         r.periodicity,
//         r.premium_per_sumassured,
//         r.sum_assured AS rate_sa
//     FROM effective_age e
//     JOIN policy_issue.product_premium_rate r
//       ON r.product_code = e.product_code
//     WHERE
//         r.isactive = true
//         AND r.age_at_entry = e.age
//         AND (e.gender = 'ALL' OR r.gender::text = e.gender OR r.gender::text = 'ALL')
//         AND r.ceasing_age_term = e.ceasing_age
//         AND (e.mode = 'QUOTE' OR r.periodicity::text = e.frequency)
// )
// SELECT
//     sum_assured,
//     age,
//     periodicity,
//     premium_per_sumassured,
//     rate_sa
// FROM rate
// ORDER BY sum_assured, periodicity;
// `
// 	rows, err := r.db.Query(ctx, query,
// 		productCode,
// 		sumAssured,
// 		age,
// 		spouseAge,
// 		frequency,
// 		premiumCeasingAge,
// 		gender,
// 		mode,
// 	)
// 	if err != nil {
// 		return nil, fmt.Errorf("querying premium rates: %w", err)
// 	}
// 	defer rows.Close()

// 	var results []domain.PremiumRow
// 	for rows.Next() {
// 		var (
// 			sa, rate, rateSA float64
// 			periodicity      string
// 			rowAge           int
// 		)
// 		if err := rows.Scan(&sa, &rowAge, &periodicity, &rate, &rateSA); err != nil {
// 			return nil, fmt.Errorf("scanning premium row: %w", err)
// 		}
// 		if rateSA <= 0 {
// 			return nil, fmt.Errorf("invalid rate_sa=%v for product=%d", rateSA, productCode)
// 		}

// 		basePremium := math.Round((sa / rateSA) * rate)
// 		loadedPremium := basePremium
// 		if strings.ToUpper(string(ageProofType)) == "NON_STANDARD" {
// 	    loadedPremium = math.Round(basePremium * 1.05)
// 	}

// 		results = append(results, domain.PremiumRow{
// 			SumAssured:    sa,
// 			Periodicity:   periodicity,
// 			Age:           rowAge,
// 			BasePremium:   basePremium,
// 			LoadedPremium: loadedPremium,
// 			Rebate:        0,
// 			NetPremium:    loadedPremium,
// 			FinalPremium:  loadedPremium,
// 			GSTAmount : 0,
// 		})
// 	}
// 	if err := rows.Err(); err != nil {
// 		return nil, fmt.Errorf("iterating premium rows: %w", err)
// 	}

// 	return results, nil
// }
