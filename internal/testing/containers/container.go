package containers

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"testing"

	"moodo/internal/infrastructure"
	"moodo/internal/pkg/utils"

	"github.com/IBM/sarama"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	openfga "github.com/openfga/go-sdk"
	"github.com/pressly/goose/v3"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	test_minio "github.com/testcontainers/testcontainers-go/modules/minio"
	test_openfga "github.com/testcontainers/testcontainers-go/modules/openfga"
	test_pg "github.com/testcontainers/testcontainers-go/modules/postgres"
	test_rs "github.com/testcontainers/testcontainers-go/modules/redis"
	test_rd "github.com/testcontainers/testcontainers-go/modules/redpanda"
	"github.com/testcontainers/testcontainers-go/wait"
)

type Container struct {
	PG       *test_pg.PostgresContainer
	Redis    *test_rs.RedisContainer
	Redpanda *test_rd.Container
	OpenFga  *test_openfga.OpenFGAContainer
	Minio    *test_minio.MinioContainer
}
type TestInfra struct {
	Redis *redis.Client
	Kafka sarama.Client
	PG    *pgxpool.Pool
	S3    *s3.Client
}

func (m *Container) Terminate(ctx context.Context) {
	m.PG.Terminate(ctx)
	m.Redis.Terminate(ctx)
	m.Redpanda.Terminate(ctx)
	m.OpenFga.Terminate(ctx)
	m.Minio.Terminate(ctx)
}

func Init(ctx context.Context, t *testing.T) Container {
	os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	fmt.Println("running redis")
	redis, err := test_rs.Run(ctx, "redis:6",
		testcontainers.WithReuseByName("testing_redis"),
	)
	if err != nil {
		panic(err)
	}
	fmt.Println("running postgres")
	pg, err := test_pg.Run(ctx,
		"postgres:16-alpine",
		test_pg.WithDatabase("test"),
		test_pg.WithUsername("postgres"),
		test_pg.WithPassword("password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2),
		),
		testcontainers.WithReuseByName("testing_postgres"),
	)

	if err != nil {
		panic(err)
	}
	Migration(ctx, pg)
	fmt.Println("running redpanda")
	redpanda, err := test_rd.Run(ctx, "docker.redpanda.com/redpandadata/redpanda:v23.1.7", test_rd.WithAutoCreateTopics(),
		testcontainers.WithReuseByName("testing_redpanda"))

	if err != nil {
		panic(err)
	}
	fmt.Println("running openfga")
	openfgaContainer, err := test_openfga.Run(context.Background(), "openfga/openfga:v1.5.0", testcontainers.WithReuseByName("testing_openfga"))

	if err != nil {
		panic(err)
	}

	minio, err := test_minio.Run(ctx, "minio/minio:RELEASE.2024-01-16T16-07-38Z", testcontainers.WithReuseByName("testing_minio"))

	if err != nil {
		panic(err)
	}
	container := Container{
		PG:       pg,
		Redis:    redis,
		Redpanda: redpanda,
		OpenFga:  openfgaContainer,
		Minio:    minio,
	}
	t.Cleanup(func() {
		container.Terminate(ctx)
	})
	return container
}

func Migration(ctx context.Context, container *test_pg.PostgresContainer) {
	host, err := container.Host(ctx)
	if err != nil {
		panic(err)
	}
	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		panic(err)
	}
	dsn := "postgres://postgres:password@" + host + ":" + port.Port() + "/test?sslmode=disable"
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if err := goose.SetDialect("postgres"); err != nil {
		panic(err)
	}

	root := utils.RootPath()
	migrationsPath := root + "/sql/migrations"
	if err := goose.Up(db, migrationsPath); err != nil {
		panic(err)
	}
}

func newMinioClient(c *test_minio.MinioContainer, endpoint string) *s3.Client {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(c.Username, c.Password, ""),
		),
		config.WithRegion("us-east-1"),
	)
	if err != nil {
		log.Fatal(err)
	}
	return s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	})
}

func NewTestMinio(ctx context.Context, c *test_minio.MinioContainer) *s3.Client {
	return newMinioClient(c, NewTestMinioEndpoint(ctx, c))
}

