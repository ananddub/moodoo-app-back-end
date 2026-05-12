package app

import (
	"os"

	"moodo/gen/sqlc"
	"moodo/internal/config"
	auth_http "moodo/internal/features/auth/delivery/http"
	auth_repo "moodo/internal/features/auth/repository"
	auth_service "moodo/internal/features/auth/service"
	mood_http "moodo/internal/features/mood/delivery/http"
	mood_repo "moodo/internal/features/mood/repository"
	mood_service "moodo/internal/features/mood/service"
	plan_http "moodo/internal/features/plan/delivery/http"
	plan_repo "moodo/internal/features/plan/repository"
	plan_service "moodo/internal/features/plan/service"
	notifications_http "moodo/internal/features/notifications/delivery/http"
	notifications_repo "moodo/internal/features/notifications/repository"
	notifications_service "moodo/internal/features/notifications/service"
	reflections_http "moodo/internal/features/reflections/delivery/http"
	reflections_repo "moodo/internal/features/reflections/repository"
	reflections_service "moodo/internal/features/reflections/service"
	support_http "moodo/internal/features/support/delivery/http"
	support_repo "moodo/internal/features/support/repository"
	support_service "moodo/internal/features/support/service"
	resource_http "moodo/internal/features/resource/delivery/http"
	resource_repo "moodo/internal/features/resource/repository"
	resource_service "moodo/internal/features/resource/service"
	payment_http "moodo/internal/features/subscription/delivery/http"
	payment_repo "moodo/internal/features/subscription/repository"
	payment_service "moodo/internal/features/subscription/service"
	users_http "moodo/internal/features/users/delivery/http"
	users_repo "moodo/internal/features/users/repository"
	users_service "moodo/internal/features/users/service"
	workspace_http "moodo/internal/features/workspace/delivery/http"
	workspace_repo "moodo/internal/features/workspace/repository"
	workspace_service "moodo/internal/features/workspace/service"
	"moodo/internal/pkg/logger"
	"moodo/internal/pkg/shopify"
)

func NewAuthHandler(deps *Dependencies, queries *sqlc.Queries, cfg *config.Config) *auth_http.AuthHandler {
	repo := auth_repo.NewAuthRepository(queries, deps.Redis)
	service := auth_service.NewAuthService(repo, deps.Kafka, deps.Redis, cfg)
	return auth_http.NewAuthHandler(service, logger.Log)
}

func NewWorkspaceHandler(deps *Dependencies, queries *sqlc.Queries, cfg *config.Config) *workspace_http.WorkspaceHandler {
	authRepo := auth_repo.NewAuthRepository(queries, deps.Redis)
	repo := workspace_repo.NewWorkspaceRepository(queries, deps.OpenFGA)
	appURL := os.Getenv("FRONTEND_URL")
	if appURL == "" {
		appURL = "http://localhost:3000"
	}
	service := workspace_service.NewWorkspaceService(repo, authRepo, deps.Kafka, appURL)
	return workspace_http.NewWorkspaceHandler(service, logger.Log)
}

func NewMoodHandler(deps *Dependencies, queries *sqlc.Queries) *mood_http.MoodHandler {
	repo := mood_repo.NewMoodRepository(queries)
	service := mood_service.NewMoodService(repo)
	return mood_http.NewMoodHandler(service, logger.Log)
}

func NewUserHandler(deps *Dependencies, queries *sqlc.Queries) *users_http.UserHandler {
	repo := users_repo.NewUserRepository(queries)
	service := users_service.NewUserService(repo, deps.S3)
	return users_http.NewUserHandler(service, logger.Log)
}

func NewResourceHandler(deps *Dependencies, queries *sqlc.Queries) *resource_http.ResourceHandler {
	repo := resource_repo.NewResourceRepository(queries)
	wsRepo := workspace_repo.NewWorkspaceRepository(queries, deps.OpenFGA)
	service := resource_service.NewResourceService(repo, wsRepo)
	return resource_http.NewResourceHandler(service, logger.Log)
}

func NewPlanHandler(deps *Dependencies, queries *sqlc.Queries) *plan_http.PlanHandler {
	repo := plan_repo.NewPlanRepository(queries)
	service := plan_service.NewPlanService(repo)
	return plan_http.NewPlanHandler(service, logger.Log)
}

func NewPaymentHandler(deps *Dependencies, queries *sqlc.Queries, cfg *config.Config) *payment_http.PaymentHandler {
	repo := payment_repo.NewPaymentRepository(queries, deps.DB)
	shopifyClient := shopify.NewClient(cfg.Shopify.StoreDomain, cfg.Shopify.AdminAPIToken)
	service := payment_service.NewPaymentService(repo, deps.Razorpay, shopifyClient, deps.Redis)
	return payment_http.NewPaymentHandler(service, logger.Log, cfg.JWT.Secret)
}

func NewSupportHandler(deps *Dependencies, queries *sqlc.Queries) *support_http.SupportHandler {
	repo := support_repo.NewSupportRepository(queries)
	service := support_service.NewSupportService(repo, deps.S3)
	return support_http.NewSupportHandler(service, logger.Log)
}

func NewNotificationsHandler(deps *Dependencies, queries *sqlc.Queries) *notifications_http.NotificationsHandler {
	repo := notifications_repo.NewNotificationsRepository(queries)
	service := notifications_service.NewNotificationsService(repo)
	return notifications_http.NewNotificationsHandler(service, logger.Log)
}

func NewReflectionsHandler(deps *Dependencies, queries *sqlc.Queries) *reflections_http.ReflectionsHandler {
	repo := reflections_repo.NewReflectionsRepository(queries)
	service := reflections_service.NewReflectionsService(repo)
	return reflections_http.NewReflectionsHandler(service, logger.Log)
}
