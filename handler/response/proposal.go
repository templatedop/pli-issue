package response

import (
	"policy-issue-service/core/domain"
	"policy-issue-service/core/port"
	"time"
)

// ProposalIndexingResponse represents the response for Create Proposal Indexing API
// [POL-API-005]
type ProposalIndexingResponse struct {
	port.StatusCodeAndMessage
	ProposalID     int64  `json:"proposal_id"`
	ProposalNumber string `json:"proposal_number"`
	Status         string `json:"status"`
}

// ProposalDetailResponse represents the response for Get Proposal API
// [POL-API-006]
type ProposalDetailResponse struct {
	port.StatusCodeAndMessage
	ProposalID       int64   `json:"proposal_id"`
	ProposalNumber   string  `json:"proposal_number"`
	Status           string  `json:"status"`
	PolicyType       string  `json:"policy_type"`
	ProductCode      int  `json:"product_code"`
	CustomerID       *int64  `json:"customer_id,omitempty"`
	SpouseCustomerID *int64  `json:"spouse_customer_id,omitempty"`
	Channel          string  `json:"channel"`
	SumAssured       float64 `json:"sum_assured"`
	PolicyTerm       int     `json:"policy_term"`
}

// ResolveProposalResponse represents the response for Resolve Proposal Number API
// [POL-API-017]
type ResolveProposalResponse struct {
	port.StatusCodeAndMessage
	ProposalID int64 `json:"proposal_id"`
}

// FirstPremiumResponse represents the response for Record First Premium API
// [POL-API-007]
type FirstPremiumResponse struct {
	port.StatusCodeAndMessage
	Status string `json:"status"`
}

// SectionUpdateResponse represents the response for section update APIs
// [POL-API-008] [POL-API-009] [POL-API-010] [POL-API-011] [POL-API-012]
type SectionUpdateResponse struct {
	port.StatusCodeAndMessage
	Status           string                   `json:"status"`
	UpdatedAt        string                   `json:"updated_at"`
	Nominees         []NomineeResponse        `json:"nominees,omitempty"`
	ExistingPolicies []ExistingPolicyResponse `json:"existing_policies,omitempty"`
}

// StartDataEntryResponse represents the response for Start Data Entry API
type StartDataEntryResponse struct {
	port.StatusCodeAndMessage
	ProposalID     int64  `json:"proposal_id"`
	ProposalNumber string `json:"proposal_number"`
	PreviousStatus string `json:"previous_status"`
	NewStatus      string `json:"new_status"`
	AssignedTo     int64  `json:"assigned_to"`
	AssignedAt     string `json:"assigned_at"`
}

// SubmitForQCResponse represents the response for Submit for QC API
// [POL-API-013]
type SubmitForQCResponse struct {
	port.StatusCodeAndMessage
	Status     string `json:"status"`
	WorkflowID string `json:"workflow_id,omitempty"`
	RunID      string `json:"run_id,omitempty"`
}

// ProposalSummaryResponse represents the response for Get Proposal Summary API
// [POL-API-016]
type ProposalSummaryResponse struct {
	port.StatusCodeAndMessage
	ProposalID     int64  `json:"proposal_id"`
	ProposalNumber string `json:"proposal_number"`
	Status         string `json:"status"`
}

// ProposalQueueResponse represents the response for Get Proposal Queue API
// [WF-POL-003]
type ProposalQueueResponse struct {
	port.StatusCodeAndMessage
	port.MetaDataResponse
	Proposals []ProposalSummary `json:"proposals"`
}

// ProposalSummary represents a proposal in the queue
type ProposalSummary struct {
	ProposalID     int64   `json:"proposal_id"`
	ProposalNumber string  `json:"proposal_number"`
	Status         string  `json:"status"`
	CustomerName   string  `json:"customer_name"`
	ProductCode    int  `json:"product_code"`
	SumAssured     float64 `json:"sum_assured"`
	CreatedAt      string  `json:"created_at"`
}

// ProposalSectionResponse represents response for section-wise proposal data
type ProposalSectionResponse struct {
	port.StatusCodeAndMessage
	Section string      `json:"section"`
	Data    interface{} `json:"data"`
}

