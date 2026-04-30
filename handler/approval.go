package handler

import (
	"fmt"
	"net/http"
	"policy-issue-service/core/domain"
	"policy-issue-service/core/port"
	resp "policy-issue-service/handler/response"
	repo "policy-issue-service/repo/postgres"
	"policy-issue-service/workflows"
	"strconv"
	"time"

	log "gitlab.cept.gov.in/it-2.0-common/api-log"
	serverHandler "gitlab.cept.gov.in/it-2.0-common/n-api-server/handler"
	serverRoute "gitlab.cept.gov.in/it-2.0-common/n-api-server/route"

	"go.temporal.io/sdk/client"
)

// ApprovalHandler handles approval-related HTTP endpoints
type ApprovalHandler struct {
	*serverHandler.Base

	temporalClient client.Client
	proposalRepo   *repo.ProposalRepository
	documentRepo   *repo.DocumentRepository
}

// NewApprovalHandler creates a new ApprovalHandler instance
func NewApprovalHandler(temporalClient client.Client, proposalRepo *repo.ProposalRepository, documentRepo *repo.DocumentRepository) *ApprovalHandler {
	base := serverHandler.New("Approval").SetPrefix("/v1").AddPrefix("")
	return &ApprovalHandler{
		Base:           base,
		temporalClient: temporalClient,
		proposalRepo:   proposalRepo,
		documentRepo:   documentRepo,
	}
}

// Routes returns the routes for the ApprovalHandler
func (h *ApprovalHandler) Routes() []serverRoute.Route {
	return []serverRoute.Route{
		serverRoute.POST("/proposals/:proposal_id/qc-decision", h.QCDecision).Name("QC Decision"),
		serverRoute.POST("/proposals/:proposal_id/approver-decision", h.ApproverDecision).Name("Approver Decision"),
		serverRoute.POST("/proposals/:proposal_id/qr-approve", h.QRApprove).Name("QR Approve"),
		serverRoute.POST("/proposals/:proposal_id/qr-reject", h.QRReject).Name("QR Reject"),
		serverRoute.POST("/proposals/:proposal_id/qr-return", h.QRReturn).Name("QR Return"),
		serverRoute.POST("/proposals/:proposal_id/approve", h.ApproverApprove).Name("Approver Approve"),
		serverRoute.POST("/proposals/:proposal_id/reject", h.ApproverReject).Name("Approver Reject"),
		serverRoute.POST("/proposals/:proposal_id/qc-missing-documents", h.QCMissingDocuments).Name("QC Missing Documents"),
	}
}

func (h *ApprovalHandler) QCDecision(sctx *serverRoute.Context, req QCDecisionRequest) (*resp.QCDecisionResponse, error) {
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		return nil, err
	}

	if proposal.Status != domain.ProposalStatusQCPending {
		return nil, badRequest(fmt.Sprintf("Proposal must be in QC_PENDING status for QC decision. Current: %s", proposal.Status))
	}

	var acceptanceDate *time.Time
	if req.ModifyAcceptanceDate {
		if req.Decision != "APPROVED" {
			return nil, badRequest("modify_acceptance_date can only be true when decision is APPROVED")
		}
		if req.AcceptanceDate == nil || *req.AcceptanceDate == "" {
			return nil, badRequest("acceptance_date is required when modify_acceptance_date is true")
		}
		parsedAcceptanceDate, err := time.Parse("2006-01-02", *req.AcceptanceDate)
		if err != nil {
			return nil, badRequest("Invalid acceptance_date format. Expected YYYY-MM-DD")
		}
		acceptanceDate = &parsedAcceptanceDate
	}

	var items []resp.MissingDocumentItem
	if req.Decision == "MISSING_DOCUMENTS" {
		items, err = h.createMissingDocuments(sctx, req.ProposalID, req.ReviewerID, "QC_REVIEW", req.Documents)
		if err != nil {
			return nil, err
		}
	}

	// if err := h.proposalRepo.RecordQCReview(sctx.Ctx, req.ProposalID, req.Decision, req.Comments, req.ReviewerID); err != nil {
	// 	return nil, err
	// }

	if err := h.proposalRepo.UpsertQCAndAcceptance(sctx.Ctx, req.ProposalID, req.Decision, req.Comments,
		req.ReviewerID, acceptanceDate); err != nil {
		return nil, err
	}

	if proposal.WorkflowID == nil {
		return nil, fmt.Errorf("workflow not found for proposal")
	}

	err = h.temporalClient.SignalWorkflow(
		sctx.Ctx,
		*proposal.WorkflowID,
		"",
		workflows.SignalQRDecision,
		workflows.QRDecisionSignal{
			Decision:   req.Decision,
			Comments:   req.Comments,
			ReviewerID: req.ReviewerID,
		},
	)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to signal workflow for QC decision", "proposalID", req.ProposalID, "decision", req.Decision, "error", err)
		return nil, err
	}

	return &resp.QCDecisionResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    qcDecisionSuccessMessage(req.Decision),
		},
		Status:           "success",
		Decision:         req.Decision,
		MissingDocuments: items,
	}, nil
}

