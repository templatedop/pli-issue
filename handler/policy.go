package handler

import (
	"fmt"
	"math"
	"net/http"
	"time"

	"policy-issue-service/core/domain"
	"policy-issue-service/core/port"
	resp "policy-issue-service/handler/response"
	repo "policy-issue-service/repo/postgres"

	"github.com/jackc/pgx/v5"
	log "gitlab.cept.gov.in/it-2.0-common/api-log"
	serverHandler "gitlab.cept.gov.in/it-2.0-common/n-api-server/handler"
	serverRoute "gitlab.cept.gov.in/it-2.0-common/n-api-server/route"
)

// PolicyHandler handles policy lifecycle HTTP endpoints
type PolicyHandler struct {
	*serverHandler.Base
	proposalRepo *repo.ProposalRepository
}

// NewPolicyHandler creates a new PolicyHandler instance
func NewPolicyHandler(proposalRepo *repo.ProposalRepository) *PolicyHandler {
	base := serverHandler.New("Policies").SetPrefix("/v1").AddPrefix("")
	return &PolicyHandler{
		Base:         base,
		proposalRepo: proposalRepo,
	}
}

// Routes returns the routes for the PolicyHandler
func (h *PolicyHandler) Routes() []serverRoute.Route {
	return []serverRoute.Route{
		serverRoute.GET("/policies/:policy_id", h.GetPolicy).Name("Get Policy"),
		serverRoute.PUT("/policies/:policy_id/dispatch", h.UpdatePolicyDispatch).Name("Update Policy Dispatch"),
		serverRoute.PUT("/policies/:policy_id/delivery", h.UpdatePolicyDelivery).Name("Update Policy Delivery"),
		serverRoute.POST("/policies/:policy_id/flc-cancel", h.CancelPolicyFLC).Name("Cancel Policy FLC"),
		serverRoute.GET("/policies/:policy_id/flc-status", h.GetFLCStatus).Name("Get FLC Status"),
	}
}

// GetPolicy retrieves policy details
// [POL-API-023] Get Policy
func (h *PolicyHandler) GetPolicy(sctx *serverRoute.Context, req PolicyIDUri) (*resp.PolicyDetailResponse, error) {
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.PolicyID)
	if err != nil {
		return nil, err
	}

	return &resp.PolicyDetailResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Policy details retrieved successfully",
		},
		ProposalID:     proposal.ProposalID,
		ProposalNumber: proposal.ProposalNumber,
		Status:         string(proposal.Status),
		CustomerID:     *proposal.CustomerID,
		SumAssured:     proposal.SumAssured,
	}, nil
}

// PolicyIDUri for policy ID in URI
type PolicyIDUri struct {
	PolicyID int64 `uri:"policy_id" validate:"required"`
}

// FLCCancelRequest for FLC cancellation
// [POL-API-022] Cancel Policy FLC
type FLCCancelRequest struct {
	PolicyID    int64  `uri:"policy_id" validate:"required"`
	Reason      string `json:"reason" validate:"required"`
	RequestedBy string `json:"requested_by" validate:"required"`
	RequestDate string `json:"request_date" validate:"required"`
}

type PolicyDispatchUpdateRequest struct {
	PolicyID     int64  `uri:"policy_id" validate:"required"`
	DispatchDate string `json:"dispatch_date" validate:"required,datetime=2006-01-02"`
	UpdatedBy    int64  `json:"updated_by" validate:"required"`
}

type PolicyDeliveryUpdateRequest struct {
	PolicyID     int64  `uri:"policy_id" validate:"required"`
	DeliveryDate string `json:"delivery_date" validate:"required,datetime=2006-01-02"`
	UpdatedBy    int64  `json:"updated_by" validate:"required"`
}

