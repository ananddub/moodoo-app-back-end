package main

import (
	"log"
	"moodo/gen/sqlc"
	"moodo/internal/app"
	"moodo/internal/common/logger"
	"moodo/internal/config"
	"moodo/internal/connections"
	auth_handler "moodo/internal/features/auth/handler"
	auth_repo "moodo/internal/features/auth/repository"
	auth_service "moodo/internal/features/auth/service"
	"moodo/internal/routes"
	queue "moodo/job"

	"github.com/gofiber/fiber/v2/middleware/cors"
)

// @title			Moodo API
// @version		1.0
// @description	This is the API for the Moodo mood tracking application.
// @termsOfService	http://swagger.io/terms/
// @contact.name	API Support
// @contact.email	support@moodo.com
// @license.name	Apache 2.0
// @license.url	http://www.apache.org/licenses/LICENSE-2.0.html
// @BasePath	/api/v1
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Type "Bearer" followed by a space and JWT token.
func main() {
	cfg := config.Load()

	// Logger
	logger.Init(logger.Config{
		Level:     cfg.Logger.Level,
		Format:    cfg.Logger.Format,
		AddSource: cfg.Logger.Add.Source,
	})

	// Connections
	db, err := connections.NewPostgres(&cfg.DB)
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	rdb := connections.NewRedis(&cfg.Redis)

	kafkaProducer, err := connections.NewKafka(&cfg.Kafka)
	if err != nil {
		log.Fatalf("Failed to create Kafka producer: %v", err)
	}

	// App Init
	app := app.New()
	app.Use(cors.New()) // Enable CORS

	// Auth Components
	queries := sqlc.New(db)
	authRepo := auth_repo.NewAuthRepository(queries, rdb)
	authService := auth_service.NewAuthService(authRepo, kafkaProducer, rdb, cfg)
	authHandler := auth_handler.NewAuthHandler(authService, logger.Log)

	// Queue Consumer
	emailClient := connections.NewEmail(&cfg.Email)
	queueConsumer, err := queue.NewConsumer(&cfg.Kafka, emailClient)
	if err != nil {
		log.Printf("Failed to initialize queue consumer: %v", err)
	} else {
		go queueConsumer.Start()
	}

	// Routes
	routes.Setup(app, cfg, authHandler)

	log.Fatal(app.Listen(":" + cfg.Server.Port))
}
