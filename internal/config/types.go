package config

import "time"

type DBConfig struct {
	Host     string      `konf:"host"`
	Port     string      `konf:"port"`
	User     string      `konf:"user"`
	Password string      `konf:"password"`
	Name     string      `konf:"name"`
	SSL      DBSSLConfig `konf:"ssl"`
}

type DBSSLConfig struct {
	Mode string `konf:"mode"`
}

type RedisConfig struct {
	Host     string `konf:"host"`
	Port     string `konf:"port"`
	Password string `konf:"password"`
	DB       int    `konf:"db"`
}

type JWTConfig struct {
	Secret  string             `konf:"secret"`
	Access  AccessTokenConfig  `konf:"access"`
	Refresh RefreshTokenConfig `konf:"refresh"`
}

type AccessTokenConfig struct {
	Expiry time.Duration `konf:"expiry"`
}

type RefreshTokenConfig struct {
	Expiry time.Duration `konf:"expiry"`
}

type EmailConfig struct {
	Host     string `konf:"host"`
	Port     string `konf:"port"`
	Username string `konf:"username"`
	Password string `konf:"password"`
	From     string `konf:"from"`
}

type KafkaConfig struct {
	Brokers string `konf:"brokers"`
}

type ServerConfig struct {
	Port string `konf:"port"`
	Host string `konf:"host"`
}

type RateConfig struct {
	Limit RateLimitConfig `konf:"limit"`
}

type RateLimitConfig struct {
	Requests int           `konf:"requests"`
	Window   time.Duration `konf:"window"`
}

type OpenFGAConfig struct {
	URL   string             `konf:"url"`
	Store OpenFGAStoreConfig `konf:"store"`
}

type OpenFGAStoreConfig struct {
	ID string `konf:"id"`
}

type LoggerConfig struct {
	Level  string          `konf:"level"`
	Format string          `konf:"format"`
	Add    LoggerAddConfig `konf:"add"`
}

type LoggerAddConfig struct {
	Source bool `konf:"source"`
}

type S3Config struct {
	Endpoint        string `konf:"endpoint"`
	PublicEndpoint  string `konf:"publicendpoint"`
	Region          string `konf:"region"`
	AccessKeyID     string `konf:"accesskey"`
	SecretAccessKey string `konf:"secretkey"`
	Bucket          string `konf:"bucket"`
}

type RazorpayConfig struct {
	KeyID     string `konf:"keyid"`
	KeySecret string `konf:"keysecret"`
}

type ShopifyConfig struct {
	StoreDomain    string `konf:"store_domain"`
	AdminAPIToken  string `konf:"admin_api_token"`
}