func (h *PolicyHandler) UpdatePolicyDispatch(sctx *serverRoute.Context, req PolicyDispatchUpdateRequest) (*resp.PolicyDispatchUpdateResponse, error) {
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.PolicyID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, notFound("Policy not found")
		}
		return nil, serverError("Failed to fetch policy", err)
	}

	if proposal.Status != domain.ProposalStatusIssued && proposal.Status != domain.ProposalStatusDispatched && proposal.Status != domain.ProposalStatusFreeLookActive {
		return nil, badRequest("Dispatch date can only be updated for ISSUED, DISPATCHED, or FREE_LOOK_ACTIVE policies")
	}

	dispatchDate, err := time.Parse("2006-01-02", req.DispatchDate)
	if err != nil {
		return nil, badRequest("Invalid dispatch_date format. Expected YYYY-MM-DD")
	}

	issuance, err := h.proposalRepo.GetIssuanceByProposalID(sctx.Ctx, req.PolicyID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, badRequest("No issuance data found for this policy")
		}
		return nil, serverError("Failed to get issuance data", err)
	}
	if issuance.PolicyIssueDate != nil && dispatchDate.Before(issuance.PolicyIssueDate.UTC()) {
		return nil, badRequest("dispatch_date cannot be before policy_issue_date")
	}
	if issuance.DeliveryDate != nil && dispatchDate.After(issuance.DeliveryDate.UTC()) {
		return nil, badRequest("dispatch_date cannot be after delivery_date")
	}

	if err := h.proposalRepo.UpdateDispatchDate(sctx.Ctx, req.PolicyID, dispatchDate.UTC()); err != nil {
		if err == pgx.ErrNoRows {
			return nil, badRequest("No issuance data found for this policy")
		}
		return nil, serverError("Failed to update dispatch date", err)
	}

	if proposal.Status == domain.ProposalStatusIssued {
		if err := h.proposalRepo.UpdateProposalStatus(sctx.Ctx, req.PolicyID, domain.ProposalStatusDispatched, "Policy dispatch recorded", req.UpdatedBy); err != nil {
			return nil, serverError("Failed to update policy status", err)
		}
		proposal.Status = domain.ProposalStatusDispatched
	}

	return &resp.PolicyDispatchUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Policy dispatch date updated successfully",
		},
		PolicyID:     req.PolicyID,
		Status:       string(proposal.Status),
		DispatchDate: dispatchDate.Format("2006-01-02"),
	}, nil
}

