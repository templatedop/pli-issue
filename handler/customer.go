package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"policy-issue-service/core/port"
	resp "policy-issue-service/handler/response"
	repo "policy-issue-service/repo/postgres"

	"github.com/google/uuid"
	config "gitlab.cept.gov.in/it-2.0-common/api-config"
	apierrors "gitlab.cept.gov.in/it-2.0-common/n-api-errors"
	log "gitlab.cept.gov.in/it-2.0-common/n-api-log"
	serverHandler "gitlab.cept.gov.in/it-2.0-common/n-api-server/handler"
	serverRoute "gitlab.cept.gov.in/it-2.0-common/n-api-server/route"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
)

// CustomerHandler handles customer-related HTTP endpoints
type CustomerHandler struct {
	*serverHandler.Base
	proposalRepo   *repo.ProposalRepository
	productRepo    *repo.ProductRepository
	cfg            *config.Config
	temporalClient client.Client
}

// NewCustomerHandler creates a new CustomerHandler instance
func NewCustomerHandler(proposalRepo *repo.ProposalRepository, productRepo *repo.ProductRepository, cfg *config.Config, temporalClient client.Client) *CustomerHandler {
	base := serverHandler.New("Customers").SetPrefix("/v1").AddPrefix("/customer")
	return &CustomerHandler{Base: base, proposalRepo: proposalRepo, productRepo: productRepo, cfg: cfg, temporalClient: temporalClient}
}

// Routes returns the routes for the CustomerHandler
func (h *CustomerHandler) Routes() []serverRoute.Route {
	return []serverRoute.Route{
		serverRoute.POST("/get", h.GetCustomer).Name("Get Customer"),
		serverRoute.POST("/create", h.CreateCustomer).Name("Create Customer"),
		serverRoute.POST("/deduplication-check", h.DeduplicateCustomer).Name("Deduplication of Customer"),
		serverRoute.POST("/address", h.CustomerAddress).Name("Customer Address"),
		serverRoute.POST("/contact", h.CustomerContact).Name("Customer Contact"),
		serverRoute.POST("/employment", h.CustomerEmployment).Name("Customer Employment"),
	}
}

func HandleWorkflowError(sctx *serverRoute.Context, err error) error {

	var appErr *temporal.ApplicationError

	if errors.As(err, &appErr) {
		return apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorBadRequest,
			appErr.Error(),
			nil,
		)
	}

	return apierrors.HandleErrorWithStatusCodeAndMessage(
		apierrors.HTTPErrorServerError,
		withErrorDetail("Workflow execution failed", err),
		err,
	)
}

func (h *CustomerHandler) DeduplicateCustomer(sctx *serverRoute.Context, input DedupInput) (*resp.CustomerDedupResponse, error) {

	workflowOptions := client.StartWorkflowOptions{
		ID:                       "customer-dedup-" + uuid.NewString(),
		TaskQueue:                "customer-tq",
		WorkflowExecutionTimeout: time.Minute,
	}

	we, err := h.temporalClient.ExecuteWorkflow(
		sctx.Ctx,
		workflowOptions,
		"CustomerDeduplicationWorkflow",
		input,
	)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to start dedupe workflow: %v", err)

		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorServerError,
			withErrorDetail("Failed to start customer deduplication", err),
			err,
		)

	}

	var result resp.DedupOutput
	err = we.Get(sctx.Ctx, &result)
	if err != nil {
		return nil, HandleWorkflowError(sctx, err)
	}
	return &resp.CustomerDedupResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Customer retrieved successfully",
		},
		DedupOutput: result,
	}, nil
}

func (h *CustomerHandler) GetCustomer(sctx *serverRoute.Context,
	input CustomerGetInput) (*resp.CustomerDetailResponse, error) {

	workflowOptions := client.StartWorkflowOptions{
		ID:                       "customer-get-" + uuid.NewString(),
		TaskQueue:                "customer-tq",
		WorkflowExecutionTimeout: time.Minute,
	}

	we, err := h.temporalClient.ExecuteWorkflow(sctx.Ctx,
		workflowOptions, "CustomerGetWorkflow", input)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to start workflow: %v", err)

		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorServerError,
			withErrorDetail("Failed to start get customer workflow", err),
			err,
		)

	}
	var result resp.CustomerGetOutput
	err = we.Get(sctx.Ctx, &result)
	if err != nil {
		return nil, HandleWorkflowError(sctx, err)
	}
	return &resp.CustomerDetailResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Customer retrieved successfully",
		},
		CustomerGetOutput: result,
	}, nil
}

