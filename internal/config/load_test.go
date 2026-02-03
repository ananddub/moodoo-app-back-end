package config

import (
	"fmt"
	"log"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

func TestLoad(t *testing.T) {

	if err := godotenv.Load("../../.env"); err != nil {
		log.Printf("Could not load root .env: %v", err)
	}

	cfg := Load()
	fmt.Printf("Config Loaded: %+v\n", cfg)

	if cfg.Server.Port == "" {
		t.Error("Server port should not be empty")
	}

	if cfg.DB.Host != "localhost" {
		t.Errorf("Expected DB.Host to be localhost, got %s", cfg.DB.Host)
	}

	if cfg.JWT.Access.Expiry == 0 {
		t.Error("Expected JWT.Access.Expiry to be set")
	}

	if cfg.JWT.Access.Expiry != 15*time.Minute {
		t.Errorf("Expected JWT.Access.Expiry to be 15m, got %v", cfg.JWT.Access.Expiry)
	}
}
