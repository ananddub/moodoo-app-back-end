package config

import "time"

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type JWTConfig struct {
	Secret        string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
}

type EmailConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type KafkaConfig struct {
	Brokers string
}

type ServerConfig struct {
	Port string
	Host string
}

type RateConfig struct {
	Requests int
	Window   time.Duration
}

type OpenFGAConfig struct {
	URL string
}
