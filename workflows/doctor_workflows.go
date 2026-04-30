package workflows

import (
	"context"
	"fmt"
	"time"

	config "gitlab.cept.gov.in/it-2.0-common/api-config"
	log "gitlab.cept.gov.in/it-2.0-common/n-api-log"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// DoctorWorkflows contains all doctor-related workflow implementations
type DoctorWorkflows struct {
	client client.Client
	cfg    *config.Config
}

// NewDoctorWorkflows creates a new DoctorWorkflows instance
func NewDoctorWorkflows(client client.Client, cfg *config.Config) *DoctorWorkflows {
	return &DoctorWorkflows{
		client: client,
		cfg:    cfg,
	}
}

// =============== Workflow Definitions ===============

// DoctorOnboardingWorkflow handles the complete doctor onboarding process
// Workflow: TW-MA-001
// Business Rules: BR-001, BR-002, BR-003
// Steps:
// 1. Validate license number format
// 2. Check for duplicate license
// 3. Create doctor record (status: PENDING_VERIFICATION)
// 4. Trigger license verification workflow
// 5. Send notification to admin
func DoctorOnboardingWorkflow(ctx workflow.Context, doctorID int64, licenseNumber string) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting doctor onboarding workflow", "doctorID", doctorID, "license", licenseNumber)

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 5 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts: 3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	// Step 1: Validate license number format (VAL-002)
	var isValidFormat bool
	err := workflow.ExecuteActivity(ctx, "ValidateLicenseFormat", licenseNumber).Get(ctx, &isValidFormat)
	if err != nil || !isValidFormat {
		logger.Error("License validation failed", "error", err)
		return err
	}

	// Step 2: Trigger license verification (external service call)
	var verificationResult LicenseVerificationResult
	err = workflow.ExecuteActivity(ctx, "VerifyLicenseWithAuthority", licenseNumber).Get(ctx, &verificationResult)
	if err != nil {
		logger.Error("License verification failed", "error", err)
		return err
	}

	// Step 3: Update doctor status based on verification
	if verificationResult.IsValid {
		err = workflow.ExecuteActivity(ctx, "ApproveDoctorCredentials", doctorID).Get(ctx, nil)
		if err != nil {
			logger.Error("Failed to approve doctor", "error", err)
			return err
		}
	} else {
		err = workflow.ExecuteActivity(ctx, "RejectDoctorCredentials", doctorID, verificationResult.Reason).Get(ctx, nil)
		if err != nil {
			logger.Error("Failed to reject doctor", "error", err)
			return err
		}
	}

	// Step 4: Send notification
	err = workflow.ExecuteActivity(ctx, "SendDoctorOnboardingNotification", doctorID, verificationResult.IsValid).Get(ctx, nil)
	if err != nil {
		logger.Warn("Notification failed (non-critical)", "error", err)
		// Don't fail workflow for notification errors
	}

	logger.Info("Doctor onboarding workflow completed", "doctorID", doctorID, "approved", verificationResult.IsValid)
	return nil
}

// LicenseVerificationWorkflow handles async license verification
// Workflow: TW-MA-002
// Business Rules: BR-002
// This can be long-running as it may involve external API calls
func LicenseVerificationWorkflow(ctx workflow.Context, doctorID int64, licenseNumber string) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting license verification workflow", "doctorID", doctorID)

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts:    5,
			BackoffCoefficient: 2.0,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	// Call external license verification service
	var result LicenseVerificationResult
	err := workflow.ExecuteActivity(ctx, "VerifyLicenseWithAuthority", licenseNumber).Get(ctx, &result)
	if err != nil {
		logger.Error("External verification failed", "error", err)
		return err
	}

	// Update doctor status based on result
	if result.IsValid {
		err = workflow.ExecuteActivity(ctx, "ApproveDoctorCredentials", doctorID).Get(ctx, nil)
	} else {
		err = workflow.ExecuteActivity(ctx, "RejectDoctorCredentials", doctorID, result.Reason).Get(ctx, nil)
	}

	if err != nil {
		logger.Error("Failed to update doctor status", "error", err)
		return err
	}

	logger.Info("License verification completed", "doctorID", doctorID, "valid", result.IsValid)
	return nil
}

// =============== Workflow Starters ===============

// StartDoctorOnboardingWorkflow starts the doctor onboarding workflow
func (dw *DoctorWorkflows) StartDoctorOnboardingWorkflow(ctx context.Context, doctorID int64, licenseNumber string) error {
	workflowOptions := client.StartWorkflowOptions{
		ID:        "doctor-onboarding-" + fmt.Sprint(doctorID),
		TaskQueue: dw.cfg.GetString("temporal.taskqueue"),
	}

	we, err := dw.client.ExecuteWorkflow(ctx, workflowOptions, DoctorOnboardingWorkflow, doctorID, licenseNumber)
	if err != nil {
		log.Error(ctx, "Failed to start doctor onboarding workflow: %v", err)
		return err
	}

	log.Info(ctx, "Started doctor onboarding workflow: WorkflowID=%s, RunID=%s", we.GetID(), we.GetRunID())
	return nil
}

// StartLicenseVerificationWorkflow starts the license verification workflow
func (dw *DoctorWorkflows) StartLicenseVerificationWorkflow(ctx context.Context, doctorID int64, licenseNumber string) error {
	workflowOptions := client.StartWorkflowOptions{
		ID:        "license-verification-" + fmt.Sprint(doctorID),
		TaskQueue: dw.cfg.GetString("temporal.taskqueue"),
	}

	we, err := dw.client.ExecuteWorkflow(ctx, workflowOptions, LicenseVerificationWorkflow, doctorID, licenseNumber)
	if err != nil {
		log.Error(ctx, "Failed to start license verification workflow: %v", err)
		return err
	}

	log.Info(ctx, "Started license verification workflow: WorkflowID=%s, RunID=%s", we.GetID(), we.GetRunID())
	return nil
}

// =============== Workflow State Types ===============

// LicenseVerificationResult represents the result of license verification
type LicenseVerificationResult struct {
	IsValid bool   `json:"is_valid"`
	Reason  string `json:"reason,omitempty"`
}
