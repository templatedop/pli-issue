package handler

import (
	"net/http"
	"policy-issue-service/core/domain"
	"policy-issue-service/core/port"
	"policy-issue-service/handler/response"
	resp "policy-issue-service/handler/response"
	repo "policy-issue-service/repo/postgres"
	"sort"    // ADD
	"strings" // ADD
	"time"    // ADD

	config "gitlab.cept.gov.in/it-2.0-common/api-config"
	serverHandler "gitlab.cept.gov.in/it-2.0-common/n-api-server/handler"
	serverRoute "gitlab.cept.gov.in/it-2.0-common/n-api-server/route"
)

// CalculationHandler handles calculation preview HTTP endpoints
// Phase 7: [CALC-POL-001] to [CALC-POL-004]
type CalculationHandler struct {
	*serverHandler.Base
	quoteRepo   *repo.QuoteRepository
	productRepo *repo.ProductRepository
	cfg         *config.Config
}

// NewCalculationHandler creates a new CalculationHandler instance
func NewCalculationHandler(quoteRepo *repo.QuoteRepository, productRepo *repo.ProductRepository, cfg *config.Config) *CalculationHandler {
	base := serverHandler.New("Calculation").SetPrefix("/v1").AddPrefix("")
	return &CalculationHandler{
		Base:        base,
		quoteRepo:   quoteRepo,
		productRepo: productRepo,
		cfg:         cfg,
	}
}

// Routes returns the routes for the CalculationHandler
func (h *CalculationHandler) Routes() []serverRoute.Route {
	return []serverRoute.Route{
		// serverRoute.POST("/calculate/premium", h.CalculatePremium).Name("Calculate Premium"),
		serverRoute.POST("/calculate", h.CalculateFirstPremiumRange).Name("CalculateFirstPremiumRange"),
		serverRoute.POST("/calculate/maturity-value", h.CalculateMaturityValue).Name("Calculate Maturity Value"),
		serverRoute.POST("/calculate/flc-refund", h.CalculateFLCRefund).Name("Calculate FLC Refund"),
		serverRoute.POST("/calculate/gst", h.CalculateGST).Name("Calculate GST"),	
	}
}

// CalculatePremium performs full premium calculation with base premium, GST, rebates
// [CALC-POL-001] Calculate premium breakdown
// [BR-POL-001] Base Premium = (SA / 1000) x Rate from Sankalan table
// [BR-POL-002] GST = 18% of net premium (CGST 9% + SGST 9% or IGST 18%)
// [BR-POL-003] Rebate based on frequency (Yearly: 2%, Half-Yearly: 1%)
// [BR-POL-004] RPLI Non-Standard Age Proof Loading = base × 1.05
// [BR-POL-010] Total Premium Calculation (End-to-End)
// func (h *CalculationHandler) CalculatePremium(sctx *serverRoute.Context, req PremiumCalculationRequest) (*resp.PremiumCalcResponse, error) {

// 	// ---------------------------------
// 	// FETCH PRODUCT (ONLY ONCE)
// 	// ---------------------------------
// 	product, err := h.productRepo.GetProductByCode(sctx.Ctx, req.ProductCode)
// 	if err != nil {
// 		log.Error(sctx.Ctx, "Invalid product code: %v", err)
// 		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
// 			apierrors.HTTPErrorBadRequest,
// 			"Invalid product code",
// 			err,
// 		)
// 	}

// 	// AGE CALCULATION (ANB)
// 	ageAtEntry, err := domain.CalculateAgeAtEntry(sctx.Ctx, req.ProductCode, req.DateOfBirth, req.SpouseDOB,
// 		req.DateOfCalculation, h.quoteRepo.GetJointLifeAgeAddition)
// 	if err != nil {
// 		log.Error(sctx.Ctx, "Age calculation failed: %v", err)
// 		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
// 			apierrors.HTTPErrorBadRequest,
// 			"Invalid age calculation",
// 			err,
// 		)
// 	}
// 	log.Info(sctx.Ctx, "AGE FINAL | Product=%s | AgeAtEntry=%d", req.ProductCode, ageAtEntry)

