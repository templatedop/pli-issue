package response

import (
	"policy-issue-service/core/domain"
	"policy-issue-service/core/port"
)

// =============== Doctor Responses ===============

// DoctorResponse represents a doctor in API responses
type DoctorResponse struct {
	ID                 int64   `json:"examiner_id"`
	DoctorName         string  `json:"examiner_name"`
	LicenseNumber      string  `json:"license_number"`
	Specialization     string  `json:"specialization"`
	MedicalOfficerType string  `json:"medical_officer_type"`
	OfficerGroup       string  `json:"officer_group"`
	Location           string  `json:"location"`
	ContactNumber      string  `json:"contact_number"`
	Email              string  `json:"email"`
	Status             string  `json:"status"`
	VerifiedAt         *string `json:"verified_at,omitempty"`
	VerifiedBy         *int64  `json:"verified_by,omitempty"`
	Remarks            *string `json:"remarks,omitempty"`
	LastLoginAt        *string `json:"last_login_at,omitempty"`
	// CreatedAt          string  `json:"created_at"`
	// UpdatedAt          string  `json:"updated_at"`
	LocationID  int64  `json:"location_id"`
	TypeName    string `json:"type_name"`
	Description string `json:"description"`
}

// NewDoctorResponse converts domain model to response DTO
func NewDoctorResponse(d domain.Doctor) DoctorResponse {
	resp := DoctorResponse{
		ID:                 d.ID,
		DoctorName:         d.DoctorName,
		LicenseNumber:      d.LicenseNumber,
		Specialization:     d.Specialization,
		MedicalOfficerType: d.MedicalOfficerType,
		OfficerGroup:       d.OfficerGroup,
		Location:           d.Location,
		ContactNumber:      d.ContactNumber,
		Email:              d.Email,
		Status:             d.Status,
		// CreatedAt:          d.CreatedAt.Format("2006-01-02 15:04:05"),
		// UpdatedAt:          d.UpdatedAt.Format("2006-01-02 15:04:05"),
		TypeName:    d.TypeName,
		Description: d.Description,
	}

	if d.LocationID.Valid {
		resp.LocationID = d.LocationID.Int64
	}

	if d.VerifiedAt.Valid {
		verifiedAt := d.VerifiedAt.Time.Format("2006-01-02 15:04:05")
		resp.VerifiedAt = &verifiedAt
	}

	if d.VerifiedBy.Valid {
		resp.VerifiedBy = &d.VerifiedBy.Int64
	}

	if d.Remarks.Valid {
		resp.Remarks = &d.Remarks.String
	}

	if d.LastLoginAt.Valid {
		lastLogin := d.LastLoginAt.Time.Format("2006-01-02 15:04:05")
		resp.LastLoginAt = &lastLogin
	}

	return resp
}

// NewDoctorsResponse converts slice of domain models to response DTOs
func NewDoctorsResponse(data []domain.Doctor) []DoctorResponse {
	res := make([]DoctorResponse, 0, len(data))
	for _, d := range data {
		res = append(res, NewDoctorResponse(d))
	}
	return res
}

// DoctorCreateResponse represents the response for creating a doctor
type DoctorCreateResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      DoctorResponse `json:"data"`
}

// DoctorFetchResponse represents the response for fetching a single doctor
type DoctorFetchResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      DoctorResponse `json:"data"`
}

// DoctorsListResponse represents the response for listing doctors
type DoctorsListResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	port.MetaDataResponse     `json:",inline"`
	Data                      []DoctorResponse `json:"data"`
}

// DoctorVerifyResponse represents the response for verifying a doctor
type DoctorVerifyResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      DoctorResponse `json:"data"`
}

// DoctorLoginResponse represents the response for doctor login
type DoctorLoginResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      struct {
		Doctor      DoctorResponse `json:"doctor"`
		AccessToken string         `json:"access_token,omitempty"`
	} `json:"data"`
}

// DoctorDashboardResponse represents the response for doctor dashboard
type DoctorDashboardResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      struct {
		Doctor     DoctorResponse   `json:"doctor"`
		Statistics map[string]int64 `json:"statistics"`
	} `json:"data"`
}