type ProposerResponse struct {
	ProposerID            int64   `json:"proposer_id"`
	CustomerID            int64   `json:"customer_id"`
	RelationshipToInsured string  `json:"relationship_to_insured"`
	RelationshipDetails   *string `json:"relationship_details,omitempty"`
}

// NomineeResponse hides proposal_id and timestamps
type NomineeResponse struct {
	NomineeID             int64   `json:"nominee_id"`
	Salutation            string  `json:"salutation"`
	FirstName             string  `json:"first_name"`
	MiddleName            *string `json:"middle_name,omitempty"`
	LastName              string  `json:"last_name"`
	Gender                string  `json:"gender"`
	DateOfBirth           *string `json:"date_of_birth,omitempty"`
	IsMinor               bool    `json:"is_minor"`
	Relationship          string  `json:"relationship"`
	SharePercentage       float64 `json:"share_percentage"`
	AppointeeName         *string `json:"appointee_name,omitempty"`
	AppointeeRelationship *string `json:"appointee_relationship,omitempty"`
	AppointeeDateOfBirth  *string `json:"appointee_date_of_birth,omitempty"`
	NomineeCustomerID     *int64  `json:"nominee_customer_id,omitempty"`
	AppointeeCustomerID   *int64  `json:"appointee_customer_id,omitempty"`
}

type ExistingPolicyResponse struct {
	ExistingPolicyID int64    `json:"existing_policy_id"`
	PolicyCategory   string   `json:"policy_category"`
	PolicyNumber     *string  `json:"policy_number,omitempty"`
	CompanyName      *string  `json:"company_name,omitempty"`
	SumAssured       *float64 `json:"sum_assured,omitempty"`
	Details          *string  `json:"details,omitempty"`
}

// QCReviewResponse hides timestamps and internal user IDs
type QCReviewResponse struct {
	QCReviewID  int64   `json:"qc_review_id"`
	QRDecision  *string `json:"qr_decision,omitempty"`
	QRComments  *string `json:"qr_comments,omitempty"`
	ReturnCount int     `json:"return_count"`
}

// DataEntryResponse hides data_entry_by and timestamps
type DataEntryResponse struct {
	DataEntryID               int64  `json:"data_entry_id"`
	PolicyTakenUnder          string `json:"policy_taken_under"`
	AgeProofType              string `json:"age_proof_type"`
	SubsequentPaymentMode     string `json:"subsequent_payment_mode"`
	DataEntryStatus           string `json:"data_entry_status"`
	InsuredDetailsComplete    bool   `json:"insured_details_complete"`
	NomineeDetailsComplete    bool   `json:"nominee_details_complete"`
	PolicyDetailsComplete     bool   `json:"policy_details_complete"`
	AgentDetailsComplete      bool   `json:"agent_details_complete"`
	MedicalDetailsComplete    bool   `json:"medical_details_complete"`
	DeclarationComplete       bool   `json:"declaration_complete"`
	ProposerDetailsComplete   bool   `json:"proposer_details_complete"`
	DocumentsComplete         bool   `json:"documents_complete"`
	AddressDetailsComplete    bool   `json:"address_details_complete"`
	ContactDetailsComplete    bool   `json:"contact_details_complete"`
	EmploymentDetailsComplete bool   `json:"employment_details_complete"`
}

func FetchProposerResponse(d *domain.ProposalProposer) *ProposerResponse {

	if d == nil {
		return nil
	}
	var relationship string
	if d.RelationshipToInsured != "" {
		relationship = string(d.RelationshipToInsured)
	}
	return &ProposerResponse{
		ProposerID:            d.ProposerID,
		CustomerID:            d.CustomerID,
		RelationshipToInsured: relationship,
		RelationshipDetails:   d.RelationshipDetails,
	}
}

