package services

import (
	"net/smtp"

	"github.com/jordan-wright/email"
	"github.com/yourusername/go-gin-auth-api/config"
)

type EmailService interface {
	SendResetPasswordEmail(to string, token string) error
}

type emailServiceImpl struct {
	config *config.Config
}

func NewEmailService(config *config.Config) EmailService {
	return &emailServiceImpl{config: config}
}

func (s *emailServiceImpl) SendResetPasswordEmail(to string, token string) error {
	e := email.NewEmail()
	e.From = s.config.SMTPUser
	e.To = []string{to}
	e.Subject = "Password Reset Token"
	e.Text = []byte("Your reset token is: " + token + ". It expires in 1 hour.")
	auth := smtp.PlainAuth("", s.config.SMTPUser, s.config.SMTPPass, s.config.SMTPHost)
	return e.Send(s.config.SMTPHost+":"+s.config.SMTPPort, auth)
}
