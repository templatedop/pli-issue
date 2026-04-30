package commonresp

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