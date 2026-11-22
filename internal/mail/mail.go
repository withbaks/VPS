package mail

import (
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strings"
)

type Message struct {
	To      string
	Subject string
	Body    string
}

type Sender interface {
	Send(msg Message) error
	Mode() string
}

func NewFromEnv() Sender {
	host := strings.TrimSpace(os.Getenv("BAKS_SMTP_HOST"))
	if host == "" {
		return LogSender{}
	}
	port := strings.TrimSpace(os.Getenv("BAKS_SMTP_PORT"))
	if port == "" {
		port = "587"
	}
	from := strings.TrimSpace(os.Getenv("BAKS_SMTP_FROM"))
	if from == "" {
		from = "baks@localhost"
	}
	return SMTPSender{
		Host:     host,
		Port:     port,
		Username: strings.TrimSpace(os.Getenv("BAKS_SMTP_USER")),
		Password: os.Getenv("BAKS_SMTP_PASS"),
		From:     from,
	}
}

// LogSender writes invite mail to the API log (local/dev default).
type LogSender struct{}

func (LogSender) Mode() string { return "log" }

func (LogSender) Send(msg Message) error {
	log.Printf("mail[%s]: to=%s subject=%q\n%s", "log", msg.To, msg.Subject, msg.Body)
	return nil
}

type SMTPSender struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

func (s SMTPSender) Mode() string { return "smtp" }

func (s SMTPSender) Send(msg Message) error {
	addr := s.Host + ":" + s.Port
	headers := strings.Join([]string{
		"From: " + s.From,
		"To: " + msg.To,
		"Subject: " + msg.Subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
	}, "\r\n")
	payload := []byte(headers + "\r\n\r\n" + msg.Body)
	var auth smtp.Auth
	if s.Username != "" {
		auth = smtp.PlainAuth("", s.Username, s.Password, s.Host)
	}
	if err := smtp.SendMail(addr, auth, s.From, []string{msg.To}, payload); err != nil {
		return fmt.Errorf("smtp send: %w", err)
	}
	return nil
}

func InviteBody(teamName, email, tempPassword, dashboardURL string) string {
	dashboardURL = strings.TrimRight(strings.TrimSpace(dashboardURL), "/")
	if dashboardURL == "" {
		dashboardURL = "http://127.0.0.1:43121"
	}
	return fmt.Sprintf(`You have been invited to %s on Cloud with Baks.

Sign in at: %s
Email: %s
Temporary password: %s

On first sign-in you will set your name and choose a new password.

If you did not expect this invite, you can ignore this message.
`, teamName, dashboardURL, email, tempPassword)
}