func (h *ApprovalHandler) ApproverDecision(sctx *serverRoute.Context, req ApproverDecisionRequest) (*resp.ApproverDecisionResponse, error) {
	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		return nil, err
	}

	if proposal.Status != domain.ProposalStatusApprovalPending {
		return nil, badRequest(fmt.Sprintf("Proposal must be in APPROVAL_PENDING status for approver decision. Current: %s", proposal.Status))
	}

	var items []resp.MissingDocumentItem
	if req.Decision == "MISSING_DOCUMENTS" {
		items, err = h.createMissingDocuments(sctx, req.ProposalID, req.ApproverID, "APPROVAL", req.Documents)
		if err != nil {
			return nil, err
		}
	}

	if err := h.proposalRepo.RecordApproval(sctx.Ctx, req.ProposalID, req.Decision, req.Comments, req.ApproverID); err != nil {
		return nil, err
	}

	if proposal.WorkflowID == nil {
		return nil, fmt.Errorf("workflow not found for proposal")
	}

	err = h.temporalClient.SignalWorkflow(
		sctx.Ctx,
		*proposal.WorkflowID,
		"",
		workflows.SignalApproverDecision,
		workflows.ApproverDecisionSignal{
			Decision:   req.Decision,
			Comments:   req.Comments,
			ApproverID: req.ApproverID,
		},
	)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to signal workflow for approver decision", "proposalID", req.ProposalID, "decision", req.Decision, "error", err)
		return nil, err
	}

	return &resp.ApproverDecisionResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    approverDecisionSuccessMessage(req.Decision),
		},
		Status:           "success",
		Decision:         req.Decision,
		MissingDocuments: items,
	}, nil
}

func (h *ApprovalHandler) createMissingDocuments(sctx *serverRoute.Context, proposalID int64, notedBy string,
	stage string, documents []MissingDocumentItemRequest) ([]resp.MissingDocumentItem, error) {
	notedByInt, err := strconv.ParseInt(notedBy, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid user id")
	}

	var items []resp.MissingDocumentItem
	for _, d := range documents {
		missingDoc := &domain.ProposalMissingDocument{
			ProposalID:   proposalID,
			DocumentType: domain.DocumentType(d.DocumentType),
			Stage:        domain.MissingDocumentStage(stage),
			NotedBy:      notedByInt,
		}
		if d.DocumentDescription != nil {
			missingDoc.DocumentDescription = d.DocumentDescription
		}

		combinedNotes := ""
		if d.ReasonMissing != "" {
			combinedNotes = "Reason: " + d.ReasonMissing
		}
		if d.Notes != "" {
			if combinedNotes != "" {
				combinedNotes += " | "
			}
			combinedNotes += d.Notes
		}

		if combinedNotes != "" {
			missingDoc.Notes = &combinedNotes
		}
		if err := h.documentRepo.CreateMissingDocument(sctx.Ctx, missingDoc); err != nil {
			return nil, err
		}

		items = append(items, resp.MissingDocumentItem{
			MissingDocID:        missingDoc.MissingDocID,
			ProposalID:          missingDoc.ProposalID,
			DocumentType:        string(missingDoc.DocumentType),
			DocumentDescription: missingDoc.DocumentDescription,
			Stage:               string(missingDoc.Stage),
			NotedBy:             missingDoc.NotedBy,
			NotedAt:             missingDoc.NotedAt,
			Status:              string(missingDoc.Status),
			FollowUpRequired:    true,
		})
	}

	return items, nil
}