func FetchNomineeResponse(data []domain.ProposalNominee) []NomineeResponse {
	resp := make([]NomineeResponse, 0, len(data))

	for _, n := range data {
		var dob *string
		if n.DateOfBirth != "" {
			dob = &n.DateOfBirth
		}

		resp = append(resp, NomineeResponse{
			NomineeID:             n.NomineeID,
			Salutation:            n.Salutation,
			FirstName:             n.FirstName,
			MiddleName:            n.MiddleName,
			LastName:              n.LastName,
			Gender:                n.Gender,
			DateOfBirth:           dob,
			IsMinor:               n.IsMinor,
			Relationship:          n.Relationship,
			SharePercentage:       n.SharePercentage,
			AppointeeName:         n.AppointeeName,
			AppointeeRelationship: n.AppointeeRelationship,
			AppointeeDateOfBirth:  n.AppointeeDOB,
			NomineeCustomerID:     n.NomineeCustomerID,
			AppointeeCustomerID:   n.AppointeeCustomerID,
		})
	}

	return resp
}

func FetchExistingPolicyResponse(data []domain.ProposalExistingPolicy) []ExistingPolicyResponse {
	resp := make([]ExistingPolicyResponse, 0, len(data))

	for _, item := range data {
		resp = append(resp, ExistingPolicyResponse{
			ExistingPolicyID: item.ExistingPolicyID,
			PolicyCategory:   string(item.PolicyCategory),
			PolicyNumber:     item.PolicyNumber,
			CompanyName:      item.CompanyName,
			SumAssured:       item.SumAssured,
			Details:          item.Details,
		})
	}

	return resp
}

func FetchQCReviewResponse(d *domain.ProposalQCReview) *QCReviewResponse {

	if d == nil {
		return nil
	}

	return &QCReviewResponse{
		QCReviewID:  d.ProposalQCReviewID,
		QRDecision:  d.QRDecision,
		QRComments:  d.QRComments,
		ReturnCount: d.ReturnCount,
	}
}

// Add similar mapping functions for DataEntry, Medical, etc.

func FetchDataEntryResponse(d *domain.ProposalDataEntry) *DataEntryResponse {

	if d == nil {
		return nil
	}

	policyTakenUnder := ""
	if d.PolicyTakenUnder != nil {
		policyTakenUnder = string(*d.PolicyTakenUnder)
	}

	ageProofType := ""
	if d.AgeProofType != nil {
		ageProofType = string(*d.AgeProofType)
	}

	subsequentPaymentMode := ""
	if d.SubsequentPaymentMode != nil {
		subsequentPaymentMode = string(*d.SubsequentPaymentMode)
	}

	return &DataEntryResponse{
		DataEntryID:               d.ProposalDataEntryID,
		PolicyTakenUnder:          policyTakenUnder,
		AgeProofType:              ageProofType,
		SubsequentPaymentMode:     subsequentPaymentMode,
		DataEntryStatus:           string(d.DataEntryStatus),
		InsuredDetailsComplete:    d.InsuredDetailsComplete,
		NomineeDetailsComplete:    d.NomineeDetailsComplete,
		PolicyDetailsComplete:     d.PolicyDetailsComplete,
		AgentDetailsComplete:      d.AgentDetailsComplete,
		MedicalDetailsComplete:    d.MedicalDetailsComplete,
		DeclarationComplete:       d.DeclarationComplete,
		ProposerDetailsComplete:   d.ProposerDetailsComplete,
		DocumentsComplete:         d.DocumentsComplete,
		AddressDetailsComplete:    d.AddressDetailsComplete,
		ContactDetailsComplete:    d.ContactDetailsComplete,
		EmploymentDetailsComplete: d.EmploymentDetailsComplete,
	}
}

type InsuredResponse struct {
	InsuredID          int64     `json:"insured_id"`
	Salutation         string    `json:"salutation"`
	FirstName          string    `json:"first_name"`
	MiddleName         *string   `json:"middle_name,omitempty"`
	LastName           string    `json:"last_name"`
	Gender             domain.Gender    `json:"gender"`
	DateOfBirth        time.Time `json:"date_of_birth"`
	MaritalStatus      string    `json:"marital_status"`
	Nationality        string    `json:"nationality"`
	FatherName         string    `json:"father_name"`
	HusbandName        string    `json:"husband_name"`
	AgeProofID         string    `json:"age_proof_id"`
	AgeProofType       string    `json:"age_proof_type"`
	AgeProofDocumentID string    `json:"age_proof_document_id"`
	PolicyTakenUnder   string    `json:"policy_taken_under"`
}

