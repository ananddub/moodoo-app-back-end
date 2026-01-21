package queue

import (
	"encoding/json"
	"fmt"
	"log"

	"moodo/internal/config"
	"moodo/internal/connections"

	"github.com/IBM/sarama"
)

type Consumer struct {
	client      sarama.Consumer
	emailClient *connections.EmailClient
	topic       string
}

func NewConsumer(cfg *config.KafkaConfig, emailClient *connections.EmailClient) (*Consumer, error) {
	consumer, err := connections.NewKafkaConsumer(cfg)
	if err != nil {
		return nil, err
	}

	return &Consumer{
		client:      consumer,
		emailClient: emailClient,
		topic:       "otp-notifications",
	}, nil
}

func (c *Consumer) Start() {
	partitionConsumer, err := c.client.ConsumePartition(c.topic, 0, sarama.OffsetNewest)
	if err != nil {
		log.Printf("Failed to start partition consumer: %v", err)
		return
	}
	defer partitionConsumer.Close()

	log.Println("Queue Consumer started processing messages...")

	for msg := range partitionConsumer.Messages() {
		c.processMessage(msg)

	}
}

type OTPMessage struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
	Type  string `json:"type"`
}

func (c *Consumer) processMessage(msg *sarama.ConsumerMessage) {
	var payload OTPMessage
	if err := json.Unmarshal(msg.Value, &payload); err != nil {
		log.Printf("Failed to unmarshal message: %v", err)
		return
	}

	log.Printf("Processing %s for %s", payload.Type, payload.Email)

	subject := "Your Verification Code"
	body := fmt.Sprintf("Your OTP code is: %s\n\nThis code will expire in 5 minutes.", payload.OTP)

	if err := c.emailClient.Send(payload.Email, subject, body); err != nil {
		log.Printf("Failed to send email to %s: %v", payload.Email, err)
	} else {
		log.Printf("Email sent to %s successfully", payload.Email)
	}
}