func qcDecisionSuccessMessage(decision string) string {
	switch decision {
	case "APPROVED":
		return "QR approval processed successfully"
	case "REJECTED":
		return "QR rejection processed successfully"
	case "RETURNED":
		return "QR return processed successfully"
	case "MISSING_DOCUMENTS":
		return "QC marked missing documents successfully"
	default:
		return "QC decision processed successfully"
	}
}

func approverDecisionSuccessMessage(decision string) string {
	switch decision {
	case "APPROVED":
		return "Approver approval processed successfully"
	case "REJECTED":
		return "Approver rejection processed successfully"
	case "RETURNED":
		return "Approver return processed successfully"
	case "MISSING_DOCUMENTS":
		return "Approver marked missing documents successfully"
	default:
		return "Approver decision processed successfully"
	}
}

// QRApprove approves a proposal at the QR level
// [POL-API-017] QR Approve
// State transition: QC_PENDING → QC_APPROVED (BR-POL-015)
func (h *ApprovalHandler) QRApprove(sctx *serverRoute.Context, req QRApproveRequest) (*resp.QRApproveResponse, error) {

	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		return nil, err
	}

	// Validate proposal is in QC_PENDING status
	if proposal.Status != domain.ProposalStatusQCPending {
		return nil, badRequest(fmt.Sprintf("Proposal must be in QC_PENDING status for QR approval. Current: %s", proposal.Status))
	}

	// Record QC review decision
	if err := h.proposalRepo.RecordQCReview(sctx.Ctx, req.ProposalID, "APPROVED", req.Comments, req.ReviewerID); err != nil {
		return nil, err
	}

	// Persist status transition: QC_PENDING → QC_APPROVED
	// changedBy, _ := strconv.ParseInt(req.ReviewerID, 10, 64)
	// if err := h.proposalRepo.UpdateProposalStatus(sctx.Ctx, req.ProposalID,
	// 	domain.ProposalStatusQCApproved, "QC approved: "+req.Comments, changedBy); err != nil {
	// 	log.Error(sctx.Ctx, "Failed to update proposal status to QC_APPROVED", "proposalID", req.ProposalID, "error", err)
	// 	return nil, err
	// }
	// log.Info(sctx.Ctx, "WorkflowID value", "proposalID", req.ProposalID, "workflowID", proposal.WorkflowID)
	// Signal workflow
	if proposal.WorkflowID != nil {
		if err := h.temporalClient.SignalWorkflow(sctx.Ctx, *proposal.WorkflowID, "", workflows.SignalQRDecision, workflows.QRDecisionSignal{
			Decision:   "APPROVED",
			Comments:   req.Comments,
			ReviewerID: req.ReviewerID,
		}); err != nil {
			log.Error(sctx.Ctx, "Failed to signal workflow for QC approval", "proposalID", req.ProposalID, "error", err)
		}
	}

	return &resp.QRApproveResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "QR approval processed successfully",
		},
		Status: "success",
	}, nil
}

