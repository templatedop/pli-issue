package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"policy-issue-service/core/domain"
	"policy-issue-service/core/port"
	resp "policy-issue-service/handler/response"
	repo "policy-issue-service/repo/postgres"
	"policy-issue-service/workflows"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	config "gitlab.cept.gov.in/it-2.0-common/api-config"
	apierrors "gitlab.cept.gov.in/it-2.0-common/n-api-errors"

	// apierrors "gitlab.cept.gov.in/it-2.0-common/n-api-errors"
	log "gitlab.cept.gov.in/it-2.0-common/n-api-log"
	serverHandler "gitlab.cept.gov.in/it-2.0-common/n-api-server/handler"
	serverRoute "gitlab.cept.gov.in/it-2.0-common/n-api-server/route"

	"go.temporal.io/sdk/client"
)

// ProposalHandler handles proposal-related HTTP endpoints
type ProposalHandler struct {
	*serverHandler.Base
	proposalRepo   *repo.ProposalRepository
	productRepo    *repo.ProductRepository
	quoteRepo      *repo.QuoteRepository
	documentRepo   *repo.DocumentRepository
	cfg            *config.Config
	temporalClient client.Client
}

// NewProposalHandler creates a new ProposalHandler instance
func NewProposalHandler(proposalRepo *repo.ProposalRepository, productRepo *repo.ProductRepository, quoteRepo *repo.QuoteRepository,
	documentRepo *repo.DocumentRepository, cfg *config.Config, temporalClient client.Client) *ProposalHandler {
	base := serverHandler.New("Proposals").SetPrefix("/v1").AddPrefix("")
	return &ProposalHandler{Base: base, proposalRepo: proposalRepo, productRepo: productRepo, documentRepo: documentRepo,
		quoteRepo: quoteRepo, cfg: cfg, temporalClient: temporalClient}
}

// Routes returns the routes for the ProposalHandler
func (h *ProposalHandler) Routes() []serverRoute.Route {
	return []serverRoute.Route{
		serverRoute.POST("/proposals/indexing", h.CreateProposalIndexing).Name("Create Proposal Indexing"),
		serverRoute.GET("/proposals/:proposal_id", h.GetProposal).Name("Get Proposal"),
		serverRoute.GET("/proposals/resolve/:proposal_number", h.ResolveProposalNumber).Name("Resolve Proposal Number"), // 3 repos calling
		serverRoute.POST("/proposals/:proposal_id/first-premium", h.RecordFirstPremium).Name("Record First Premium"),// 3 repos calling
		serverRoute.POST("/proposals/:proposal_id/premium-adjustments", h.RecordPremiumAdjustment).Name("Record Premium Adjustment"),
		serverRoute.PUT("/proposals/:proposal_id/sections/insured", h.UpdateInsuredDetails).Name("Update Insured Details"),
		serverRoute.PUT("/proposals/:proposal_id/sections/nominees", h.UpdateNominees).Name("Update Nominees"),
		serverRoute.PUT("/proposals/:proposal_id/sections/existing-policies", h.UpdateExistingPolicies).Name("Update Existing Policies"),
		// serverRoute.PUT("/proposals/:proposal_id/sections/policy-details", h.UpdatePolicyDetails).Name("Update Policy Details"),
		serverRoute.PUT("/proposals/:proposal_id/sections/huf", h.UpsertHUFDetails).Name("Update HUF Details"),
		serverRoute.PUT("/proposals/:proposal_id/sections/mwpa", h.UpsertMWPATrustee).Name("Update MWPA Details"),
		serverRoute.PUT("/proposals/:proposal_id/sections/agent", h.UpdateAgentDetails).Name("Update Agent Details"),
		serverRoute.PUT("/proposals/:proposal_id/sections/medical", h.UpdateMedicalInfo).Name("Update Medical Info"),
		serverRoute.PUT("/proposals/:proposal_id/sections/enhanced-medical", h.UpdateEnhancedMedicalInfo).Name("Update Enhanced Medical Info"),
		serverRoute.PUT("/proposals/:proposal_id/sections/proposal-medical", h.UpdateProposalMedical).Name("Update Proposal Medical"),
		serverRoute.PUT("/proposals/:proposal_id/sections/declaration", h.UpdateDeclaration).Name("Update Declaration"),
		serverRoute.PUT("/proposals/:proposal_id/sections/proposer", h.UpdateProposerDetails).Name("Update Proposer Details"),
		serverRoute.PUT("/proposals/:proposal_id/sections/proposer-address", h.UpsertProposerAddress).Name("Upsert Proposer Address"),
		serverRoute.PUT("/proposals/:proposal_id/sections/proposer-contact", h.UpsertProposerContact).Name("Upsert Proposer Contact"),
		serverRoute.PUT("/proposals/:proposal_id/sections/proposer-employment", h.UpsertProposerEmployment).Name("Upsert Proposer Employment"),
		serverRoute.PUT("/proposals/:proposal_id/submit-for-qc", h.SubmitForQC).Name("Submit for QC"),
		serverRoute.POST("/proposals/:proposal_id/start-data-entry", h.StartDataEntry).Name("Start Data Entry"),
		serverRoute.GET("/proposals/:proposal_id/summary", h.GetProposalSummary).Name("Get Proposal Summary"),
		serverRoute.GET("/proposals/queue", h.GetProposalQueue).Name("Get Proposal Queue"),

		serverRoute.GET("/proposals/sections", h.GetProposalSection).Name("Get Proposal Sections"),

		// Audit Logs
		serverRoute.GET("/proposals/:proposal_id/audit-logs", h.GetProposalAuditLogs).Name("Get Proposal Audit Logs"),
		serverRoute.GET("/proposals/:proposal_id/entities/:entity_type/:entity_id/audit-logs", h.GetEntityAuditLogs).Name("Get Entity Audit Logs"),
	}
}

// CreateProposalIndexing creates a new proposal through CPC indexing
// [POL-API-005] Create Proposal Indexing
// [FR-POL-007] New Business Indexing
func (h *ProposalHandler) CreateProposalIndexing(sctx *serverRoute.Context, req ProposalIndexingRequest) (*resp.ProposalIndexingResponse, error) {

	// Parse dates
	var proposerDateOfBirth *time.Time
	var spouseDOB *time.Time
	declarationDate, err := time.Parse("2006-01-02", req.Dates.DeclarationDate)
	if err != nil {
		log.Error(sctx.Ctx, "Invalid declaration_date format: %v", err)
		return nil, badRequest("Invalid declaration_date format. Expected YYYY-MM-DD")
	}
	receiptDate, err := time.Parse("2006-01-02", req.Dates.ReceiptDate)
	if err != nil {
		log.Error(sctx.Ctx, "Invalid receipt_date format: %v", err)
		return nil, badRequest("Invalid receipt_date format. Expected YYYY-MM-DD")
	}
	indexingDate, err := time.Parse("2006-01-02", req.Dates.IndexingDate)
	if err != nil {
		log.Error(sctx.Ctx, "Invalid indexing_date format: %v", err)
		return nil, badRequest("Invalid indexing_date format. Expected YYYY-MM-DD")
	}
	proposalDate, err := time.Parse("2006-01-02", req.Dates.ProposalDate)
	if err != nil {
		log.Error(sctx.Ctx, "Invalid proposal_date format: %v", err)
		return nil, badRequest("Invalid proposal_date format. Expected YYYY-MM-DD")
	}
	if req.ProposerDateOfBirth != "" {
		parsedDOB, err := time.Parse("2006-01-02", req.ProposerDateOfBirth)
		if err != nil {
			log.Error(sctx.Ctx, "Invalid date_of_birth format: %v", err)
			return nil, badRequest("Invalid date_of_birth format. Expected YYYY-MM-DD")
		}
		proposerDateOfBirth = &parsedDOB
	}
	if req.SpouseDOB != nil && *req.SpouseDOB != "" {
		parsedSpouseDOB, err := time.Parse("2006-01-02", *req.SpouseDOB)
		if err != nil {
			log.Error(sctx.Ctx, "Invalid spouse_dob format: %v", err)
			return nil, badRequest("Invalid spouse_dob format. Expected YYYY-MM-DD")
		}
		spouseDOB = &parsedSpouseDOB
	}

	// Validate date sequence: declaration_date <= receipt_date <= indexing_date <= proposal_date
	if declarationDate.After(receiptDate) || receiptDate.After(indexingDate) || indexingDate.After(proposalDate) {
		return nil, badRequest(domain.ErrInvalidDateSequence.Error())
	}

	// declarationDate, err := time.Parse("2006-01-02", req.Dates.DeclarationDate)
	productData, err := h.productRepo.GetProductByCode(sctx.Ctx, req.ProductCode)
	if err != nil {
		log.Error(sctx.Ctx, "Invalid product code: %v", err)
		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorBadRequest,
			"Invalid product code",
			err,
		)
	}

			
	// [BR-POL-024] Deduplication check — prevent duplicate proposals for same customer + product
	// existingProposal, err := h.proposalRepo.CheckDuplicateProposal(sctx.Ctx, req.ProductCode)
	// if err != nil {
	// 	log.Error(sctx.Ctx, "Failed to check for duplicate proposals", err)
	// 	return nil, err
	// }
	// if existingProposal != nil {
	// 	return &resp.ProposalIndexingResponse{
	// 		StatusCodeAndMessage: port.StatusCodeAndMessage{
	// 			StatusCode: http.StatusConflict,
	// 			Message:    fmt.Sprintf("ERR-POL-055: Duplicate proposal exists — proposal %s (status: %s) for customer %d with product %s is already in progress", existingProposal.ProposalNumber, existingProposal.Status, req.ProductCode),
	// 		},
	// 	}, nil
	// }

	
	if req.ProductCode == 1005 && spouseDOB == nil {
		return nil, badRequest("spouse_dob is required for Joint Life")
	}
	// mode := "SINGLE"
	 result, err := h.quoteRepo.CheckEligibilityAndCalculatePremiumBatch(
		sctx.Ctx,
		repo.BatchQuoteInput{
			ProductCode: req.ProductCode,
			SumAssured:  req.SumAssured,
			DOB:         req.ProposerDateOfBirth,
			SpouseDOB:   req.SpouseDOB,
			ProposalDate: req.Dates.ProposalDate,
			Gender:      req.Gender,
			PCAT:        req.PremiumCeasingAgeTerm,
			Frequency:   req.PremiumPaymentFrequency,
			AgeProof:    req.AgeProofType,
			Mode:        "SINGLE",
		},
	)
	if err != nil {
		return nil, err
	}

	if !result.IsEligible {
		return nil, badRequest("Customer not eligible: " + result.Reason)
	}

	if len(result.PremiumRows) == 0 {
		return nil, badRequest("No premium data found")
	}


	// CheckOnlyEligibility := false
// comments started 
// 	// 1. Eligibility
// 	isEligible, reason, age, err := h.quoteRepo.CheckEligibility(
// 		sctx.Ctx,
// 	 req.ProductCode,
// 	 float64(req.SumAssured),
// 	 req.ProposerDateOfBirth,
// 	 req.SpouseDOB,
// 	 req.Dates.ProposalDate,
// 	 req.Gender,
// 	 req.PremiumCeasingAgeTerm,
// 	)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// 2. Eligibility-only
// 	// if CheckOnlyEligibility {
// 	// 	// return response.BuildEligibilityResponse(req.Coverage.SumAssured, isEligible, reason, "Eligibility checked successfully"), nil
// 	// return &response.QuoteCreateResponse{
// 	// 	StatusCodeAndMessage: port.StatusCodeAndMessage{
// 	// 		StatusCode: http.StatusCreated,
// 	// 		Message:    "Eligibility checked successfully",
// 	// 	},
// 	// }}
	

// 	// 3. Not eligible
// 	if !isEligible {
// 	return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
// 		apierrors.HTTPErrorBadRequest,
// 		"Customer not eligible: "+reason,
// 		nil,
// 	)
// }
	


// 	// 4. Spouse age (for joint-life product 1005)
	// spouseAge := 0
	// if req.SpouseDOB != nil && *req.SpouseDOB != "" && req.ProductCode == 1005 {
	// 	const layout = "2006-01-02"
	// 	calcDate, calcErr := time.Parse(layout, req.Dates.ProposalDate)
	// 	sd, sdErr := time.Parse(layout, *req.SpouseDOB)
	// 	if calcErr == nil && sdErr == nil {
	// 		years := calcDate.Year() - sd.Year()
	// 		if calcDate.Month() < sd.Month() ||
	// 			(calcDate.Month() == sd.Month() && calcDate.Day() < sd.Day()) {
	// 			years--
	// 		}
	// 		spouseAge = years + 1
	// 	}
	// }

// 	// 5. Premium
// 	rows, err := h.quoteRepo.CalculatePremium(
// 		sctx.Ctx,
// 		req.ProductCode,
// 		req.SumAssured,
// 		age,
// 		spouseAge,
// 		req.PremiumPaymentFrequency,
// 		req.PremiumCeasingAgeTerm,
// 		req.AgeProofType,
// 		req.Gender,
// 		mode,
// 	)
// 	if err != nil {
// 		return nil, err
// 	}
// 	// if len(rows) == 0 {

// 	// 	return response.BuildEligibilityResponse(req.Coverage.SumAssured, false, "NO_RATE_FOUND", "No premium data found"), nil
// 	// }
// 	if len(rows) == 0 {
// 		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
// 			apierrors.HTTPErrorBadRequest,
// 			"No premium data found",
// 			nil,
// 		)
// 	} 
// commented ended  

	// Create proposal domain object with all required fields
	quoteRef := req.QuoteRefNumber
	var policyTerm   int
		
	
	if domain.UsesPolicyCategory(string(productData.ProductCategory)) {
		policyTerm = req.PremiumCeasingAgeTerm
		// premiumCeasingAgeTerm = req.PremiumCeasingAgeTerm
	} else {
		policyTerm = req.PremiumCeasingAgeTerm - result.Age
	}	
	policyPlan := fmt.Sprintf(
		"%s/%s-%d (%s)",
		strings.TrimSpace(string(productData.ProductType)),
		strings.TrimSpace(string(productData.ProductCategory)),
		req.PremiumCeasingAgeTerm,
		strings.ToUpper(strings.TrimSpace(productData.ProductName)),
	)
	// Combine first_name, middle_name, and last_name into insurant_name
	nameParts := []string{req.ProposalFirstName}
	if req.ProposalMiddleName != nil && strings.TrimSpace(*req.ProposalMiddleName) != "" {
		nameParts = append(nameParts, strings.TrimSpace(*req.ProposalMiddleName))
	}
	if req.ProposalLastName != nil && strings.TrimSpace(*req.ProposalLastName) != "" {
		nameParts = append(nameParts, strings.TrimSpace(*req.ProposalLastName))
	}
	insurantName := strings.Join(nameParts, " ")

	proposal := &domain.Proposal{
		PolicyType:     domain.PolicyType(string(productData.ProductType)),
		ProductCode:    req.ProductCode,
		InsurantName:   insurantName,
		AcceptanceDate: &declarationDate,
		// CustomerID:              req.CustomerID,
		SpouseCustomerID:        req.SpouseCustomerID,
		Channel:                 domain.Channel(req.Channel),
		EntryPath:               domain.EntryPath(req.EntryPath),
		Status:                  domain.ProposalStatusIndexed,
		QuoteRefNumber:          &quoteRef,
		SumAssured:              req.SumAssured,
		PolicyTerm:              policyTerm,
		PremiumCeasingAgeTerm:   req.PremiumCeasingAgeTerm,
		PremiumPaymentFrequency: domain.PremiumFrequency(req.PremiumPaymentFrequency),
		BasePremium:             req.BasePremium,
		GSTAmount:               req.GSTAmount,
		TotalPremium:            req.TotalPremium,
		PolicyPlan:              &policyPlan,
		CreatedBy:               req.CreatedBy,
		AgentID:                 req.AgentID,
		AgentCode:               req.AgentCode,
		AgeProofType:			  &req.AgeProofType,
		Gender: &req.Gender,
	}

	// Create indexing data with dates
	indexingData := &domain.ProposalIndexing{
		ProposalFirstName:   req.ProposalFirstName,
		ProposalMiddleName:  req.ProposalMiddleName,
		ProposalLastName:    req.ProposalLastName,	
		DeclarationDate:     declarationDate,
		ReceiptDate:         receiptDate,
		IndexingDate:        indexingDate,
		ProposalDate:        proposalDate,
		ProposerDateOfBirth: proposerDateOfBirth,
		SpouseDOB:           spouseDOB,	
		IssuePostOfficeID:   req.IssuePostOfficeID,		
	}

		if proposal == nil || indexingData == nil {
		return nil, badRequest("proposal and indexing data required")
	}
	// Create proposal with indexing data - inserts into proposals, proposal_indexing, and proposal_status_history
	if err := h.proposalRepo.CreateProposalWithIndexing(sctx.Ctx, proposal, indexingData); err != nil {
		log.Error(sctx.Ctx, "Error creating proposal with indexing: %v", err)
		return nil, serverError("Failed to create proposal", err)
	}


	// err := h.proposalRepo.CreateProposalWithIndexing(
	// 	sctx.Ctx,
	// 	proposal,
	// 	indexingData,
	// );

	if err != nil {
		log.Error(sctx.Ctx, "Error creating proposal: %v", err)
		return nil, serverError("Failed to create proposal", err)
	}


	return &resp.ProposalIndexingResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusCreated,
			Message:    "Proposal indexed successfully",
		},
		ProposalID:     proposal.ProposalID,
		ProposalNumber: proposal.ProposalNumber,
		Status:         string(proposal.Status),
	}, nil
}

