package connections

import (
	"moodo/internal/config"
	"net/smtp"
)

type EmailClient struct {
	Host string
	Port string
	Auth smtp.Auth
	From string
}

func NewEmail(cfg *config.EmailConfig) *EmailClient {
	var auth smtp.Auth
	if cfg.Username != "" && cfg.Password != "" {
		auth = smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	}

	return &EmailClient{
		Host: cfg.Host,
		Port: cfg.Port,
		Auth: auth,
		From: cfg.From,
	}
}

func (c *EmailClient) Send(to, subject, body string) error {
	addr := c.Host + ":" + c.Port
	msg := []byte("From: " + c.From + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"\r\n" +
		body + "\r\n")

	if c.Auth != nil {
		return smtp.SendMail(addr, c.Auth, c.From, []string{to}, msg)
	}
	// MailHog often doesn't require auth, so we can try sending without it if auth is nil
	// but smtp.SendMail requires auth mechanism if provided.
	// If auth is nil, we can just use a simple dialer or pass nil auth.
	return smtp.SendMail(addr, nil, c.From, []string{to}, msg)
}