// QRReject rejects a proposal at the QR level
// [POL-API-018] QR Reject
// State transition: QC_PENDING → QC_REJECTED (BR-POL-015)
func (h *ApprovalHandler) QRReject(sctx *serverRoute.Context, req QRRejectRequest,
) (*resp.QRRejectResponse, error) {

	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		return nil, err
	}

	// Validate status
	if proposal.Status != domain.ProposalStatusQCPending {
		return nil, badRequest(fmt.Sprintf(
			"Proposal must be in QC_PENDING status for QR rejection. Current: %s",
			proposal.Status,
		))
	}

	// Record QC review
	err = h.proposalRepo.RecordQCReview(sctx.Ctx, req.ProposalID, "REJECTED", req.Comments,
		req.ReviewerID)

	if err != nil {
		log.Error(sctx.Ctx, "Failed to record QC review", "proposalID", req.ProposalID,
			"error", err)
		return nil, err
	}

	// Workflow must exist
	if proposal.WorkflowID == nil {
		return nil, fmt.Errorf("workflow not found for proposal")
	}

	// Signal workflow
	err = h.temporalClient.SignalWorkflow(
		sctx.Ctx,
		*proposal.WorkflowID,
		"",
		workflows.SignalQRDecision,
		workflows.QRDecisionSignal{
			Decision:   "REJECTED",
			Comments:   req.Comments,
			ReviewerID: req.ReviewerID,
		},
	)

	if err != nil {
		log.Error(sctx.Ctx, "Failed to signal workflow", "proposalID", req.ProposalID,
			"error", err)
		return nil, err
	}

	return &resp.QRRejectResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "QR rejection processed successfully",
		},
		Status: "success",
	}, nil
}

// func (h *ApprovalHandler) QRReject(sctx *serverRoute.Context, req QRRejectRequest) (*resp.QRRejectResponse, error) {

// 	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// Validate proposal is in QC_PENDING status
// 	if proposal.Status != domain.ProposalStatusQCPending {
// 		return &resp.QRRejectResponse{
// 			StatusCodeAndMessage: port.StatusCodeAndMessage{
// 				StatusCode: http.StatusBadRequest,
// 				Message:    fmt.Sprintf("Proposal must be in QC_PENDING status for QR rejection. Current: %s", proposal.Status),
// 			},
// 		}, nil
// 	}

// 	// Record QC review decision
// 	if err := h.proposalRepo.RecordQCReview(sctx.Ctx, req.ProposalID, "REJECTED", req.Comments, req.ReviewerID); err != nil {
// 		return nil, err
// 	}

// 	// Persist status transition: QC_PENDING → QC_REJECTED
// 	// changedBy, _ := strconv.ParseInt(req.ReviewerID, 10, 64)
// 	// if err := h.proposalRepo.UpdateProposalStatus(sctx.Ctx, req.ProposalID,
// 	// 	domain.ProposalStatusQCRejected, "QC rejected: "+req.Comments, changedBy); err != nil {
// 	// 	log.Error(sctx.Ctx, "Failed to update proposal status to QC_REJECTED", "proposalID", req.ProposalID, "error", err)
// 	// 	return nil, err
// 	// }

// 	// Signal workflow
// 	if proposal.WorkflowID != nil {
// 		err := h.temporalClient.SignalWorkflow(sctx.Ctx, *proposal.WorkflowID, "", workflows.SignalQRDecision, workflows.QRDecisionSignal{
// 			Decision:   "REJECTED",
// 			Comments:   req.Comments,
// 			ReviewerID: req.ReviewerID,
// 		},
// 		)
// 		if err != nil {
// 			log.Error(sctx.Ctx, "Failed to signal workflow",
// 				"proposalID", req.ProposalID,
// 				"error", err)

// 			return nil, err
// 		}
// 	}

// 	return &resp.QRRejectResponse{
// 		StatusCodeAndMessage: port.StatusCodeAndMessage{
// 			StatusCode: http.StatusOK,
// 			Message:    "QR rejection processed successfully",
// 		},
// 		Status: "success",
// 	}, nil
// }

