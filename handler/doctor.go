package handler

import (
	"database/sql"
	"fmt"

	"policy-issue-service/core/domain"
	"policy-issue-service/core/port"
	resp "policy-issue-service/handler/response"
	repo "policy-issue-service/repo/postgres"
	"policy-issue-service/workflows"

	apierrors "gitlab.cept.gov.in/it-2.0-common/n-api-errors"

	// apierrors "gitlab.cept.gov.in/it-2.0-common/n-api-errors"
	log "gitlab.cept.gov.in/it-2.0-common/n-api-log"
	serverHandler "gitlab.cept.gov.in/it-2.0-common/n-api-server/handler"
	serverRoute "gitlab.cept.gov.in/it-2.0-common/n-api-server/route"
)

type DoctorHandler struct {
	*serverHandler.Base
	svc      *repo.DoctorRepository
	temporal *workflows.DoctorWorkflows
}

func NewDoctorHandler(
	svc *repo.DoctorRepository,
	temporalWorkflows *workflows.DoctorWorkflows,
) *DoctorHandler {
	base := serverHandler.New("Doctors")
	return &DoctorHandler{
		Base:     base,
		svc:      svc,
		temporal: temporalWorkflows,
	}
}

// Routes defines all routes for doctor management
func (h *DoctorHandler) Routes() []serverRoute.Route {
	return []serverRoute.Route{
		serverRoute.POST("/doctors", h.CreateDoctor).Name("Create Doctor"),
		serverRoute.PUT("/doctors/:examiner_id/verify", h.VerifyDoctor).Name("Verify Doctor"),
		serverRoute.POST("/doctors/login", h.DoctorLogin).Name("Doctor Login"), // NA
		serverRoute.GET("/doctors/dashboard", h.GetDoctorDashboard).Name("Doctor Dashboard"),
		serverRoute.GET("/doctors/eligible", h.GetEligibleDoctors).Name("Get Eligible Doctors"),
		serverRoute.GET("/doctors", h.ListDoctors).Name("List Doctors"),
		serverRoute.GET("/doctors/:examiner_id", h.GetDoctorByID).Name("Get Doctor By ID"),
		serverRoute.PUT("/doctors/:examiner_id", h.UpdateDoctor).Name("Update Doctor"),
		serverRoute.GET("/doctors_location/:location_id", h.GetDoctorByLocationID).Name("Get Doctor By Location ID"),
	}
}

// ================= COMMON ERROR HANDLER =================

func handleError(err error, message string) error {
	return apierrors.HandleErrorWithStatusCodeAndMessage(
		apierrors.HTTPErrorUnauthorized,
		message,
		err,
	)
}

