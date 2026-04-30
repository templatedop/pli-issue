package handler

import (
	"database/sql"
	"fmt"
	"time"

	"policy-issue-service/core/domain"
	"policy-issue-service/core/port"
	resp "policy-issue-service/handler/response"
	repo "policy-issue-service/repo/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	serverHandler "gitlab.cept.gov.in/it-2.0-common/n-api-server/handler"
	serverRoute "gitlab.cept.gov.in/it-2.0-common/n-api-server/route"
)

// MedicalFeeHandler handles medical fee calculation and payment
type MedicalFeeHandler struct {
	*serverHandler.Base
	svc *repo.MedicalFeeRepository
}

// NewMedicalFeeHandler creates a new medical fee handler
func NewMedicalFeeHandler(svc *repo.MedicalFeeRepository) *MedicalFeeHandler {
	base := serverHandler.New("MedicalFee")
	return &MedicalFeeHandler{
		Base: base,
		svc:  svc,
	}
}

// Routes registers the medical fee routes
func (h *MedicalFeeHandler) Routes() []serverRoute.Route {
	return []serverRoute.Route{
		serverRoute.POST("/medical-fee/calculate", h.CalculateMedicalFee).Name("Calculate Medical Fee"),
		serverRoute.POST("/medical-fee/pay", h.ProcessMedicalFeePayment).Name("Process Medical Fee Payment"),
		serverRoute.GET("/medical-fee/:payment_id/status", h.GetMedicalFeePaymentStatus).Name("Get Medical Fee Payment Status"),
	}
}

// CalculateMedicalFee calculates the medical fee based on sum assured and case type
// @Summary Calculate medical fee
// @Description Calculate medical fee based on sum assured and case type
// @Tags medical-fee
// @Accept json
// @Produce json
// @Param request body CalculateMedicalFeeRequest true "Fee calculation details"
// @Success 200 {object} resp.MedicalFeeCalculationResponse
// @Failure 400 {object} port.StatusCodeAndMessage
// @Failure 500 {object} port.StatusCodeAndMessage
// @Router /medical-fee/calculate [post]
// @Security BearerAuth
// Business Rules: MA_BR_031, MA_BR_032, MA_BR_033, MA_BR_034
// Functional Requirements: FR_MA_022
func (h *MedicalFeeHandler) CalculateMedicalFee(
	sctx *serverRoute.Context,
	req CalculateMedicalFeeRequest,
) (*resp.MedicalFeeCalculationResponse, error) {

	ctx := sctx.Ctx

	feeAmount, feeBand, err := h.svc.CalculateFee(ctx, req.SumAssured, req.CaseType)
	if err != nil {
		return nil, handleError(err,
			fmt.Sprintf("Failed to calculate medical fee: %v", err))
	}

	r := &resp.MedicalFeeCalculationResponse{
		StatusCodeAndMessage: port.CreateSuccess,
		Data: resp.FeeCalculationData{
			SumAssured: req.SumAssured,
			CaseType:   req.CaseType,
			FeeAmount:  feeAmount,
			FeeBand:    feeBand,
		},
	}
	return r, nil
}