// 	// effectivePolicyTerm, effectivePremiumCeasingAge, err := domain.ResolveCoverageForProduct(
// 	// 	req.ProductCode,
// 	// 	ageAtEntry,
// 	// 	&req.Term,
// 	// 	&req.PremiumCeasingAge,
// 	// )
// 	// if err != nil {
// 	// 	return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
// 	// 		apierrors.HTTPErrorBadRequest,
// 	// 		err.Error(),
// 	// 		err,
// 	// 	)
// 	// }

// 	err = domain.ValidateProductAge(req.ProductCode, ageAtEntry, req.Term)
// 	if err != nil {
// 		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
// 			apierrors.HTTPErrorBadRequest,
// 			"Age validation failed",
// 			err,
// 		)
// 	}
// 	// layout := "2006-01-02"

// 	// dob, err := time.Parse(layout, req.DateOfBirth)
// 	// if err != nil {
// 	// 	return nil, fmt.Errorf("invalid date_of_birth format (YYYY-MM-DD required)")
// 	// }

// 	// calcDate, err := time.Parse(layout, req.DateOfCalculation)
// 	// if err != nil {
// 	// 	return nil, fmt.Errorf("invalid date_of_calculation format (YYYY-MM-DD required)")
// 	// }

// 	// if calcDate.Before(dob) {
// 	// 	return nil, fmt.Errorf("date_of_calculation cannot be before date_of_birth")
// 	// }

// 	// // ---- PROPOSER ANB ----
// 	// years := calcDate.Year() - dob.Year()
// 	// if calcDate.Month() < dob.Month() ||
// 	// 	(calcDate.Month() == dob.Month() && calcDate.Day() < dob.Day()) {
// 	// 	years--
// 	// }

// 	// proposerANB := years + 1
// 	// ageAtEntry := proposerANB

// 	// // JOINT LIFE AGE CALCULATION (ONLY FOR 1005)
// 	// if req.ProductCode == "1005" {

// 	// 	if req.SpouseDOB == nil {
// 	// 		return nil, fmt.Errorf("spouse_dob required for product 1005")
// 	// 	}

// 	// 	spouseDob, err := time.Parse(layout, *req.SpouseDOB)
// 	// 	if err != nil {
// 	// 		return nil, fmt.Errorf("invalid spouse_dob format (YYYY-MM-DD required)")
// 	// 	}

// 	// 	if calcDate.Before(spouseDob) {
// 	// 		return nil, fmt.Errorf("date_of_calculation cannot be before spouse_dob")
// 	// 	}

// 	// 	spouseYears := calcDate.Year() - spouseDob.Year()
// 	// 	if calcDate.Month() < spouseDob.Month() ||
// 	// 		(calcDate.Month() == spouseDob.Month() && calcDate.Day() < spouseDob.Day()) {
// 	// 		spouseYears--
// 	// 	}

// 	// 	spouseANB := spouseYears + 1

// 	// 	// Determine lower & higher age
// 	// 	lowerAge := proposerANB
// 	// 	higherAge := spouseANB

// 	// 	if spouseANB < proposerANB {
// 	// 		lowerAge = spouseANB
// 	// 		higherAge = proposerANB
// 	// 	}

// 	// 	ageDiff := higherAge - lowerAge

// 	// 	// Fetch addition from table
// 	// 	ageAddition, err := h.quoteRepo.GetJointLifeAgeAddition(
// 	// 		sctx.Ctx,
// 	// 		ageDiff,
// 	// 	)
// 	// 	if err != nil {
// 	// 		return nil, err
// 	// 	}

// 	// 	ageAtEntry = lowerAge + ageAddition
// 	// }

