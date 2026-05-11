package config

import (
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/nil-go/konf"
	"github.com/nil-go/konf/provider/env"
)

type Config struct {
	DB      DBConfig      `konf:"db"`
	Redis   RedisConfig   `konf:"redis"`
	JWT     JWTConfig     `konf:"jwt"`
	Email   EmailConfig   `konf:"email"`
	Kafka   KafkaConfig   `konf:"redpanda"`
	Server  ServerConfig  `konf:"server"`
	Rate    RateConfig    `konf:"rate"`
	OpenFGA OpenFGAConfig `konf:"openfga"`
	Logger  LoggerConfig  `konf:"log"`
	S3       S3Config       `konf:"s3"`
	Razorpay RazorpayConfig `konf:"razorpay"`
	Shopify  ShopifyConfig  `konf:"shopify"`
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	} else {
		log.Printf(".env file loaded successfully")
	}

	var cfg Config
	config := konf.New(konf.WithOnStatus(func(loader konf.Loader, changed bool, err error) {
		if err != nil {
			log.Printf("Error loading config from %v: %v", loader, err)
		}
	}))

	// Load from environment variables
	// env.New() by default maps MY_VAR to my.var
	// verifying mapping behavior: defaults to splitting by _ and lowercasing.
	if err := config.Load(env.New()); err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	if err := config.Unmarshal("", &cfg); err != nil {
		log.Fatalf("Failed to unmarshal configuration: %v", err)
	}

	log.Printf("Server config loaded: Port=%s", cfg.Server.Port)
	log.Printf("Kafka config loaded: Brokers=%s", cfg.Kafka.Brokers)
	return &cfg
}

// LoadTest returns a configuration suitable for testing
func LoadTest() *Config {
	return &Config{
		Server: ServerConfig{
			Port: "4000",
			Host: "localhost",
		},
		DB: DBConfig{
			Host:     "localhost",
			Port:     "5432",
			User:     "postgres",
			Password: "password",
			Name:     "app_db", // Or test_db
			SSL:      DBSSLConfig{Mode: "disable"},
		},
		Redis: RedisConfig{
			Host: "localhost",
			Port: "6379",
			DB:   0,
		},
		JWT: JWTConfig{
			Secret: "test-secret-key",
			Access: AccessTokenConfig{
				Expiry: 15 * time.Minute,
			},
			Refresh: RefreshTokenConfig{
				Expiry: 24 * time.Hour,
			},
		},
		Rate: RateConfig{
			Limit: RateLimitConfig{
				Requests: 100,
				Window:   1 * time.Minute,
			},
		},
		Kafka: KafkaConfig{
			Brokers: "localhost:9092",
		},
		Email: EmailConfig{
			Host: "localhost",
			Port: "1025",
			From: "test@moodo.app",
		},
		OpenFGA: OpenFGAConfig{
			URL:   "http://localhost:8080",
			Store: OpenFGAStoreConfig{ID: "test-store-id"},
		},
		Logger: LoggerConfig{
			Level: "info",
		},
		S3: S3Config{
			Endpoint:        "http://localhost:9000",
			Region:          "us-east-1",
			AccessKeyID:     "minioadmin",
			SecretAccessKey: "minioadmin",
			Bucket:          "profile",
		},
		Razorpay: RazorpayConfig{
			KeyID:     "rzp_test_dummy",
			KeySecret: "test_secret_dummy",
		},
		Shopify: ShopifyConfig{
			StoreDomain:   "test-store.myshopify.com",
			AdminAPIToken: "test_token",
		},
	}
}
