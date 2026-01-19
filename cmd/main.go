package main

import (
	"log"
	"moodo/internal/app"
	"moodo/internal/config"
	"moodo/internal/connections"
	"moodo/internal/routes"
	"moodo/queue"
)

//	@title			Moodo API
//	@version		1.0
//	@description	This is the API for the Moodo mood tracking application.
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	API Support
//	@contact.email	support@moodo.com

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

//	@host		localhost:8080
//	@BasePath	/api/v1

// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Type "Bearer" followed by a space and JWT token.
func main() {
	cfg := config.Load()
	app := app.New()
	// Initialize Email Client
	emailClient := connections.NewEmail(&cfg.Email)

	// Start Queue Consumer
	queueConsumer, err := queue.NewConsumer(&cfg.Kafka, emailClient)
	if err != nil {
		log.Printf("Failed to initialize queue consumer: %v", err)
	} else {
		go queueConsumer.Start()
	}
	routes.Setup(app)
	log.Fatal(app.Listen(":" + cfg.Server.Port))
}