func (h *CustomerHandler) CreateCustomer(sctx *serverRoute.Context,
	input CustomerCreateInput) (*resp.CustomerCreateOutput, error) {

	workflowOptions := client.StartWorkflowOptions{
		ID:                       "customer-create-" + input.IdempotencyKey,
		TaskQueue:                "customer-tq",
		WorkflowExecutionTimeout: time.Minute,
	}

	we, err := h.temporalClient.ExecuteWorkflow(sctx.Ctx, workflowOptions,
		"CustomerCreateWorkflowSplit", input)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to start workflow: %v", err)
		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorServerError,
			withErrorDetail("Failed to start create customer workflow", err),
			err,
		)
	}

	// Decode into workflow output
	var wfResult resp.CustomerCreateOutput
	err = we.Get(sctx.Ctx, &wfResult)
	if err != nil {
		log.Error(sctx.Ctx, "Workflow execution failed: %v", err)
		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorServerError,
			withErrorDetail("Create customer workflow failed", err),
			err,
		)
	}

	// Build HTTP response separately
	response := resp.CustomerCreateOutput{
		CustomerID:    wfResult.CustomerID,
		Status:        wfResult.Status,
		CreatedAt:     wfResult.CreatedAt,
		DedupWarnings: wfResult.DedupWarnings,
	}

	return &response, nil
}

func (h *CustomerHandler) CustomerAddress(sctx *serverRoute.Context,
	input CustomerAddressInput) (*resp.CustomerAddressResponse, error) {
	input = normalizeCustomerAddressInput(input)

	workflowOptions := client.StartWorkflowOptions{
		ID:                       "customer-address-" + uuid.NewString(),
		TaskQueue:                "customer-tq",
		WorkflowExecutionTimeout: time.Minute,
	}
	if input.Action == "CREATE" && len(input.Address) == 0 {
		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorBadRequest,
			"At least one address must be provided",
			nil,
		)
	}
	we, err := h.temporalClient.ExecuteWorkflow(
		sctx.Ctx,
		workflowOptions,
		"CustomerAddressWorkflow",
		input,
	)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to start address workflow: %v", err)
		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorServerError,
			withErrorDetail("Failed to start address workflow", err),
			err,
		)
	}

	var result resp.CustomerAddressOutput
	err = we.Get(sctx.Ctx, &result)
	if err != nil {
		return nil, HandleWorkflowError(sctx, err)
	}

	return &resp.CustomerAddressResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Customer address processed successfully",
		},
		CustomerAddressOutput: result,
	}, nil
}

func (h *CustomerHandler) CustomerContact(sctx *serverRoute.Context,
	input CustomerContactInput) (*resp.CustomerContactResponse, error) {
	input = normalizeCustomerContactInput(input)

	workflowOptions := client.StartWorkflowOptions{
		ID:                       "customer-contact-" + uuid.NewString(),
		TaskQueue:                "customer-tq",
		WorkflowExecutionTimeout: time.Minute,
	}

	// validation
	if input.Action == "CREATE" && len(input.Contacts) == 0 {
		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorBadRequest,
			"At least one contact must be provided",
			nil,
		)
	}

	we, err := h.temporalClient.ExecuteWorkflow(sctx.Ctx,
		workflowOptions, "CustomerContactWorkflow", input)

	if err != nil {
		log.Error(sctx.Ctx, "Failed to start contact workflow: %v", err)
		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorServerError,
			withErrorDetail("Failed to start contact workflow", err),
			err,
		)
	}

	var result resp.CustomerContactOutput

	err = we.Get(sctx.Ctx, &result)
	if err != nil {
		return nil, HandleWorkflowError(sctx, err)
	}

	return &resp.CustomerContactResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Customer contact processed successfully",
		},
		CustomerContactOutput: result,
	}, nil
}

func (h *CustomerHandler) CustomerEmployment(sctx *serverRoute.Context,
	input CustomerEmploymentInput) (*resp.CustomerEmploymentResponse, error) {
	input = normalizeCustomerEmploymentInput(input)

	workflowOptions := client.StartWorkflowOptions{
		ID:                       "customer-employment-" + uuid.NewString(),
		TaskQueue:                "customer-tq",
		WorkflowExecutionTimeout: time.Minute,
	}

	// validation
	if input.Action == "CREATE" && input.Employment == nil {
		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorBadRequest,
			"employment details required for CREATE",
			nil,
		)
	}

	we, err := h.temporalClient.ExecuteWorkflow(sctx.Ctx,
		workflowOptions, "CustomerEmploymentWorkflow", input)

	if err != nil {
		log.Error(sctx.Ctx, "Failed to start employment workflow: %v", err)
		return nil, apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorServerError,
			withErrorDetail("Failed to start employment workflow", err),
			err,
		)
	}

	var result resp.EmploymentOutput

	err = we.Get(sctx.Ctx, &result)
	if err != nil {
		return nil, HandleWorkflowError(sctx, err)
	}

	return &resp.CustomerEmploymentResponse{
		StatusCodeAndMessage: port.StatusCodeAndMessage{
			StatusCode: http.StatusOK,
			Message:    "Customer employment processed successfully",
		},
		EmploymentOutput: result,
	}, nil
}

