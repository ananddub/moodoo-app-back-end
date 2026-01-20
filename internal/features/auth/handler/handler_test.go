package auth_handler_test

import (
	"context"
	"fmt"
	"moodo/gen/sqlc"
	container_test "moodo/internal/common/test"
	"moodo/internal/config"
	auth_dto "moodo/internal/features/auth/dto"
	auth_repository "moodo/internal/features/auth/repository"
	auth_service "moodo/internal/features/auth/service"
	"testing"

	"github.com/IBM/sarama"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

type TestSetup struct {
	Service    auth_service.AuthService
	Redis      *redis.Client
	DB         *sqlc.Queries
	Kafka      sarama.SyncProducer
	Containers container_test.Container
}

func StupConnection(ctx context.Context) *TestSetup {
	container := container_test.Init(ctx)
	connections := container_test.SetupTestConnections(ctx, container)
	repo := auth_repository.NewAuthRepository(
		sqlc.New(connections.DB),
		connections.Redis,
	)
	host, err := container.Redpanda.KafkaSeedBroker(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to get kafka seed broker: %v", err))
	}
	scfg := sarama.NewConfig()
	scfg.Version = sarama.V3_5_0_0
	scfg.Producer.Return.Successes = true
	brokers := []string{host}
	producer, err := sarama.NewSyncProducer(brokers, scfg)
	if err != nil {
		panic(fmt.Sprintf("failed to create kafka sync producer: %v", err))
	}
	cfg := config.Load()
	service := auth_service.NewAuthService(
		repo,
		producer,
		connections.Redis,
		cfg,
	)

	return &TestSetup{
		Service:    *service,
		Redis:      connections.Redis,
		DB:         sqlc.New(connections.DB),
		Kafka:      producer,
		Containers: container,
	}
}

func TestSignUp(t *testing.T) {
	ctx := context.Background()
	service := StupConnection(ctx)
	req := auth_dto.SignUpRequest{
		Email:         "test@gmail.com",
		Name:          "test",
		PreferredName: "Anand",
	}
	err := service.Service.RequestSignUp(ctx, req)
	assert.NoError(t, err)
	otpKey := fmt.Sprintf("AUTH:OTP:%s", req.Email)
	otp, err := service.Redis.Get(ctx, otpKey).Result()
	assert.NoError(t, err)
	assert.NotEmpty(t, otp)
	pendingKey := fmt.Sprintf("AUTH:PENDING:%s", req.Email)
	user, err := service.Redis.Get(ctx, pendingKey).Result()
	assert.NoError(t, err)
	assert.NotEmpty(t, user)
	host, err := service.Containers.Redpanda.KafkaSeedBroker(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to get kafka seed broker: %v", err))
	}
	brokers := []string{host}
	kafka, err := sarama.NewClient(brokers, sarama.NewConfig())
	if err != nil {
		panic("kafka connect failed: " + err.Error())
	}
	consumer, err := sarama.NewConsumerFromClient(kafka)
	if err != nil {
		panic("kafka consumer connect failed: " + err.Error())
	}
	partitionConsumer, err := consumer.ConsumePartition("otp-notifications", 0, sarama.OffsetOldest)
	if err != nil {
		panic("kafka partition consumer connect failed: " + err.Error())
	}
	msg := <-partitionConsumer.Messages()
	fmt.Println("Received message:", string(msg.Value))
	assert.NotNil(t, msg)
	partitionConsumer.Close()
	consumer.Close()
	kafka.Close()
	assert.NoError(t, err)
	t.Run("verfiy user for create", func(t *testing.T) {
		assert.NoError(t, err)
		verify_user, err := service.Service.VerifyOTP(ctx, auth_dto.VerifyRequest{
			Email: req.Email,
			OTP:   otp,
		})
		assert.NoError(t, err)
		assert.NotNil(t, verify_user)
		nuser, err := service.DB.GetUserByEmail(ctx, req.Email)
		assert.NoError(t, err)
		assert.Equal(t, req.Email, nuser.Email)
		assert.Equal(t, req.Name, nuser.Name)
		assert.Equal(t, req.PreferredName, nuser.PreferredName.String)
		resp := service.Service.RequestSignUp(ctx, req)
		assert.Error(t, resp)
		assert.NotNil(t, resp)
	})
}

func TestSignupVerifyOtp(t *testing.T) {
	ctx := context.Background()
	service := StupConnection(ctx)
	req := auth_dto.SignUpRequest{
		Email:         "test@gmail.com",
		Name:          "test",
		PreferredName: "Anand",
	}
	resp := service.Service.RequestSignUp(ctx, req)
	assert.NoError(t, resp)
	otpKey := fmt.Sprintf("AUTH:OTP:%s", req.Email)
	otp, err := service.Redis.Get(ctx, otpKey).Result()
	assert.NoError(t, err)
	assert.NotEmpty(t, otp)
	pendingKey := fmt.Sprintf("AUTH:PENDING:%s", req.Email)
	user, err := service.Redis.Get(ctx, pendingKey).Result()
	assert.NoError(t, err)
	assert.NotEmpty(t, user)
	host, err := service.Containers.Redpanda.KafkaSeedBroker(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to get kafka seed broker: %v", err))
	}
	brokers := []string{host}
	kafka, err := sarama.NewClient(brokers, sarama.NewConfig())
	if err != nil {
		panic("kafka connect failed: " + err.Error())
	}
	consumer, err := sarama.NewConsumerFromClient(kafka)
	if err != nil {
		panic("kafka consumer connect failed: " + err.Error())
	}
	partitionConsumer, err := consumer.ConsumePartition("otp-notifications", 0, sarama.OffsetOldest)
	if err != nil {
		panic("kafka partition consumer connect failed: " + err.Error())
	}
	msg := <-partitionConsumer.Messages()
	fmt.Println("Received message:", string(msg.Value))
	assert.NotNil(t, msg)
	partitionConsumer.Close()
	consumer.Close()
	kafka.Close()
	assert.NoError(t, err)
	t.Run("verify invalid otp", func(t *testing.T) {
		verify_user, err := service.Service.VerifyOTP(ctx, auth_dto.VerifyRequest{
			Email: req.Email,
			OTP:   "asdflkjasfd",
		})
		assert.Error(t, err)
		assert.Nil(t, verify_user)
		_, err = service.DB.GetUserByEmail(ctx, req.Email)
		assert.Error(t, err)
	})

	t.Run("verify valid otp", func(t *testing.T) {
		verify_user, err := service.Service.VerifyOTP(ctx, auth_dto.VerifyRequest{
			Email: req.Email,
			OTP:   otp,
		})
		assert.NoError(t, err)
		assert.NotNil(t, verify_user)
		nuser, err := service.DB.GetUserByEmail(ctx, req.Email)
		assert.NoError(t, err)
		assert.Equal(t, req.Email, nuser.Email)
		assert.Equal(t, req.Name, nuser.Name)
		assert.Equal(t, req.PreferredName, nuser.PreferredName.String)
	})
}

func CreateUser(t *testing.T, ctx context.Context, service *TestSetup, req auth_dto.SignUpRequest) {
	err := service.Service.RequestSignUp(ctx, req)
	assert.NoError(t, err)
	otpKey := fmt.Sprintf("AUTH:OTP:%s", req.Email)
	otp, err := service.Redis.Get(ctx, otpKey).Result()
	assert.NoError(t, err)
	assert.NotEmpty(t, otp)
	pendingKey := fmt.Sprintf("AUTH:PENDING:%s", req.Email)
	user, err := service.Redis.Get(ctx, pendingKey).Result()
	assert.NoError(t, err)
	assert.NotEmpty(t, user)
	host, err := service.Containers.Redpanda.KafkaSeedBroker(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to get kafka seed broker: %v", err))
	}
	brokers := []string{host}
	kafka, err := sarama.NewClient(brokers, sarama.NewConfig())
	if err != nil {
		panic("kafka connect failed: " + err.Error())
	}
	consumer, err := sarama.NewConsumerFromClient(kafka)
	if err != nil {
		panic("kafka consumer connect failed: " + err.Error())
	}
	partitionConsumer, err := consumer.ConsumePartition("otp-notifications", 0, sarama.OffsetOldest)
	if err != nil {
		panic("kafka partition consumer connect failed: " + err.Error())
	}
	msg := <-partitionConsumer.Messages()
	fmt.Println("Received message:", string(msg.Value))
	assert.NotNil(t, msg)
	partitionConsumer.Close()
	consumer.Close()
	kafka.Close()
	assert.NoError(t, err)
	verify_user, err := service.Service.VerifyOTP(ctx, auth_dto.VerifyRequest{
		Email: req.Email,
		OTP:   otp,
	})
	assert.NoError(t, err)
	assert.NotNil(t, verify_user)
	nuser, err := service.DB.GetUserByEmail(ctx, req.Email)
	assert.NoError(t, err)
	assert.Equal(t, req.Email, nuser.Email)
	assert.Equal(t, req.Name, nuser.Name)
	assert.Equal(t, req.PreferredName, nuser.PreferredName.String)
	err = service.Redis.Del(ctx, otpKey).Err()
	err = service.Redis.Del(ctx, pendingKey).Err()
	assert.NoError(t, err)
}

func TestSign(t *testing.T) {
	ctx := context.Background()
	service := StupConnection(ctx)
	req := auth_dto.SignUpRequest{
		Email:         "test_user@gmail",
		Name:          "test",
		PreferredName: "Anand",
	}
	CreateUser(t, ctx, service, req)
	res := service.Service.RequestSignIn(ctx, auth_dto.SignInRequest{
		Email: req.Email,
	})
	assert.NoError(t, res)
	otpKey := fmt.Sprintf("AUTH:OTP:%s", req.Email)
	otp, err := service.Redis.Get(ctx, otpKey).Result()
	assert.NoError(t, err)
	assert.NotEmpty(t, otp)
	host, err := service.Containers.Redpanda.KafkaSeedBroker(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to get kafka seed broker: %v", err))
	}
	brokers := []string{host}
	kafka, err := sarama.NewClient(brokers, sarama.NewConfig())
	if err != nil {
		panic("kafka connect failed: " + err.Error())
	}
	consumer, err := sarama.NewConsumerFromClient(kafka)
	if err != nil {
		panic("kafka consumer connect failed: " + err.Error())
	}
	partitionConsumer, err := consumer.ConsumePartition("otp-notifications", 0, sarama.OffsetOldest)
	if err != nil {
		panic("kafka partition consumer connect failed: " + err.Error())
	}
	msg := <-partitionConsumer.Messages()
	fmt.Println("Received message:", string(msg.Value))
	assert.NotNil(t, msg)
	partitionConsumer.Close()
	consumer.Close()
	kafka.Close()
	t.Run("verfy email otp", func(t *testing.T) {
		verify_user, err := service.Service.VerifyOTP(ctx, auth_dto.VerifyRequest{
			Email: req.Email,
			OTP:   otp,
		})
		assert.NoError(t, err)
		assert.NotNil(t, verify_user)
	})
}

func TestSignInVerifyOtp(t *testing.T) {
	ctx := context.Background()
	service := StupConnection(ctx)
	req := auth_dto.SignUpRequest{
		Email:         "test_user@gmail",
		Name:          "test",
		PreferredName: "Anand",
	}
	CreateUser(t, ctx, service, req)
	res := service.Service.RequestSignIn(ctx, auth_dto.SignInRequest{
		Email: req.Email,
	})
	assert.NoError(t, res)
	otpKey := fmt.Sprintf("AUTH:OTP:%s", req.Email)
	otp, err := service.Redis.Get(ctx, otpKey).Result()
	assert.NoError(t, err)
	assert.NotEmpty(t, otp)
	host, err := service.Containers.Redpanda.KafkaSeedBroker(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to get kafka seed broker: %v", err))
	}
	brokers := []string{host}
	kafka, err := sarama.NewClient(brokers, sarama.NewConfig())
	if err != nil {
		panic("kafka connect failed: " + err.Error())
	}
	consumer, err := sarama.NewConsumerFromClient(kafka)
	if err != nil {
		panic("kafka consumer connect failed: " + err.Error())
	}
	partitionConsumer, err := consumer.ConsumePartition("otp-notifications", 0, sarama.OffsetOldest)
	if err != nil {
		panic("kafka partition consumer connect failed: " + err.Error())
	}
	msg := <-partitionConsumer.Messages()
	fmt.Println("Received message:", string(msg.Value))
	assert.NotNil(t, msg)
	partitionConsumer.Close()
	consumer.Close()
	kafka.Close()
	t.Run("verify invalid otp", func(t *testing.T) {
		verify_user, err := service.Service.VerifyOTP(ctx, auth_dto.VerifyRequest{
			Email: req.Email,
			OTP:   "asdflkjasfd",
		})
		assert.Error(t, err)
		assert.Nil(t, verify_user)
	})

	t.Run("verify valid otp", func(t *testing.T) {
		verify_user, err := service.Service.VerifyOTP(ctx, auth_dto.VerifyRequest{
			Email: req.Email,
			OTP:   otp,
		})
		assert.NoError(t, err)
		assert.NotNil(t, verify_user)
	})
}

func TestRefreshToken(t *testing.T) {
	ctx := context.Background()
	service := StupConnection(ctx)
	req := auth_dto.SignUpRequest{
		Email:         "test_user@gmail",
		Name:          "test",
		PreferredName: "Anand",
	}
	CreateUser(t, ctx, service, req)
	res := service.Service.RequestSignIn(ctx, auth_dto.SignInRequest{
		Email: req.Email,
	})
	assert.NoError(t, res)
	otpKey := fmt.Sprintf("AUTH:OTP:%s", req.Email)
	otp, err := service.Redis.Get(ctx, otpKey).Result()
	assert.NoError(t, err)
	assert.NotEmpty(t, otp)
	host, err := service.Containers.Redpanda.KafkaSeedBroker(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to get kafka seed broker: %v", err))
	}
	brokers := []string{host}
	kafka, err := sarama.NewClient(brokers, sarama.NewConfig())
	if err != nil {
		panic("kafka connect failed: " + err.Error())
	}
	consumer, err := sarama.NewConsumerFromClient(kafka)
	if err != nil {
		panic("kafka consumer connect failed: " + err.Error())
	}
	partitionConsumer, err := consumer.ConsumePartition("otp-notifications", 0, sarama.OffsetOldest)
	if err != nil {
		panic("kafka partition consumer connect failed: " + err.Error())
	}
	msg := <-partitionConsumer.Messages()
	fmt.Println("Received message:", string(msg.Value))
	assert.NotNil(t, msg)
	partitionConsumer.Close()
	consumer.Close()
	kafka.Close()
	verify_user, err := service.Service.VerifyOTP(ctx, auth_dto.VerifyRequest{
		Email: req.Email,
		OTP:   otp,
	})
	assert.NoError(t, err)
	assert.NotNil(t, verify_user)
	fmt.Println("refresh token ", verify_user.RefreshToken)
	t.Run("refresh token", func(t *testing.T) {
		refresh_resp, err := service.Service.RefreshToken(ctx, auth_dto.RefreshRequest{
			RefreshToken: verify_user.RefreshToken,
		})
		assert.NoError(t, err)
		assert.NotNil(t, refresh_resp)
	})
}

func TestLogout(t *testing.T) {
	ctx := context.Background()
	service := StupConnection(ctx)
	req := auth_dto.SignUpRequest{
		Email:         "test_user@gmail",
		Name:          "test",
		PreferredName: "Anand",
	}

	CreateUser(t, ctx, service, req)
	resp, err := service.DB.GetUserByEmail(ctx, req.Email)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	refresh_token, err := service.DB.GetRefreshToken(ctx, resp.ID)
	assert.NoError(t, err)
	assert.NotEmpty(t, refresh_token)
	t.Run("logout", func(t *testing.T) {
		err := service.Service.Logout(ctx, auth_dto.LogoutRequest{
			RefreshToken: refresh_token,
		})
		assert.NoError(t, err)
	})
}
