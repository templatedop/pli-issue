package response

import (
	"time"

	"policy-issue-service/core/port"
)

// MedicalFeeCalculationResponse is the response for fee calculation
type MedicalFeeCalculationResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      FeeCalculationData `json:"data"`
}

// FeeCalculationData contains fee calculation details
type FeeCalculationData struct {
	SumAssured float64 `json:"sum_assured"`
	CaseType   string  `json:"case_type"`
	FeeAmount  float64 `json:"fee_amount"`
	FeeBand    string  `json:"fee_band"`
}

// FeePaymentResponse is the response for fee payment processing
type FeePaymentResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      FeePaymentData `json:"data"`
}

// FeePaymentData contains payment processing details
type FeePaymentData struct {
	PaymentID        string     `json:"payment_id"`
	AppointmentID    string     `json:"appointment_id"`
	DoctorID         string     `json:"examiner_id"`
	FeeAmount        float64    `json:"fee_amount"`
	FeeBand          string     `json:"fee_band"`
	PaymentStatus    string     `json:"payment_status"`
	PaymentReference string     `json:"payment_reference"`
	PaymentDate      *time.Time `json:"payment_date"`
	FundSource       string     `json:"fund_source"`
	AccountHead      string     `json:"account_head"`
}

// FeePaymentStatusResponse is the response for payment status inquiry
type FeePaymentStatusResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      FeePaymentStatusData `json:"data"`
}

// FeePaymentStatusData contains complete payment status information
type FeePaymentStatusData struct {
	PaymentID         string     `json:"payment_id"`
	AppointmentID     string     `json:"appointment_id"`
	ProposalID        string     `json:"proposal_id,omitempty"`
	PolicyNumber      string     `json:"policy_number,omitempty"`
	DoctorID          string     `json:"examiner_id"`
	CaseType          string     `json:"case_type"`
	SumAssured        float64    `json:"sum_assured"`
	FeeAmount         float64    `json:"fee_amount"`
	FeeBand           string     `json:"fee_band"`
	PaymentStatus     string     `json:"payment_status"`
	PaymentDate       *time.Time `json:"payment_date,omitempty"`
	PaymentReference  string     `json:"payment_reference,omitempty"`
	FundSource        string     `json:"fund_source"`
	AccountHead       string     `json:"account_head"`
	DeductedInRefund  bool       `json:"deducted_in_refund"`
	RefundType        string     `json:"refund_type,omitempty"`
	PaymentFailReason string     `json:"payment_fail_reason,omitempty"`
}