func (h *PolicyHandler) UpdatePolicyDelivery(sctx *serverRoute.Context, req PolicyDeliveryUpdateRequest) (*resp.PolicyDeliveryUpdateResponse, error) {
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.PolicyID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, notFound("Policy not found")
		}
		return nil, serverError("Failed to fetch policy", err)
	}

	if proposal.Status != domain.ProposalStatusIssued && proposal.Status != domain.ProposalStatusDispatched && proposal.Status != domain.ProposalStatusFreeLookActive {
		return nil, badRequest("Delivery date can only be updated for ISSUED, DISPATCHED, or FREE_LOOK_ACTIVE policies")
	}

	deliveryDate, err := time.Parse("2006-01-02", req.DeliveryDate)
	if err != nil {
		return nil, badRequest("Invalid delivery_date format. Expected YYYY-MM-DD")
	}

	issuance, err := h.proposalRepo.GetIssuanceByProposalID(sctx.Ctx, req.PolicyID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, badRequest("No issuance data found for this policy")
		}
		return nil, serverError("Failed to get issuance data", err)
	}
	if issuance.PolicyIssueDate != nil && deliveryDate.Before(issuance.PolicyIssueDate.UTC()) {
		return nil, badRequest("delivery_date cannot be before policy_issue_date")
	}
	if issuance.DispatchDate != nil && deliveryDate.Before(issuance.DispatchDate.UTC()) {
		return nil, badRequest("delivery_date cannot be before dispatch_date")
	}

	flcPeriodDays := 15
	channel := string(proposal.Channel)
	productType := string(proposal.PolicyType)
	flcConfig, configErr := h.proposalRepo.GetFLCConfig(sctx.Ctx, channel, &productType)
	if configErr == nil && flcConfig.PeriodDays > 0 {
		flcPeriodDays = flcConfig.PeriodDays
	}

	if err := h.proposalRepo.UpdateDeliveryDateAndFLC(sctx.Ctx, req.PolicyID, deliveryDate.UTC(), flcPeriodDays); err != nil {
		if err == pgx.ErrNoRows {
			return nil, badRequest("No issuance data found for this policy")
		}
		return nil, serverError("Failed to update delivery date", err)
	}

	if proposal.Status == domain.ProposalStatusIssued {
		if err := h.proposalRepo.UpdateProposalStatus(sctx.Ctx, req.PolicyID, domain.ProposalStatusDispatched, "Policy dispatch inferred before delivery confirmation", req.UpdatedBy); err != nil {
			return nil, serverError("Failed to update policy status", err)
		}
		proposal.Status = domain.ProposalStatusDispatched
	}
	if proposal.Status == domain.ProposalStatusDispatched {
		if err := h.proposalRepo.UpdateProposalStatus(sctx.Ctx, req.PolicyID, domain.ProposalStatusFreeLookActive, "Policy delivery confirmed and FLC started", req.UpdatedBy); err != nil {
			return nil, serverError("Failed to update policy status", err)
		}
		proposal.Status = domain.ProposalStatusFreeLookActive
	}

	flcEndDate := deliveryDate.AddDate(0, 0, flcPeriodDays)
	return &resp.PolicyDeliveryUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Policy delivery date updated successfully and FLC started",
		},
		PolicyID:     req.PolicyID,
		Status:       string(proposal.Status),
		DeliveryDate: deliveryDate.Format("2006-01-02"),
		FLCPeriod: &resp.FLCPeriodInfo{
			StartDate:     deliveryDate.Format("2006-01-02"),
			EndDate:       flcEndDate.Format("2006-01-02"),
			DaysRemaining: int(time.Until(flcEndDate).Hours() / 24),
			PeriodDays:    flcPeriodDays,
		},
	}, nil
}

