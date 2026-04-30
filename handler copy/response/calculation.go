package response

import (
	"net/http"
	"policy-issue-service/core/port"
)

// --- CALC-POL-001: Premium Calculation ---

type PeriodicityPremium struct {
	Periodicity       string  `json:"periodicity"`
	BasePremium       float64 `json:"base_premium"`
	LoadedPremium     float64 `json:"loaded_premium"`
	RebateAmount      float64 `json:"rebate_amount"`
	NetPremium        float64 `json:"net_premium"`
	TotalGST          float64 `json:"total_gst"`
	TotalFirstPayment float64 `json:"total_first_payment"`
	ModalPremium      float64 `json:"modal_premium"`
	IsEligible        bool    `json:"is_eligible"`
	Reason            string  `json:"reason,omitempty"`
}

type SumAssuredPremium struct {
	SumAssured       int                  `json:"sum_assured"`
	AllPeriodicities []PeriodicityPremium `json:"all_periodicities"`
}

// Full premium response (used by CalculatePremium + CalculateFirstPremium)
type PremiumCalcResponse struct {
	port.StatusCodeAndMessage
	MedicalFee      float64             `json:"medical_fee"`
	SumAssuredRange []SumAssuredPremium `json:"sum_assured_range"`
}

// Range/eligibility response (used by CalculateFirstPremiumRange)
type PremiumCalResponse struct {
	port.StatusCodeAndMessage
	SumAssuredRange []SumAssuredPremium `json:"sum_assured_range"`
}

// --- CALC-POL-002: Maturity Value Calculation ---

type MaturityCalcResponse struct {
	port.StatusCodeAndMessage
	GuaranteedSumAssured    float64 `json:"guaranteed_sum_assured"`
	IndicativeBonus         float64 `json:"indicative_bonus"`
	IndicativeMaturityValue float64 `json:"indicative_maturity_value"`
	BonusRateUsed           float64 `json:"bonus_rate_used"`
	Disclaimer              string  `json:"disclaimer"`
}

// --- CALC-POL-003: FLC Refund Calculation ---

type FLCRefundCalcResponse struct {
	port.StatusCodeAndMessage
	PremiumPaid              float64 `json:"premium_paid"`
	ProportionateRiskPremium float64 `json:"proportionate_risk_premium"`
	StampDutyDeduction       float64 `json:"stamp_duty_deduction"`
	MedicalFeeDeduction      float64 `json:"medical_fee_deduction"`
	TotalDeductions          float64 `json:"total_deductions"`
	NetRefundAmount          float64 `json:"net_refund_amount"`
}

// --- CALC-POL-004: GST Calculation ---

type GSTCalcResponse struct {
	port.StatusCodeAndMessage
	BaseAmount float64 `json:"base_amount"`
	GSTRate    float64 `json:"gst_rate"`
	CGST       float64 `json:"cgst"`
	SGST       float64 `json:"sgst"`
	IGST       float64 `json:"igst"`
	TotalGST   float64 `json:"total_gst"`
	GSTType    string  `json:"gst_type"`
}

type GetTermAndPremiumCeasingAgeResponse struct {
	StatusCodeAndMessage port.StatusCodeAndMessage `json:",inline"`
	ProductCode          string                    `json:"product_code"`
	AgeAtEntry           int                       `json:"age_at_entry"`
	Periodicity          []string                  `json:"periodicity"`
	Terms                []int                     `json:"terms,omitempty"`
	PremiumCeasingAges   []int                     `json:"premium_ceasing_ages,omitempty"`
}

func BuildEligibilityResponse(sumAssured int, isEligible bool, reason, message string) *PremiumCalResponse {
	return &PremiumCalResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Success:    true,
			Message:    message,
		},
		SumAssuredRange: []SumAssuredPremium{{
			SumAssured: sumAssured,
			AllPeriodicities: []PeriodicityPremium{{
				IsEligible: isEligible,
				Reason:     reason,
			}},
		}},
	}
}