package domain

import (
	"database/sql"
	"time"
)

// MedicalFeeRecord represents a medical fee payment record.
type MedicalFeeRecord struct {
	ID                string         `json:"fee_id" db:"fee_id"`
	AppointmentID     string         `json:"appointment_id" db:"appointment_id"`
	ProposalID        string         `json:"proposal_id" db:"proposal_id"`
	PolicyNumber      sql.NullString `json:"policy_number" db:"policy_number"`
	DoctorID          string         `json:"examiner_id" db:"doctor_id"`
	CaseType          string         `json:"case_type" db:"case_type"`
	SumAssured        float64        `json:"sum_assured" db:"sum_assured"`
	FeeAmount         float64        `json:"fee_amount" db:"fee_amount"`
	FeeBand           string         `json:"fee_band" db:"fee_band"`
	PaymentStatus     string         `json:"payment_status" db:"payment_status"`
	PaymentReference  sql.NullString `json:"payment_reference" db:"payment_reference"`
	PaymentDate       sql.NullTime   `json:"payment_date" db:"payment_date"`
	FundSource        string         `json:"fund_source" db:"fund_source"`
	AccountHead       string         `json:"account_head" db:"account_head"`
	DeductedInRefund  bool           `json:"deducted_in_refund" db:"deducted_in_refund"`
	RefundType        sql.NullString `json:"refund_type" db:"refund_type"`
	PaymentFailReason sql.NullString `json:"payment_fail_reason" db:"payment_fail_reason"`
	CreatedAt         time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at" db:"updated_at"`
	CreatedBy         int64          `json:"created_by" db:"created_by"`
	UpdatedBy         *int64         `json:"updated_by" db:"updated_by"`
}