// CancelPolicyFLC cancels policy during free look period
// [POL-API-022] Cancel Policy FLC
// [BR-POL-009] FLC Refund Calculation
// [BR-POL-021] Free Look Period Duration
// [BR-POL-028] FLC Start Date Determination
func (h *PolicyHandler) CancelPolicyFLC(sctx *serverRoute.Context, req FLCCancelRequest) (*resp.FLCCancelResponse, error) {
	// Step 1: Get proposal and validate status
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.PolicyID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, notFound("Policy not found")
		}
		return nil, serverError("Failed to fetch policy", err)
	}

	// Validate that proposal is in FREE_LOOK_ACTIVE status (state machine check)
	if proposal.Status != domain.ProposalStatusFreeLookActive {
		return nil, badRequest("Policy must be in FREE_LOOK_ACTIVE status for FLC cancellation. Current status: " + string(proposal.Status))
	}

	// Step 2: Get issuance data for FLC dates
	issuance, err := h.proposalRepo.GetIssuanceByProposalID(sctx.Ctx, req.PolicyID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, badRequest("No issuance data found for this policy")
		}
		log.Error(sctx.Ctx, "Failed to get issuance data", "policyID", req.PolicyID, "error", err)
		return nil, serverError("Failed to get issuance data", err)
	}

	// Step 3: Determine FLC window using free_look_config
	// [BR-POL-028] FLC Start Date Determination
	flcStartDate, flcEndDate, periodDays, err := h.computeFLCWindow(sctx, proposal, issuance)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to compute FLC window", "policyID", req.PolicyID, "error", err)
		return nil, err
	}

	// Step 4: Validate request date is within FLC window
	now := time.Now()
	if now.After(flcEndDate) {
		daysExpired := int(now.Sub(flcEndDate).Hours() / 24)
		return nil, badRequest(fmt.Sprintf(
			"Free look period has expired (ERR-POL-053). Start: %s, End: %s, DaysExpired: %d",
			flcStartDate.Format("2006-01-02"),
			flcEndDate.Format("2006-01-02"),
			daysExpired,
		))
	}

	// Step 5: Calculate refund
	// [BR-POL-009] Refund = Premium Paid - Proportionate Risk - Stamp Duty - Medical Fee
	premiumPaid, err := h.proposalRepo.GetFirstPremiumAmount(sctx.Ctx, req.PolicyID)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to get premium amount", "policyID", req.PolicyID, "error", err)
		premiumPaid = 0
	}

	refundDetails := h.calculateFLCRefund(premiumPaid, flcStartDate, now, proposal)

	// Step 6: Persist FLC cancellation with refund
	if err := h.proposalRepo.UpdateFLCCancellation(sctx.Ctx, req.PolicyID, req.Reason, refundDetails.RefundAmount); err != nil {
		log.Error(sctx.Ctx, "Failed to update FLC cancellation", "policyID", req.PolicyID, "error", err)
		return nil, err
	}

	// Step 7: Transition proposal status FREE_LOOK_ACTIVE → FLC_CANCELLED
	if err := h.proposalRepo.UpdateProposalStatus(sctx.Ctx, req.PolicyID,
		domain.ProposalStatusFLCCancelled, "FLC cancellation: "+req.Reason, proposal.CreatedBy); err != nil {
		log.Error(sctx.Ctx, "Failed to update proposal status", "policyID", req.PolicyID, "error", err)
		return nil, err
	}

	daysRemaining := int(flcEndDate.Sub(now).Hours() / 24)

	return &resp.FLCCancelResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Policy FLC cancellation processed successfully",
		},
		PolicyID:           req.PolicyID,
		CancellationStatus: "FLC_CANCELLED",
		RefundDetails:      refundDetails,
		FLCPeriod: &resp.FLCPeriodInfo{
			StartDate:     flcStartDate.Format("2006-01-02"),
			EndDate:       flcEndDate.Format("2006-01-02"),
			DaysRemaining: daysRemaining,
			PeriodDays:    periodDays,
		},
	}, nil
}

// computeFLCWindow determines the FLC start/end dates.
// As per the documented lifecycle, FLC starts on delivery confirmation.
func (h *PolicyHandler) computeFLCWindow(sctx *serverRoute.Context, proposal *domain.Proposal, issuance *repo.IssuanceData) (time.Time, time.Time, int, error) {
	// If dates are already set in issuance record, use them
	if issuance.FLCStartDate != nil && issuance.FLCEndDate != nil {
		periodDays := int(issuance.FLCEndDate.Sub(*issuance.FLCStartDate).Hours() / 24)
		return *issuance.FLCStartDate, *issuance.FLCEndDate, periodDays, nil
	}

	if issuance.DeliveryDate == nil {
		return time.Time{}, time.Time{}, 0, badRequest("FLC has not started because delivery_date is not available")
	}

	channel := string(proposal.Channel)
	productType := string(proposal.PolicyType)
	flcConfig, err := h.proposalRepo.GetFLCConfig(sctx.Ctx, channel, &productType)
	periodDays := 15
	if err != nil {
		log.Warn(sctx.Ctx, "FLC config not found, using default 15 days from delivery", "channel", channel)
	} else if flcConfig.PeriodDays > 0 {
		periodDays = flcConfig.PeriodDays
	}

	startDate := *issuance.DeliveryDate
	endDate := startDate.AddDate(0, 0, periodDays)
	return startDate, endDate, periodDays, nil
}