// CreateDoctor creates a new doctor (onboarding)
// @Summary Create a new doctor
// @Description Onboard a new doctor for medical reviews
// @Tags doctor-management
// @Accept json
// @Produce json
// @Param request body CreateDoctorRequest true "Doctor details"
// @Success 201 {object} resp.DoctorCreateResponse
// @Failure 400 {object} port.StatusCodeAndMessage
// @Failure 500 {object} port.StatusCodeAndMessage
// @Router /doctors [post]
// @Security BearerAuth
// Business Rules: BR-001, BR-002
// Functional Requirements: FR_MA_001, FR_MA_002
// Validation Rules: VAL-001 to VAL-006
// Workflow: TW-MA-001 (Doctor Onboarding)
func (h *DoctorHandler) CreateDoctor(sctx *serverRoute.Context, req CreateDoctorRequest) (*resp.DoctorCreateResponse, error) {
	// Check if license number already exists
	_, found, err := h.svc.FindByLicenseNumber(sctx.Ctx, req.LicenseNumber)
	if err != nil {
		// log.Error(sctx.Ctx, "Error checking existing license: %v", err)
		// return nil, err
		errMsg := apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorUnauthorized,
			fmt.Sprintf("Error checking existing license: %v", err),
			fmt.Errorf("Error checking existing license: %v", err))
		return nil, errMsg
	}
	if found {
		log.Info(sctx.Ctx, "License number already exists: %s", req.LicenseNumber)
		// return nil,
		errMsg := apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorUnauthorized,
			fmt.Sprintf("license number already exists"),
			fmt.Errorf("license number already exists"))
		return nil, errMsg
		//fmt.Errorf("license number already exists")
	}

	// Determine officer group from medical officer type
	// This should ideally come from a lookup table
	officerGroup := h.determineOfficerGroup(req.MedicalOfficerType)

	doctor := domain.Doctor{
		DoctorName:         req.DoctorName,
		LicenseNumber:      req.LicenseNumber,
		Specialization:     req.Specialization,
		MedicalOfficerType: req.MedicalOfficerType,
		OfficerGroup:       officerGroup,
		Location:           req.Location,
		LocationID:         sql.NullInt64{Int64: req.LocationID, Valid: req.LocationID != 0},
		ContactNumber:      req.ContactNumber,
		Email:              req.Email,
		// ExaminerProfileCode: req.ExaminerProfileCode,
		CreatedBy: int64(req.CreatedBy),
		Remarks: sql.NullString{
			String: req.Remarks,
			Valid:  req.Remarks != "",
		},
		// UpdatedBy:          req.UpdatedBy,
	}

	result, err := h.svc.Create(sctx.Ctx, doctor)
	if err != nil {
		// log.Error(sctx.Ctx, "Failed to create doctor: %v", err)
		// return nil, err
		errMsg := apierrors.HandleErrorWithStatusCodeAndMessage(
			apierrors.HTTPErrorUnauthorized,
			fmt.Sprintf("Failed to create doctor: %v", err),
			fmt.Errorf("Failed to create doctor: %v", err))
		return nil, errMsg
	}

	// Trigger Temporal workflow for license verification (async)
	if h.temporal != nil {
		go h.temporal.StartLicenseVerificationWorkflow(sctx.Ctx, result.ID, result.LicenseNumber)
	}

	r := &resp.DoctorCreateResponse{
		StatusCodeAndMessage: port.CreateSuccess,
		Data:                 resp.NewDoctorResponse(result),
	}
	return r, nil
}

// VerifyDoctor verifies or rejects a doctor after credential check
// @Summary Verify or reject a doctor
// @Description Approve or reject a doctor's credentials
// @Tags doctor-management
// @Accept json
// @Produce json
// @Param examiner_id path string true "Doctor ID"
// @Param request body VerifyDoctorRequest true "Verification details"
// @Success 200 {object} resp.DoctorVerifyResponse
// @Failure 404 {object} port.StatusCodeAndMessage
// @Failure 500 {object} port.StatusCodeAndMessage
// @Router /doctors/{examiner_id}/verify [put]
// @Security BearerAuth
// Business Rules: BR-002, BR-003
// Functional Requirements: FR_MA_002
// Workflow: TW-MA-002 (License Verification)
func (h *DoctorHandler) VerifyDoctor(sctx *serverRoute.Context, req VerifyDoctorRequest) (*resp.DoctorVerifyResponse, error) {

	var result domain.Doctor
	var err error

	if req.Action == "APPROVE" {
		result, err = h.svc.VerifyDoctor(sctx.Ctx, int64(req.DoctorID), req.VerifiedBy, req.Remarks)
	} else {
		if req.Remarks == "" {
			return nil, handleError(
				fmt.Errorf("rejection remarks are required"),
				"rejection remarks are required",
			)
		}
		result, err = h.svc.RejectDoctor(sctx.Ctx, int64(req.DoctorID), req.Remarks, req.VerifiedBy)
	}

	if err != nil {
		return nil, handleError(err, fmt.Sprintf("Failed to verify doctor: %v", err))
	}

	r := &resp.DoctorVerifyResponse{
		StatusCodeAndMessage: port.UpdateSuccess,
		Data:                 resp.NewDoctorResponse(result),
	}
	return r, nil
}

// DoctorLogin handles doctor login
// @Summary Doctor login
// @Description Authenticate doctor and get access token
// @Tags doctor-management
// @Accept json
// @Produce json
// @Param request body DoctorLoginRequest true "Login credentials"
// @Success 200 {object} resp.DoctorLoginResponse
// @Failure 401 {object} port.StatusCodeAndMessage
// @Failure 500 {object} port.StatusCodeAndMessage
// @Router /doctors/login [post]
// Functional Requirements: FR_MA_006
func (h *DoctorHandler) DoctorLogin(sctx *serverRoute.Context, req DoctorLoginRequest) (*resp.DoctorLoginResponse, error) {

	doctor, err := h.svc.FindByLoginID(sctx.Ctx, req.LoginID)
	if err != nil {
		return nil, handleError(err, fmt.Sprintf("Failed to login doctor: %v", err))
	}

	err = h.svc.UpdateLastLogin(sctx.Ctx, doctor.ID)
	if err != nil {
		log.Error(sctx.Ctx, "Failed to update last login: %v", err)
	}

	r := &resp.DoctorLoginResponse{
		StatusCodeAndMessage: port.FetchSuccess,
	}
	r.Data.Doctor = resp.NewDoctorResponse(doctor)
	r.Data.AccessToken = "mock-jwt-token"

	return r, nil
}

