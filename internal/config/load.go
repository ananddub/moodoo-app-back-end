package config

import (
	"log"

	"github.com/joho/godotenv"
)

type Config struct {
	DB      DBConfig
	Redis   RedisConfig
	JWT     JWTConfig
	Email   EmailConfig
	Kafka   KafkaConfig
	Server  ServerConfig
	Rate    RateConfig
	OpenFGA OpenFGAConfig
}

func Load() *Config {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	} else {
		log.Printf(".env file loaded successfully")
	}

	cfg := &Config{
		DB:      loadDBConfig(),
		Redis:   loadRedisConfig(),
		JWT:     loadJWTConfig(),
		Email:   loadEmailConfig(),
		Kafka:   loadKafkaConfig(),
		Server:  loadServerConfig(),
		Rate:    loadRateConfig(),
		OpenFGA: loadOpenFGAConfig(),
	}

	log.Printf("Server config loaded: Port=%s", cfg.Server.Port)
	log.Printf("Kafka config loaded: Brokers=%s", cfg.Kafka.Brokers)
	return cfg
}