// 	// ---------------------------------
// 	// DETERMINE LOOKUP FIELD
// 	// ---------------------------------
// 	var lookupField string
// 	var lookupValue int

// 	switch req.ProductCode {
// 	case "1002", "1005", "5002", "5003":
// 		if req.Term <= 0 {
// 			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
// 				apierrors.HTTPErrorBadRequest,
// 				fmt.Sprintf("term required for product %s", req.ProductCode),
// 				nil,
// 			)
// 		}
// 		lookupField = "term"
// 		lookupValue = req.Term

// 	case "1001", "1003", "1004", "1006",
// 		"5001", "5004", "5005", "5006":
// 		if req.PremiumCeasingAge <= ageAtEntry {
// 			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
// 				apierrors.HTTPErrorBadRequest,
// 				fmt.Sprintf("premium_ceasing_age must be greater than age_at_entry for product %s", req.ProductCode),
// 				nil,
// 			)
// 		}
// 		// lookupField := "term"
// 		// lookupValue := effectivePolicyTerm
// 		// if effectivePremiumCeasingAge != nil {
// 		lookupField = "premium_ceasing_age"
// 		lookupValue = req.PremiumCeasingAge

// 	default:
// 		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
// 			apierrors.HTTPErrorBadRequest,
// 			fmt.Sprintf("product code not found: %s", req.ProductCode),
// 			nil,
// 		)
// 		// 	lookupValue = *effectivePremiumCeasingAge
// 		// }
// 	}
// 	// ---------------------------------
// 	// GST / STAMP DUTY / MEDICAL
// 	// ---------------------------------
// 	gstRate := 0.0

// 	providerState := req.ProviderState
// 	if providerState == "" {
// 		providerState = "MH"
// 	}

// 	stampDuty := 0.0

// 	medicalFee := 0.0
// 	if product.IsMedicalRequired(float64(req.SumAssured)) {
// 		medicalFee = 500.0
// 	}

// 	// ---------------------------------
// 	// CALCULATE SUM ASSURED RANGE
// 	// ---------------------------------
// 	sumAssuredRange := make([]resp.SumAssuredPremium, 0)
// 	stepSize := 100000
// 	totalRows := 5

// 	for i := 0; i < totalRows; i++ {

// 		sa := req.SumAssured + (i * stepSize)
// 		saPeriodicities := make([]resp.PeriodicityPremium, 0)

// 		for _, p := range product.AvailableFrequencies {

// 			pRate, pBaseSumAssd, err := h.quoteRepo.GetPremiumRate(
// 				sctx.Ctx,
// 				req.ProductCode,
// 				string(product.ProductCategory),
// 				ageAtEntry,
// 				req.Gender,
// 				p,
// 				lookupField,
// 				lookupValue,
// 			)
// 			if err != nil || pBaseSumAssd <= 0 || sa%pBaseSumAssd != 0 {
// 				continue
// 			}

// 			pUnits := sa / pBaseSumAssd
// 			pBase := math.Round(float64(pUnits) * pRate)

// 			pLoaded := pBase
// 			if req.AgeProofType == "NON_STANDARD" && product.ProductType == domain.PolicyTypeRPLI {
// 				pLoaded = math.Round(pBase * 1.05)
// 			}
// 			pRebate, err := h.quoteRepo.GetRebate(sctx.Ctx, req.ProductCode, sa)
// 			if err != nil || pRebate > pLoaded {
// 				pRebate = 0
// 			}

