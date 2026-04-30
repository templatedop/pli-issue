package bootstrap

import (
	"context"
	"errors"
	"fmt"
	handler "policy-issue-service/handler"
	repo "policy-issue-service/repo/postgres"
	"policy-issue-service/workflows"
	"policy-issue-service/workflows/activities"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	config "gitlab.cept.gov.in/it-2.0-common/api-config"
	log "gitlab.cept.gov.in/it-2.0-common/n-api-log"
	serverHandler "gitlab.cept.gov.in/it-2.0-common/n-api-server/handler"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
	"go.uber.org/fx"
)

// FxRepo module provides all repository implementations
var FxRepo = fx.Module(
	"Repomodule",
	fx.Provide(
		repo.NewQuoteRepository,
		repo.NewProductRepository,
		repo.NewProposalRepository,
		repo.NewAadhaarRepository,
		repo.NewBulkUploadRepository,
		repo.NewDoctorRepository,
		repo.NewMedicalFeeRepository,

		// ✅ MinIO client provider
		func(cfg *config.Config) (*minio.Client, error) {
			endpoint := cfg.GetString("minio.endpoint")
			accessKey := cfg.GetString("minio.access_key")
			secretKey := cfg.GetString("minio.secret_key")
			useSSL := cfg.GetBool("minio.use_ssl")

			client, err := minio.New(endpoint, &minio.Options{
				Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
				Secure: useSSL,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to initialize MinIO client: %w", err)
			}
			return client, nil
		},

		repo.NewDocumentRepository, // ✅ after minio
	),
)

// FxHandler module provides all HTTP handlers
var FxHandler = fx.Module(
	"Handlermodule",
	fx.Provide(
		fx.Annotate(
			handler.NewDoctorHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		fx.Annotate(
			handler.NewMedicalFeeHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		fx.Annotate(
			handler.NewQuoteHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		fx.Annotate(
			handler.NewProposalHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		fx.Annotate(
			handler.NewAadhaarHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		fx.Annotate(
			handler.NewApprovalHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		fx.Annotate(
			handler.NewPolicyHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		fx.Annotate(
			handler.NewLookupHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		// fx.Annotate(
		// 	handler.NewValidationHandler,
		// 	fx.As(new(serverHandler.Handler)),
		// 	fx.ResultTags(serverHandler.ServerControllersGroupTag),
		// ),
		fx.Annotate(
			handler.NewCalculationHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		fx.Annotate(
			handler.NewDocumentHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		fx.Annotate(
			handler.NewStatusHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		fx.Annotate(
			handler.NewWorkflowHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		fx.Annotate(
			handler.NewBulkUploadHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
		fx.Annotate(
			handler.NewCustomerHandler,
			fx.As(new(serverHandler.Handler)),
			fx.ResultTags(serverHandler.ServerControllersGroupTag),
		),
	),
)

// FxTemporal module provides Temporal client and worker
var FxTemporal = fx.Module(
	"Temporalmodule",
	fx.Provide(
		func(cfg *config.Config, ctx context.Context) (client.Client, error) {
			temporalHost := cfg.GetString("temporal.host")
			temporalPort := cfg.GetString("temporal.port")
			temporalNamespace := cfg.GetString("temporal.namespace")
			log.Info(ctx, "Connecting temporal at:", temporalHost+":"+temporalPort)
			return client.Dial(client.Options{
				HostPort:  temporalHost + ":" + temporalPort,
				Namespace: temporalNamespace,
			})
		},
		activities.NewProposalActivities,
		activities.NewAadhaarActivities,
		workflows.NewDoctorActivities,
		workflows.NewDoctorWorkflows,
		func(cfg *config.Config, proposalRepo *repo.ProposalRepository, c client.Client) (*activities.PMLifecycleActivities, error) {
			pmTaskQueue := cfg.GetString("temporal.pm_taskqueue")
			if pmTaskQueue == "" {
				pmTaskQueue = cfg.GetString("pm.task_queue")
			}
			if pmTaskQueue == "" {
				return nil, fmt.Errorf("temporal.pm_taskqueue or pm.task_queue must be configured for PM lifecycle signalling")
			}
			return activities.NewPMLifecycleActivities(proposalRepo, c, pmTaskQueue), nil
		},
	),

	fx.Invoke(
		func(
			c client.Client,
			proposalActivities *activities.ProposalActivities,
			aadhaarActivities *activities.AadhaarActivities,
			pmLifecycleActivities *activities.PMLifecycleActivities,
			doctorActivities *workflows.DoctorActivities,
			cfg *config.Config,
		) error {
			workerTaskQueue := cfg.GetString("temporal.taskqueue")
			if workerTaskQueue == "" {
				return fmt.Errorf("temporal.taskqueue must be configured")
			}
			w := worker.New(c, workerTaskQueue, worker.Options{})

			w.RegisterWorkflow(workflows.PolicyIssuanceWorkflow)
			w.RegisterWorkflow(workflows.InstantIssuanceWorkflow)
			w.RegisterWorkflow(workflows.PMSignalReconciliationWorkflow)
			w.RegisterWorkflow(workflows.DoctorOnboardingWorkflow)
			w.RegisterWorkflow(workflows.LicenseVerificationWorkflow)

			w.RegisterActivity(proposalActivities.ValidateProposalActivity)
			w.RegisterActivity(proposalActivities.CheckEligibilityActivity)
			// w.RegisterActivity(proposalActivities.CalculatePremiumActivity)
			w.RegisterActivity(proposalActivities.SavePremiumToProposalActivity)
			w.RegisterActivity(proposalActivities.UpdateProposalStatusActivity)
			w.RegisterActivity(proposalActivities.SendNotificationActivity)
			w.RegisterActivity(proposalActivities.RequestMedicalReviewActivity)
			w.RegisterActivity(proposalActivities.RouteToApproverActivity)
			w.RegisterActivity(proposalActivities.GeneratePolicyNumberActivity)
			w.RegisterActivity(proposalActivities.GenerateBondActivity)
			w.RegisterActivity(proposalActivities.CreatePolicyIssuanceActivity)
			w.RegisterActivity(proposalActivities.GetPolicyIssuanceActivity)
			w.RegisterActivity(proposalActivities.GetIndexingDetailsActivity)
			w.RegisterActivity(proposalActivities.UpdateBondDetailsActivity)
			w.RegisterActivity(proposalActivities.ValidateAllMissingDocsResolvedActivity)
			w.RegisterActivity(aadhaarActivities.CalculatePremiumNewActivity)
			w.RegisterActivity(aadhaarActivities.CreateAadhaarProposalActivity)
			w.RegisterActivity(aadhaarActivities.CheckInstantIssuanceEligibilityActivity)
			w.RegisterActivity(aadhaarActivities.SendPolicyBondElectronicActivity)
			w.RegisterActivity(pmLifecycleActivities.StartPMLifecycleActivity)
			w.RegisterActivity(pmLifecycleActivities.FindUnsignalledPoliciesActivity)
			w.RegisterActivity(doctorActivities.ValidateLicenseFormat)
			w.RegisterActivity(doctorActivities.VerifyLicenseWithAuthority)
			w.RegisterActivity(doctorActivities.ApproveDoctorCredentials)
			w.RegisterActivity(doctorActivities.RejectDoctorCredentials)
			w.RegisterActivity(doctorActivities.SendDoctorOnboardingNotification)
			w.RegisterActivity(doctorActivities.CheckDuplicateLicense)
			w.RegisterActivity(doctorActivities.GenerateLoginCredentials)

			if err := w.Start(); err != nil {
				return err
			}

			_ = ensurePMReconciliationSchedule(context.Background(), c, cfg)
			return nil
		},
	),
)

func ensurePMReconciliationSchedule(ctx context.Context, c client.Client, cfg *config.Config) error {
	workerTaskQueue := cfg.GetString("temporal.taskqueue")
	if workerTaskQueue == "" {
		return fmt.Errorf("temporal.taskqueue must be configured")
	}

	_, err := c.ScheduleClient().Create(ctx, client.ScheduleOptions{
		ID: "pm-signal-reconciliation-schedule",
		Spec: client.ScheduleSpec{
			CronExpressions: []string{"*/15 * * * *"},
		},
		Action: &client.ScheduleWorkflowAction{
			ID:        workflows.PMReconciliationWorkflowID,
			Workflow:  workflows.PMSignalReconciliationWorkflow,
			TaskQueue: workerTaskQueue,
			RetryPolicy: &temporal.RetryPolicy{
				MaximumAttempts: 1,
			},
		},
	})
	if err == nil {
		log.Info(ctx, "Created PM reconciliation schedule")
		return nil
	}

	var alreadyExistsErr *serviceerror.AlreadyExists
	if errors.As(err, &alreadyExistsErr) {
		log.Info(ctx, "PM reconciliation schedule already exists")
		return nil
	}

	log.Error(ctx, "Failed to ensure PM reconciliation schedule", "error", err)
	return err
}