// GetDoctorDashboard retrieves doctor dashboard with statistics
// @Summary Get doctor dashboard
// @Description Get doctor profile and statistics
// @Tags doctor-management
// @Produce json
// @Param examiner_id query string true "Doctor ID"
// @Success 200 {object} resp.DoctorDashboardResponse
// @Failure 404 {object} port.StatusCodeAndMessage
// @Failure 500 {object} port.StatusCodeAndMessage
// @Router /doctors/dashboard [get]
// @Security BearerAuth
// Functional Requirements: FR_MA_007
func (h *DoctorHandler) GetDoctorDashboard(sctx *serverRoute.Context, req DoctorIDUri) (*resp.DoctorDashboardResponse, error) {

	doctor, err := h.svc.FindByID(sctx.Ctx, int64(req.DoctorID))
	if err != nil {
		return nil, handleError(err, fmt.Sprintf("Failed to get doctor: %v", err))
	}

	stats, err := h.svc.GetDashboardStats(sctx.Ctx, int64(req.DoctorID))
	if err != nil {
		return nil, handleError(err, fmt.Sprintf("Failed to get dashboard stats: %v", err))
	}

	r := &resp.DoctorDashboardResponse{
		StatusCodeAndMessage: port.FetchSuccess,
	}
	r.Data.Doctor = resp.NewDoctorResponse(doctor)
	r.Data.Statistics = stats

	return r, nil
}

// GetEligibleDoctors retrieves eligible doctors based on sum assured
// @Summary Get eligible doctors
// @Description Get list of eligible doctors for appointment based on sum assured
// @Tags doctor-management
// @Produce json
// @Param sum_assured query integer true "Sum Assured amount"
// @Param location query string false "Doctor location"
// @Success 200 {object} resp.DoctorsListResponse
// @Failure 500 {object} port.StatusCodeAndMessage
// @Router /doctors/eligible [get]
// @Security BearerAuth
// Business Rules: BR-021, BR-022, BR-023
// Functional Requirements: FR_MA_003
func (h *DoctorHandler) GetEligibleDoctors(sctx *serverRoute.Context, req EligibleDoctorsParams) (*resp.DoctorsListResponse, error) {

	results, err := h.svc.ListEligible(sctx.Ctx, req.SumAssured, req.Location)
	if err != nil {
		return nil, handleError(err, fmt.Sprintf("Failed to get eligible doctors: %v", err))
	}

	r := &resp.DoctorsListResponse{
		StatusCodeAndMessage: port.ListSuccess,
		Data:                 resp.NewDoctorsResponse(results),
	}
	return r, nil
}

// ListDoctors retrieves all doctors with pagination
// @Summary List all doctors
// @Description Get paginated list of doctors
// @Tags doctor-management
// @Produce json
// @Param skip query integer false "Skip records"
// @Param limit query integer false "Limit records"
// @Param orderBy query string false "Order by field"
// @Param sortType query string false "Sort type (ASC/DESC)"
// @Param status query string false "Filter by status"
// @Success 200 {object} resp.DoctorsListResponse
// @Failure 500 {object} port.StatusCodeAndMessage
// @Router /doctors [get]
// @Security BearerAuth
// Functional Requirements: FR_MA_004
func (h *DoctorHandler) ListDoctors(sctx *serverRoute.Context, req ListDoctorsParams) (*resp.DoctorsListResponse, error) {

	results, totalCount, err := h.svc.List(sctx.Ctx, req.Skip, req.Limit, req.OrderBy, req.SortType, req.Status)
	if err != nil {
		return nil, handleError(err, fmt.Sprintf("Failed to list doctors: %v", err))
	}

	r := &resp.DoctorsListResponse{
		StatusCodeAndMessage: port.ListSuccess,
		MetaDataResponse:     port.NewMetaDataResponse(int64(totalCount), metadataPage(req.Skip, req.Limit), metadataLimit(req.Limit)),
		Data:                 resp.NewDoctorsResponse(results),
	}
	return r, nil
}

