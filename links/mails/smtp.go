package mails

import (
	"context"
	"net/smtp"

	"go.laravel.com/mail"
)

// SMTP sends email to an SMTP server without authentication,
// such as Mailpit in development.
type SMTP struct {
	Addr string
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	var to []string
	for _, list := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, address := range list {
			to = append(to, address.Email)
		}
	}

	return smtp.SendMail(s.Addr, nil, email.From.Email, to, message)
}
