package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"moodo/internal/app"
	"moodo/internal/config"
	"moodo/internal/pkg/logger"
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

	logger.Init(logger.Config{
		Level:     cfg.Logger.Level,
		Format:    cfg.Logger.Format,
		AddSource: cfg.Logger.Add.Source,
	})

	ctx := context.Background()

	deps, err := app.Bootstrap(ctx, cfg)
	if err != nil {
		log.Fatalf("Failed to bootstrap application: %v", err)
	}
	defer deps.Close()

	server := app.New()
	app.Wire(server, deps, cfg)
	go func() {
		if err := server.Listen(":" + cfg.Server.Port); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	log.Println("Shutting down server...")
	if err := server.Shutdown(); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}
	log.Println("Server exited")
}