func FetchInsuredResponse(d *domain.ProposalInsuredOuptput) *InsuredResponse {

	if d == nil {
		return nil
	}

	maritalStatus := ""
	if d.MaritalStatus != nil {
		maritalStatus = *d.MaritalStatus
	}

	nationality := ""
	if d.Nationality != nil {
		nationality = *d.Nationality
	}

	fatherName := ""
	if d.FatherName != nil {
		fatherName = *d.FatherName
	}

	husbandName := ""
	if d.HusbandName != nil {
		husbandName = *d.HusbandName
	}

	ageProofID := ""
	if d.AgeProofID != nil {
		ageProofID = *d.AgeProofID
	}

	ageProofType := ""
	if d.AgeProofType != nil {
		ageProofType = string(*d.AgeProofType)
	}

	ageProofDocumentID := ""
	if d.AgeProofDocumentID != nil {
		ageProofDocumentID = *d.AgeProofDocumentID
	}

	policyTakenUnder := ""
	if d.PolicyTakenUnder != nil {
		policyTakenUnder = string(*d.PolicyTakenUnder)
	}

	return &InsuredResponse{
		InsuredID:          d.InsuredID,
		Salutation:         d.Salutation,
		FirstName:          d.FirstName,
		MiddleName:         d.MiddleName,
		LastName:           d.LastName,
		Gender:             d.Gender,
		DateOfBirth:        d.DateOfBirth,
		MaritalStatus:      maritalStatus,
		Nationality:        nationality,
		FatherName:         fatherName,
		HusbandName:        husbandName,
		AgeProofID:         ageProofID,
		AgeProofType:       ageProofType,
		AgeProofDocumentID: ageProofDocumentID,
		PolicyTakenUnder:   policyTakenUnder,
	}
}

type MedicalInfoResponse struct {
	InsuredIndex             int    `json:"insured_index"`
	IsSoundHealth            bool   `json:"is_sound_health"`
	DiseaseTB                bool   `json:"disease_tb"`
	DiseaseCancer            bool   `json:"disease_cancer"`
	DiseaseParalysis         bool   `json:"disease_paralysis"`
	DiseaseInsanity          bool   `json:"disease_insanity"`
	DiseaseHeartLungs        bool   `json:"disease_heart_lungs"`
	DiseaseKidney            bool   `json:"disease_kidney"`
	DiseaseBrain             bool   `json:"disease_brain"`
	DiseaseHIV               bool   `json:"disease_hiv"`
	DiseaseHepatitisB        bool   `json:"disease_hepatitis_b"`
	DiseaseEpilepsy          bool   `json:"disease_epilepsy"`
	DiseaseNervous           bool   `json:"disease_nervous"`
	DiseaseLiver             bool   `json:"disease_liver"`
	DiseaseLeprosy           bool   `json:"disease_leprosy"`
	DiseasePhysicalDeformity bool   `json:"disease_physical_deformity"`
	DiseaseOther             bool   `json:"disease_other"`
	DiseaseDetails           string `json:"disease_details"`
	FamilyHereditary         bool   `json:"family_hereditary"`
	FamilyHereditaryDetails  string `json:"family_hereditary_details"`
}

func FetchMedicalInfoResponse(data []domain.ProposalMedicalInfo) []MedicalInfoResponse {

	resp := make([]MedicalInfoResponse, 0, len(data))

	for _, m := range data {

		resp = append(resp, MedicalInfoResponse{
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
			DiseasePhysicalDeformity: m.DiseasePhysicalDeformity,
			DiseaseOther:             m.DiseaseOther,
			DiseaseDetails:           m.DiseaseDetails,
			FamilyHereditary:         m.FamilyHereditary,
			FamilyHereditaryDetails:  m.FamilyHereditaryDetails,
		})
	}

	return resp
}