// calculateFLCRefund computes the refund per BR-POL-009
// Refund = Premium Paid - Proportionate Risk - Stamp Duty - Medical Fee
func (h *PolicyHandler) calculateFLCRefund(premiumPaid float64, flcStartDate, cancelDate time.Time, proposal *domain.Proposal) *resp.FLCRefundDetails {
	// Calculate proportionate risk premium (days of coverage)
	daysCovered := int(cancelDate.Sub(flcStartDate).Hours()/24) + 1
	if daysCovered < 1 {
		daysCovered = 1
	}

	// Annual premium basis for proportionate calculation
	annualPremium := premiumPaid // simplified: assume premium_paid is the period premium
	dailyRate := annualPremium / 365.0
	proportionateRisk := math.Round(dailyRate*float64(daysCovered)*100) / 100

	// Stamp duty: typically ₹50 for most policies (configurable in future)
	stampDuty := 50.0

	// Medical fee: deduct if medical examination was performed
	var medicalFee float64
	if proposal.IsMedicalRequired {
		medicalFee = 500.0 // standard medical examination fee
	}

	refundAmount := premiumPaid - proportionateRisk - stampDuty - medicalFee
	if refundAmount < 0 {
		refundAmount = 0
	}
	refundAmount = math.Round(refundAmount*100) / 100

	return &resp.FLCRefundDetails{
		PremiumPaid:       premiumPaid,
		ProportionateRisk: proportionateRisk,
		StampDuty:         stampDuty,
		MedicalFee:        medicalFee,
		RefundAmount:      refundAmount,
	}
}

// GetFLCStatus retrieves free look period status
// [POL-API-024] Get FLC Status
func (h *PolicyHandler) GetFLCStatus(sctx *serverRoute.Context, req PolicyIDUri) (*resp.FLCStatusResponse, error) {
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.PolicyID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, notFound("Policy not found")
		}
		return nil, serverError("Failed to fetch policy", err)
	}

	// Get issuance data
	issuance, err := h.proposalRepo.GetIssuanceByProposalID(sctx.Ctx, req.PolicyID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return &resp.FLCStatusResponse{
				StatusCodeAndMessage: port.StatusCodeAndMessage{
					StatusCode: http.StatusOK,
					Message:    "FLC status retrieved",
				},
				PolicyID: req.PolicyID,
				Status:   string(proposal.Status),
				Eligible: false,
			}, nil
		}
		return nil, err
	}

	// Determine FLC status and eligibility
	flcStatus := "NOT_APPLICABLE"
	eligible := false
	var flcPeriod *resp.FLCPeriodInfo

	// if proposal.Status == domain.ProposalStatusFreeLookActive {
	// 	flcStartDate, flcEndDate, periodDays, err := h.computeFLCWindow(sctx, proposal, issuance)
	// 	if err == nil {
	// 		now := time.Now()
	// 		daysRemaining := int(flcEndDate.Sub(now).Hours() / 24)

	// 		if now.Before(flcEndDate) {
	// 			flcStatus = "ACTIVE"
	// 			eligible = true
	// 		} else {
	// 			flcStatus = "EXPIRED"
	// 			eligible = false
	// 		}

	switch proposal.Status {
	case domain.ProposalStatusFreeLookActive:
		flcStartDate, flcEndDate, periodDays, err := h.computeFLCWindow(sctx, proposal, issuance)
		if err == nil {
			now := time.Now()
			daysRemaining := int(flcEndDate.Sub(now).Hours() / 24)

			if now.Before(flcEndDate) {
				flcStatus = "ACTIVE"
				eligible = true
			} else {
				flcStatus = "EXPIRED"
				eligible = false
			}

			flcPeriod = &resp.FLCPeriodInfo{
				StartDate:     flcStartDate.Format("2006-01-02"),
				EndDate:       flcEndDate.Format("2006-01-02"),
				DaysRemaining: daysRemaining,
				PeriodDays:    periodDays,
			}
		}
	case domain.ProposalStatusFLCCancelled:
		flcStatus = "CANCELLED"
	case domain.ProposalStatusActive:
		flcStatus = "EXPIRED"
	}

	return &resp.FLCStatusResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "FLC status retrieved successfully",
		},
		PolicyID:  req.PolicyID,
		Status:    flcStatus,
		FLCPeriod: flcPeriod,
		Eligible:  eligible,
	}, nil
}
