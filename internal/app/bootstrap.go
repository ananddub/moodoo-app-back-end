package app

import (
	"moodo/internal/config"
	"moodo/internal/infrastructure"
	"moodo/internal/pkg/logger"
	"moodo/job"

	"github.com/IBM/sarama"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/openfga/go-sdk/client"
	"github.com/redis/go-redis/v9"
)

type Dependencies struct {
	DB          *pgxpool.Pool
	Redis       *redis.Client
	Kafka       sarama.SyncProducer
	OpenFGA     *client.OpenFgaClient
	EmailClient *infrastructure.EmailClient
}

func Bootstrap(cfg *config.Config) (*Dependencies, error) {

	db, err := infrastructure.NewPostgres(&cfg.DB)

	if err != nil {
		return nil, err
	}

	rdb := infrastructure.NewRedis(&cfg.Redis)

	kafkaProducer, err := infrastructure.NawKafka(&cfg.Kafka)
	if err != nil {
		return nil, err
	}

	openfgaClient, err := infrastructure.NewOpenFGA(&cfg.OpenFGA)

	if err != nil {
		return nil, err
	}

	emailClient := infrastructure.NewEmail(&cfg.Email)

	// Start background job for email queue processing
	go job.SetupQueue(*cfg)

	return &Dependencies{
		DB:          db,
		Redis:       rdb,
		Kafka:       kafkaProducer,
		EmailClient: emailClient,
		OpenFGA:     openfgaClient,
	}, nil
}

func (d *Dependencies) Close() {
	if d.DB != nil {
		d.DB.Close()
		logger.Log.Info("Database connection closed")
	}

	if d.Redis != nil {
		if err := d.Redis.Close(); err != nil {
			logger.Log.Error("Error closing Redis", "error", err)
		} else {
			logger.Log.Info("Redis connection closed")
		}
	}

	if d.Kafka != nil {
		if err := d.Kafka.Close(); err != nil {
			logger.Log.Error("Error closing Kafka producer", "error", err)
		} else {
			logger.Log.Info("Kafka producer closed")
		}
	}

}