// GetProposal retrieves proposal details
// [POL-API-006] Get Proposal
func (h *ProposalHandler) GetProposal(sctx *serverRoute.Context, req ProposalIDUri) (*resp.ProposalDetailResponse, error) {

	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)
		return nil, handleRepoError(err, "Proposal not found", "Failed to fetch proposal")
	}

	return &resp.ProposalDetailResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Proposal retrieved successfully",
		},
		ProposalID:       proposal.ProposalID,
		ProposalNumber:   proposal.ProposalNumber,
		Status:           string(proposal.Status),
		PolicyType:       string(proposal.PolicyType),
		ProductCode:      proposal.ProductCode,
		CustomerID:       proposal.CustomerID,
		SpouseCustomerID: proposal.SpouseCustomerID,
		Channel:          string(proposal.Channel),
		SumAssured:       proposal.SumAssured,
		PolicyTerm:       proposal.PolicyTerm,
	}, nil
}

// ResolveProposalNumber resolves proposal number to ID
// [POL-API-017] Resolve Proposal Number
func (h *ProposalHandler) ResolveProposalNumber(sctx *serverRoute.Context, req ProposalNumberUri) (*resp.ProposalDetailResponse, error) {

	proposal, err := h.proposalRepo.GetProposalByNumber(sctx.Ctx, req.ProposalNumber)
	if err != nil {
		log.Error(sctx.Ctx, "Error resolving proposal number: %v", err)
		return nil, handleRepoError(err, "Proposal not found", "Failed to resolve proposal")
	}

	
		ProposalID:= proposal.ProposalID
	

	proposals, err := h.proposalRepo.GetProposalByID(sctx.Ctx, ProposalID)
	if err != nil {
		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)
		return nil, handleRepoError(err, "Proposal not found", "Failed to fetch proposal")
	}

	return &resp.ProposalDetailResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Proposal retrieved successfully",
		},
		ProposalID:       proposals.ProposalID,
		ProposalNumber:   proposals.ProposalNumber,
		Status:           string(proposals.Status),
		PolicyType:       string(proposals.PolicyType),
		ProductCode:      proposals.ProductCode,
		CustomerID:       proposals.CustomerID,
		SpouseCustomerID: proposals.SpouseCustomerID,
		Channel:          string(proposals.Channel),
		SumAssured:       proposals.SumAssured,
		PolicyTerm:       proposals.PolicyTerm,
	}, nil
}

// RecordFirstPremium records first premium payment
// [POL-API-007] Record First Premium
// [BR-POL-023] First Premium Collection
func (h *ProposalHandler) RecordFirstPremium(sctx *serverRoute.Context, req FirstPremiumRequest) (*resp.FirstPremiumResponse, error) {

	// Parse payment date
	paymentDate, err := time.Parse("2006-01-02", req.FirstPremiumPaidDate)
	if err != nil {
		log.Error(sctx.Ctx, "Invalid first_premium_paid_date format: %v", err)
		return nil, badRequest("Invalid first_premium_paid_date format. Expected YYYY-MM-DD")
	}

	// Get proposal to verify it exists and is in correct status
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		log.Error(sctx.Ctx, "Error fetching proposal for first premium: %v", err)
		return nil, handleRepoError(err, "Proposal not found", "Failed to fetch proposal")
	}

	if req.ProposalNumber != proposal.ProposalNumber {
		return nil, badRequest("proposal_number does not match the proposal_id")
	}

	// Validate proposal status - must be in DATA_ENTRY or later stage
	validStatuses := []domain.ProposalStatus{
		domain.ProposalStatusIndexed,
		domain.ProposalStatusDataEntry,
		domain.ProposalStatusQCPending,
		domain.ProposalStatusQCApproved,
	}
	validStatus := false
	for _, status := range validStatuses {
		if proposal.Status == status {
			validStatus = true
			break
		}
	}
	if !validStatus {
		return nil, badRequest("Proposal must be in DATA_ENTRY or later stage to record first premium")
	}

	premiumAlreadyPaid, err := h.proposalRepo.CheckPremiumPaid(sctx.Ctx, req.ProposalID)
	if err != nil {
		log.Error(sctx.Ctx, "Error checking existing first premium: %v", err)
		return nil, serverError("Failed to validate first premium status", err)
	}

	nilIfZeroInt64 := func(value int64) *int64 {
		if value == 0 {
			return nil
		}
		return &value
	}
	nilIfEmptyString := func(value string) *string {
		if strings.TrimSpace(value) == "" {
			return nil
		}
		return &value
	}
	shortExcessPremium := req.FirstPremiumAmount - req.FirstPremiumAmountPaid

	firstPremium := &domain.ProposalFirstPremium{
		ProposalID:                &req.ProposalID,
		ProposalNumber:            &req.ProposalNumber,
		FirstPremiumAmount:        &req.FirstPremiumAmount,
		FirstPremiumAmountPaid:    &req.FirstPremiumAmountPaid,
		ShortExcessPremium:        &shortExcessPremium,
		FirstPremiumPaidDate:      &paymentDate,
		FirstPremiumReceiptNumber: &req.FirstPremiumReceiptNumber,
		FirstPremiumPaymentMode:   &req.FirstPremiumPaymentMode,
		FirstPremiumFrequency:     nilIfEmptyString(req.FirstPremiumFrequency),
		FirstPremiumPaidOffice:    nilIfZeroInt64(req.FirstPremiumPaidOffice),
		CreatedBy:                 nilIfZeroInt64(req.CreatedBy),
		FirstPremiumCollectedBy:   nilIfZeroInt64(req.FirstPremiumCollectedBy),
	}

	if premiumAlreadyPaid {
		return nil, badRequest("first premium already recorded; use premium-adjustments endpoint for subsequent collection")
	}

	// Record the initial first premium only once.
	if err := h.proposalRepo.RecordFirstPremium(sctx.Ctx, firstPremium); err != nil {
		log.Error(sctx.Ctx, "Error recording first premium: %v", err)
		return nil, serverError("Failed to record first premium", err)
	}
	// Mark the premium section complete only on the initial first premium collection.
	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "premium", true); err != nil {
		log.Error(sctx.Ctx, "Error updating first premium section: %v", err)
		return nil, serverError("Failed to update premium section", err)
	}

	return &resp.FirstPremiumResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "First premium recorded successfully",
		},
		Status: "RECORDED",
	}, nil
}

// RecordPremiumAdjustment records subsequent premium adjustments after rework.
func (h *ProposalHandler) RecordPremiumAdjustment(sctx *serverRoute.Context, req PremiumAdjustmentRequest) (*resp.FirstPremiumResponse, error) {
	var additionalPremiumPaidDate *time.Time
	if req.AdditionalPremiumPaidDate != nil && *req.AdditionalPremiumPaidDate != "" {
		parsedAdditionalPremiumPaidDate, err := time.Parse("2006-01-02", *req.AdditionalPremiumPaidDate)
		if err != nil {
			log.Error(sctx.Ctx, "Invalid additional_premium_paid_date format: %v", err)
			return nil, badRequest("Invalid additional_premium_paid_date format. Expected YYYY-MM-DD")
		}
		additionalPremiumPaidDate = &parsedAdditionalPremiumPaidDate
	}

	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		log.Error(sctx.Ctx, "Error fetching proposal for premium adjustment: %v", err)
		return nil, handleRepoError(err, "Proposal not found", "Failed to fetch proposal")
	}

	if req.ProposalNumber != proposal.ProposalNumber {
		return nil, badRequest("proposal_number does not match the proposal_id")
	}

	premiumAlreadyPaid, err := h.proposalRepo.CheckPremiumPaid(sctx.Ctx, req.ProposalID)
	if err != nil {
		log.Error(sctx.Ctx, "Error checking existing first premium: %v", err)
		return nil, serverError("Failed to validate first premium status", err)
	}
	if !premiumAlreadyPaid {
		return nil, badRequest("first premium not yet recorded; use first-premium endpoint for initial collection")
	}

	if req.ShortExcessPremium == 0 && req.AdditionalPremiumAmount == 0 && additionalPremiumPaidDate == nil {
		return nil, badRequest("at least one premium adjustment field is required")
	}

	nilIfZeroFloat := func(value float64) *float64 {
		if value == 0 {
			return nil
		}
		return &value
	}
	nilIfZeroInt64 := func(value int64) *int64 {
		if value == 0 {
			return nil
		}
		return &value
	}

	adjustment := &domain.ProposalFirstPremium{
		ProposalID:                   &req.ProposalID,
		ProposalNumber:               &req.ProposalNumber,
		ShortExcessPremium:           nilIfZeroFloat(req.ShortExcessPremium),
		AdditionalPremiumAmount:      nilIfZeroFloat(req.AdditionalPremiumAmount),
		AdditionalPremiumPaidDate:    additionalPremiumPaidDate,
		AdditionalPremiumPaidOffice:  nilIfZeroInt64(req.AdditionalPremiumPaidOffice),
		AdditionalPremiumCollectedBy: nilIfZeroInt64(req.AdditionalPremiumCollectedBy),
		CreatedBy:                    nilIfZeroInt64(req.CreatedBy),
	}

	if err := h.proposalRepo.RecordAdditionalPremiumAdjustment(sctx.Ctx, adjustment); err != nil {
		log.Error(sctx.Ctx, "Error recording premium adjustment: %v", err)
		return nil, serverError("Failed to record premium adjustment", err)
	}

	return &resp.FirstPremiumResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Premium adjustment recorded successfully",
		},
		Status: "ADJUSTED",
	}, nil
}

// UpdateInsuredDetails updates insured person details
// [POL-API-008] Update Insured Details
func (h *ProposalHandler) UpdateInsuredDetails(sctx *serverRoute.Context, req InsuredDetailsRequest) (*resp.SectionUpdateResponse, error) {
	if req.CustomerID <= 0 {
		return nil, badRequest("customer_id is required")
	}
	// Get proposal to verify it exists and is in DATA_ENTRY status
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return &resp.SectionUpdateResponse{
				StatusCodeAndMessage: port.StatusCodeAndMessage{
					StatusCode: http.StatusNotFound,
					Message:    "Proposal not found",
				},
			}, nil
		}
		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)
		return nil, err
	}

	// Validate status - must be in DATA_ENTRY
	if proposal.Status != domain.ProposalStatusDataEntry {
		return &resp.SectionUpdateResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: http.StatusBadRequest,
				Message:    "Proposal must be in DATA_ENTRY status",
			},
		}, nil
	}

	// Persist actual insured details
	insured := &domain.ProposalInsured{
		Salutation:    req.Salutation,
		CustomerID: &req.CustomerID,
		FirstName:     req.FirstName,
		MiddleName:    &req.MiddleName,
		LastName:      req.LastName,
		Gender:        req.Gender,
		DateOfBirth:   req.DateOfBirth,
		MaritalStatus: &req.MaritalStatus,	
		AgeProofID:        &req.AgeProofID,
		AgeProofType:       &req.AgeProofType,
		AgeProofDocumentID: &req.AgeProofDocumentID,
		HusbandName:        &req.HusbandName,
		FatherName:         &req.FatherName,
		Nationality:        &req.Nationality,
		PolicyTakenUnder:   &req.PolicyTakenUnder,
		CreatedBy:          &req.DataEntryBy,
		UpdatedBy:          &req.DataEntryBy,	
	}

	if err := h.proposalRepo.SaveInsuredDetails(sctx.Ctx, req.ProposalID, insured, req.DataEntryBy); err != nil {
		log.Error(sctx.Ctx, "Error saving insured details: %v", err)
		return nil, err
	}

	// Update section completion status
	// if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "insured", true); err != nil {
	// 	log.Error(sctx.Ctx, "Error updating insured section: %v", err)
	// 	return nil, err
	// }

	return &resp.SectionUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Insured details updated successfully",
		},
		Status:    "UPDATED",
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}
// func (h *ProposalHandler) UpdateInsuredDetails(sctx *serverRoute.Context, req InsuredDetailsRequest) (*resp.SectionUpdateResponse, error) {
// 	if req.CustomerID <= 0 {
// 		return nil, badRequest("customer_id is required")
// 	}

// 	// Get proposal to verify it exists and is in DATA_ENTRY status
// 	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
// 	if err != nil {
// 		if errors.Is(err, pgx.ErrNoRows) {
// 			return nil, notFound("Proposal not found")
// 		}
// 		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)
// 		return nil, serverError("Failed to fetch proposal", err)
// 	}

// 	// Validate status - must be in DATA_ENTRY
// 	if proposal.Status != domain.ProposalStatusDataEntry {
// 		return nil, badRequest("Proposal must be in DATA_ENTRY status")
// 	}

// 	nilIfEmptyString := func(value string) *string {
// 		if strings.TrimSpace(value) == "" {
// 			return nil
// 		}
// 		return &value
// 	}
// 	nilIfZeroInt64 := func(value int64) *int64 {
// 		if value == 0 {
// 			return nil
// 		}
// 		return &value
// 	}

// 	var ageProofType *domain.AgeProofType
// 	if strings.TrimSpace(req.AgeProofType) != "" {
// 		value := domain.AgeProofType(req.AgeProofType)
// 		ageProofType = &value
// 	}

// 	var policyTakenUnder *domain.PolicyTakenUnder
// 	if strings.TrimSpace(req.PolicyTakenUnder) != "" {
// 		value := domain.PolicyTakenUnder(req.PolicyTakenUnder)
// 		policyTakenUnder = &value
// 	}
// 	customerID := req.CustomerID
// 	// Persist actual insured details
// 	insured := &domain.ProposalInsured{
// 		CustomerID:         &customerID,
// 		Salutation:         req.Salutation,
// 		FirstName:          req.FirstName,
// 		MiddleName:         nilIfEmptyString(req.MiddleName),
// 		LastName:           req.LastName,
// 		Gender:             req.Gender,
// 		DateOfBirth:        req.DateOfBirth,
// 		MaritalStatus:      nilIfEmptyString(req.MaritalStatus),
// 		AgeProofID:         nilIfEmptyString(req.AgeProofID),
// 		AgeProofType:       ageProofType,
// 		AgeProofDocumentID: nilIfEmptyString(req.AgeProofDocumentID),
// 		HusbandName:        nilIfEmptyString(req.HusbandName),
// 		FatherName:         nilIfEmptyString(req.FatherName),
// 		Nationality:        nilIfEmptyString(req.Nationality),
// 		PolicyTakenUnder:   policyTakenUnder,
// 		CreatedBy:          nilIfZeroInt64(req.DataEntryBy),
// 		UpdatedBy:          nilIfZeroInt64(req.DataEntryBy),
// 	}

