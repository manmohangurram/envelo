package model

import "github.com/mohan9182/envelo/internal/repo"

// Message is a stored envelope on the wire. It carries no body.
type Message struct {
	ID         string `json:"id"`
	MailboxID  string `json:"mailboxId"`
	Folder     string `json:"folder"`
	MessageID  string `json:"messageId"`
	From       string `json:"from"`
	To         string `json:"to"`
	Cc         string `json:"cc"`
	Subject    string `json:"subject"`
	SentAt     string `json:"sentAt"`
	ReceivedAt string `json:"receivedAt"`
}

func MessageView(message repo.Message) Message {
	return Message{
		ID:         message.ID,
		MailboxID:  message.MailboxID,
		Folder:     message.Folder,
		MessageID:  message.MessageID,
		From:       message.From,
		To:         message.To,
		Cc:         message.Cc,
		Subject:    message.Subject,
		SentAt:     message.SentAt,
		ReceivedAt: message.ReceivedAt,
	}
}