// DoctorUpdateResponse represents the response for updating a doctor
type DoctorUpdateResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      DoctorResponse `json:"data"`
}

// =============== Lookup Responses ===============

// MedicalOfficerTypeResponse represents a medical officer type in responses
type MedicalOfficerTypeResponse struct {
	ExaminerTypeCode string `json:"examiner_type_code"`
	TypeName         string `json:"type_name"`
	OfficerGroup     string `json:"officer_group"`
	MaxSumAssured    int64  `json:"max_sum_assured"`
	Description      string `json:"description"`
	DisplayOrder     int    `json:"display_order"`
}

// NewMedicalOfficerTypeResponse converts domain to response
func NewMedicalOfficerTypeResponse(d domain.MedicalOfficerType) MedicalOfficerTypeResponse {
	return MedicalOfficerTypeResponse{
		ExaminerTypeCode: d.ExaminerTypeCode,
		TypeName:         d.TypeName,
		OfficerGroup:     d.OfficerGroup,
		MaxSumAssured:    d.MaxSumAssured,
		Description:      d.Description,
		DisplayOrder:     d.DisplayOrder,
	}
}

// NewMedicalOfficerTypesResponse converts slice
func NewMedicalOfficerTypesResponse(data []domain.MedicalOfficerType) []MedicalOfficerTypeResponse {
	res := make([]MedicalOfficerTypeResponse, 0, len(data))
	for _, d := range data {
		res = append(res, NewMedicalOfficerTypeResponse(d))
	}
	return res
}