// NewTestMinioClientWithEndpoint creates an S3 client using an explicit endpoint URL.
// Use this to create a second client (e.g., for presigning) pointing to a different
// address for the same container.
func NewTestMinioClientWithEndpoint(c *test_minio.MinioContainer, endpoint string) *s3.Client {
	return newMinioClient(c, endpoint)
}

func NewTestMinioEndpoint(ctx context.Context, c *test_minio.MinioContainer) string {
	host, err := c.Host(ctx)
	if err != nil {
		panic(err)
	}
	port, err := c.MappedPort(ctx, "9000/tcp")
	if err != nil {
		panic(err)
	}
	return "http://" + host + ":" + port.Port()
}

// NewTestMinioEndpointAlt returns a second address for the same container using
// 127.0.0.1 instead of localhost. Used in tests to simulate the production split
// between an internal (minio:9000) and a public (localhost:9000) endpoint.
func NewTestMinioEndpointAlt(ctx context.Context, c *test_minio.MinioContainer) string {
	port, err := c.MappedPort(ctx, "9000/tcp")
	if err != nil {
		panic(err)
	}
	return "http://127.0.0.1:" + port.Port()
}

func NewTestRedis(ctx context.Context, c *test_rs.RedisContainer) *redis.Client {
	host, err := c.Host(ctx)
	if err != nil {
		panic(err)
	}
	port, err := c.MappedPort(ctx, "6379/tcp")
	if err != nil {
		panic(err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: host + ":" + port.Port(),
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		panic("redis connect failed: " + err.Error())
	}

	return rdb
}

func NewTestKafka(ctx context.Context, c *test_rd.Container) sarama.Client {
	host, err := c.KafkaSeedBroker(ctx)
	if err != nil {
		panic(err)
	}
	brokers := []string{host}
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V3_5_0_0
	cfg.Producer.Return.Successes = true
	client, err := sarama.NewClient(brokers, cfg)
	if err != nil {
		panic("kafka connect failed: " + err.Error())
	}
	return client
}

func NewTestOpenFga(ctx context.Context, c *test_openfga.OpenFGAContainer) *openfga.Configuration {
	host, err := c.Host(ctx)
	if err != nil {
		panic(err)
	}
	port, err := c.MappedPort(ctx, "8080/tcp")
	if err != nil {
		panic(err)
	}
	url := "http://" + host + ":" + port.Port()
	client, err := openfga.NewConfiguration(openfga.Configuration{
		ApiUrl: url,
	})
	if err != nil {
		panic("openfga connect failed: " + err.Error())
	}
	return client
}

func NewTestPostgres(ctx context.Context, c *test_pg.PostgresContainer) *pgxpool.Pool {
	host, _ := c.Host(ctx)
	port, _ := c.MappedPort(ctx, "5432/tcp")
	dsn := "postgres://postgres:password@" + host + ":" + port.Port() + "/test?sslmode=disable"
	db, err := infrastructure.NewPostgresWithDSN(dsn)
	if err != nil {
		panic(err)
	}
	if err := db.Ping(ctx); err != nil {
		panic("postgres connect failed: " + err.Error())
	}
	return db
}

type TestConnections struct {
	DB    *pgxpool.Pool
	Redis *redis.Client
	Kafka sarama.Client
}

func NewTestKafkaProducer(ctx context.Context, c *test_rd.Container) sarama.Client {
	host, err := c.KafkaSeedBroker(ctx)
	brokers := []string{host}
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V3_5_0_0
	cfg.Producer.Return.Successes = true
	producer, err := sarama.NewClient(brokers, cfg)
	if err != nil {
		panic("kafka producer connect failed: " + err.Error())
	}
	return producer
}

func SetupTestConnections(ctx context.Context, c Container) *TestConnections {
	return &TestConnections{
		DB:    NewTestPostgres(ctx, c.PG),
		Redis: NewTestRedis(ctx, c.Redis),
		Kafka: NewTestKafkaProducer(ctx, c.Redpanda),
	}
}

func StupConnection(ctx context.Context, t *testing.T) *TestConnections {
	container := Init(ctx, t)
	connections := SetupTestConnections(ctx, container)
	return connections
}
