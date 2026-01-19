package auth_handler_test

import (
	"context"
	"database/sql"
	"moodo/internal/common"
	auth_handler "moodo/internal/features/auth/handler"
	"testing"

	"embed"

	"github.com/IBM/sarama"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// MockKafkaProducer is a mock implementation of sarama.SyncProducer
type MockKafkaProducer struct {
	LastMessage *sarama.ProducerMessage
}

var (
	dbPool    *pgxpool.Pool
	redisCli  *redis.Client
	handler   *auth_handler.AuthHandler
	mockKafka *MockKafkaProducer
	app       *fiber.App
)

type Container struct {
	PG       testcontainers.Container
	Redis    testcontainers.Container
	Redpanda testcontainers.Container
}

func (m *Container) Terminate(ctx context.Context) {
	m.PG.Terminate(ctx)
	m.Redis.Terminate(ctx)
	m.Redpanda.Terminate(ctx)
}

func Init(ctx context.Context) Container {
	redis, err := testcontainers.Run(ctx, "redis:6")
	if err != nil {
		panic(err)
	}
	pg, err := testcontainers.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("test"),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
	)

	if err != nil {
		panic(err)
	}
	Migration(ctx, pg)
	redpanda, err := testcontainers.Run(ctx,
		"docker.redpanda.com/redpandadata/redpanda:v23.1.7",
	)
	return Container{
		PG:       pg,
		Redis:    redis,
		Redpanda: redpanda,
	}
}
func Migration(ctx context.Context, container testcontainers.Container) {
	// setup database
	endpoint, err := container.Endpoint(ctx, "5432/tcp")
	if err != nil {
		panic(err)
	}
	db, err := sql.Open("pgx", endpoint+"?sslmode=disable&user=user&password=password&dbname=test")

	root := common.RootPath()
	path := root + "/sql/migrations"

	goose.SetBaseFS(embed.FS{})
	if err := goose.SetDialect("postgres"); err != nil {
		panic(err)
	}

	if err := goose.Up(db, "migrations"); err != nil {
		panic(err)
	}
}

func TestSignUp(t *testing.T) {
	ctx := context.Background()
	container := Init(ctx)
	defer container.Terminate(ctx)
}