// QRReturn returns a proposal to data entry at the QR level
// [POL-API-019] QR Return
// State transition: QC_PENDING → QC_RETURNED (BR-POL-015)
func (h *ApprovalHandler) QRReturn(sctx *serverRoute.Context, req QRReturnRequest) (*resp.QRReturnResponse, error) {

	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		return nil, err
	}

	// Validate proposal is in QC_PENDING status
	if proposal.Status != domain.ProposalStatusQCPending {
		return nil, badRequest(fmt.Sprintf("Proposal must be in QC_PENDING status for QR return. Current: %s", proposal.Status))
	}

	// Record QC review decision
	if err := h.proposalRepo.RecordQCReview(sctx.Ctx, req.ProposalID, "RETURNED", req.Comments, req.ReviewerID); err != nil {
		return nil, err
	}

	// Persist status transition: QC_PENDING → QC_RETURNED
	// changedBy, _ := strconv.ParseInt(req.ReviewerID, 10, 64)
	// if err := h.proposalRepo.UpdateProposalStatus(sctx.Ctx, req.ProposalID,
	// 	domain.ProposalStatusQCReturned, "QC returned to data entry: "+req.Comments, changedBy); err != nil {
	// 	log.Error(sctx.Ctx, "Failed to update proposal status to QC_RETURNED", "proposalID", req.ProposalID, "error", err)
	// 	return nil, err
	// }

	// Signal workflow
	if proposal.WorkflowID != nil {
		if err := h.temporalClient.SignalWorkflow(sctx.Ctx, *proposal.WorkflowID, "", workflows.SignalQRDecision, workflows.QRDecisionSignal{
			Decision:   "RETURNED",
			Comments:   req.Comments,
			ReviewerID: req.ReviewerID,
		}); err != nil {
			log.Error(sctx.Ctx, "Failed to signal workflow for QC return", "proposalID", req.ProposalID, "error", err)
		}
	}

	return &resp.QRReturnResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "QR return processed successfully",
		},
		Status: "success",
	}, nil
}

// ApproverApprove approves a proposal at the approver level
// [POL-API-020] Approver Approve
// State transition: APPROVAL_PENDING → APPROVED (BR-POL-015)
func (h *ApprovalHandler) ApproverApprove(sctx *serverRoute.Context, req ApproverApproveRequest) (*resp.ApproverApproveResponse, error) {

	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		return nil, err
	}

	// Validate proposal is in APPROVAL_PENDING status
	if proposal.Status != domain.ProposalStatusApprovalPending {
		return nil, badRequest(fmt.Sprintf("Proposal must be in APPROVAL_PENDING status for approval. Current: %s", proposal.Status))
	}

	// Record approval decision
	if err := h.proposalRepo.RecordApproval(sctx.Ctx, req.ProposalID, "APPROVED", req.Comments, req.ApproverID); err != nil {
		return nil, err
	}

	// Persist status transition: APPROVAL_PENDING → APPROVED
	// changedBy, _ := strconv.ParseInt(req.ApproverID, 10, 64)
	// if err := h.proposalRepo.UpdateProposalStatus(sctx.Ctx, req.ProposalID,
	// 	domain.ProposalStatusApproved, "Approved: "+req.Comments, changedBy); err != nil {
	// 	log.Error(sctx.Ctx, "Failed to update proposal status to APPROVED", "proposalID", req.ProposalID, "error", err)
	// 	return nil, err
	// }

	// Signal workflow
	if proposal.WorkflowID != nil {
		if err := h.temporalClient.SignalWorkflow(sctx.Ctx, *proposal.WorkflowID, "", workflows.SignalApproverDecision, workflows.ApproverDecisionSignal{
			Decision:   "APPROVED",
			Comments:   req.Comments,
			ApproverID: req.ApproverID,
		}); err != nil {
			log.Error(sctx.Ctx, "Failed to signal workflow for approval", "proposalID", req.ProposalID, "error", err)
		}
	}

	return &resp.ApproverApproveResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Approver approval processed successfully",
		},
		Status: "success",
	}, nil
}