// 	if err := h.proposalRepo.SaveInsuredDetails(sctx.Ctx, req.ProposalID, req.CustomerID, insured, req.DataEntryBy); err != nil {
// 		log.Error(sctx.Ctx, "Error saving insured details: %v", err)
// 		return nil, handleRepoError(err, "Insured details not found", "Failed to save insured details")
// 	}

// 	dataEntryUpdates := map[string]interface{}{}
// 	if ageProofType != nil {
// 		dataEntryUpdates["age_proof_type"] = *ageProofType
// 	}
// 	if policyTakenUnder != nil {
// 		dataEntryUpdates["policy_taken_under"] = *policyTakenUnder
// 	}
// 	if len(dataEntryUpdates) > 0 {
// 		if err := h.proposalRepo.UpdateDataEntryFields(sctx.Ctx, req.ProposalID, dataEntryUpdates); err != nil {
// 			log.Error(sctx.Ctx, "Error syncing insured metadata to data entry: %v", err)
// 			return nil, serverError("Failed to sync insured metadata", err)
// 		}
// 	}

// 	switch req.PolicyTakenUnder {
// 	case string(domain.PolicyTakenUnderHUF):
// 		if len(req.HUFMembers) == 0 {
// 			return nil, badRequest("HUF members required for HUF policy")
// 		}
// 		members := make([]repo.HUFMemberRepoInput, 0, len(req.HUFMembers))
// 		for _, m := range req.HUFMembers {
// 			members = append(members, repo.HUFMemberRepoInput{
// 				IsFinancedHUF:                 m.IsFinancedHUF,
// 				KartaName:                     m.KartaName,
// 				HUFPan:                        m.HUFPan,
// 				LifeAssuredDifferentFromKarta: m.LifeAssuredDifferentFromKarta,
// 				KartaDifferentReason:          m.KartaDifferentReason,
// 				MemberName:                    m.MemberName,
// 				MemberRelationship:            m.MemberRelationship,
// 				MemberAge:                     m.MemberAge,
// 			})
// 		}
// 		if err := h.proposalRepo.InsertHUFMembers(sctx.Ctx, req.ProposalID, members); err != nil {
// 			log.Error(sctx.Ctx, "Error inserting HUF members: %v", err)
// 			return nil, serverError("Failed to save HUF details", err)
// 		}
// 		if err := h.proposalRepo.DeactivateMWPATrustee(sctx.Ctx, req.ProposalID); err != nil {
// 			log.Error(sctx.Ctx, "Error deactivating MWPA trustee: %v", err)
// 			return nil, serverError("Failed to clear MWPA details", err)
// 		}
// 	case string(domain.PolicyTakenUnderMWPA):
// 		if err := h.proposalRepo.DeactivateHUFMembers(sctx.Ctx, req.ProposalID); err != nil {
// 			log.Error(sctx.Ctx, "Error deactivating HUF members: %v", err)
// 			return nil, serverError("Failed to clear HUF details", err)
// 		}
// 		if req.MWPATrustee == nil {
// 			return nil, badRequest("MWPA trustee details required")
// 		}
// 		trustee := repo.MWPATrusteeRepoInput{
// 			TrustType:    req.MWPATrustee.TrustType,
// 			TrusteeName:  req.MWPATrustee.TrusteeName,
// 			TrusteeDOB:   req.MWPATrustee.TrusteeDOB,
// 			Relationship: req.MWPATrustee.Relationship,
// 			Address:      req.MWPATrustee.Address,
// 		}
// 		if err := h.proposalRepo.InsertMWPATrustee(sctx.Ctx, req.ProposalID, trustee); err != nil {
// 			log.Error(sctx.Ctx, "Error inserting MWPA trustee: %v", err)
// 			return nil, serverError("Failed to save MWPA details", err)
// 		}
// 	case string(domain.PolicyTakenUnderOther):
// 		if err := h.proposalRepo.DeactivateHUFMembers(sctx.Ctx, req.ProposalID); err != nil {
// 			log.Error(sctx.Ctx, "Error deactivating HUF members: %v", err)
// 			return nil, serverError("Failed to clear HUF details", err)
// 		}
// 		if err := h.proposalRepo.DeactivateMWPATrustee(sctx.Ctx, req.ProposalID); err != nil {
// 			log.Error(sctx.Ctx, "Error deactivating MWPA trustee: %v", err)
// 			return nil, serverError("Failed to clear MWPA details", err)
// 		}
// 	}

// 	if req.Gender == "FEMALE" && req.AdditionalInfo != nil {
// 		var (
// 			hufDetails  json.RawMessage
// 			mwpaDetails json.RawMessage
// 		)
// 		if len(req.HUFMembers) > 0 {
// 			if data, err := json.Marshal(req.HUFMembers); err == nil {
// 				hufDetails = data
// 			}
// 		}
// 		if req.MWPATrustee != nil {
// 			if data, err := json.Marshal(req.MWPATrustee); err == nil {
// 				mwpaDetails = data
// 			}
// 		}
// 		additionalPolicyTakenUnder := req.PolicyTakenUnder
// 		if strings.TrimSpace(additionalPolicyTakenUnder) == "" {
// 			additionalPolicyTakenUnder = string(domain.PolicyTakenUnderOther)
// 		}
// 		additionalInfo := repo.ProposerAdditionalInfoRepoInput{
// 			NumChildren:      req.AdditionalInfo.NumChildren,
// 			IsPregnantNow:    req.AdditionalInfo.IsPregnantNow,
// 			DateLastDelivery: req.AdditionalInfo.DateLastDelivery,
// 			PolicyTakenUnder: nilIfEmptyString(additionalPolicyTakenUnder),
// 			HUFDetails:       hufDetails,
// 			MWPADetails:      mwpaDetails,
// 			CreatedBy:        nilIfZeroInt64(req.DataEntryBy),
// 			UpdatedBy:        nilIfZeroInt64(req.DataEntryBy),
// 		}
// 		if value := strings.TrimSpace(req.AdditionalInfo.ExpectedMonthOfDelivery); value != "" {
// 			additionalInfo.ExpectedMonthOfDelivery = &value
// 		}
// 		if value := strings.TrimSpace(req.AdditionalInfo.MiscarriageDetails); value != "" {
// 			additionalInfo.MiscarriageDetails = &value
// 		}
// 		if err := h.proposalRepo.UpsertProposerAdditionalInfo(sctx.Ctx, req.ProposalID, additionalInfo); err != nil {
// 			log.Error(sctx.Ctx, "Error saving proposer additional info: %v", err)
// 			return nil, serverError("Failed to save proposer additional info", err)
// 		}
// 	}

// 	if proposal.ProductCode == 1005 {
// 		log.Info(sctx.Ctx, "Processing spouse details for product 1005", "proposal_id", req.ProposalID)
// 		if req.SpouseDetails == nil {
// 			return nil, badRequest("spouse_details are required for product 1005")
// 		}
// 		var spouseCustomerID int64
// 		switch {
// 		case req.SpouseDetails.SpouseCustomerID != nil && *req.SpouseDetails.SpouseCustomerID > 0:
// 			spouseCustomerID = *req.SpouseDetails.SpouseCustomerID
// 		case proposal.SpouseCustomerID != nil && *proposal.SpouseCustomerID > 0:
// 			spouseCustomerID = *proposal.SpouseCustomerID
// 		default:
// 			return nil, badRequest("spouse_customer_id is required for product 1005")
// 		}
// 		spouse := repo.SpouseDetailsRepoInput{
// 			SpouseCustomerID:         spouseCustomerID,
// 			SpouseName:               strings.TrimSpace(req.SpouseDetails.SpouseName),
// 			SpouseDateOfBirth:        req.SpouseDetails.SpouseDateOfBirth,
// 			SpouseAgeProof:           nilIfEmptyString(req.SpouseDetails.SpouseAgeProof),
// 			SpouseAgeProofID:         nilIfEmptyString(req.SpouseDetails.SpouseAgeProofID),
// 			SpouseAgeProofDocumentID: nilIfEmptyString(req.SpouseDetails.SpouseAgeProofDocumentID),
// 			Nationality:              nilIfEmptyString(req.SpouseDetails.Nationality),
// 			CreatedBy:                nilIfZeroInt64(req.DataEntryBy),
// 			UpdatedBy:                nilIfZeroInt64(req.DataEntryBy),
// 		}
// 		if spouse.SpouseName == "" {
// 			return nil, badRequest("spouse_name is required for product 1005")
// 		}
// 		log.Info(sctx.Ctx, "Calling UpsertSpouseDetails", "proposal_id", req.ProposalID, "spouse_customer_id", spouseCustomerID, "spouse_name", spouse.SpouseName)
// 		if err := h.proposalRepo.UpsertSpouseDetails(sctx.Ctx, req.ProposalID, spouse); err != nil {
// 			log.Error(sctx.Ctx, "Error saving spouse details: %v", err)
// 			return nil, serverError("Failed to save spouse details", err)
// 		}
// 	}

// 	// Update section completion status
// 	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "insured", true); err != nil {
// 		log.Error(sctx.Ctx, "Error updating insured section: %v", err)
// 		return nil, handleRepoError(err, "Proposal not found", "Failed to update insured section")
// 	}

// 	return &resp.SectionUpdateResponse{
// 		StatusCodeAndMessage: port.StatusCodeAndMessage{
// 			StatusCode: http.StatusOK,
// 			Message:    "Insured details updated successfully",
// 		},
// 		Status:    "UPDATED",
// 		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
// 	}, nil
// }

// UpdateNominees updates nominee details
// [POL-API-009] Update Nominees
func (h *ProposalHandler) UpdateNominees(sctx *serverRoute.Context, req NomineesRequest) (*resp.SectionUpdateResponse, error) {

	// Get proposal to verify it exists and is in DATA_ENTRY status
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)
		return nil, handleRepoError(err, "Proposal not found", "Failed to fetch proposal")
	}

	// Validate status - must be in DATA_ENTRY
	if proposal.Status != domain.ProposalStatusDataEntry {
		return nil, badRequest("Proposal must be in DATA_ENTRY status")
	}

	// --- Cross-field nominee validation ---
	// [VAL-POL-004] Maximum 3 nominees
	const maxNominees = 3
	if len(req.Nominees) > maxNominees {
		return nil, badRequest(fmt.Sprintf("ERR-POL-022: Maximum %d nominees allowed, got %d", maxNominees, len(req.Nominees)))
	}

	// [VAL-POL-003] Nominee shares must total 100%
	var totalShare float64
	for _, n := range req.Nominees {
		totalShare += n.SharePercentage
	}
	// Use tolerance for floating point comparison
	if totalShare < 99.99 || totalShare > 100.01 {
		return nil, badRequest(fmt.Sprintf("ERR-POL-023: Nominee shares must total 100%%, got %.2f%%", totalShare))
	}

	// [VAL-POL-006] Appointee required for minor nominee
	for i, n := range req.Nominees {
		if n.IsMinor {
			if strings.TrimSpace(resolveAppointeeDisplayName(n)) == "" || strings.TrimSpace(n.AppointeeRelationship) == "" {
				return nil, badRequest(fmt.Sprintf(
					"ERR-POL-024: Appointee name and relationship required for minor nominee at index %d (%s %s)",
					i, n.FirstName, n.LastName,
				))
			}
			if n.AppointeeCustomerID == nil {
				if strings.TrimSpace(n.AppointeeFirstName) == "" || strings.TrimSpace(n.AppointeeLastName) == "" ||
					strings.TrimSpace(n.AppointeeGender) == "" || strings.TrimSpace(n.AppointeeDateOfBirth) == "" {
					return nil, badRequest(fmt.Sprintf(
						"ERR-POL-025: appointee_first_name, appointee_last_name, appointee_gender and appointee_date_of_birth are required to create appointee customer at index %d",
						i,
					))
				}
			}
		}
	}

	nominees := make([]*domain.ProposalNominee, len(req.Nominees))
	// for i, n := range req.Nominees {
	// 	nomineeCustomerID, err := h.ensureNomineeCustomerAndSync(sctx, proposal, n, i)
	// 	if err != nil {
	// 		return nil, err
	// 	}

	// 	var appointeeCustomerID *int64
	// 	if n.IsMinor {
	// 		appointeeCustomerID, err = h.ensureAppointeeCustomerAndSync(sctx, proposal, n, i)
	// 		if err != nil {
	// 			return nil, err
	// 		}
	// 	}  ------ Expecting customer ID from UI validation 
for i, n := range req.Nominees {
		var nomineeID int64
		if n.NomineeID != nil {
			nomineeID = *n.NomineeID
		}

		middleName := emptyStringToNil(n.MiddleName)
		appointeeName := emptyStringToNil(resolveAppointeeDisplayName(n))
		appointeeRelationship := emptyStringToNil(n.AppointeeRelationship)
		appointeeDOB := emptyStringToNil(n.AppointeeDateOfBirth)
		nominees[i] = &domain.ProposalNominee{
			NomineeID:             nomineeID,
			Salutation:            n.Salutation,
			FirstName:             n.FirstName,
			MiddleName:            middleName,
			LastName:              n.LastName,
			Gender:                n.Gender,
			DateOfBirth:           n.DateOfBirth,
			IsMinor:               n.IsMinor,
			Relationship:          n.Relationship,
			SharePercentage:       n.SharePercentage,
			AppointeeName:         appointeeName,
			AppointeeRelationship: appointeeRelationship,
			AppointeeDOB:          appointeeDOB,
			NomineeCustomerID:     n.NomineeCustomerID,
			AppointeeCustomerID:   n.AppointeeCustomerID,
		}
	}

	savedNominees, err := h.proposalRepo.SaveNominees(sctx.Ctx, req.ProposalID, nominees)
	if err != nil {
		if errors.Is(err, repo.ErrNomineeAlreadyExists) {
			return nil, badRequest("Nominee already exists for the proposal")
		}
		log.Error(sctx.Ctx, "Error saving nominees: %v", err)
		return nil, serverError("Failed to save nominees", err)
	}

	// Update section completion status
	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "nominees", true); err != nil {
		log.Error(sctx.Ctx, "Error updating nominee section: %v", err)
		return nil, handleRepoError(err, "Proposal not found", "Failed to update nominee section")
	}

	return &resp.SectionUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Nominee details updated successfully",
		},
		Status:    "UPDATED",
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
		Nominees:  resp.FetchNomineeResponse(savedNominees),
	}, nil
}

// func (h *ProposalHandler) ensureNomineeCustomerAndSync(sctx *serverRoute.Context, proposal *domain.Proposal, nominee NomineeDTO, index int) (*int64, error) {
// 	customerID, created, err := h.resolveNomineeCustomerID(sctx, proposal, nominee, index)
// 	if err != nil {
// 		return nil, err
// 	}

// 	if nominee.NomineeAddress != nil {
// 		if !created {
// 			if err := h.syncParticipantAddressToCustomerCore(sctx, customerID, created, nominee.NomineeAddress, "NOMINEE"); err != nil {
// 				return nil, err
// 			}
// 		}
// 		if err := h.upsertParticipantAddresses(sctx, proposal.ProposalID, customerID, nominee.NomineeAddress, "NOMINEE", nil); err != nil {
// 			return nil, err
// 		}
// 	}

// 	if nominee.NomineeContacts != nil {
// 		if !created {
// 			if err := h.syncParticipantContactToCustomerCore(sctx, customerID, created, nominee.NomineeContacts); err != nil {
// 				return nil, err
// 			}
// 		}
// 		if err := h.upsertParticipantContacts(sctx, proposal.ProposalID, customerID, nominee.NomineeContacts, nil); err != nil {
// 			return nil, err
// 		}
// 	}

// 	return &customerID, nil
// }

// func (h *ProposalHandler) ensureAppointeeCustomerAndSync(sctx *serverRoute.Context, proposal *domain.Proposal, nominee NomineeDTO, index int) (*int64, error) {
// 	customerID, created, err := h.resolveAppointeeCustomerID(sctx, proposal, nominee, index)
// 	if err != nil {
// 		return nil, err
// 	}

// 	if nominee.AppointeeAddress != nil {
// 		if !created {
// 			if err := h.syncParticipantAddressToCustomerCore(sctx, customerID, created, nominee.AppointeeAddress, "APPOINTEE"); err != nil {
// 				return nil, err
// 			}
// 		}
// 		if err := h.upsertParticipantAddresses(sctx, proposal.ProposalID, customerID, nominee.AppointeeAddress, "APPOINTEE", nil); err != nil {
// 			return nil, err
// 		}
// 	}

