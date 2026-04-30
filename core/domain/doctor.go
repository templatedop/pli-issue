package domain

import (
	"database/sql"
	"time"
)

// Doctor represents a medical practitioner authorized for medical reviews
// Entity: E-001
// Business Rules: BR-001, BR-002, BR-003, BR-021, BR-022, BR-023
// Validation Rules: VAL-001 to VAL-006, VAL-017
type Doctor struct {
	ID                  int64          `json:"examiner_id" db:"examiner_id"`
	DoctorName          string         `json:"examiner_name" db:"examiner_name"`
	LicenseNumber       string         `json:"license_number" db:"license_number"`
	Specialization      string         `json:"specialization" db:"specialization"`
	MedicalOfficerType  string         `json:"medical_officer_type" db:"medical_officer_type"`
	OfficerGroup        string         `json:"officer_group" db:"officer_group"`
	Location            string         `json:"location" db:"location"`
	ContactNumber       string         `json:"contact_number" db:"contact_number"`
	Email               string         `json:"email" db:"email"`
	Status              string         `json:"status" db:"status"`
	ExaminerProfileCode sql.NullString `json:"examiner_profile_code" db:"examiner_profile_code"`
	VerifiedAt          sql.NullTime   `json:"verified_at" db:"verified_at"`
	VerifiedBy          sql.NullInt64  `json:"verified_by" db:"verified_by"`
	Remarks             sql.NullString `json:"remarks" db:"remarks"`
	LoginID             sql.NullString `json:"login_id" db:"login_id"`
	PasswordHash        sql.NullString `json:"-" db:"password_hash"`
	LastLoginAt         sql.NullTime   `json:"last_login_at" db:"last_login_at"`
	CreatedAt           time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at" db:"updated_at"`
	CreatedBy           int64          `json:"created_by" db:"created_by"`
	UpdatedBy           *int64         `json:"updated_by" db:"updated_by"`
	LocationID          sql.NullInt64  `json:"location_id" db:"location_id"`
	TypeName            string         `json:"type_name" db:"type_name"`
	Description         string         `json:"description" db:"description"`
}

// MedicalOfficerType represents the type of medical officer
// Used for determining eligibility based on Sum Assured (BR-021, BR-022, BR-023)
type MedicalOfficerType struct {
	ExaminerTypeCode string     `json:"examiner_type_code" db:"examiner_type_code"`
	TypeName         string     `json:"type_name" db:"type_name"`
	OfficerGroup     string     `json:"officer_group" db:"officer_group"`
	MaxSumAssured    int64      `json:"max_sum_assured" db:"max_sum_assured"`
	Description      string     `json:"description" db:"description"`
	DisplayOrder     int        `json:"display_order" db:"display_order"`
	IsActive         bool       `json:"is_active" db:"is_active"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        *time.Time `json:"updated_at" db:"updated_at"`
	CreatedBy        *int64     `json:"created_by" db:"created_by"`
	UpdatedBy        *int64     `json:"updated_by" db:"updated_by"`
}

// Specialization represents medical specializations
type Specialization struct {
	SpecializationCode string     `json:"specialization_code" db:"specialization_code"`
	Name               string     `json:"name" db:"name"`
	Description        string     `json:"description" db:"description"`
	DisplayOrder       int        `json:"display_order" db:"display_order"`
	IsActive           bool       `json:"is_active" db:"is_active"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt          *time.Time `json:"updated_at" db:"updated_at"`
	CreatedBy          *int64     `json:"created_by" db:"created_by"`
	UpdatedBy          *int64     `json:"updated_by" db:"updated_by"`
}

// DiseaseHistoryChecklist represents diseases to check in medical questionnaire
type DiseaseHistoryChecklist struct {
	DiseaseCode  string     `json:"disease_code" db:"disease_code"`
	DiseaseName  string     `json:"disease_name" db:"disease_name"`
	Description  string     `json:"description" db:"description"`
	DisplayOrder int        `json:"display_order" db:"display_order"`
	IsActive     bool       `json:"is_active" db:"is_active"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at" db:"updated_at"`
	CreatedBy    *int64     `json:"created_by" db:"created_by"`
	UpdatedBy    *int64     `json:"updated_by" db:"updated_by"`
}

// DocumentType represents types of medical documents
// type DocumentType struct {
// 	DocumentTypeCode string     `json:"document_type_code" db:"document_type_code"`
// 	TypeName         string     `json:"type_name" db:"type_name"`
// 	Description      string     `json:"description" db:"description"`
// 	DisplayOrder     int        `json:"display_order" db:"display_order"`
// 	IsActive         bool       `json:"is_active" db:"is_active"`
// 	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
// 	UpdatedAt    *time.Time `json:"updated_at" db:"updated_at"`
// 	CreatedBy    *int64     `json:"created_by" db:"created_by"`
// 	UpdatedBy    *int64     `json:"updated_by" db:"updated_by"`
// }

// FeeStructure represents medical fee structure based on Sum Assured
// Business Rules: BR-031, BR-032, BR-033, BR-034
type FeeStructure struct {
	FeeID         int64         `json:"fee_id" db:"fee_id"`
	CaseType      string        `json:"case_type" db:"case_type"`
	MinSumAssured int64         `json:"min_sum_assured" db:"min_sum_assured"`
	MaxSumAssured sql.NullInt64 `json:"max_sum_assured" db:"max_sum_assured"`
	FeeAmount     int           `json:"fee_amount" db:"fee_amount"`
	Description   string        `json:"description" db:"description"`
	IsActive      bool          `json:"is_active" db:"is_active"`
	CreatedAt     time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt     *time.Time    `json:"updated_at" db:"updated_at"`
	CreatedBy     *int64        `json:"created_by" db:"created_by"`
	UpdatedBy     *int64        `json:"updated_by" db:"updated_by"`
}

// ExtendedHealthCondition represents health conditions for SA >= 20 Lakhs
type ExtendedHealthCondition struct {
	ExtendedHealthCode string     `json:"extended_health_code" db:"extended_health_code"`
	Question           string     `json:"question" db:"question"`
	Description        string     `json:"description" db:"description"`
	DisplayOrder       int        `json:"display_order" db:"display_order"`
	IsActive           bool       `json:"is_active" db:"is_active"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt          *time.Time `json:"updated_at" db:"updated_at"`
	CreatedBy          *int64     `json:"created_by" db:"created_by"`
	UpdatedBy          *int64     `json:"updated_by" db:"updated_by"`
}

// DoctorLocation represents locations where doctors practice
type DoctorLocation struct {
	LocationCode string     `json:"location_code" db:"location_code"`
	City         string     `json:"city" db:"city"`
	State        string     `json:"state" db:"state"`
	PinCode      string     `json:"pin_code" db:"pin_code"`
	IsActive     bool       `json:"is_active" db:"is_active"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at" db:"updated_at"`
	CreatedBy    *int64     `json:"created_by" db:"created_by"`
	UpdatedBy    *int64     `json:"updated_by" db:"updated_by"`
}
