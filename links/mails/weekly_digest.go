package mails

import (
	"go.laravel.com/mail"

	"app/models"
)

// WeeklyDigest lists the top links of the last seven days.
type WeeklyDigest struct {
	Links []models.Link
}

func (m WeeklyDigest) Build() mail.Message {
	return mail.Message{
		Subject: "This week's top links",
		View:    "mails.weekly-digest",
		Data:    m,
	}
}