// SpecializationResponse represents a specialization in responses
type SpecializationResponse struct {
	SpecializationCode string `json:"specialization_code"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	DisplayOrder       int    `json:"display_order"`
}

// NewSpecializationResponse converts domain to response
func NewSpecializationResponse(d domain.Specialization) SpecializationResponse {
	return SpecializationResponse{
		SpecializationCode: d.SpecializationCode,
		Name:               d.Name,
		Description:        d.Description,
		DisplayOrder:       d.DisplayOrder,
	}
}

// NewSpecializationsResponse converts slice
func NewSpecializationsResponse(data []domain.Specialization) []SpecializationResponse {
	res := make([]SpecializationResponse, 0, len(data))
	for _, d := range data {
		res = append(res, NewSpecializationResponse(d))
	}
	return res
}

// DiseaseHistoryChecklistResponse represents a disease checklist item
type DiseaseHistoryChecklistResponse struct {
	DiseaseCode  string `json:"disease_code"`
	DiseaseName  string `json:"disease_name"`
	Description  string `json:"description"`
	DisplayOrder int    `json:"display_order"`
}

// NewDiseaseHistoryChecklistResponse converts domain to response
func NewDiseaseHistoryChecklistResponse(d domain.DiseaseHistoryChecklist) DiseaseHistoryChecklistResponse {
	return DiseaseHistoryChecklistResponse{
		DiseaseCode:  d.DiseaseCode,
		DiseaseName:  d.DiseaseName,
		Description:  d.Description,
		DisplayOrder: d.DisplayOrder,
	}
}

// NewDiseaseHistoryChecklistsResponse converts slice
func NewDiseaseHistoryChecklistsResponse(data []domain.DiseaseHistoryChecklist) []DiseaseHistoryChecklistResponse {
	res := make([]DiseaseHistoryChecklistResponse, 0, len(data))
	for _, d := range data {
		res = append(res, NewDiseaseHistoryChecklistResponse(d))
	}
	return res
}

// DocumentTypeResponse represents a document type in responses
type DocumentTypeResponse struct {
	DocumentType string `json:"document_type"`
}

// NewDocumentTypeResponse converts domain to response
func NewDocumentTypeResponse(d domain.DocumentType) DocumentTypeResponse {
	return DocumentTypeResponse{
		DocumentType: string(d),
	}
}

// NewDocumentTypesResponse converts slice
func NewDocumentTypesResponse(data []domain.DocumentType) []DocumentTypeResponse {
	res := make([]DocumentTypeResponse, 0, len(data))
	for _, d := range data {
		res = append(res, NewDocumentTypeResponse(d))
	}
	return res
}

// FeeStructureResponse represents fee structure in responses
type FeeStructureResponse struct {
	FeeID         int64  `json:"fee_id"`
	CaseType      string `json:"case_type"`
	MinSumAssured int64  `json:"min_sum_assured"`
	MaxSumAssured *int64 `json:"max_sum_assured,omitempty"`
	FeeAmount     int    `json:"fee_amount"`
	Description   string `json:"description"`
}

// NewFeeStructureResponse converts domain to response
func NewFeeStructureResponse(d domain.FeeStructure) FeeStructureResponse {
	resp := FeeStructureResponse{
		FeeID:         d.FeeID,
		CaseType:      d.CaseType,
		MinSumAssured: d.MinSumAssured,
		FeeAmount:     d.FeeAmount,
		Description:   d.Description,
	}
	if d.MaxSumAssured.Valid {
		resp.MaxSumAssured = &d.MaxSumAssured.Int64
	}
	return resp
}

// NewFeeStructuresResponse converts slice
func NewFeeStructuresResponse(data []domain.FeeStructure) []FeeStructureResponse {
	res := make([]FeeStructureResponse, 0, len(data))
	for _, d := range data {
		res = append(res, NewFeeStructureResponse(d))
	}
	return res
}

// ExtendedHealthConditionResponse represents extended health condition
type ExtendedHealthConditionResponse struct {
	ExtendedHealthCode string `json:"extended_health_code"`
	Question           string `json:"question"`
	Description        string `json:"description"`
	DisplayOrder       int    `json:"display_order"`
}

// NewExtendedHealthConditionResponse converts domain to response
func NewExtendedHealthConditionResponse(d domain.ExtendedHealthCondition) ExtendedHealthConditionResponse {
	return ExtendedHealthConditionResponse{
		ExtendedHealthCode: d.ExtendedHealthCode,
		Question:           d.Question,
		Description:        d.Description,
		DisplayOrder:       d.DisplayOrder,
	}
}

// NewExtendedHealthConditionsResponse converts slice
func NewExtendedHealthConditionsResponse(data []domain.ExtendedHealthCondition) []ExtendedHealthConditionResponse {
	res := make([]ExtendedHealthConditionResponse, 0, len(data))
	for _, d := range data {
		res = append(res, NewExtendedHealthConditionResponse(d))
	}
	return res
}

// DoctorLocationResponse represents doctor location in responses
type DoctorLocationResponse struct {
	LocationCode string `json:"location_code"`
	City         string `json:"city"`
	State        string `json:"state"`
	PinCode      string `json:"pin_code"`
}

// NewDoctorLocationResponse converts domain to response
func NewDoctorLocationResponse(d domain.DoctorLocation) DoctorLocationResponse {
	return DoctorLocationResponse{
		LocationCode: d.LocationCode,
		City:         d.City,
		State:        d.State,
		PinCode:      d.PinCode,
	}
}

// NewDoctorLocationsResponse converts slice
func NewDoctorLocationsResponse(data []domain.DoctorLocation) []DoctorLocationResponse {
	res := make([]DoctorLocationResponse, 0, len(data))
	for _, d := range data {
		res = append(res, NewDoctorLocationResponse(d))
	}
	return res
}

// =============== Lookup List Responses ===============

// MedicalOfficerTypesListResponse for medical officer types
type MedicalOfficerTypesListResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      []MedicalOfficerTypeResponse `json:"data"`
}

// SpecializationsListResponse for specializations
type SpecializationsListResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      []SpecializationResponse `json:"data"`
}

// DiseaseHistoryChecklistListResponse for disease checklist
type DiseaseHistoryChecklistListResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      []DiseaseHistoryChecklistResponse `json:"data"`
}

// DocumentTypesListResponse for document types
type DocumentTypesListResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      []DocumentTypeResponse `json:"data"`
}

// FeeStructureListResponse for fee structure
type FeeStructureListResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      []FeeStructureResponse `json:"data"`
}

// ExtendedHealthConditionsListResponse for extended health conditions
type ExtendedHealthConditionsListResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      []ExtendedHealthConditionResponse `json:"data"`
}

// DoctorLocationsListResponse for doctor locations
type DoctorLocationsListResponse struct {
	port.StatusCodeAndMessage `json:",inline"`
	Data                      []DoctorLocationResponse `json:"data"`
}