func normalizeCustomerAddressInput(input CustomerAddressInput) CustomerAddressInput {
	input.Action = inferCustomerAction(input.Action, len(input.Address) > 0)
	for i := range input.Address {
		input.Address[i].AddressType = strings.ToUpper(strings.TrimSpace(input.Address[i].AddressType))
		if input.Address[i].ChangeReason == "" {
			input.Address[i].ChangeReason = input.ChangeReason
		}
		if input.Action == "CREATE" && input.Address[i].CreatedBy == nil {
			input.Address[i].CreatedBy = input.ApprovedBy
		}
		if input.Action != "CREATE" && input.Address[i].UpdatedBy == nil {
			input.Address[i].UpdatedBy = input.ApprovedBy
		}
	}
	input.AddressType = strings.ToUpper(strings.TrimSpace(input.AddressType))
	return input
}

func normalizeCustomerContactInput(input CustomerContactInput) CustomerContactInput {
	input.Action = inferCustomerAction(input.Action, len(input.Contacts) > 0)
	input.ContactType = strings.ToUpper(strings.TrimSpace(input.ContactType))
	for i := range input.Contacts {
		input.Contacts[i].ContactType = strings.ToUpper(strings.TrimSpace(input.Contacts[i].ContactType))
		if input.Action == "CREATE" && input.Contacts[i].CreatedBy == nil {
			input.Contacts[i].CreatedBy = input.ApprovedBy
		}
		if input.Action != "CREATE" && input.Contacts[i].UpdatedBy == nil {
			input.Contacts[i].UpdatedBy = input.ApprovedBy
		}
	}
	return input
}

func normalizeCustomerEmploymentInput(input CustomerEmploymentInput) CustomerEmploymentInput {
	input.Action = inferCustomerEmploymentAction(input.Action)
	if input.Employment != nil {
		normalizeEmploymentInputFields(input.Employment)
		if input.Action == "CREATE" && input.Employment.CreatedBy == nil {
			input.Employment.CreatedBy = input.ApprovedBy
		}
		if input.Action != "CREATE" && input.Employment.UpdatedBy == nil {
			input.Employment.UpdatedBy = input.ApprovedBy
		}
		if input.Employment.EmployerAddress != nil {
			input.Employment.EmployerAddress.AddressType = strings.ToUpper(strings.TrimSpace(input.Employment.EmployerAddress.AddressType))
			if input.Action == "CREATE" && input.Employment.EmployerAddress.CreatedBy == nil {
				input.Employment.EmployerAddress.CreatedBy = input.ApprovedBy
			}
			if input.Action != "CREATE" && input.Employment.EmployerAddress.UpdatedBy == nil {
				input.Employment.EmployerAddress.UpdatedBy = input.ApprovedBy
			}
		}
	}
	return input
}

func normalizeEmploymentInputFields(input *EmploymentInput) {
	if input == nil {
		return
	}

	input.Occupation = strings.TrimSpace(input.Occupation)
	input.PAODDOCode = strings.TrimSpace(input.PAODDOCode)
	input.Organization = strings.TrimSpace(input.Organization)
	input.Designation = strings.TrimSpace(input.Designation)
	input.DateOfEntry = strings.TrimSpace(input.DateOfEntry)
	input.SuperiorDesignation = strings.TrimSpace(input.SuperiorDesignation)
	input.Qualification = strings.TrimSpace(input.Qualification)
}

func inferCustomerEmploymentAction(action string) string {
	normalized := strings.ToUpper(strings.TrimSpace(action))
	if normalized != "" {
		return normalized
	}

	// Employment is maintained as a single current record in customer core.
	// When clients omit action on edit requests, defaulting to UPDATE is safer
	// than CREATE and matches the observed API usage.
	return "UPDATE"
}

func inferCustomerAction(action string, hasPayload bool) string {
	normalized := strings.ToUpper(strings.TrimSpace(action))
	if normalized != "" {
		return normalized
	}
	if hasPayload {
		return "CREATE"
	}
	return "UPDATE"
}