// 	if nominee.AppointeeContacts != nil {
// 		if !created {
// 			if err := h.syncParticipantContactToCustomerCore(sctx, customerID, created, nominee.AppointeeContacts); err != nil {
// 				return nil, err
// 			}
// 		}
// 		if err := h.upsertParticipantContacts(sctx, proposal.ProposalID, customerID, nominee.AppointeeContacts, nil); err != nil {
// 			return nil, err
// 		}
// 	}

// 	return &customerID, nil
// }

// func (h *ProposalHandler) resolveNomineeCustomerID(sctx *serverRoute.Context, proposal *domain.Proposal, nominee NomineeDTO, index int) (int64, bool, error) {
// 	if nominee.NomineeCustomerID != nil && *nominee.NomineeCustomerID > 0 {
// 		return *nominee.NomineeCustomerID, false, nil
// 	}

// 	customerID, err := h.createCustomerCore(sctx, buildParticipantCustomerCreateInput(
// 		proposal,
// 		fmt.Sprintf("proposal-%d-nominee-%d", proposal.ProposalID, index),
// 		"NOMINEE",
// 		nominee.Salutation,
// 		nominee.FirstName,
// 		nominee.MiddleName,
// 		nominee.LastName,
// 		nominee.DateOfBirth,
// 		nominee.Gender,
// 		nominee.NomineeAddress,
// 		nominee.NomineeContacts,
// 	))
// 	if err != nil {
// 		log.Error(sctx.Ctx, "Error creating nominee customer: %v", err)
// 		return 0, false, serverError("Failed to create nominee customer", err)
// 	}
// 	return customerID, true, nil
// }

// func (h *ProposalHandler) resolveAppointeeCustomerID(sctx *serverRoute.Context, proposal *domain.Proposal, nominee NomineeDTO, index int) (int64, bool, error) {
// 	if nominee.AppointeeCustomerID != nil && *nominee.AppointeeCustomerID > 0 {
// 		return *nominee.AppointeeCustomerID, false, nil
// 	}

// 	customerID, err := h.createCustomerCore(sctx, buildParticipantCustomerCreateInput(
// 		proposal,
// 		fmt.Sprintf("proposal-%d-appointee-%d", proposal.ProposalID, index),
// 		"APPOINTEE",
// 		nominee.AppointeeSalutation,
// 		nominee.AppointeeFirstName,
// 		nominee.AppointeeMiddleName,
// 		nominee.AppointeeLastName,
// 		nominee.AppointeeDateOfBirth,
// 		nominee.AppointeeGender,
// 		nominee.AppointeeAddress,
// 		nominee.AppointeeContacts,
// 	))
// 	if err != nil {
// 		log.Error(sctx.Ctx, "Error creating appointee customer: %v", err)
// 		return 0, false, serverError("Failed to create appointee customer", err)
// 	}
// 	return customerID, true, nil
// }

func (h *ProposalHandler) createCustomerCore(sctx *serverRoute.Context, input CustomerCreateInput) (int64, error) {
	workflowOptions := client.StartWorkflowOptions{
		ID:                       "customer-create-" + input.IdempotencyKey,
		TaskQueue:                "customer-tq",
		WorkflowExecutionTimeout: time.Minute,
	}

	we, err := h.temporalClient.ExecuteWorkflow(sctx.Ctx, workflowOptions, "CustomerCreateWorkflowSplit", input)
	if err != nil {
		return 0, err
	}

	var result resp.CustomerCreateOutput
	if err := we.Get(sctx.Ctx, &result); err != nil {
		return 0, err
	}

	return result.CustomerID, nil
}

func (h *ProposalHandler) syncParticipantAddressToCustomerCore(sctx *serverRoute.Context, customerID int64, created bool, addresses []AddressInput, participantType string) error {
	if len(addresses) == 0 {
		return nil
	}

	workflowOptions := client.StartWorkflowOptions{
		ID:                       "customer-address-" + uuid.NewString(),
		TaskQueue:                "customer-tq",
		WorkflowExecutionTimeout: time.Minute,
	}

	input := CustomerAddressInput{
		Action:     customerAction(created),
		CustomerID: customerID,
		Address:    cloneAddressesWithType(addresses, participantType),
	}

	we, err := h.temporalClient.ExecuteWorkflow(sctx.Ctx, workflowOptions, "CustomerAddressWorkflow", input)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to start participant address workflow: %v", err)
		return apierrors.HandleErrorWithStatusCodeAndMessage(apierrors.HTTPErrorServerError, withErrorDetail("Failed to sync participant address with customer core", err), err)
	}

	var result resp.CustomerAddressOutput
	if err := we.Get(sctx.Ctx, &result); err != nil {
		return HandleWorkflowError(sctx, err)
	}
	return nil
}

func (h *ProposalHandler) syncParticipantContactToCustomerCore(sctx *serverRoute.Context, customerID int64, created bool, contacts []ContactInput) error {
	if len(contacts) == 0 {
		return nil
	}

	workflowOptions := client.StartWorkflowOptions{
		ID:                       "customer-contact-" + uuid.NewString(),
		TaskQueue:                "customer-tq",
		WorkflowExecutionTimeout: time.Minute,
	}

	input := CustomerContactInput{
		Action:     customerAction(created),
		CustomerID: customerID,
		Contacts:   cloneContacts(contacts),
	}

	we, err := h.temporalClient.ExecuteWorkflow(sctx.Ctx, workflowOptions, "CustomerContactWorkflow", input)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to start participant contact workflow: %v", err)
		return apierrors.HandleErrorWithStatusCodeAndMessage(apierrors.HTTPErrorServerError, withErrorDetail("Failed to sync participant contact with customer core", err), err)
	}

	var result resp.CustomerContactOutput
	if err := we.Get(sctx.Ctx, &result); err != nil {
		return HandleWorkflowError(sctx, err)
	}
	return nil
}

func (h *ProposalHandler) upsertParticipantAddresses(sctx *serverRoute.Context, proposalID int64, customerID int64, addresses []AddressInput, participantType string, actor *int64) error {
	for _, item := range cloneAddressesWithType(addresses, participantType) {
		address := &domain.ProposalProposerAddress{
			CustomerID:   customerID,
			ProposalID:   proposalID,
			AddressType:  item.AddressType,
			AddressLine1: strPtr(item.Line1),
			AddressLine2: emptyStringToNil(item.Line2),
			Village:      emptyStringToNil(item.Village),
			Mandal:       emptyStringToNil(item.Mandal),
			District:     strPtr(item.District),
			City:         strPtr(item.City),
			State:        strPtr(item.State),
			Pincode:      strPtr(item.PinCode),
			Country:      strPtr(item.Country),
			VersionID:    defaultVersion(item.VersionID),
			IsActive:     true,
			CreatedBy:    actorForCreate("CREATE", actor),
			UpdatedBy:    actorForUpdate("UPDATE", actor),
		}
		if err := h.proposalRepo.UpsertParticipantAddress(sctx.Ctx, address); err != nil {
			log.Error(sctx.Ctx, "Error upserting participant address: %v", err)
			return serverError("Failed to upsert participant address", err)
		}
	}
	return nil
}

func (h *ProposalHandler) upsertParticipantContacts(sctx *serverRoute.Context, proposalID int64, customerID int64, contacts []ContactInput, actor *int64) error {
	contactTypes := make([]string, 0, len(contacts))
	for _, item := range cloneContacts(contacts) {
		contactTypes = append(contactTypes, strings.ToUpper(strings.TrimSpace(item.ContactType)))
		contact := &domain.ProposalProposerContact{
			CustomerID:   customerID,
			ProposalID:   proposalID,
			ContactType:  strings.ToUpper(strings.TrimSpace(item.ContactType)),
			ContactValue: item.ContactValue,
			IsPrimary:    item.IsPrimary,
			IsActive:     true,
			CreatedBy:    actorForCreate("CREATE", actor),
			UpdatedBy:    actorForUpdate("UPDATE", actor),
		}
		if err := h.proposalRepo.UpsertParticipantContact(sctx.Ctx, contact); err != nil {
			log.Error(sctx.Ctx, "Error upserting participant contact: %v", err)
			return serverError("Failed to upsert participant contact", err)
		}
	}
	if err := h.proposalRepo.DeactivateMissingParticipantContacts(sctx.Ctx, proposalID, customerID, contactTypes, actor); err != nil {
		log.Error(sctx.Ctx, "Error deactivating omitted participant contacts: %v", err)
		return serverError("Failed to deactivate omitted participant contacts", err)
	}
	return nil
}

func buildParticipantCustomerCreateInput(proposal *domain.Proposal, idempotencyKey string, participantType string, salutation string, firstName string, middleName string, lastName string, dob string, gender string, addresses []AddressInput, contacts []ContactInput) CustomerCreateInput {
	return CustomerCreateInput{
		IdempotencyKey: idempotencyKey,
		ProductType:    string(proposal.PolicyType),
		Identity: CustomerIdentityInput{
			FirstName:           strings.TrimSpace(firstName),
			MiddleName:          strings.TrimSpace(middleName),
			LastName:            strings.TrimSpace(lastName),
			DOB:                 strings.TrimSpace(dob),
			Gender:              normalizeCustomerGender(gender),
			Salutation:          normalizeCustomerSalutation(salutation),
			InsuredProposerSame: false,
		},
		Addresses: cloneAddressesWithType(addresses, participantType),
		Contacts:  cloneContacts(contacts),
	}
}

func cloneAddressesWithType(addresses []AddressInput, forcedType string) []AddressInput {
	if len(addresses) == 0 {
		return nil
	}

	cloned := make([]AddressInput, 0, len(addresses))
	for _, item := range addresses {
		item.AddressType = strings.ToUpper(strings.TrimSpace(item.AddressType))
		if forcedType != "" {
			item.AddressType = forcedType
		}
		cloned = append(cloned, item)
	}
	return cloned
}

func cloneContacts(contacts []ContactInput) []ContactInput {
	if len(contacts) == 0 {
		return nil
	}

	cloned := make([]ContactInput, 0, len(contacts))
	for _, item := range contacts {
		item.ContactType = strings.ToUpper(strings.TrimSpace(item.ContactType))
		cloned = append(cloned, item)
	}
	return cloned
}

func customerAction(created bool) string {
	if created {
		return "CREATE"
	}
	return "UPDATE"
}

func resolveAppointeeDisplayName(n NomineeDTO) string {
	if value := strings.TrimSpace(n.AppointeeName); value != "" {
		return value
	}
	return joinNonEmpty([]string{n.AppointeeFirstName, n.AppointeeMiddleName, n.AppointeeLastName})
}

func joinNonEmpty(values []string) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return strings.Join(parts, " ")
}

func normalizeCustomerGender(gender string) string {
	switch strings.ToUpper(strings.TrimSpace(gender)) {
	case "M":
		return "MALE"
	case "F":
		return "FEMALE"
	case "O":
		return "OTHER"
	default:
		return strings.ToUpper(strings.TrimSpace(gender))
	}
}

func normalizeCustomerSalutation(salutation string) string {
	switch strings.ToUpper(strings.TrimSpace(salutation)) {
	case "MASTER":
		return "MR"
	default:
		return strings.ToUpper(strings.TrimSpace(salutation))
	}
}

// UpdateExistingPolicies updates existing policy details for a proposal.
func (h *ProposalHandler) UpdateExistingPolicies(sctx *serverRoute.Context, req ExistingPoliciesRequest,
) (*resp.SectionUpdateResponse, error) {

	if req.ProposalID == 0 {
		return nil, badRequest("proposal_id is required")
	}

	if len(req.ExistingPolicies) == 0 {
		return nil, badRequest("existing_policies cannot be empty")
	}

	proposal, err := h.proposalRepo.GetProposalByID(sctx, req.ProposalID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, notFound("Proposal not found")
		}
		log.Error(sctx, "Error fetching proposal: %v", err)
		return nil, serverError("Failed to fetch proposal", err)
	}

	if proposal.Status != domain.ProposalStatusDataEntry {
		return nil, badRequest("Proposal must be in DATA_ENTRY status")
	}

	isValidPolicyCategory := func(value string) bool {
		switch domain.ProductCategory(value) {
		case domain.ProductCategoryWLA,
			domain.ProductCategoryCWLA,
			domain.ProductCategoryEA,
			domain.ProductCategoryAEA,
			domain.ProductCategoryJLA,
			domain.ProductCategoryChild:
			// ,
			// domain.ProductCategoryTenYear
			
			return true
		default:
			return false
		}
	}

	nilIfTrimmedEmpty := func(value *string) *string {
		if value == nil {
			return nil
		}
		trimmed := strings.TrimSpace(*value)
		if trimmed == "" {
			return nil
		}
		return &trimmed
	}

	existingPolicies := make([]*domain.ProposalExistingPolicy, len(req.ExistingPolicies))

	for i, item := range req.ExistingPolicies {

		if !isValidPolicyCategory(item.PolicyCategory) {
			return nil, badRequest(fmt.Sprintf("invalid policy_category at index %d", i))
		}

		if item.SumAssured != nil && *item.SumAssured <= 0 {
			return nil, badRequest(fmt.Sprintf("sum_assured must be greater than 0 at index %d", i))
		}

		var existingPolicyID int64
		if item.ExistingPolicyID != nil {
			existingPolicyID = *item.ExistingPolicyID
		}

		existingPolicies[i] = &domain.ProposalExistingPolicy{
			ExistingPolicyID: existingPolicyID,
			PolicyCategory:   domain.ProductCategory(item.PolicyCategory),
			PolicyNumber:     nilIfTrimmedEmpty(item.PolicyNumber),
			CompanyName:      nilIfTrimmedEmpty(item.CompanyName),
			SumAssured:       item.SumAssured,
			Details:          nilIfTrimmedEmpty(item.Details),
		}
	}

	savedPolicies, err := h.proposalRepo.SaveExistingPolicies(sctx, req.ProposalID, existingPolicies)
	if err != nil {

		var ownershipErr *repo.ExistingPolicyOwnershipError
		if errors.As(err, &ownershipErr) {

			if ownershipErr.ActualProposalID != nil {
				return nil, badRequest(fmt.Sprintf(
					"existing_policy_id %d belongs to proposal %d, not proposal %d",
					ownershipErr.ExistingPolicyID,
					*ownershipErr.ActualProposalID,
					ownershipErr.ProposalID,
				))
			}

			return nil, badRequest(fmt.Sprintf(
				"existing_policy_id %d not found for proposal %d",
				ownershipErr.ExistingPolicyID,
				ownershipErr.ProposalID,
			))
		}

		log.Error(sctx, "Error saving existing policies: %v", err)
		return nil, serverError("Failed to save existing policies", err)
	}

	return &resp.SectionUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Existing policies updated successfully",
		},
		Status:           "UPDATED",
		UpdatedAt:        time.Now().Format("2006-01-02 15:04:05"),
		ExistingPolicies: resp.FetchExistingPolicyResponse(savedPolicies),
	}, nil
}

// UpdatePolicyDetails updates policy details
// [POL-API-010] Update Policy Details
// func (h *ProposalHandler) UpdatePolicyDetails(sctx *serverRoute.Context, req PolicyDetailsRequest) (*resp.SectionUpdateResponse, error) {

// 	// Get proposal to verify it exists and is in DATA_ENTRY status
// 	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
// 	if err != nil {
// 		if errors.Is(err, pgx.ErrNoRows) {
// 			return nil, notFound("Proposal not found")
// 		}
// 		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)
// 		return nil, serverError("Failed to fetch proposal", err)
// 	}

// 	// Validate status - must be in DATA_ENTRY
// 	if proposal.Status != domain.ProposalStatusDataEntry {
// 		return nil, badRequest("Proposal must be in DATA_ENTRY status")
// 	}

// 	insured, err := h.proposalRepo.GetInsuredByProposalID(sctx.Ctx, req.ProposalID)
// 	if err != nil {
// 		log.Error(sctx.Ctx, "Error fetching insured details for policy update: %v", err)
// 		return nil, err
// 	}
// 	indexing, err := h.proposalRepo.GetIndexingSection(sctx.Ctx, req.ProposalID)
// 	if err != nil {
// 		log.Error(sctx.Ctx, "Error fetching proposal indexing for policy update: %v", err)
// 		return nil, err
// 	}