type EnhancedMedicalInfoResponse struct {
	InsuredIndex              int    `json:"insured_index"`
	TestsInvestigations       bool   `json:"tests_investigations"`
	Diabetes                  bool   `json:"diabetes"`
	BloodPressure             bool   `json:"blood_pressure"`
	OncologistVisit           bool   `json:"oncologist_visit"`
	AilmentOver1Week          bool   `json:"ailment_over_1_week"`
	Thyroid                   bool   `json:"thyroid"`
	AngioplastySurgery        bool   `json:"angioplasty_surgery"`
	EyeEarNose                bool   `json:"eye_ear_nose"`
	AnaemiaBlood              bool   `json:"anaemia_blood"`
	Musculoskeletal           bool   `json:"musculoskeletal"`
	FemaleAbortionMiscarriage bool   `json:"female_abortion_miscarriage"`
	FemaleGynaecological      bool   `json:"female_gynaecological"`
	FemaleReproductive        bool   `json:"female_reproductive"`
	HabitSmokeTobacco         string `json:"habit_smoke_tobacco"`
	HabitAlcohol              string `json:"habit_alcohol"`
	HabitDrugs                string `json:"habit_drugs"`
	HabitAdverse              string `json:"habit_adverse"`
}

func FetchEnhancedMedicalInfoResponse(data []domain.ProposalEnhancedMedical) []EnhancedMedicalInfoResponse {
	resp := make([]EnhancedMedicalInfoResponse, 0, len(data))

	for _, m := range data {
		resp = append(resp, EnhancedMedicalInfoResponse{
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
			HabitSmokeTobacco:         m.HabitSmokeTobacco,
			HabitAlcohol:              m.HabitAlcohol,
			HabitDrugs:                m.HabitDrugs,
			HabitAdverse:              m.HabitAdverse,
		})
	}

	return resp
}

type ProposalMedicalResponse struct {
	ProposalID               int64   `json:"proposal_id"`
	MedicalStatus            string  `json:"medical_status,omitempty"`
	MedicalExaminerID        *int64  `json:"medical_examiner_id,omitempty"`
	MedicalExaminerName      *string `json:"medical_examiner_name,omitempty"`
	MedicalReportDocumentID  *string `json:"medical_report_document_id,omitempty"`
	CreatedBy                *int64  `json:"created_by,omitempty"`
	Remarks                  *string `json:"remarks,omitempty"`
	MedicalRejectionReason   *string `json:"medical_rejection_reason,omitempty"`
	MedicalExaminationDate   *string `json:"medical_examination_date,omitempty"`
	MedicalReexaminationDate *string `json:"medical_reexamination_date,omitempty"`
	MedicalExaminerCode      *string `json:"medical_examiner_code,omitempty"`
}

func FetchProposalMedicalResponse(data *domain.ProposalMedical) *ProposalMedicalResponse {
	if data == nil {
		return nil
	}

	var medicalStatus string
	if data.MedicalStatus != nil {
		medicalStatus = *data.MedicalStatus
	}

	var medicalExaminationDate *string
	if data.MedicalExaminationDate != nil {
		v := data.MedicalExaminationDate.Format("2006-01-02")
		medicalExaminationDate = &v
	}

	var medicalReexaminationDate *string
	if data.MedicalReexaminationDate != nil {
		v := data.MedicalReexaminationDate.Format("2006-01-02")
		medicalReexaminationDate = &v
	}

	return &ProposalMedicalResponse{
		ProposalID:               data.ProposalID,
		MedicalStatus:            medicalStatus,
		MedicalExaminerID:        data.MedicalExaminerID,
		MedicalExaminerName:      data.MedicalExaminerName,
		MedicalReportDocumentID:  data.MedicalReportDocumentID,
		CreatedBy:                data.CreatedBy,
		Remarks:                  data.Remarks,
		MedicalRejectionReason:   data.MedicalRejectionReason,
		MedicalExaminationDate:   medicalExaminationDate,
		MedicalReexaminationDate: medicalReexaminationDate,
		MedicalExaminerCode:      data.MedicalExaminerCode,
	}
}