// ApproverReject rejects a proposal at the approver level
// [POL-API-021] Approver Reject
// State transition: APPROVAL_PENDING → REJECTED (BR-POL-015)
func (h *ApprovalHandler) ApproverReject(sctx *serverRoute.Context, req ApproverRejectRequest) (*resp.ApproverRejectResponse, error) {

	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		return nil, err
	}

	// Validate proposal is in APPROVAL_PENDING status
	if proposal.Status != domain.ProposalStatusApprovalPending {
		return nil, badRequest(fmt.Sprintf("Proposal must be in APPROVAL_PENDING status for rejection. Current: %s", proposal.Status))
	}

	// Record approval decision
	if err := h.proposalRepo.RecordApproval(sctx.Ctx, req.ProposalID, "REJECTED", req.Comments, req.ApproverID); err != nil {
		return nil, err
	}

	// // Persist status transition: APPROVAL_PENDING → REJECTED
	// changedBy, _ := strconv.ParseInt(req.ApproverID, 10, 64)
	// if err := h.proposalRepo.UpdateProposalStatus(sctx.Ctx, req.ProposalID,
	// 	domain.ProposalStatusRejected, "Rejected: "+req.Comments, changedBy); err != nil {
	// 	log.Error(sctx.Ctx, "Failed to update proposal status to REJECTED", "proposalID", req.ProposalID, "error", err)
	// 	return nil, err
	// }

	// Signal workflow
	if proposal.WorkflowID != nil {
		if err := h.temporalClient.SignalWorkflow(sctx.Ctx, *proposal.WorkflowID, "", workflows.SignalApproverDecision, workflows.ApproverDecisionSignal{
			Decision:   "REJECTED",
			Comments:   req.Comments,
			ApproverID: req.ApproverID,
		}); err != nil {
			log.Error(sctx.Ctx, "Failed to signal workflow for rejection", "proposalID", req.ProposalID, "error", err)
		}
	}

	return &resp.ApproverRejectResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Approver rejection processed successfully",
		},
		Status: "success",
	}, nil
}

func (h *ApprovalHandler) QCMissingDocuments(sctx *serverRoute.Context, req QCMissingDocumentsRequest,
) (*resp.QCMissingDocumentsResponse, error) {

	proposal, err := h.proposalRepo.GetProposalByID(sctx.Ctx, req.ProposalID)
	if err != nil {
		return nil, err
	}

	if proposal.Status != domain.ProposalStatusQCPending {
		return nil, fmt.Errorf("invalid status: %s", proposal.Status)
	}
	reviewerID, err := strconv.ParseInt(req.ReviewerID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid reviewer_id")
	}
	var items []resp.MissingDocumentItem
	//  Create missing document entry
	for _, d := range req.Documents {
		missingDoc := &domain.ProposalMissingDocument{
			ProposalID:   req.ProposalID,
			DocumentType: domain.DocumentType(d.DocumentType),
			Stage:        domain.MissingDocumentStage("QC_REVIEW"),
			NotedBy:      reviewerID,
		}
		if d.DocumentDescription != nil {
			missingDoc.DocumentDescription = d.DocumentDescription
		}
		// Combine reason + notes
		combinedNotes := ""
		if d.ReasonMissing != "" {
			combinedNotes = "Reason: " + d.ReasonMissing
		}
		if d.Notes != "" {
			if combinedNotes != "" {
				combinedNotes += " | "
			}
			combinedNotes += d.Notes
		}

		if combinedNotes != "" {
			missingDoc.Notes = &combinedNotes
		}
		if err := h.documentRepo.CreateMissingDocument(sctx.Ctx, missingDoc); err != nil {
			return nil, err
		}
		items = append(items, resp.MissingDocumentItem{
			MissingDocID:        missingDoc.MissingDocID,
			ProposalID:          missingDoc.ProposalID,
			DocumentType:        string(missingDoc.DocumentType),
			DocumentDescription: missingDoc.DocumentDescription,
			Stage:               string(missingDoc.Stage),
			NotedBy:             missingDoc.NotedBy,
			NotedAt:             missingDoc.NotedAt,
			Status:              string(missingDoc.Status),
			FollowUpRequired:    true,
		})

	}
	//  Record QC review
	if err := h.proposalRepo.RecordQCReview(sctx.Ctx, req.ProposalID, "MISSING_DOCUMENTS",
		req.Comments, req.ReviewerID,
	); err != nil {
		return nil, err
	}

	// Signal workflow
	if proposal.WorkflowID == nil {
		return nil, fmt.Errorf("workflow not found")
	}

	err = h.temporalClient.SignalWorkflow(
		sctx.Ctx,
		*proposal.WorkflowID,
		"",
		workflows.SignalQRDecision,
		workflows.QRDecisionSignal{
			Decision:   "MISSING_DOCUMENTS",
			Comments:   req.Comments,
			ReviewerID: req.ReviewerID,
		},
	)
	if err != nil {
		return nil, err
	}

	return &resp.QCMissingDocumentsResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "QC marked missing documents successfully",
		},
		Status:           "success",
		MissingDocuments: items,
	}, nil
}
