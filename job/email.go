package job

import (
	"encoding/json"
	"fmt"
	"moodo/internal/infrastructure"
	"moodo/internal/template"

	"github.com/IBM/sarama"
)

type KafkaMsg struct {
	Email         string `json:"email"`
	Type          string `json:"type"`
	OTP           string `json:"otp,omitempty"`
	InviterName   string `json:"inviter_name,omitempty"`
	WorkspaceName string `json:"workspace_name,omitempty"`
	AppURL        string `json:"app_url,omitempty"`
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

		var subject, body string

		switch payload.Type {
		case "INVITE":
			subject = fmt.Sprintf("You're invited to %s on Moodo", payload.WorkspaceName)
			body = template.EmailInviteTemplateData(
				payload.InviterName,
				payload.WorkspaceName,
				payload.AppURL,
			)
		default:
			// OTP emails (SIGNUP, SIGNIN, etc.)
			subject = payload.Type
			body = template.EmailOtpTemplateData(payload.OTP)
		}

		err = emailclient.Send(payload.Email, subject, body)
		if err != nil {
			sarama.Logger.Println(fmt.Sprintf("Error sending email: %v", err))
			continue
		}
	}
	return nil
}