// 	ageAtEntry := domain.CalculateANB(insured.DateOfBirth, indexing.ProposalDate)
// 	product, err := h.productRepo.GetProductByCode(sctx.Ctx, proposal.ProductCode)
// 	if err != nil {
// 		log.Error(sctx.Ctx, "Error fetching product configuration for policy update: %v", err)
// 		return nil, serverError("Failed to fetch product configuration", err)
// 	}
// 	effectivePolicyTerm, effectivePremiumCeasingAge, err := domain.ResolveCoverageForProduct(
// 		proposal.ProductCode,
// 		ageAtEntry,
// 		req.PolicyTerm,
// 		req.PremiumCeasingAgeTerm,
// 	)
// 	if err != nil {
// 		return nil, badRequest(err.Error())
// 	}
// 	var isMedicalRequired bool

// 	if product.MedicalSAThreshold != nil &&
// 		req.CumulativeSumAssured != nil &&
// 		*req.CumulativeSumAssured > *product.MedicalSAThreshold {

// 		isMedicalRequired = true
// 	} else {
// 		isMedicalRequired = false
// 	}
// 	// Update proposal with new values
// 	proposalUpdates := map[string]interface{}{
// 		"sum_assured":               req.SumAssured,
// 		"policy_term":               effectivePolicyTerm,
// 		"premium_ceasing_age_term":  effectivePremiumCeasingAge,
// 		"premium_payment_frequency": domain.PremiumFrequency(req.PremiumFrequency),
// 		"cumulative_sum_assured":    *req.CumulativeSumAssured,
// 		"is_medical_required":       isMedicalRequired,
// 	}
// 	log.Info(sctx, "CumulativeSumAssured VALUE: %v", *req.CumulativeSumAssured)
// 	log.Info(sctx, "isMedicalRequired: %v", isMedicalRequired)
// 	if err := h.proposalRepo.UpdateProposalFields(sctx.Ctx, req.ProposalID, proposalUpdates); err != nil {
// 		log.Error(sctx.Ctx, "Error updating proposal fields: %v", err)
// 		return nil, handleRepoError(err, "Proposal not found", "Failed to update proposal Fields")
// 	}
// 	// Ensure proposal_data_entry row exists
// 	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "policy", false); err != nil {
// 		log.Error(sctx.Ctx, "Error ensuring data entry row: %v", err)
// 		return nil, err
// 	}

// 	policySectionComplete := false
// 	if req.ShortExcessPremium != nil {
// 		premiumPaid, err := h.proposalRepo.CheckPremiumPaid(sctx.Ctx, req.ProposalID)
// 		if err != nil {
// 			log.Error(sctx.Ctx, "Error checking premium details for policy update: %v", err)
// 			return nil, serverError("Failed to validate premium details", err)
// 		}
// 		if !premiumPaid {
// 			return nil, badRequest("first premium must be recorded before updating short_excess_premium")
// 		}
// 		if err := h.proposalRepo.UpdateShortExcessPremium(sctx.Ctx, req.ProposalID, *req.ShortExcessPremium, *req.FirstPremiumAmount); err != nil {
// 			log.Error(sctx.Ctx, "Error updating short excess premium: %v", err)
// 			return nil, serverError("Failed to update short excess premium", err)
// 		}
// 		policySectionComplete = *req.ShortExcessPremium >= 0
// 	}

// 		// Update section completion status
// 	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "policy", policySectionComplete); err != nil {
// 		log.Error(sctx.Ctx, "Error updating policy section: %v", err)
// 		return nil, handleRepoError(err, "Proposal not found", "Failed to update policy section")
// 	}

// 	return &resp.SectionUpdateResponse{
// 		StatusCodeAndMessage: port.StatusCodeAndMessage{
// 			StatusCode: http.StatusOK,
// 			Message:    "Policy details updated successfully",
// 		},
// 		Status:    "UPDATED",
// 		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
// 	}, nil
// }

// UpdateAgentDetails updates agent association
// [POL-API-011] Update Agent Details
func (h *ProposalHandler) UpdateAgentDetails(sctx *serverRoute.Context, req AgentDetailsRequest) (*resp.SectionUpdateResponse, error) {

	// Get proposal to verify it exists and is in DATA_ENTRY status
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, notFound("Proposal not found")
		}
		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)
		return nil, serverError("Failed to fetch proposal", err)
	}

	// Validate status - must be in DATA_ENTRY
	if proposal.Status != domain.ProposalStatusDataEntry {
		return nil, badRequest("Proposal must be in DATA_ENTRY status")
	}

	// Persist agent details
	// if err := h.proposalRepo.SaveAgentDetails(sctx.Ctx, req.ProposalID, req.AgentCode, req.AgentType); err != nil {
	// 	log.Error(sctx.Ctx, "Error saving agent details: %v", err)
	// 	return nil, err
	// }
	if err := h.proposalRepo.SaveAgentDetails(sctx.Ctx, req.ProposalID, req.AgentID, req.AgentCode,
		req.AgentSalutation, req.AgentName, req.AgentMobile, req.AgentEmail,
		req.AgentLandline, req.AgentStdCode, req.ReceivesCorrespondence, req.OpportunityID,
	); err != nil {

		log.Error(sctx.Ctx, "Error saving agent details: %v", err)
		return nil, serverError("Failed to save agent details", err)
	}

	// Update section completion status
	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "agent", true); err != nil {
		log.Error(sctx.Ctx, "Error updating agent section: %v", err)
		return nil, serverError("Failed to update agent section", err)
	}

	return &resp.SectionUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Agent details updated successfully",
		},
		Status:    "UPDATED",
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func (h *ProposalHandler) UpsertHUFDetails(
	sctx *serverRoute.Context,
	
	req HUFMembersRequest,
) (*resp.SectionUpdateResponse, error) {
   
	 // or from URI binding
	now := time.Now()
   proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, notFound("Proposal not found")
		}
		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)
		return nil, serverError("Failed to fetch proposal", err)
	}
	proposalID := proposal.ProposalID
	// if proposal.Status != domain.ProposalStatusDataEntry {
	// 	return nil, badRequest("Proposal must be in DATA_ENTRY status")
	// }
	var members []domain.HUFMemberRepoInput

	for _, m := range req.Members {
		member := domain.HUFMemberRepoInput{
			ProposalID: proposalID,

			IsFinancedHUF:                 m.IsFinancedHUF,
			KartaName:                     m.KartaName,
			HUFPan:                        m.HUFPan,
			LifeAssuredDifferentFromKarta: m.LifeAssuredDifferentFromKarta,
			KartaDifferentReason:          m.KartaDifferentReason,

			MemberName:         m.MemberName,
			MemberRelationship: m.MemberRelationship,
			MemberAge:          m.MemberAge,

			CreatedAt: now,
			UpdatedAt: now,
		}

		members = append(members, member)
	}

	if err := h.proposalRepo.InsertHUFMembers(sctx.Ctx, proposalID, members); err != nil {
		log.Error(sctx.Ctx, "Error saving HUF members: %v", err)
		return nil, serverError("Failed to save HUF members", err)
	}

	return &resp.SectionUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "HUF details updated successfully",
		},
		Status:    "UPDATED",
		UpdatedAt: now.Format("2006-01-02 15:04:05"),
	}, nil
}

func (h *ProposalHandler) UpsertMWPATrustee(
	sctx *serverRoute.Context,
	req MWPATrusteeCreateRequest,
) (*resp.SectionUpdateResponse, error) {

	// Validate Proposal
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, notFound("Proposal not found")
		}
		return nil, serverError("Failed to fetch proposal", err)
	}

	// Optional: enforce status
	if proposal.Status != domain.ProposalStatusDataEntry {
		return nil, badRequest("Proposal must be in DATA_ENTRY status")
	}

	// Prepare repo input
	trustee := repo.MWPATrusteeRepoInput{
		TrustType:    req.TrustType,
		TrusteeName:  req.TrusteeName,
		TrusteeDOB:   req.TrusteeDOB,
		Relationship: req.Relationship,
		Address:      req.Address,
		CreatedBy:    &req.CreatedBy,
		UpdatedBy:    &req.UpdatedBy,
	}

	if err := h.proposalRepo.InsertMWPATrustee(sctx.Ctx, req.ProposalID, trustee); err != nil {
		return nil, serverError("Failed to save MWPA trustee", err)
	}

	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "mwpa", true); err != nil {
		return nil, serverError("Failed to update MWPA section", err)
	}

	return &resp.SectionUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "MWPA trustee saved successfully",
		},
		Status:    "UPDATED",
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateMedicalInfo updates medical questionnaire
// [POL-API-012] Update Medical Info
func (h *ProposalHandler) UpdateMedicalInfo(sctx *serverRoute.Context, req MedicalInfoRequest) (*resp.SectionUpdateResponse, error) {

	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, notFound("Proposal not found")
		}
		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)
		return nil, serverError("Failed to fetch proposal", err)
	}

	if proposal.Status != domain.ProposalStatusDataEntry {
		return nil, badRequest("Proposal must be in DATA_ENTRY status")
	}

	// Persist medical info
	for _, m := range req.MedicalInfo {
		var hospitalizationFrom, hospitalizationTo *time.Time
		if m.HospitalizationFrom != nil && *m.HospitalizationFrom != "" {
			parsedFrom, err := time.Parse("2006-01-02", *m.HospitalizationFrom)
			if err != nil {
				log.Error(sctx.Ctx, "Error parsing hospitalization from date: %v", err)
				return nil, invalidDate("hospitalization_from")
			}
			hospitalizationFrom = &parsedFrom
		}
		if m.HospitalizationTo != nil && *m.HospitalizationTo != "" {
			parsedTo, err := time.Parse("2006-01-02", *m.HospitalizationTo)
			if err != nil {
				log.Error(sctx.Ctx, "Error parsing hospitalization to date: %v", err)
				return nil, invalidDate("hospitalization_to")
			}
			hospitalizationTo = &parsedTo
		}

		medical := &domain.ProposalMedicalInfo{
			InsuredIndex:             m.InsuredIndex,
			IsSoundHealth:            m.IsSoundHealth,
			DiseaseTB:                m.DiseaseTB,
			DiseaseCancer:            m.DiseaseCancer,
			DiseaseParalysis:         m.DiseaseParalysis,
			DiseaseInsanity:          m.DiseaseInsanity,
			DiseaseHeartLungs:        m.DiseaseHeartLungs,
			DiseaseKidney:            m.DiseaseKidney,
			DiseaseBrain:             m.DiseaseBrain,
			DiseaseHIV:               m.DiseaseHIV,
			DiseaseHepatitisB:        m.DiseaseHepatitisB,
			DiseaseEpilepsy:          m.DiseaseEpilepsy,
			DiseaseNervous:           m.DiseaseNervous,
			DiseaseLiver:             m.DiseaseLiver,
			DiseaseLeprosy:           m.DiseaseLeprosy,
			DiseaseOther:             m.DiseaseOther,
			DiseasePhysicalDeformity: m.DiseasePhysicalDeformity,
			DiseaseDetails:           m.DiseaseDetails,
			FamilyHereditary:         m.FamilyHereditary,
			FamilyHereditaryDetails:  m.FamilyHereditaryDetails,
			MedicalLeave3yr:          m.MedicalLeave3yr,
			LeaveKind:                m.LeaveKind,
			LeavePeriod:              m.LeavePeriod,
			LeaveAilment:             m.LeaveAilment,
			HospitalName:             m.HospitalName,
			HospitalizationFrom:      hospitalizationFrom,
			HospitalizationTo:        hospitalizationTo,
			PhysicalDeformity:        m.PhysicalDeformity,
			DeformityType:            m.DeformityType,
			FamilyDoctorName:         m.FamilyDoctorName,
		}
		if err := h.proposalRepo.SaveMedicalInfo(sctx.Ctx, req.ProposalID, medical); err != nil {
			log.Error(sctx.Ctx, "Error saving medical info: %v", err)
			return nil, serverError("Failed to save medical info", err)
		}
	}

	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "medical", true); err != nil {
		log.Error(sctx.Ctx, "Error updating medical section: %v", err)
		return nil, serverError("Failed to update medical section", err)
	}

	return &resp.SectionUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Medical information updated successfully",
		},
		Status:    "UPDATED",
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func normalizeHabitFrequency(value string) string {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "FREQUENTLY":
		return "FREQUENTLY"
	case "OCCASIONALLY":
		return "OCCASIONALLY"
	default:
		return "NO"
	}
}

func (h *ProposalHandler) UpdateEnhancedMedicalInfo(sctx *serverRoute.Context, req EnhancedMedicalInfoRequest) (*resp.SectionUpdateResponse, error) {
	return h.saveEnhancedMedicalInfo(sctx, req.ProposalID, req.EnhancedMedical)
}

func normalizeMedicalStatus(value *string) (*string, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}

	v := strings.ToUpper(strings.TrimSpace(*value))
	switch v {
	case "NOT_REQUIRED", "PENDING", "APPROVED", "REJECTED", "EXPIRED":
		return &v, nil
	default:
		return nil, fmt.Errorf("invalid medical_status")
	}
}