// 			// multiply rebate based on periodicity
// 			switch p {
// 			case "MONTHLY":
// 				pRebate = pRebate * 1
// 			case "QUARTERLY":
// 				pRebate = pRebate * 3
// 			case "HALF_YEARLY":
// 				pRebate = pRebate * 6
// 			case "YEARLY":
// 				pRebate = pRebate * 12
// 			}
// 			// safety check after multiplying
// 			if pRebate > pLoaded {
// 				pRebate = pLoaded
// 			}
// 			pNet := math.Round(pLoaded - pRebate)
// 			var pCGST, pSGST, pIGST float64
// 			if req.InsuredState == providerState || req.InsuredState == "" {
// 				pCGST = pNet * gstRate / 2
// 				pSGST = pNet * gstRate / 2
// 			} else {
// 				pIGST = pNet * gstRate
// 			}
// 			pGST := math.Round((pCGST+pSGST+pIGST)*100) / 100
// 			pTotal := math.Round(pNet + pGST + stampDuty + medicalFee)

// 			saPeriodicities = append(saPeriodicities, resp.PeriodicityPremium{
// 				Periodicity:       p,
// 				BasePremium:       pBase,
// 				LoadedPremium:     pLoaded,
// 				RebateAmount:      pRebate,
// 				NetPremium:        pNet,
// 				TotalGST:          pGST,
// 				TotalFirstPayment: pTotal,
// 				ModalPremium:      pNet,
// 			})
// 		}

// 		if len(saPeriodicities) > 0 {
// 			sumAssuredRange = append(sumAssuredRange, resp.SumAssuredPremium{
// 				SumAssured:       sa,
// 				AllPeriodicities: saPeriodicities,
// 			})
// 		}
// 	}

// 	if len(sumAssuredRange) == 0 {
// 		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
// 			apierrors.HTTPErrorNotFound,
// 			"No premium rates found for this product and age combination",
// 			nil,
// 		)
// 	}

// 	// ---------------------------------
// 	// RESPONSE
// 	// ---------------------------------
// 	return &resp.PremiumCalcResponse{
// 		StatusCodeAndMessage: port.StatusCodeAndMessage{
// 			StatusCode: http.StatusOK,
// 			Success:    true,
// 			Message:    "Premium calculated successfully",
// 		},
// 		MedicalFee:      medicalFee,
// 		SumAssuredRange: sumAssuredRange,
// 	}, nil
// }

// CalculateMaturityValue estimates indicative maturity value with guaranteed and bonus components
// [CALC-POL-002] Maturity value estimation
// [FR-POL-001] Quote generation with benefit illustration
func (h *CalculationHandler) CalculateMaturityValue(sctx *serverRoute.Context, req MaturityCalculationRequest) (*resp.MaturityCalcResponse, error) {
	guaranteedSA := req.SumAssured

	// Get indicative bonus rate from config
	bonusRate := h.cfg.GetFloat64("quote.default_bonus_rate")
	if bonusRate <= 0 {
		bonusRate = 4.5 // fallback default: 4.5% per annum
	}

	// Indicative bonus = SA × (bonus_rate / 100) × policy_term
	indicativeBonus := req.SumAssured * (bonusRate / 100) * float64(req.PolicyTerm)

	// Indicative maturity value = guaranteed SA + indicative bonus
	indicativeMaturityValue := guaranteedSA + indicativeBonus

	return &resp.MaturityCalcResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Maturity value calculated successfully",
		},
		GuaranteedSumAssured:    guaranteedSA,
		IndicativeBonus:         indicativeBonus,
		IndicativeMaturityValue: indicativeMaturityValue,
		BonusRateUsed:           bonusRate,
		Disclaimer:              "The maturity value shown is indicative only. Actual maturity value depends on bonus declared by PLI Directorate each year. Past performance is not indicative of future results.",
	}, nil
}

