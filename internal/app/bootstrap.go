package app

import (
	"context"

	"moodo/internal/config"
	"moodo/internal/infrastructure"
	"moodo/internal/pkg/logger"
	"moodo/internal/pkg/migration"
	"moodo/internal/pkg/storage"
	"moodo/job"

	"github.com/IBM/sarama"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/openfga/go-sdk/client"
	razorpay "github.com/razorpay/razorpay-go"
	"github.com/redis/go-redis/v9"
)

type Dependencies struct {
	DB          *pgxpool.Pool
	Redis       *redis.Client
	Kafka       sarama.SyncProducer
	OpenFGA     *client.OpenFgaClient
	EmailClient *infrastructure.EmailClient
	S3          *storage.S3Storage
	Razorpay    *razorpay.Client
}

func Bootstrap(ctx context.Context, cfg *config.Config) (*Dependencies, error) {

	db, err := infrastructure.NewPostgres(&cfg.DB)
	if err != nil {
		return nil, err
	}

	if err := migration.Migrate(db); err != nil {
		return nil, err
	}

	rdb := infrastructure.NewRedis(&cfg.Redis)

	kafkaProducer, err := infrastructure.NawKafka(&cfg.Kafka)
	if err != nil {
		return nil, err
	}

	openfgaClient, err := infrastructure.NewOpenFGA(ctx, &cfg.OpenFGA)
	if err != nil {
		return nil, err
	}

	emailClient := infrastructure.NewEmail(&cfg.Email)

	s3Storage, err := storage.NewS3Storage(storage.S3Config{
		Endpoint:        cfg.S3.Endpoint,
		PublicEndpoint:  cfg.S3.PublicEndpoint,
		Region:          cfg.S3.Region,
		AccessKeyID:     cfg.S3.AccessKeyID,
		SecretAccessKey: cfg.S3.SecretAccessKey,
		Bucket:          cfg.S3.Bucket,
	})
	if err != nil {
		return nil, err
	}

	if err := migration.CreateBuckets(ctx, cfg.S3, s3Storage.GetClient()); err != nil {
		logger.Log.Warn("failed to setup MinIO bucket", "error", err)
	}

	go job.SetupQueue(*cfg)

	rzpClient := infrastructure.NewRazorpay(&cfg.Razorpay)

	return &Dependencies{
		DB:          db,
		Redis:       rdb,
		Kafka:       kafkaProducer,
		EmailClient: emailClient,
		OpenFGA:     openfgaClient,
		S3:          s3Storage,
		Razorpay:    rzpClient,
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