func (h *ProposalHandler) UpdateProposalMedical(sctx *serverRoute.Context, req ProposalMedicalRequest) (*resp.SectionUpdateResponse, error) {
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, notFound("Proposal not found")
		}
		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)
		return nil, serverError("Failed to fetch proposal", err)
	}

	if proposal.Status != domain.ProposalStatusDataEntry {
		return nil, badRequest("Proposal must be in DATA_ENTRY status")
	}

	medicalStatus, err := normalizeMedicalStatus(req.MedicalStatus)
	if err != nil {
		return nil, badRequest("medical_status must be one of NOT_REQUIRED, PENDING, APPROVED, REJECTED, EXPIRED")
	}

	var medicalExaminationDate *time.Time
	if req.MedicalExaminationDate != nil && strings.TrimSpace(*req.MedicalExaminationDate) != "" {
		parsed, err := time.Parse("2006-01-02", *req.MedicalExaminationDate)
		if err != nil {
			return nil, invalidDate("medical_examination_date")
		}
		medicalExaminationDate = &parsed
	}

	var medicalReexaminationDate *time.Time
	if req.MedicalReexaminationDate != nil && strings.TrimSpace(*req.MedicalReexaminationDate) != "" {
		parsed, err := time.Parse("2006-01-02", *req.MedicalReexaminationDate)
		if err != nil {
			return nil, invalidDate("medical_reexamination_date")
		}
		medicalReexaminationDate = &parsed
	}

	now := time.Now()
	proposalMedical := &domain.ProposalMedical{
		MedicalStatus:            medicalStatus,
		MedicalExaminerID:        req.MedicalExaminerID,
		MedicalExaminerName:      req.MedicalExaminerName,
		MedicalReportDocumentID:  req.MedicalReportDocumentID,
		CreatedBy:                req.CreatedBy,
		CreatedAt:                &now,
		Remarks:                  req.Remarks,
		MedicalRejectionReason:   req.MedicalRejectionReason,
		MedicalExaminationDate:   medicalExaminationDate,
		MedicalReexaminationDate: medicalReexaminationDate,
		MedicalExaminerCode:      req.MedicalExaminerCode,
	}

	if err := h.proposalRepo.SaveProposalMedical(sctx.Ctx, req.ProposalID, proposalMedical); err != nil {
		log.Error(sctx.Ctx, "Error saving proposal medical: %v", err)
		return nil, serverError("Failed to save proposal medical", err)
	}

	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "medical", true); err != nil {
		log.Error(sctx.Ctx, "Error updating proposal medical section: %v", err)
		return nil, serverError("Failed to update proposal medical section", err)
	}

	return &resp.SectionUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Proposal medical updated successfully",
		},
		Status:    "UPDATED",
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func (h *ProposalHandler) saveEnhancedMedicalInfo(sctx *serverRoute.Context, proposalID int64, items []EnhancedMedicalInfoDTO) (*resp.SectionUpdateResponse, error) {
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, proposalID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, notFound("Proposal not found")
		}
		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)
		return nil, serverError("Failed to fetch proposal", err)
	}

	if proposal.Status != domain.ProposalStatusDataEntry {
		return nil, badRequest("Proposal must be in DATA_ENTRY status")
	}

	for _, m := range items {
		enhancedMedical := &domain.ProposalEnhancedMedical{
			InsuredIndex:              m.InsuredIndex,
			TestsInvestigations:       m.TestsInvestigations,
			Diabetes:                  m.Diabetes,
			BloodPressure:             m.BloodPressure,
			OncologistVisit:           m.OncologistVisit,
			AilmentOver1Week:          m.AilmentOver1Week,
			Thyroid:                   m.Thyroid,
			AngioplastySurgery:        m.AngioplastySurgery,
			EyeEarNose:                m.EyeEarNose,
			AnaemiaBlood:              m.AnaemiaBlood,
			Musculoskeletal:           m.Musculoskeletal,
			FemaleAbortionMiscarriage: m.FemaleAbortionMiscarriage,
			FemaleGynaecological:      m.FemaleGynaecological,
			FemaleReproductive:        m.FemaleReproductive,
			HabitSmokeTobacco:         normalizeHabitFrequency(m.HabitSmokeTobacco),
			HabitAlcohol:              normalizeHabitFrequency(m.HabitAlcohol),
			HabitDrugs:                normalizeHabitFrequency(m.HabitDrugs),
			HabitAdverse:              normalizeHabitFrequency(m.HabitAdverse),
		}

		if err := h.proposalRepo.SaveEnhancedMedicalInfo(sctx.Ctx, proposalID, enhancedMedical); err != nil {
			log.Error(sctx.Ctx, "Error saving enhanced medical info: %v", err)
			return nil, serverError("Failed to save enhanced medical info", err)
		}
	}

	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, proposalID, "medical", true); err != nil {
		log.Error(sctx.Ctx, "Error updating enhanced medical section: %v", err)
		return nil, serverError("Failed to update enhanced medical section", err)
	}

	return &resp.SectionUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Enhanced medical information updated successfully",
		},
		Status:    "UPDATED",
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateDeclaration updates declaration status
func (h *ProposalHandler) UpdateDeclaration(sctx *serverRoute.Context, req DeclarationRequest) (*resp.SectionUpdateResponse, error) {

	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, notFound("Proposal not found")
		}
		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)
		return nil, serverError("Failed to fetch proposal", err)
	}

	if proposal.Status != domain.ProposalStatusDataEntry {
		return nil, badRequest("Proposal must be in DATA_ENTRY status")
	}

	if !req.IsAgreed {
		return nil, badRequest("You must agree to the declaration")
	}

	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "declaration", true); err != nil {
		log.Error(sctx.Ctx, "Error updating declaration section: %v", err)
		return nil, serverError("Failed to update declaration section", err)
	}

	return &resp.SectionUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Declaration updated successfully",
		},
		Status:    "UPDATED",
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateProposerDetails updates proposer details
// [POL-API-019] Update Proposer Details
func (h *ProposalHandler) UpdateProposerDetails(sctx *serverRoute.Context, req ProposerDetailsRequest) (*resp.SectionUpdateResponse, error) {

	// Get proposal details
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		return nil, handleRepoError(err, "Proposal not found", "Failed to fetch proposal")
	}

	// Validate status - must be in DATA_ENTRY
	if proposal.Status != domain.ProposalStatusDataEntry {
		return nil, badRequest("Proposal must be in DATA_ENTRY status")
	}
	dataEntryBy := req.DataEntryBy
	if dataEntryBy == 0 {
		dataEntryBy = 1
	}
	// Handle different proposer cases
	if req.IsSameAsInsured {
		if proposal.CustomerID == nil {
			return nil, badRequest("Insured customer ID not found")
		}

		proposer := &domain.ProposalProposer{
			ProposalID:            req.ProposalID,
			CustomerID:            *proposal.CustomerID,
			RelationshipToInsured: domain.ProposerRelationshipSelf,
		}

		err := h.proposalRepo.SaveProposerDetails(sctx.Ctx, req.ProposalID, proposer, dataEntryBy, true)
		if err != nil {
			log.Error(sctx.Ctx, "Error saving proposer: %v", err)
			return nil, serverError("Failed to save proposer details", err)
		}

	} else {

		// ================================
		// CASE 2: Proposer different
		// ================================

		if req.CustomerID == "" {
			return nil, badRequest("customer_id is required when proposer is different from insured")
		}
		customerID, err := strconv.ParseInt(req.CustomerID, 10, 64)
		if err != nil {
			return nil, badRequest("Invalid customer_id")
		}

		if req.Relationship == "" {
			return nil, badRequest("relationship is required when proposer is different from insured")
		}

		relationship := domain.ProposerRelationship(req.Relationship)

		validRelationships := []domain.ProposerRelationship{
			domain.ProposerRelationshipParent,
			domain.ProposerRelationshipSpouse,
			domain.ProposerRelationshipEmployer,
			domain.ProposerRelationshipHUFKarta,
			domain.ProposerRelationshipGuardian,
			domain.ProposerRelationshipOther,
		}

		valid := false
		for _, rel := range validRelationships {
			if relationship == rel {
				valid = true
				break
			}
		}

		if !valid {
			return nil, badRequest("Invalid relationship type")
		}

		// Validate specific cases based on relationship
		switch relationship {
		case domain.ProposerRelationshipParent:
			// Child policy validation
			// Check if product is children's policy (Bal Jeevan Bima / Gram Bal Jeevan Bima)
			// This would require product catalog lookup
			// For now, just log for future implementation
			log.Info(sctx.Ctx, "Parent relationship detected - child policy validation required")

		case domain.ProposerRelationshipSpouse:
			// Yugal Suraksha validation
			// Check if product is Yugal Suraksha (Joint Life)
			if proposal.SpouseCustomerID == nil {
				log.Warn(sctx.Ctx, "Spouse relationship but no spouse_customer_id set - may be regular policy with spouse as proposer")
			} else {
				log.Info(sctx.Ctx, "Spouse relationship with spouse_customer_id - Yugal Suraksha policy")
			}

		case domain.ProposerRelationshipEmployer:
			// Employer-sponsored policy validation
			// Check premium payer type
			if proposal.PremiumPayerType != domain.PremiumPayerEmployer {
				log.Warn(sctx.Ctx, "Employer relationship but premium payer is not EMPLOYER")
			}

		case domain.ProposerRelationshipHUFKarta:
			// HUF policy validation
			// Check if policy is taken under HUF
			// This would require checking proposal_data_entry.policy_taken_under
			log.Info(sctx.Ctx, "HUF Karta relationship - HUF policy validation required")

		case domain.ProposerRelationshipGuardian:
			// Guardian for minor validation
			// Check if insured is minor
			log.Info(sctx.Ctx, "Guardian relationship - minor insured validation required")

		case domain.ProposerRelationshipOther:
			// Other relationship - ensure relationship_details is provided
			if req.RelationshipDetails == "" {
				return nil, badRequest("Relationship details required when relationship is OTHER")
			}
		}

		// TODO: In a real implementation, we would:
		// 1. Create/update customer record for proposer in Customer Service
		// 2. Get customer_id from Customer Service
		// 3. Save proposer details with the customer_id

		// For now, create a mock proposer record
		// In production, customer_id should come from Customer Service
		// mockCustomerID := int64(999999) // This should be replaced with actual customer ID from Customer Service

		// Set relationship details if relationship is "OTHER"
		var relationshipDetails *string
		if relationship == domain.ProposerRelationshipOther {
			relationshipDetails = &req.RelationshipDetails
		}

		// if proposal.CustomerID == nil || *proposal.CustomerID == 0 {
		// 	return &resp.SectionUpdateResponse{
		// 		StatusCodeAndMessage: port.StatusCodeAndMessage{
		// 			StatusCode: http.StatusBadRequest,
		// 			Message:    "Customer ID must be set before updating proposer details",
		// 		},
		// 	}, nil
		// }
		proposer := &domain.ProposalProposer{
			ProposalID:            req.ProposalID,
			CustomerID:            customerID,
			RelationshipToInsured: relationship,
			RelationshipDetails:   relationshipDetails,
		}
		// Save proposer details
		// dataEntryBy := req.DataEntryBy
		// if dataEntryBy == 0 {
		// 	// Use a default value if not provided (in production, this should come from auth context)
		// 	dataEntryBy = 1
		// }

		if err := h.proposalRepo.SaveProposerDetails(sctx.Ctx, req.ProposalID, proposer, dataEntryBy, false); err != nil {
			log.Error(sctx.Ctx, "Error saving proposer details: %v", err)
			return nil, serverError("Failed to save proposer details", err)
		}
		// Update proposer customer_id in proposals table
		proposalUpdates := map[string]interface{}{
			"proposer_customer_id": customerID,
		}

		if err := h.proposalRepo.UpdateProposalFields(sctx.Ctx, req.ProposalID, proposalUpdates); err != nil {
			log.Error(sctx.Ctx, "Error updating proposal customer_id: %v", err)
			return nil, serverError("Failed to update proposal customer_id", err)
		}
	}
	// Update section completion status
	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "proposer", true); err != nil {
		log.Error(sctx.Ctx, "Error updating proposer section: %v", err)
		return nil, serverError("Failed to update proposer section", err)
	}

	return &resp.SectionUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Proposer details updated successfully",
		},
		Status:    "UPDATED",
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func (h *ProposalHandler) UpsertProposerAddress(sctx *serverRoute.Context, req ProposerAddressRequest) (*resp.SectionUpdateResponse, error) {
	// _, customerID, err := h.validateProposalProposerSync(sctx, req.ProposalID, req.CustomerID)
	// if err != nil {
	// 	return nil, err
	// }
 

	// TO send INSERT or UPDATE action to Customer Core
	//  action, err := h.proposalRepo.GetProposerAddressAction(sctx.Ctx, req.ProposalID, customerID)
	// if err != nil {
	// 	log.Error(sctx.Ctx, "Error checking proposer address action: %v", err)
	// 	return nil, serverError("Failed to determine proposer address action", err)
	// }

	//  if err := h.syncProposerAddressToCustomerCore(sctx, customerID, action, req); err != nil {
	// 	return nil, err
	// }

	// actor := resolveActorID(req.ApprovedBy)
	addressTypes := make([]string, 0, len(req.Address))
	for _, item := range req.Address {
		addressTypes = append(addressTypes, strings.ToUpper(strings.TrimSpace(item.AddressType)))
		address := &domain.ProposalProposerAddress{
			CustomerID:   req.CustomerID,
			ProposalID:   req.ProposalID,
			AddressType:  strings.ToUpper(strings.TrimSpace(item.AddressType)),
			AddressLine1: strPtr(item.Line1),
			AddressLine2: emptyStringToNil(item.Line2),
			Village:      emptyStringToNil(item.Village),
			Mandal:       emptyStringToNil(item.Mandal),
			District:     strPtr(item.District),
			City:         strPtr(item.City),
			State:        strPtr(item.State),
			Pincode:      strPtr(item.PinCode),
			Country:      strPtr(item.Country),
			VersionID:    defaultVersion(item.VersionID),
			IsActive:     true,
			CreatedBy:    req.ApprovedBy,
			UpdatedBy:    req.ApprovedBy,
		}

		if err := h.proposalRepo.UpsertProposerAddress(sctx.Ctx, address); err != nil {
			log.Error(sctx.Ctx, "Error upserting proposer address: %v", err)
			return nil, serverError("Failed to upsert proposer address", err)
		}
	}
	// if err := h.proposalRepo.DeactivateMissingProposerAddresses(sctx.Ctx, req.ProposalID, customerID, addressTypes, actor); err != nil {
	// 	log.Error(sctx.Ctx, "Error deactivating omitted proposer addresses: %v", err)
	// 	return nil, serverError("Failed to deactivate omitted proposer addresses", err)
	// }
	//  if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "address", true); err != nil {
	// 	log.Error(sctx.Ctx, "Error updating address section: %v", err)
	// 	return nil, handleRepoError(err, "Proposal not found", "Failed to update address section")
	// }

	return sectionUpdatedResponse(fmt.Sprintf("Proposer address %s successfully")), nil
}

func (h *ProposalHandler) UpsertProposerContact(sctx *serverRoute.Context, req ProposerContactRequest) (*resp.SectionUpdateResponse, error) {
	// _, customerID, err := h.validateProposalProposerSync(sctx, req.ProposalID, req.CustomerID)
	// if err != nil {
	// 	return nil, err
	// }

	// action, err := h.proposalRepo.GetProposerContactAction(sctx.Ctx, req.ProposalID, customerID)
	// if err != nil {
	// 	log.Error(sctx.Ctx, "Error checking proposer contact action: %v", err)
	// 	return nil, serverError("Failed to determine proposer contact action", err)
	// }

	// if err := h.syncProposerContactToCustomerCore(sctx, customerID, action, req); err != nil {
	// 	return nil, err
	// }

	// actor := resolveActorID(req.ApprovedBy)
	contactTypes := make([]string, 0, len(req.Contacts))
	for _, item := range req.Contacts {
		contactTypes = append(contactTypes, strings.ToUpper(strings.TrimSpace(item.ContactType)))
		contact := &domain.ProposalProposerContact{
			CustomerID:   req.CustomerID,
			ProposalID:   req.ProposalID,
			ContactType:  strings.ToUpper(strings.TrimSpace(item.ContactType)),
			ContactValue: item.ContactValue,
			IsPrimary:    item.IsPrimary,
			IsActive:     true,
			CreatedBy:    req.ApprovedBy,
			UpdatedBy:    req.ApprovedBy,
		}

		if err := h.proposalRepo.UpsertProposerContact(sctx.Ctx, contact); err != nil {
			log.Error(sctx.Ctx, "Error upserting proposer contact: %v", err)
			return nil, serverError("Failed to upsert proposer contact", err)
		}
	}
	// if err := h.proposalRepo.DeactivateMissingProposerContacts(sctx.Ctx, req.ProposalID, req.CustomerID, contactTypes, req.ApprovedBy); err != nil {
	// 	log.Error(sctx.Ctx, "Error deactivating omitted proposer contacts: %v", err)
	// 	return nil, serverError("Failed to deactivate omitted proposer contacts", err)
	// }
	// if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "contact", true); err != nil {
	// 	log.Error(sctx.Ctx, "Error updating contact section: %v", err)
	// 	return nil, handleRepoError(err, "Proposal not found", "Failed to update contact section")
	// }

	return sectionUpdatedResponse(fmt.Sprintf("Proposer contact %s successfully")), nil
}

func (h *ProposalHandler) UpsertProposerEmployment(sctx *serverRoute.Context, req ProposerEmploymentRequest) (*resp.SectionUpdateResponse, error) {
	normalizeEmploymentInputFields(&req.Employment)

	// _, customerID, err := h.validateProposalProposerSync(sctx, req.ProposalID, req.CustomerID)
	// if err != nil {
	// 	return nil, err
	// }

	// action, err := h.proposalRepo.GetProposerEmploymentAction(sctx.Ctx, req.ProposalID)
	// if err != nil {
	// 	log.Error(sctx.Ctx, "Error checking proposer employment action: %v", err)
	// 	return nil, serverError("Failed to determine proposer employment action", err)
	// }

	// if err := h.syncProposerEmploymentToCustomerCore(sctx, customerID, action, req); err != nil {
	// 	return nil, err
	// }

	var dateOfEntry *time.Time
	if req.Employment.DateOfEntry != "" {
		parsedDate, err := time.Parse("2006-01-02", req.Employment.DateOfEntry)
		if err != nil {
			return nil, badRequest("Invalid date_of_entry format. Expected YYYY-MM-DD")
		}
		dateOfEntry = &parsedDate
	}

	employment := &domain.ProposalProposerEmployment{
		CustomerID:          req.CustomerID,
		ProposalID:          req.ProposalID,
		Occupation:          req.Employment.Occupation,
		PAODDOCode:          emptyStringToNil(req.Employment.PAODDOCode),
		Organization:        emptyStringToNil(req.Employment.Organization),
		Designation:         emptyStringToNil(req.Employment.Designation),
		DateOfEntry:         dateOfEntry,
		SuperiorDesignation: emptyStringToNil(req.Employment.SuperiorDesignation),
		MonthlyIncome:       floatPtrIfPositive(req.Employment.MonthlyIncome),
		Qualification:       emptyStringToNil(req.Employment.Qualification),
		IsActive:            true,
		CreatedBy:           req.ApprovedBy,
		UpdatedBy:           req.ApprovedBy,
	}

	if err := h.proposalRepo.UpsertProposerEmployment(sctx.Ctx, employment); err != nil {
		log.Error(sctx.Ctx, "Error upserting proposer employment: %v", err)
		return nil, serverError("Failed to upsert proposer employment", err)
	}
	if err := h.proposalRepo.UpdateSectionComplete(sctx.Ctx, req.ProposalID, "employment", true); err != nil {
		log.Error(sctx.Ctx, "Error updating employment section: %v", err)
		return nil, handleRepoError(err, "Proposal not found", "Failed to update employment section")
	}

	return sectionUpdatedResponse(fmt.Sprintf("Proposer employment %s successfully")), nil
}

