package email

import (
	"fmt"
	"net/smtp"
)

type EmailConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type EmailSender struct {
	config *EmailConfig
}

func NewEmailSender(config *EmailConfig) *EmailSender {
	return &EmailSender{config: config}
}

func (e *EmailSender) Send(to []string, subject, body string) error {
	auth := smtp.PlainAuth("", e.config.Username, e.config.Password, e.config.Host)

	msg := []byte(fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"\r\n"+
		"%s\r\n", e.config.From, to[0], subject, body))

	addr := fmt.Sprintf("%s:%s", e.config.Host, e.config.Port)
	return smtp.SendMail(addr, auth, e.config.From, to, msg)
}

func (e *EmailSender) SendHTML(to []string, subject, htmlBody string) error {
	auth := smtp.PlainAuth("", e.config.Username, e.config.Password, e.config.Host)

	msg := []byte(fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"MIME-version: 1.0;\r\n"+
		"Content-Type: text/html; charset=\"UTF-8\";\r\n"+
		"\r\n"+
		"%s\r\n", e.config.From, to[0], subject, htmlBody))

	addr := fmt.Sprintf("%s:%s", e.config.Host, e.config.Port)
	return smtp.SendMail(addr, auth, e.config.From, to, msg)
}
