package config

import (
	"log"
)

func loadDBConfig() DBConfig {
	return DBConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "postgres"),
		Name:     getEnv("DB_NAME", "app_db"),
		SSLMode:  getEnv("DB_SSL_MODE", "disable"),
	}
}

func loadRedisConfig() RedisConfig {
	return RedisConfig{
		Host:     getEnv("REDIS_HOST", "localhost"),
		Port:     getEnv("REDIS_PORT", "6379"),
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       getEnvInt("REDIS_DB", 0),
	}
}

func loadJWTConfig() JWTConfig {
	return JWTConfig{
		Secret:        getEnv("JWT_SECRET", "secret"),
		AccessExpiry:  getEnvDuration("JWT_ACCESS_EXPIRY", "15m"),
		RefreshExpiry: getEnvDuration("JWT_REFRESH_EXPIRY", "168h"),
	}
}

func loadEmailConfig() EmailConfig {
	return EmailConfig{
		Host:     getEnv("EMAIL_HOST", "localhost"),
		Port:     getEnv("EMAIL_PORT", "1025"),
		Username: getEnv("EMAIL_USERNAME", ""),
		Password: getEnv("EMAIL_PASSWORD", ""),
		From:     getEnv("EMAIL_FROM", "noreply@app.com"),
	}
}

func loadKafkaConfig() KafkaConfig {
	brokers := getEnv("REDPANDA_BROKERS", "localhost:9092")
	log.Printf("Loading Kafka config with brokers: %s", brokers)
	return KafkaConfig{
		Brokers: brokers,
	}
}

func loadServerConfig() ServerConfig {
	return ServerConfig{
		Port: getEnv("SERVER_PORT", "8080"),
		Host: getEnv("SERVER_HOST", "localhost"),
	}
}

func loadRateConfig() RateConfig {
	return RateConfig{
		Requests: getEnvInt("RATE_LIMIT_REQUESTS", 100),
		Window:   getEnvDuration("RATE_LIMIT_WINDOW", "1m"),
	}
}

func loadOpenFGAConfig() OpenFGAConfig {
	return OpenFGAConfig{
		URL: getEnv("OPENFGA_URL", "http://localhost:8080"),
	}
}