// func (h *ProposalHandler) validateProposalProposerSync(sctx *serverRoute.Context, proposalID int64, requestedCustomerID int64) (*domain.Proposal, int64, error) {
// 	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, proposalID)
// 	if err != nil {
// 		return nil, 0, handleRepoError(err, "Proposal not found", "Failed to fetch proposal")
// 	}
// 	if proposal.Status != domain.ProposalStatusDataEntry {
// 		return nil, 0, badRequest("Proposal must be in DATA_ENTRY status")
// 	}

// 	customerID, err := resolveProposerCustomerID(proposal)
// 	if err != nil {
// 		return nil, 0, badRequest(err.Error())
// 	}
// 	if requestedCustomerID != customerID {
// 		return nil, 0, badRequest("customer_id does not match the proposal-linked proposer customer")
// 	}

// 	return proposal, customerID, nil
// }

func resolveProposerCustomerID(proposal *domain.Proposal) (int64, error) {
	if proposal.ProposerCustomerID != nil && *proposal.ProposerCustomerID > 0 {
		return *proposal.ProposerCustomerID, nil
	}
	if proposal.CustomerID != nil && *proposal.CustomerID > 0 {
		return *proposal.CustomerID, nil
	}
	return 0, fmt.Errorf("proposer customer_id not found for proposal")
}

// func (h *ProposalHandler) syncProposerAddressToCustomerCore(sctx *serverRoute.Context, customerID int64, action string, req ProposerAddressRequest) error {
// 	workflowOptions := client.StartWorkflowOptions{
// 		ID:                       "customer-address-" + uuid.NewString(),
// 		TaskQueue:                "customer-tq",
// 		WorkflowExecutionTimeout: time.Minute,
// 	}

// 	input := CustomerAddressInput{
// 		Action:       action,
// 		CustomerID:   customerID,
// 		Address:      req.Address,
// 		Reason:       req.ChangeReason,
// 		ChangeReason: req.ChangeReason,
// 	}
// 	for i := range input.Address {
// 		input.Address[i].CreatedBy = actorForCreate(action, resolveCustomerActor(req.ApprovedBy, input.Address[i].CreatedBy, input.Address[i].UpdatedBy))
// 		input.Address[i].UpdatedBy = actorForUpdate(action, resolveCustomerActor(req.ApprovedBy, input.Address[i].UpdatedBy, input.Address[i].CreatedBy))
// 		input.Address[i].ApprovedBy = nil
// 	}

// 	we, err := h.temporalClient.ExecuteWorkflow(sctx.Ctx, workflowOptions, "CustomerAddressWorkflow", input)
// 	if err != nil {
// 		log.Error(sctx.Ctx, "Failed to start proposer address workflow: %v", err)
// 		return apierrors.HandleErrorWithStatusCodeAndMessage(apierrors.HTTPErrorServerError, withErrorDetail("Failed to sync proposer address with customer core", err), err)
// 	}

// 	var result resp.CustomerAddressOutput
// 	if err := we.Get(sctx.Ctx, &result); err != nil {
// 		return HandleWorkflowError(sctx, err)
// 	}
// 	return nil
// }

func (h *ProposalHandler) syncProposerContactToCustomerCore(sctx *serverRoute.Context, customerID int64, action string, req ProposerContactRequest) error {
	workflowOptions := client.StartWorkflowOptions{
		ID:                       "customer-contact-" + uuid.NewString(),
		TaskQueue:                "customer-tq",
		WorkflowExecutionTimeout: time.Minute,
	}

	input := CustomerContactInput{
		Action:     action,
		CustomerID: customerID,
		Contacts:   req.Contacts,
		Reason:     req.Reason,
	}
	for i := range input.Contacts {
		input.Contacts[i].CreatedBy = actorForCreate(action, resolveCustomerActor(req.ApprovedBy, input.Contacts[i].CreatedBy, input.Contacts[i].UpdatedBy))
		input.Contacts[i].UpdatedBy = actorForUpdate(action, resolveCustomerActor(req.ApprovedBy, input.Contacts[i].UpdatedBy, input.Contacts[i].CreatedBy))
		input.Contacts[i].ApprovedBy = nil
	}

	we, err := h.temporalClient.ExecuteWorkflow(sctx.Ctx, workflowOptions, "CustomerContactWorkflow", input)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to start proposer contact workflow: %v", err)
		return apierrors.HandleErrorWithStatusCodeAndMessage(apierrors.HTTPErrorServerError, withErrorDetail("Failed to sync proposer contact with customer core", err), err)
	}

	var result resp.CustomerContactOutput
	if err := we.Get(sctx.Ctx, &result); err != nil {
		return HandleWorkflowError(sctx, err)
	}
	return nil
}

func (h *ProposalHandler) syncProposerEmploymentToCustomerCore(sctx *serverRoute.Context, customerID int64, action string, req ProposerEmploymentRequest) error {
	workflowOptions := client.StartWorkflowOptions{
		ID:                       "customer-employment-" + uuid.NewString(),
		TaskQueue:                "customer-tq",
		WorkflowExecutionTimeout: time.Minute,
	}

	input := CustomerEmploymentInput{
		Action:     action,
		CustomerID: customerID,
		Employment: &req.Employment,
		Reason:     req.Reason,
	}
	if input.Employment != nil {
		input.Employment.CreatedBy = actorForCreate(action, resolveCustomerActor(req.ApprovedBy, input.Employment.CreatedBy, input.Employment.UpdatedBy))
		input.Employment.UpdatedBy = actorForUpdate(action, resolveCustomerActor(req.ApprovedBy, input.Employment.UpdatedBy, input.Employment.CreatedBy))
		input.Employment.ApprovedBy = nil
	}

	we, err := h.temporalClient.ExecuteWorkflow(sctx.Ctx, workflowOptions, "CustomerEmploymentWorkflow", input)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to start proposer employment workflow: %v", err)
		return apierrors.HandleErrorWithStatusCodeAndMessage(apierrors.HTTPErrorServerError, withErrorDetail("Failed to sync proposer employment with customer core", err), err)
	}

	var result resp.EmploymentOutput
	if err := we.Get(sctx.Ctx, &result); err != nil {
		return HandleWorkflowError(sctx, err)
	}
	return nil
}

func actionResponseWord(action string) string {
	if strings.EqualFold(action, "CREATE") {
		return "created"
	}
	return "updated"
}

func sectionUpdatedResponse(message string) *resp.SectionUpdateResponse {
	return &resp.SectionUpdateResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    message,
		},
		Status:    "UPDATED",
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}
}

func strPtr(value string) *string {
	return &value
}

func emptyStringToNil(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

func resolveActorID(actor *int64) *int64 {
	return actor
}

func resolveCustomerActor(actor *int64, existing ...*int64) *int64 {
	if actor != nil {
		return actor
	}
	for _, value := range existing {
		if value != nil {
			return value
		}
	}
	return nil
}

func actorForCreate(action string, actor *int64) *int64 {
	if strings.EqualFold(action, "CREATE") {
		return actor
	}
	return nil
}

func actorForUpdate(action string, actor *int64) *int64 {
	if !strings.EqualFold(action, "CREATE") {
		return actor
	}
	return nil
}

func floatPtrIfPositive(value float64) *float64 {
	if value == 0 {
		return nil
	}
	return &value
}

func defaultVersion(version int) int {
	if version <= 0 {
		return 1
	}
	return version
}

// SubmitForQC submits proposal for quality review
// [POL-API-013] Submit for QC
func (h *ProposalHandler) SubmitForQC(sctx *serverRoute.Context, req SubmitForQCRequest) (*resp.SubmitForQCResponse, error) {

	// Get proposal details
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, notFound("Proposal not found")
		}
		log.Error(sctx.Ctx, "Failed to get proposal for QC submission", err)
		return nil, serverError("Failed to fetch proposal", err)
	}

	// Validate proposal status - must be in DATA_ENTRY to submit for QC
	if proposal.Status != domain.ProposalStatusDataEntry {
		return nil, badRequest("Proposal must be in DATA_ENTRY status to submit for QC")
	}

	// Check if all required sections are complete
	allComplete, err := h.proposalRepo.CheckAllSectionsComplete(sctx.Ctx, req.ProposalID)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to check section completeness", err)
		return nil, err
	}
	if !allComplete {
		return nil, badRequest("All data entry sections must be completed before submitting for QC")
	}

	// Check if first premium is paid — premium is tracked separately in proposal_indexing
	// and must be verified before QC can proceed
	premiumPaid, err := h.proposalRepo.CheckPremiumPaid(sctx.Ctx, req.ProposalID)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to check premium payment status", err)
		return nil, err
	}
	if !premiumPaid {
		return nil, badRequest("First premium must be paid before submitting for QC")
	}

	pendingDocs, err := h.documentRepo.GetMissingDocuments(sctx.Ctx, req.ProposalID, "", string(domain.MissingDocStatusPending))
	if err != nil {
		log.Error(sctx.Ctx, "Failed to fetch missing documents", err)
		return nil, err
	}
	if len(pendingDocs) > 0 {
		return nil, badRequest(fmt.Sprintf(
			"Cannot submit for QC: %d missing documents still pending",
			len(pendingDocs),
		))
	}
	// Update proposal_data_entry status BEFORE proposal status update
	// changedBy := proposal.CreatedBy // Use the proposal creator as the change initiator
	changedBy := req.DataEntryBy
	err = h.proposalRepo.UpdateDataEntryStatus(sctx.Ctx, req.ProposalID,
		"SUBMITTED_TO_QC", changedBy,
	)
	if err != nil {
		log.Error(sctx.Ctx, "Failed updating data entry status", err)
		return nil, err
	}

	// If workflow already exists → signal it
	if proposal.WorkflowID != nil {

		err = h.temporalClient.SignalWorkflow(
			sctx.Ctx,
			*proposal.WorkflowID,
			"",
			workflows.SignalSubmitForQC,
			workflows.SubmitForQCSignal{
				DataEntryID: changedBy,
			},
		)

		if err != nil {
			log.Error(sctx.Ctx, "Failed to signal workflow", err)
			return nil, err
		}

		return &resp.SubmitForQCResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: http.StatusOK,
				Message:    "Proposal resubmitted for QC successfully",
			},
			Status:     string(domain.ProposalStatusQCPending),
			WorkflowID: *proposal.WorkflowID,
		}, nil
	}
	// Fetch insured details for workflow
	insured, err := h.proposalRepo.GetInsuredByProposalID(sctx.Ctx, req.ProposalID)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to get insured details for workflow", err)
		return nil, err
	}

	// Fetch data entry details for age proof type
	dataEntry, err := h.proposalRepo.GetDataEntryByProposalID(sctx.Ctx, req.ProposalID)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to get data entry details for workflow", err)
		return nil, err
	}

	// ageAtEntry := domain.CalculateAgeTime(insured.DateOfBirth)
	indexing, err := h.proposalRepo.GetIndexingSection(
		sctx.Ctx,
		req.ProposalID,
	)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to fetch proposal indexing", err)
		return nil, err
	}

	ageAtEntry := domain.CalculateANB(
		insured.DateOfBirth,
		indexing.ProposalDate,
	)

	gender := insured.Gender
	ageProofType := ""
	if dataEntry.AgeProofType != nil {
		ageProofType = string(*dataEntry.AgeProofType)
	}
	product, err := h.productRepo.GetProductByCode(sctx.Ctx, proposal.ProductCode)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to fetch product catalog", err)
		return nil, err
	}
	if product.ProductCategory == "" {
		return nil, fmt.Errorf("product category not configured for product code %s", proposal.ProductCode)
	}
	// changedBy := proposal.CreatedBy // Use the proposal creator as the change initiator
	if err := h.proposalRepo.UpdateProposalStatus(sctx.Ctx, req.ProposalID, domain.ProposalStatusQCPending, "Submitted for QC", changedBy); err != nil {
		log.Error(sctx.Ctx, "Failed to update proposal status to QC_PENDING", err)
		return nil, err
	}

	customerID := ""
	if proposal.CustomerID != nil {
		customerID = fmt.Sprintf("%d", *proposal.CustomerID)
	}
	workflowInput := workflows.PolicyIssuanceInput{
		ProposalID:              proposal.ProposalID,
		ProposalNumber:          proposal.ProposalNumber,
		CustomerID:              customerID,
		PolicyholderDOB:         insured.DateOfBirth,
		ProductCode:             proposal.ProductCode,
		ProductCategory:         string(product.ProductCategory),
		PolicyType:              proposal.PolicyType,
		SumAssured:              proposal.SumAssured,
		PolicyTerm:              proposal.PolicyTerm,
		PremiumCeasingAgeTerm:   proposal.PremiumCeasingAgeTerm,
		PremiumPaymentFrequency: proposal.PremiumPaymentFrequency,
		AgeAtEntry:              ageAtEntry,
		Gender:                  gender,
		AgeProofType:            ageProofType,
		InsuredState:            "",
		ProposalDate:            indexing.ProposalDate,
		SpouseDOB:               *indexing.SpouseDOB,
	}
	log.Info(sctx.Ctx, "Policy Issuance Workflow Input", workflowInput)
	we, err := h.temporalClient.ExecuteWorkflow(
		sctx.Ctx,
		client.StartWorkflowOptions{
			ID:        "policy-issuance-" + proposal.ProposalNumber,
			TaskQueue: h.cfg.GetString("temporal.taskqueue"),
		},
		workflows.PolicyIssuanceWorkflow,
		workflowInput,
	)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to start Policy Issuance Workflow", err)
		return nil, err
	}

	// Persist Workflow ID
	if err := h.proposalRepo.UpdateWorkflowID(sctx.Ctx, req.ProposalID, we.GetID()); err != nil {
		log.Error(sctx.Ctx, "Failed to update workflow ID", err)
		// We don't return error here as workflow is already started
	}

	return &resp.SubmitForQCResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Proposal submitted for QC successfully",
		},
		Status:     string(domain.ProposalStatusQCPending),
		WorkflowID: we.GetID(),
		RunID:      we.GetRunID(),
	}, nil
}

