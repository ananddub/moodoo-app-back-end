package job

import (
	"fmt"
	"moodo/internal/config"
	"moodo/internal/infrastructure"

	"github.com/IBM/sarama"
)

func SetupQueue(cfg config.Config) {

	fmt.Println("Starting Queue Worker...")

	emailClient := infrastructure.NewEmail(&cfg.Email)
	consumer, err := infrastructure.NewKafkaConsumer(&cfg.Kafka)
	otpqueue, err := consumer.ConsumePartition("otp-notifications", 0, sarama.OffsetNewest)

	if err != nil {
		panic(err)
	}

	err = queueEmailJob(emailClient, otpqueue)

	if err != nil {
		panic(err)
	}
}
