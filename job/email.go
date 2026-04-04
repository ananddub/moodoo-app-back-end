package job

import (
	"encoding/json"
	"fmt"
	"moodo/internal/infrastructure"
	"moodo/internal/template"

	"github.com/IBM/sarama"
)

type KafkaMsg struct {
	Email string `json:"email"`
	Type  string `json:"type"`
	OTP   string `json:"otp"`
}

func queueEmailJob(emailclient *infrastructure.EmailClient, queue sarama.PartitionConsumer) error {
	defer queue.Close()
	for msg := range queue.Messages() {
		var payload KafkaMsg
		err := json.Unmarshal(msg.Value, &payload)
		if err != nil {
			sarama.Logger.Println(fmt.Sprintf("Error unmarshalling message: %v", err))
			continue
		}
		emailtemp := template.EmailOtpTemplateData(payload.OTP)
		err = emailclient.Send(payload.Email, payload.Type, emailtemp)
		if err != nil {
			sarama.Logger.Println(fmt.Sprintf("Error sending email: %v", err))
			continue
		}
	}
	return nil
}