// StartDataEntry starts data entry on an indexed proposal
// [POL-API-018] Start Data Entry
// State transition: INDEXED → DATA_ENTRY (BR-POL-015)
func (h *ProposalHandler) StartDataEntry(sctx *serverRoute.Context, req StartDataEntryRequest) (*resp.StartDataEntryResponse, error) {

	// Get proposal details
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, notFound("Proposal not found")
		}
		log.Error(sctx.Ctx, "Failed to get proposal for data entry start", err)
		return nil, serverError("Failed to fetch proposal", err)
	}

	// Validate proposal is in INDEXED status
	// if proposal.Status != domain.ProposalStatusIndexed {
	if proposal.Status != domain.ProposalStatusIndexed &&
		proposal.Status != domain.ProposalStatusQCReturned &&
		proposal.Status != domain.ProposalStatusQCMissingDocuments &&
		proposal.Status != domain.ProposalStatusApprovalReturned &&
		proposal.Status != domain.ProposalStatusApprovalMissingDocuments {
		return nil, badRequest(fmt.Sprintf("Proposal must be in INDEXED, QC_RETURNED, QC_MISSING_DOCUMENTS, APPROVAL_RETURNED, or APPROVAL_MISSING_DOCUMENTS status to start data entry. Current: %s", proposal.Status))
	}

	// Update proposal status to DATA_ENTRY
	previousStatus := proposal.Status
	assignedTo := req.AssignedTo
	if err := h.proposalRepo.UpdateProposalStatusWithAssignment(sctx.Ctx, req.ProposalID,
		domain.ProposalStatusDataEntry, "Data entry started: "+req.Comments, req.AssignedTo, &assignedTo, req.OfficeID); err != nil {
		log.Error(sctx.Ctx, "Failed to update proposal status to DATA_ENTRY", err)
		return nil, serverError("Failed to update proposal status to DATA_ENTRY", err)
	}
	log.Info(sctx.Ctx, "UpdateProposalStatus completed")

	log.Info(sctx.Ctx, "Calling RecordDataEntryAssignment")
	// Record assignment in proposal_data_entry table
	if err := h.proposalRepo.RecordDataEntryAssignment(sctx.Ctx, req.ProposalID, req.AssignedTo, req.Comments); err != nil {
		log.Error(sctx.Ctx, "Failed to record data entry assignment", err)
		// Don't fail the whole request if assignment recording fails
	}

	return &resp.StartDataEntryResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Data entry started successfully",
		},
		ProposalID:     proposal.ProposalID,
		ProposalNumber: proposal.ProposalNumber,
		PreviousStatus: string(previousStatus),
		NewStatus:      string(domain.ProposalStatusDataEntry),
		AssignedTo:     req.AssignedTo,
		AssignedAt:     time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

// GetProposalSummary retrieves proposal summary for review
// [POL-API-016] Get Proposal Summary
func (h *ProposalHandler) GetProposalSummary(sctx *serverRoute.Context, req ProposalIDUri) (*resp.ProposalSummaryResponse, error) {
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, notFound("Proposal not found")
		}
		log.Error(sctx.Ctx, "Error fetching proposal summary: %v", err)
		return nil, serverError("Failed to fetch proposal summary", err)
	}

	return &resp.ProposalSummaryResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Proposal summary retrieved successfully",
		},
		ProposalID:     proposal.ProposalID,
		ProposalNumber: proposal.ProposalNumber,
		Status:         string(proposal.Status),
	}, nil
}

// GetProposalQueue retrieves proposals in queue
// [WF-POL-003] Get Proposal Queue
func (h *ProposalHandler) GetProposalQueue(sctx *serverRoute.Context, req GetProposalQueueRequest) (*resp.ProposalQueueResponse, error) {
	// Set default pagination values
	req.MetadataRequest.SetDefaults()

	// Get proposals by status
	proposals, total, err := h.proposalRepo.GetProposalsByStatus(sctx.Ctx, req.Status, int(req.Skip), int(req.Limit))
	if err != nil {
		log.Error(sctx.Ctx, "Error fetching proposal queue: %v", err)
		return nil, err
	}

	// Map to response
	summaries := make([]resp.ProposalSummary, len(proposals))
	for i, p := range proposals {
		summaries[i] = resp.ProposalSummary{
			ProposalID:     p.ProposalID,
			ProposalNumber: p.ProposalNumber,
			Status:         string(p.Status),
			CustomerName:   "", // TODO: Fetch from customer service
			ProductCode:    p.ProductCode,
			SumAssured:     p.SumAssured,
			CreatedAt:      p.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return &resp.ProposalQueueResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Proposal queue retrieved successfully",
		},
		MetaDataResponse: port.NewMetaDataResponse(total, int(req.Skip), int(req.Limit)),
		Proposals:        summaries,
	}, nil
}

func (h *ProposalHandler) GetProposalSection(sctx *serverRoute.Context, req GetProposalSectionRequest,
) (*resp.ProposalSectionResponse, error) {

	if req.Section == "" {
		return nil, badRequest("section is required")
	}

	if req.Section == "quote" {

		if req.QuoteRefNumber == "" {
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorBadRequest,
				"quote_ref_number is required",
				nil,
			)
		}

		quote, err := h.quoteRepo.GetQuoteByRefNumber(sctx.Ctx, req.QuoteRefNumber)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching quote: %v", err)
			return nil, serverError("Failed to fetch quote", err)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Quote fetched successfully",
			},
			Section: req.Section,
			Data:    quote,
		}, nil
	}

	if req.ProposalNumber == "" {
		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorBadRequest,
			"proposal_number is required",
			nil,
		)
	}

	proposal, err := h.proposalRepo.GetProposalByNumber(sctx.Ctx, req.ProposalNumber)
	if err != nil {
		log.Error(sctx.Ctx, "Error fetching proposal: %v", err)

		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorServerError,
			"Failed to fetch proposal",
			err,
		)
	}

	if proposal == nil {
		return nil, notFound("Proposal not found")
	}

	proposalID := proposal.ProposalID
	switch req.Section {

	case "proposal":

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Proposal fetched successfully",
			},
			Section: req.Section,
			Data:    resp.FetchProposalResponse(proposal),
		}, nil

	case "indexing":

		data, err := h.proposalRepo.GetIndexingSection(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching indexing: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch indexing",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Indexing fetched successfully",
			},
			Section: req.Section,
			Data:    data,
		}, nil

	case "first_premium":

		data, err := h.proposalRepo.GetFirstPremiumSection(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching first premium: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch first premium",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "First premium fetched successfully",
			},
			Section: req.Section,
			Data:    data,
		}, nil

	case "insured":

		data, err := h.proposalRepo.GetInsuredByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching insured: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch insured",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Insured fetched successfully",
			},
			Section: req.Section,
			Data:    data,
		}, nil

	case "nominee":

		data, err := h.proposalRepo.GetNomineesByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching nominees: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch nominees",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Nominees fetched successfully",
			},
			Section: req.Section,
			Data:    resp.FetchNomineeResponse(data),
		}, nil

	case "existing_policy", "existing-policies":

		data, err := h.proposalRepo.GetExistingPoliciesByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching existing policies: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch existing policies",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Existing policies fetched successfully",
			},
			Section: req.Section,
			Data:    resp.FetchExistingPolicyResponse(data),
		}, nil

	case "address":

		data, err := h.proposalRepo.GetProposerAddressesByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching proposer addresses: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch proposer addresses",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Address fetched successfully",
			},
			Section: req.Section,
			Data:    data,
		}, nil

	case "contact":

		data, err := h.proposalRepo.GetProposerContactsByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching proposer contacts: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch proposer contacts",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Contact fetched successfully",
			},
			Section: req.Section,
			Data:    data,
		}, nil

	case "employment":

		data, err := h.proposalRepo.GetProposerEmploymentByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			if !errors.Is(err, pgx.ErrNoRows) {
				log.Error(sctx.Ctx, "Error fetching proposer employment: %v", err)

				return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
					apierrors.HTTPErrorServerError,
					"Failed to fetch proposer employment",
					err,
				)
			}
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Employment fetched successfully",
			},
			Section: req.Section,
			Data:    data,
		}, nil

	case "agent":

		data, err := h.proposalRepo.GetAgentByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching agent: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch agent",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Agent fetched successfully",
			},
			Section: req.Section,
			Data:    data,
		}, nil

	case "data_entry":

		data, err := h.proposalRepo.GetDataEntryByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching data entry: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch data entry",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Data entry fetched successfully",
			},
			Section: req.Section,
			Data:    resp.FetchDataEntryResponse(data),
		}, nil

	case "medical_info":

		data, err := h.proposalRepo.GetMedicalInfoByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching medical info: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch medical info",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Medical info fetched successfully",
			},
			Section: req.Section,
			Data:    data,
		}, nil

	case "enhanced_medical":

		data, err := h.proposalRepo.GetEnhancedMedicalInfoByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching enhanced medical info: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch enhanced medical info",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Enhanced medical info fetched successfully",
			},
			Section: req.Section,
			Data:    resp.FetchEnhancedMedicalInfoResponse(data),
		}, nil

	case "proposal_medical":

		data, err := h.proposalRepo.GetProposalMedicalByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching proposal medical: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch proposal medical",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Proposal medical fetched successfully",
			},
			Section: req.Section,
			Data:    resp.FetchProposalMedicalResponse(data),
		}, nil

	case "proposer":

		data, err := h.proposalRepo.GetProposerByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching proposer: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch proposer",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Proposer fetched successfully",
			},
			Section: req.Section,
			Data:    resp.FetchProposerResponse(data),
		}, nil

	case "qc_review":

		data, err := h.proposalRepo.GetQCReviewByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching qc review: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch qc review",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "QC review fetched successfully",
			},
			Section: req.Section,
			Data:    resp.FetchQCReviewResponse(data),
		}, nil
	case "issuance":

		data, err := h.proposalRepo.GetIssuanceByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching issuance: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch issuance",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Issuance fetched successfully",
			},
			Section: req.Section,
			Data:    data,
		}, nil

	case "approval":
		data, err := h.proposalRepo.GetApprovalByProposalID(sctx.Ctx, proposalID)
		if err != nil {
			log.Error(sctx.Ctx, "Error fetching approval: %v", err)

			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch approval",
				err,
			)
		}

		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "Approval fetched successfully",
			},
			Section: req.Section,
			Data:    resp.FetchApprovalResponse(data),
		}, nil

	case "all":

		indexing, err := h.proposalRepo.GetIndexingSection(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching indexing for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch indexing",
				err,
			)
		}

		firstPremium, err := h.proposalRepo.GetFirstPremiumSection(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching first premium for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch first premium",
				err,
			)
		}

		insured, err := h.proposalRepo.GetInsuredByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching insured for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch insured",
				err,
			)
		}

		nominees, err := h.proposalRepo.GetNomineesByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching nominees for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch nominees",
				err,
			)
		}

		agent, err := h.proposalRepo.GetAgentByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching agent for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch agent",
				err,
			)
		}

		dataEntry, err := h.proposalRepo.GetDataEntryByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching data entry for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch data entry",
				err,
			)
		}

		medical, err := h.proposalRepo.GetMedicalInfoByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching medical info for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch medical info",
				err,
			)
		}

		enhancedMedical, err := h.proposalRepo.GetEnhancedMedicalInfoByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching enhanced medical info for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch enhanced medical info",
				err,
			)
		}

		proposalMedical, err := h.proposalRepo.GetProposalMedicalByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching proposal medical for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch proposal medical",
				err,
			)
		}

		proposer, err := h.proposalRepo.GetProposerByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching proposer for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch proposer",
				err,
			)
		}

		existingPolicies, err := h.proposalRepo.GetExistingPoliciesByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching existing policies for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch existing policies",
				err,
			)
		}

		addresses, err := h.proposalRepo.GetProposerAddressesByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching proposer addresses for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch proposer addresses",
				err,
			)
		}

		contacts, err := h.proposalRepo.GetProposerContactsByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching proposer contacts for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch proposer contacts",
				err,
			)
		}

		employment, err := h.proposalRepo.GetProposerEmploymentByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching proposer employment for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch proposer employment",
				err,
			)
		}

		qc, err := h.proposalRepo.GetQCReviewByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching qc review for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch qc review",
				err,
			)
		}

		issuance, err := h.proposalRepo.GetIssuanceByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching issuance for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch issuance",
				err,
			)
		}

		approval, err := h.proposalRepo.GetApprovalByProposalID(sctx.Ctx, proposalID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Error(sctx.Ctx, "Error fetching approval for all section: %v", err)
			return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
				apierrors.HTTPErrorServerError,
				"Failed to fetch approval",
				err,
			)
		}

		data := map[string]interface{}{
			"proposal":          resp.FetchProposalResponse(proposal),
			"indexing":          indexing,
			"first_premium":     firstPremium,
			"insured":           resp.FetchInsuredResponse(insured),
			"nominee":           resp.FetchNomineeResponse(nominees),
			"agent":             agent,
			"data_entry":        resp.FetchDataEntryResponse(dataEntry),
			"medical_info":      resp.FetchMedicalInfoResponse(medical),
			"enhanced_medical":  resp.FetchEnhancedMedicalInfoResponse(enhancedMedical),
			"proposal_medical":  resp.FetchProposalMedicalResponse(proposalMedical),
			"proposer":          resp.FetchProposerResponse(proposer),
			"existing_policy":   resp.FetchExistingPolicyResponse(existingPolicies),
			"existing_policies": resp.FetchExistingPolicyResponse(existingPolicies),
			"address":           addresses,
			"contact":           contacts,
			"employment":        employment,
			"qc_review":         resp.FetchQCReviewResponse(qc),
			"issuance":          issuance,
			"approval":          resp.FetchApprovalResponse(approval),
		}
		return &resp.ProposalSectionResponse{
			StatusCodeAndMessage: port.StatusCodeAndMessage{
				StatusCode: 200,
				Message:    "All sections fetched successfully",
			},
			Section: req.Section,
			Data:    data,
		}, nil

	default:

		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorBadRequest,
			"Invalid section",
			nil,
		)
	}
}

// GetProposalAuditLogs retrieves audit logs for a specific proposal
// [FR-POL-033] Proposal Summary View (audit trail component)
func (h *ProposalHandler) GetProposalAuditLogs(sctx *serverRoute.Context, req struct {
	ProposalID int64 `param:"proposal_id"`
}) (*resp.AuditLogsResponse, error) {

	domainLogs, err := h.proposalRepo.GetAuditLogsByProposal(sctx.Ctx, req.ProposalID)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to get proposal audit logs: %v", err)
		return nil, err
	}

	// Convert domain logs to response logs
	auditLogs := make([]resp.AuditLog, 0, len(domainLogs))
	for _, domainLog := range domainLogs {
		auditLogs = append(auditLogs, resp.AuditLog{
			AuditID:      domainLog.AuditID,
			ProposalID:   domainLog.ProposalID,
			EntityType:   domainLog.EntityType,
			EntityID:     domainLog.EntityID,
			FieldName:    domainLog.FieldName,
			OldValue:     domainLog.OldValue,
			NewValue:     domainLog.NewValue,
			ChangeType:   string(domainLog.ChangeType),
			ChangedBy:    domainLog.ChangedBy,
			ChangedAt:    domainLog.ChangedAt.Format(time.RFC3339),
			ChangeReason: domainLog.ChangeReason,
			Metadata:     domainLog.Metadata,
		})
	}

	return &resp.AuditLogsResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Proposal audit logs retrieved successfully",
		},
		AuditLogs: auditLogs,
	}, nil
}

// GetEntityAuditLogs retrieves audit logs for a specific entity within a proposal
func (h *ProposalHandler) GetEntityAuditLogs(sctx *serverRoute.Context, req struct {
	ProposalID int64  `param:"proposal_id"`
	EntityType string `param:"entity_type"`
	EntityID   int64  `param:"entity_id"`
}) (*resp.AuditLogsResponse, error) {

	domainLogs, err := h.proposalRepo.GetAuditLogsByEntity(sctx.Ctx, req.EntityType, req.EntityID)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to get entity audit logs: %v", err)
		return nil, err
	}

	// Convert domain logs to response logs
	auditLogs := make([]resp.AuditLog, 0, len(domainLogs))
	for _, domainLog := range domainLogs {
		auditLogs = append(auditLogs, resp.AuditLog{
			AuditID:      domainLog.AuditID,
			ProposalID:   domainLog.ProposalID,
			EntityType:   domainLog.EntityType,
			EntityID:     domainLog.EntityID,
			FieldName:    domainLog.FieldName,
			OldValue:     domainLog.OldValue,
			NewValue:     domainLog.NewValue,
			ChangeType:   string(domainLog.ChangeType),
			ChangedBy:    domainLog.ChangedBy,
			ChangedAt:    domainLog.ChangedAt.Format(time.RFC3339),
			ChangeReason: domainLog.ChangeReason,
			Metadata:     domainLog.Metadata,
		})
	}

	return &resp.AuditLogsResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Entity audit logs retrieved successfully",
		},
		AuditLogs: auditLogs,
	}, nil
}