// CalculateFLCRefund calculates the Free Look Cancellation refund amount
// [CALC-POL-003] FLC refund preview
// [BR-POL-009] FLC Refund Calculation:
//
//	proportionate_risk_premium = (base_premium / 365) × days_of_coverage
//	flc_refund = initial_premium_paid - proportionate_risk_premium - stamp_duty - medical_fee
//	NOTE: GST is NOT refunded
func (h *CalculationHandler) CalculateFLCRefund(sctx *serverRoute.Context, req FLCRefundCalculationRequest) (*resp.FLCRefundCalcResponse, error) {
	// [BR-POL-009] Calculate proportionate risk premium
	proportionateRiskPremium := (req.BasePremium / 365.0) * float64(req.DaysOfCoverage)

	// Stamp duty deduction
	stampDutyDeduction := req.StampDuty

	// Medical fee deduction
	medicalFeeDeduction := req.MedicalFee

	// Total deductions
	totalDeductions := proportionateRiskPremium + stampDutyDeduction + medicalFeeDeduction

	// Net refund amount
	netRefundAmount := req.PremiumPaid - totalDeductions
	if netRefundAmount < 0 {
		netRefundAmount = 0
	}

	return &resp.FLCRefundCalcResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "FLC refund calculated successfully",
		},
		PremiumPaid:              req.PremiumPaid,
		ProportionateRiskPremium: proportionateRiskPremium,
		StampDutyDeduction:       stampDutyDeduction,
		MedicalFeeDeduction:      medicalFeeDeduction,
		TotalDeductions:          totalDeductions,
		NetRefundAmount:          netRefundAmount,
	}, nil
}

// CalculateGST calculates GST breakdown based on state of insured vs provider
// [CALC-POL-004] GST breakdown
// [BR-POL-002] GST Calculation:
//
//	Intra-state (same state): CGST 9% + SGST 9%
//	Inter-state (different state): IGST 18%
//	Union Territory: CGST 9% + UTGST 9% (treated same as SGST for simplicity)
func (h *CalculationHandler) CalculateGST(sctx *serverRoute.Context, req GSTCalculationRequest) (*resp.GSTCalcResponse, error) {
	providerState := req.ProviderState
	if providerState == "" {
		providerState = "MH" // Default: Maharashtra (PLI Directorate HQ)
	}

	gstRate := 0.0 // 18% GST rate

	var cgst, sgst, igst, totalGST float64
	var gstType string

	if req.InsuredState == providerState {
		// Intra-state: CGST + SGST (each 9%)
		gstType = "INTRASTATE"
		cgst = req.BaseAmount * 0.00
		sgst = req.BaseAmount * 0.00
		igst = 0
	} else {
		// Inter-state: IGST (18%)
		gstType = "INTERSTATE"
		cgst = 0
		sgst = 0
		igst = req.BaseAmount * 0.18
	}
	totalGST = cgst + sgst + igst

	return &resp.GSTCalcResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "GST calculated successfully",
		},
		BaseAmount: req.BaseAmount,
		GSTRate:    gstRate,
		CGST:       cgst,
		SGST:       sgst,
		IGST:       igst,
		TotalGST:   totalGST,
		GSTType:    gstType,
	}, nil
}

