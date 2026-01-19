package app

import (
	"context"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/jackc/pgx/v5/pgxpool"

	"moodo/gen/sqlc"
	"moodo/internal/config"
	"moodo/internal/connections"
	auth_handler "moodo/internal/features/auth/handler"
	auth_repository "moodo/internal/features/auth/repository"
	auth_service "moodo/internal/features/auth/service"
	"moodo/internal/routes"
)

func New() *fiber.App {
	// Load Config
	cfg := config.Load()

	// Initialize Connections
	// 1. Postgres
	dbPool, err := pgxpool.New(context.Background(), "postgres://"+cfg.DB.User+":"+cfg.DB.Password+"@"+cfg.DB.Host+":"+cfg.DB.Port+"/"+cfg.DB.Name+"?sslmode="+cfg.DB.SSLMode)
	if err != nil {
		log.Fatal("Unable to connect to database: ", err)
	}
	db := sqlc.New(dbPool)

	// 2. Redis
	redisClient := connections.NewRedis(&cfg.Redis)

	// 3. Kafka (Redpanda)
	kafkaProducer, err := connections.NewKafka(&cfg.Kafka)
	if err != nil {
		log.Printf("Failed to connect to Kafka: %v", err)
	}

	app := fiber.New(fiber.Config{
		AppName: "Moodo API v1.0",
	})

	// Middleware
	app.Use(cors.New())
	app.Use(logger.New())

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Moodo API is running",
		})
	})

	// Setup routes first
	routes.Setup(app)

	// Repositories
	authRepo := auth_repository.NewAuthRepository(db, redisClient)

	// Services
	authService := auth_service.NewAuthService(authRepo, kafkaProducer, redisClient, cfg)

	// Handlers
	authHandler := auth_handler.NewAuthHandler(authService)

	// Setup auth routes with dependencies
	api := app.Group("/api/v1")
	routes.SetupAuthRoutes(api, authHandler)

	return app
}