// ProcessMedicalFeePayment processes medical fee payment to doctor
// @Summary Process medical fee payment
// @Description Process payment of medical fee to doctor from POLI/RPLI fund
// @Tags medical-fee
// @Accept json
// @Produce json
// @Param request body ProcessFeePaymentRequest true "Payment details"
// @Success 200 {object} resp.FeePaymentResponse
// @Failure 400 {object} port.StatusCodeAndMessage
// @Failure 404 {object} port.StatusCodeAndMessage
// @Failure 500 {object} port.StatusCodeAndMessage
// @Router /medical-fee/pay [post]
// @Security BearerAuth
// Business Rules: MA_BR_031, MA_BR_032, MA_BR_033, MA_BR_034, MA_BR_039
// Functional Requirements: FR_MA_022
func (h *MedicalFeeHandler) ProcessMedicalFeePayment(
	sctx *serverRoute.Context,
	req ProcessFeePaymentRequest,
) (*resp.FeePaymentResponse, error) {

	ctx := sctx.Ctx

	feeAmount, feeBand, err := h.svc.CalculateFee(ctx, req.SumAssured, req.CaseType)
	if err != nil {
		return nil, handleError(err,
			fmt.Sprintf("Failed to calculate medical fee: %v", err))
	}

	accountHead := "PLI-MED-PAY"
	if req.FundSource == "RPLI" {
		accountHead = "RPLI-MED-PAY"
	}

	feeRecord := domain.MedicalFeeRecord{
		ID:            uuid.New().String(),
		AppointmentID: req.AppointmentID,
		ProposalID:    req.ProposalID,
		PolicyNumber:  sql.NullString{String: req.PolicyNumber, Valid: req.PolicyNumber != ""},
		DoctorID:      req.DoctorID,
		CaseType:      req.CaseType,
		SumAssured:    req.SumAssured,
		FeeAmount:     feeAmount,
		FeeBand:       feeBand,
		PaymentStatus: "pending",
		FundSource:    req.FundSource,
		AccountHead:   accountHead,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		CreatedBy:     req.CreatedBy,
	}

	createdRecord, err := h.svc.Create(ctx, feeRecord)
	if err != nil {
		return nil, handleError(err,
			fmt.Sprintf("Failed to create medical fee record: %v", err))
	}

	paymentRef := fmt.Sprintf("MED-FEE-%s-%s", req.FundSource, createdRecord.ID[:8])

	processedRecord, err := h.svc.ProcessPayment(ctx, createdRecord.ID, paymentRef)
	if err != nil {
		_, _ = h.svc.MarkPaymentFailed(ctx, createdRecord.ID, err.Error())
		return nil, handleError(err,
			fmt.Sprintf("Failed to process medical fee payment: %v", err))
	}

	var paymentDate *time.Time
	if processedRecord.PaymentDate.Valid {
		paymentDate = &processedRecord.PaymentDate.Time
	}

	r := &resp.FeePaymentResponse{
		StatusCodeAndMessage: port.CreateSuccess,
		Data: resp.FeePaymentData{
			PaymentID:        processedRecord.ID,
			AppointmentID:    processedRecord.AppointmentID,
			DoctorID:         processedRecord.DoctorID,
			FeeAmount:        processedRecord.FeeAmount,
			FeeBand:          processedRecord.FeeBand,
			PaymentStatus:    processedRecord.PaymentStatus,
			PaymentReference: processedRecord.PaymentReference.String,
			PaymentDate:      paymentDate,
			FundSource:       processedRecord.FundSource,
			AccountHead:      processedRecord.AccountHead,
		},
	}
	return r, nil
}

// GetMedicalFeePaymentStatus gets the payment status for a medical fee record
// @Summary Get medical fee payment status
// @Description Retrieve payment status and details for a medical fee record
// @Tags medical-fee
// @Accept json
// @Produce json
// @Param payment_id path string true "Payment ID"
// @Success 200 {object} resp.FeePaymentStatusResponse
// @Failure 404 {object} port.StatusCodeAndMessage
// @Failure 500 {object} port.StatusCodeAndMessage
// @Router /medical-fee/{payment_id}/status [get]
// @Security BearerAuth
// Business Rules: MA_BR_031, MA_BR_032, MA_BR_033, MA_BR_034
// Functional Requirements: FR_MA_022
func (h *MedicalFeeHandler) GetMedicalFeePaymentStatus(
	sctx *serverRoute.Context,
	req PaymentIDUri,
) (*resp.FeePaymentStatusResponse, error) {

	ctx := sctx.Ctx

	record, err := h.svc.FindByID(ctx, req.PaymentID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, handleError(fmt.Errorf("medical fee payment record not found"),
				"medical fee payment record not found")
		}
		return nil, handleError(err,
			fmt.Sprintf("Failed to find medical fee payment record: %v", err))
	}

	var paymentDate *time.Time
	if record.PaymentDate.Valid {
		paymentDate = &record.PaymentDate.Time
	}

	r := &resp.FeePaymentStatusResponse{
		StatusCodeAndMessage: port.FetchSuccess,
		Data: resp.FeePaymentStatusData{
			PaymentID:         record.ID,
			AppointmentID:     record.AppointmentID,
			ProposalID:        record.ProposalID,
			PolicyNumber:      record.PolicyNumber.String,
			DoctorID:          record.DoctorID,
			CaseType:          record.CaseType,
			SumAssured:        record.SumAssured,
			FeeAmount:         record.FeeAmount,
			FeeBand:           record.FeeBand,
			PaymentStatus:     record.PaymentStatus,
			PaymentDate:       paymentDate,
			PaymentReference:  record.PaymentReference.String,
			FundSource:        record.FundSource,
			AccountHead:       record.AccountHead,
			DeductedInRefund:  record.DeductedInRefund,
			RefundType:        record.RefundType.String,
			PaymentFailReason: record.PaymentFailReason.String,
		},
	}
	return r, nil
}