// calculatePremiumRebate calculates rebate based on payment frequency
// [BR-POL-003] Rebate Calculation
func calculatePremiumRebate(premium float64, frequency domain.PremiumFrequency) float64 {
	switch frequency {
	case domain.FrequencyYearly:
		return premium * 0.02 // 2% rebate for yearly
	case domain.FrequencyHalfYearly:
		return premium * 0.01 // 1% rebate for half-yearly
	default:
		return 0 // No rebate for monthly/quarterly
	}
}
func (h *CalculationHandler) CalculateFirstPremiumRange(
	sctx *serverRoute.Context,
	req FirstPremiumCalRequest, // same package — no prefix needed
) (*resp.PremiumCalResponse, error) {

	mode := strings.ToUpper(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "SINGLE"
	}

	// 1. Eligibility
	isEligible, reason, age, err := h.quoteRepo.CheckEligibility(
		sctx.Ctx,
		req.ProductCode,
		float64(req.SumAssured),
		req.DateOfBirth,
		req.SpouseDOB,
		req.DateOfCalculation,
		req.Gender,
		req.PremiumCeasingAge,
	)
	if err != nil {
		return nil, err
	}

	// 2. Eligibility-only
	if req.CheckOnlyEligibility {
		return response.BuildEligibilityResponse(req.SumAssured, isEligible, reason, "Eligibility checked successfully"), nil
	}

	// 3. Not eligible
	if !isEligible {
		return response.BuildEligibilityResponse(req.SumAssured, false, reason, "Not eligible"), nil
	}

	// 4. Spouse age (for joint-life product 1005)
	spouseAge := 0
	if req.SpouseDOB != nil && *req.SpouseDOB != "" && req.ProductCode == 1005 {
		const layout = "2006-01-02"
		calcDate, calcErr := time.Parse(layout, req.DateOfCalculation)
		sd, sdErr := time.Parse(layout, *req.SpouseDOB)
		if calcErr == nil && sdErr == nil {
			years := calcDate.Year() - sd.Year()
			if calcDate.Month() < sd.Month() ||
				(calcDate.Month() == sd.Month() && calcDate.Day() < sd.Day()) {
				years--
			}
			spouseAge = years + 1
		}
	}

	// 5. Premium
	rows, err := h.quoteRepo.CalculatePremium(
		sctx.Ctx,
		req.ProductCode,
		float64(req.SumAssured),
		age,
		spouseAge,
		string(req.Frequency),
		req.PremiumCeasingAge,
		string(req.AgeProofType),
		string(req.Gender),
		mode,
	)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return response.BuildEligibilityResponse(req.SumAssured, false, "NO_RATE_FOUND", "No premium data found"), nil
	}

	// 6. Group by SA
	resultMap := map[float64][]resp.PeriodicityPremium{}
	for _, row := range rows {
		resultMap[row.SumAssured] = append(resultMap[row.SumAssured], resp.PeriodicityPremium{
			Periodicity:       row.Periodicity,
			BasePremium:       row.BasePremium,
			LoadedPremium:     row.LoadedPremium,
			RebateAmount:      row.Rebate,
			NetPremium:        row.NetPremium,
			TotalGST:          0,
			TotalFirstPayment: row.FinalPremium,
			ModalPremium:      row.FinalPremium,
			IsEligible:        true,
			Reason:            "ELIGIBLE",
		})
	}

	// 7. Map → slice, stable order
	// 7. Map → slice, stable order, only whole lakhs
	output := make([]resp.SumAssuredPremium, 0, len(resultMap))
	for sa, freqs := range resultMap {
		if int(sa)%100000 != 0 {
			continue // skip 5.5L, 6.5L, etc.
		}
		sortPeriodicities(freqs)
		output = append(output, resp.SumAssuredPremium{
			SumAssured:       sa,
			AllPeriodicities: freqs,
		})
	}
	sort.Slice(output, func(i, j int) bool {
		return output[i].SumAssured < output[j].SumAssured
	})

	// 8. Final response
	message := "Premium calculated successfully"
	if mode == "QUOTE" {
		message = "Quote generated successfully"
	}

	return &resp.PremiumCalResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Success:    true,
			Message:    message,
		},
		SumAssuredRange: output,
	}, nil
}


// YEARLY → HALF_YEARLY → QUARTERLY → MONTHLY
var periodicityOrder = map[string]int{
	"YEARLY":      1,
	"HALF_YEARLY": 2,
	"QUARTERLY":   3,
	"MONTHLY":     4,
}

func sortPeriodicities(items []resp.PeriodicityPremium) {
	sort.SliceStable(items, func(i, j int) bool {
		oi, oki := periodicityOrder[items[i].Periodicity]
		oj, okj := periodicityOrder[items[j].Periodicity]
		if !oki {
			oi = 99
		}
		if !okj {
			oj = 99
		}
		if oi != oj {
			return oi < oj
		}
		return items[i].Periodicity < items[j].Periodicity
	})
}
