package workflows

import (
	"context"
	"fmt"
	"regexp"

	log "gitlab.cept.gov.in/it-2.0-common/n-api-log"
	repo "policy-issue-service/repo/postgres"
)

// DoctorActivities contains all doctor-related activity implementations
type DoctorActivities struct {
	doctorRepo *repo.DoctorRepository
}

// NewDoctorActivities creates a new DoctorActivities instance
func NewDoctorActivities(doctorRepo *repo.DoctorRepository) *DoctorActivities {
	return &DoctorActivities{
		doctorRepo: doctorRepo,
	}
}

// =============== Activity Implementations ===============

// ValidateLicenseFormat validates license number format
// Validation Rule: VAL-002
func (da *DoctorActivities) ValidateLicenseFormat(ctx context.Context, licenseNumber string) (bool, error) {
	log.Info(ctx, "Validating license format: %s", licenseNumber)

	// License format: Must be alphanumeric, length 6-20 characters
	pattern := `^[A-Z0-9]{6,20}$`
	matched, err := regexp.MatchString(pattern, licenseNumber)
	if err != nil {
		log.Error(ctx, "License format validation error: %v", err)
		return false, err
	}

	if !matched {
		log.Info(ctx, "Invalid license format: %s", licenseNumber)
		return false, nil
	}

	log.Info(ctx, "License format valid: %s", licenseNumber)
	return true, nil
}

// VerifyLicenseWithAuthority verifies license with external authority
// Business Rule: BR-002
// NOTE: This is a mock implementation. In production, integrate with Medical Council API
func (da *DoctorActivities) VerifyLicenseWithAuthority(ctx context.Context, licenseNumber string) (LicenseVerificationResult, error) {
	log.Info(ctx, "Verifying license with authority: %s", licenseNumber)

	// Mock verification logic
	// In production, call external Medical Council API
	// For now, approve all licenses that start with 'MCI' or 'SMC'
	isValid := len(licenseNumber) >= 3 && (licenseNumber[0:3] == "MCI" || licenseNumber[0:3] == "SMC")

	result := LicenseVerificationResult{
		IsValid: isValid,
	}

	if !isValid {
		result.Reason = "License not found in Medical Council registry"
	}

	log.Info(ctx, "License verification result: %s - Valid=%v", licenseNumber, isValid)
	return result, nil
}

// ApproveDoctorCredentials approves doctor credentials
// Business Rule: BR-002
func (da *DoctorActivities) ApproveDoctorCredentials(ctx context.Context, doctorID int64) error {
	log.Info(ctx, "Approving doctor credentials: %d", doctorID)

	_, err := da.doctorRepo.VerifyDoctor(ctx, doctorID, 0, "Approved by system")
	if err != nil {
		log.Error(ctx, "Failed to approve doctor %d: %v", doctorID, err)
		return err
	}

	log.Info(ctx, "Doctor credentials approved: %d", doctorID)
	return nil
}

// RejectDoctorCredentials rejects doctor credentials
// Business Rule: BR-003
func (da *DoctorActivities) RejectDoctorCredentials(ctx context.Context, doctorID int64, reason string, verifiedBy int64) error {
	log.Info(ctx, "Rejecting doctor credentials: %d, reason: %s", doctorID, reason)

	_, err := da.doctorRepo.RejectDoctor(ctx, doctorID, reason, verifiedBy)
	if err != nil {
		log.Error(ctx, "Failed to reject doctor %d: %v", doctorID, err)
		return err
	}

	log.Info(ctx, "Doctor credentials rejected: %d", doctorID)
	return nil
}

// SendDoctorOnboardingNotification sends notification about onboarding status
// NOTE: Mock implementation. Integrate with notification service in production
func (da *DoctorActivities) SendDoctorOnboardingNotification(ctx context.Context, doctorID string, approved bool) error {
	log.Info(ctx, "Sending onboarding notification: doctorID=%s, approved=%v", doctorID, approved)

	// Mock notification
	// In production: call email/SMS service
	status := "approved"
	if !approved {
		status = "rejected"
	}

	log.Info(ctx, "Notification sent: Doctor %s has been %s", doctorID, status)
	return nil
}

// =============== Additional Helper Activities ===============

// CheckDuplicateLicense checks if license already exists
// Validation Rule: VAL-002
func (da *DoctorActivities) CheckDuplicateLicense(ctx context.Context, licenseNumber string) (bool, error) {
	log.Info(ctx, "Checking for duplicate license: %s", licenseNumber)

	_, found, err := da.doctorRepo.FindByLicenseNumber(ctx, licenseNumber)
	if err != nil {
		log.Error(ctx, "Error checking duplicate license: %v", err)
		return false, err
	}

	if found {
		log.Info(ctx, "Duplicate license found: %s", licenseNumber)
		return true, nil
	}

	log.Info(ctx, "No duplicate license: %s", licenseNumber)
	return false, nil
}

// GenerateLoginCredentials generates login credentials for doctor
// Functional Requirement: FR_MA_006
// NOTE: Mock implementation
func (da *DoctorActivities) GenerateLoginCredentials(ctx context.Context, doctorID int64, email string) (string, error) {
	log.Info(ctx, "Generating login credentials for doctor: %d", doctorID)

	// Generate login ID (use email prefix + doctor ID)
	loginID := fmt.Sprintf("DR%d", doctorID)

	// In production: generate secure password and hash it
	// For now: mock password hash
	passwordHash := "mock-bcrypt-hash"

	err := da.doctorRepo.UpdateLoginCredentials(ctx, doctorID, loginID, passwordHash)
	if err != nil {
		log.Error(ctx, "Failed to update login credentials: %v", err)
		return "", err
	}

	log.Info(ctx, "Login credentials generated: %s", loginID)
	return loginID, nil
}