// GetDoctorByID retrieves a doctor by ID
// @Summary Get doctor by ID
// @Description Get doctor details by ID
// @Tags doctor-management
// @Produce json
// @Param examiner_id path string true "Doctor ID"
// @Success 200 {object} resp.DoctorFetchResponse
// @Failure 404 {object} port.StatusCodeAndMessage
// @Failure 500 {object} port.StatusCodeAndMessage
// @Router /doctors/{examiner_id} [get]
// @Security BearerAuth
// Functional Requirements: FR_MA_004
func (h *DoctorHandler) GetDoctorByID(sctx *serverRoute.Context, req DoctorIDUri) (*resp.DoctorFetchResponse, error) {

	result, err := h.svc.FindByID(sctx.Ctx, req.DoctorID)
	if err != nil {
		return nil, handleError(err, fmt.Sprintf("Failed to get doctor: %v", err))
	}

	r := &resp.DoctorFetchResponse{
		StatusCodeAndMessage: port.FetchSuccess,
		Data:                 resp.NewDoctorResponse(result),
	}
	return r, nil
}

func (h *DoctorHandler) GetDoctorByLocationID(sctx *serverRoute.Context, req LocationIDUri) (*resp.DoctorsListResponse, error) {

	doctors, err := h.svc.FindByLocationID(sctx.Ctx, req.LocationID)
	if err != nil {
		return nil, handleError(err, fmt.Sprintf("Failed to get doctor: %v", err))
	}

	res := &resp.DoctorsListResponse{
		StatusCodeAndMessage: port.FetchSuccess,
		Data:                 resp.NewDoctorsResponse(doctors),
	}

	return res, nil
}

// UpdateDoctor updates doctor profile fields
// @Summary Update doctor profile
// @Description Update doctor contact information and location
// @Tags doctor-management
// @Accept json
// @Produce json
// @Param examiner_id path string true "Doctor ID"
// @Param request body UpdateDoctorRequest true "Update details"
// @Success 200 {object} resp.DoctorUpdateResponse
// @Failure 404 {object} port.StatusCodeAndMessage
// @Failure 500 {object} port.StatusCodeAndMessage
// @Router /doctors/{examiner_id} [put]
// @Security BearerAuth
// Functional Requirements: FR_MA_005
func (h *DoctorHandler) UpdateDoctor(sctx *serverRoute.Context, req UpdateDoctorRequest) (*resp.DoctorUpdateResponse, error) {

	var contactNumber, email, location *string

	if req.ContactNumber != "" {
		contactNumber = &req.ContactNumber
	}
	if req.Email != "" {
		email = &req.Email
	}
	if req.Location != "" {
		location = &req.Location
	}

	result, err := h.svc.Update(sctx.Ctx, int64(req.DoctorID), contactNumber, email, location)
	if err != nil {
		return nil, handleError(err, fmt.Sprintf("Failed to update doctor: %v", err))
	}

	r := &resp.DoctorUpdateResponse{
		StatusCodeAndMessage: port.UpdateSuccess,
		Data:                 resp.NewDoctorResponse(result),
	}
	return r, nil
}

// determineOfficerGroup determines officer group from medical officer type
// Business Rules: BR-021, BR-022, BR-023
func (h *DoctorHandler) determineOfficerGroup(officerType string) string {
	// Group A: Types 1, 2, 3 (up to 5 Lakhs)
	// Group B: Types 4, 5, 6 (5-10 Lakhs)
	// Group C: Types 7, 8, 9 (above 10 Lakhs)
	switch officerType {
	case "TYPE_1", "TYPE_2", "TYPE_3":
		return "A"
	case "TYPE_4", "TYPE_5", "TYPE_6":
		return "B"
	case "TYPE_7", "TYPE_8", "TYPE_9":
		return "C"
	default:
		return "A" // default to lowest group
	}
}

func metadataPage(skip, limit uint64) int {
	if limit == 0 {
		return 1
	}
	return int(skip/limit) + 1
}

func metadataLimit(limit uint64) int {
	if limit == 0 {
		return 10
	}
	return int(limit)
}
