package infrastructure

import (
	"log"
	"moodo/internal/config"
	"strings"

	"github.com/IBM/sarama"
)

func NawKafka(cfg *config.KafkaConfig) (sarama.SyncProducer, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5

	brokers := strings.Split(cfg.Brokers, ",")
	log.Printf("Kafka producer connecting to brokers: %v", brokers)
	return sarama.NewSyncProducer(brokers, config)
}

func NewKafkaConsumer(cfg *config.KafkaConfig) (sarama.Consumer, error) {
	config := sarama.NewConfig()
	config.Consumer.Return.Errors = true
	config.Version = sarama.V2_6_0_0
	brokers := strings.Split(cfg.Brokers, ",")
	log.Printf("Kafka consumer connecting to brokers: %v", brokers)
	return sarama.NewConsumer(brokers, config)
}