type ProposalResponse struct {
	ProposalID              int64   `json:"proposal_id"`
	ProposalNumber          string  `json:"proposal_number"`
	InsurantName            string  `json:"insurant_name"`
	QuoteRefNumber          string  `json:"quote_ref_number"`
	CustomerID              int64   `json:"customer_id"`
	ProposerCustomerID      int64   `json:"proposer_customer_id"`
	IsProposerSameAsInsured bool    `json:"is_proposer_same_as_insured"`
	PremiumPayerType        string  `json:"premium_payer_type"`
	ProductCode             int  `json:"product_code"`
	PolicyType              string  `json:"policy_type"`
	SumAssured              float64 `json:"sum_assured"`
	PolicyTerm              int     `json:"policy_term"`
	PremiumCeasingAge       int     `json:"premium_ceasing_age"`
	PremiumPaymentFrequency string  `json:"premium_payment_frequency"`
	EntryPath               string  `json:"entry_path"`
	Channel                 string  `json:"channel"`
	Status                  string  `json:"status"`
	CurrentStage            string  `json:"current_stage"`
	BasePremium             float64 `json:"base_premium"`
	TotalPremium            float64 `json:"total_premium"`
	GSTAmount               float64 `json:"gst_amount"`
}

func FetchProposalResponse(d *domain.ProposalOutput) *ProposalResponse {

	if d == nil {
		return nil
	}

	quoteRef := ""
	if d.QuoteRefNumber != nil {
		quoteRef = *d.QuoteRefNumber
	}

	customerID := int64(0)
	if d.CustomerID != nil {
		customerID = *d.CustomerID
	}

	proposerCustomerID := int64(0)
	if d.ProposerCustomerID != nil {
		proposerCustomerID = *d.ProposerCustomerID
	}

	premiumCeasingAge := 0
	if d.PremiumCeasingAgeTerm != 0 {
		premiumCeasingAge = d.PremiumCeasingAgeTerm
	}

	return &ProposalResponse{
		ProposalID:              d.ProposalID,
		ProposalNumber:          d.ProposalNumber,
		InsurantName:            d.InsurantName,
		QuoteRefNumber:          quoteRef,
		CustomerID:              customerID,
		ProposerCustomerID:      proposerCustomerID,
		IsProposerSameAsInsured: d.IsProposerSameAsInsured,
		PremiumPayerType:        string(d.PremiumPayerType),
		ProductCode:             d.ProductCode,
		PolicyType:              string(d.PolicyType),
		SumAssured:              d.SumAssured,
		PolicyTerm:              d.PolicyTerm,
		PremiumCeasingAge:       premiumCeasingAge,
		PremiumPaymentFrequency: string(d.PremiumPaymentFrequency),
		EntryPath:               string(d.EntryPath),
		Channel:                 string(d.Channel),
		Status:                  string(d.Status),
		CurrentStage:            d.CurrentStage,
		BasePremium:             d.BasePremium,
		TotalPremium:            d.TotalPremium,
		GSTAmount:               d.GSTAmount,
	}
}

type ApprovalResponse struct {
	ApprovalID              int64   `json:"approval_id"`
	ApproverDecision        *string `json:"approver_decision,omitempty"`
	ApproverComments        *string `json:"approver_comments,omitempty"`
	ApproverRejectionReason *string `json:"approver_rejection_reason,omitempty"`
}

func FetchApprovalResponse(d *domain.ProposalApproval) *ApprovalResponse {

	if d == nil {
		return nil
	}

	return &ApprovalResponse{
		ApprovalID:              d.ProposalApprovalID,
		ApproverDecision:        d.ApproverDecision,
		ApproverComments:        d.ApproverComments,
		ApproverRejectionReason: d.ApproverRejectionReason,
	}
}

// AuditLogsResponse represents the response for audit log retrieval APIs
type AuditLogsResponse struct {
	port.StatusCodeAndMessage
	AuditLogs []AuditLog `json:"audit_logs"`
}

// AuditLog represents a single audit log entry in the response
type AuditLog struct {
	AuditID      int64   `json:"audit_id"`
	ProposalID   int64   `json:"proposal_id"`
	EntityType   string  `json:"entity_type"`
	EntityID     int64   `json:"entity_id"`
	FieldName    string  `json:"field_name"`
	OldValue     *string `json:"old_value,omitempty"`
	NewValue     *string `json:"new_value,omitempty"`
	ChangeType   string  `json:"change_type"`
	ChangedBy    int64   `json:"changed_by"`
	ChangedAt    string  `json:"changed_at"`
	ChangeReason *string `json:"change_reason,omitempty"`
	Metadata     *string `json:"metadata,omitempty"`
}
