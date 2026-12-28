// Package model holds the wire types: camelCase JSON, no storage concerns.
package model

import (
	"github.com/mohan9182/envelo/internal/imap"
	"github.com/mohan9182/envelo/internal/repo"
)

type Mailbox struct {
	ID              string   `json:"id"`
	Label           string   `json:"label"`
	Host            string   `json:"host"`
	Port            int      `json:"port"`
	TLS             string   `json:"tls"`
	Username        string   `json:"username"`
	Folders         []string `json:"folders"`
	PollIntervalSec int      `json:"pollIntervalSec"`
	Enabled         bool     `json:"enabled"`
	LastPolledAt    string   `json:"lastPolledAt,omitempty"`
	LastError       string   `json:"lastError,omitempty"`
	CreatedAt       string   `json:"createdAt"`
	UpdatedAt       string   `json:"updatedAt"`
}

type MailboxInput struct {
	Label           string   `json:"label"`
	Host            string   `json:"host"`
	Port            int      `json:"port"`
	TLS             string   `json:"tls"`
	Username        string   `json:"username"`
	Password        string   `json:"password"`
	Folders         []string `json:"folders"`
	PollIntervalSec int      `json:"pollIntervalSec"`
	Enabled         *bool    `json:"enabled"`
}

type Folder struct {
	Name      string `json:"name"`
	Delimiter string `json:"delimiter"`
}

func MailboxView(mailbox repo.Mailbox) Mailbox {
	return Mailbox{
		ID:              mailbox.ID,
		Label:           mailbox.Label,
		Host:            mailbox.Host,
		Port:            mailbox.Port,
		TLS:             mailbox.TLS,
		Username:        mailbox.Username,
		Folders:         mailbox.Folders,
		PollIntervalSec: mailbox.PollIntervalSec,
		Enabled:         mailbox.Enabled,
		LastPolledAt:    mailbox.LastPolledAt,
		LastError:       mailbox.LastError,
		CreatedAt:       mailbox.CreatedAt,
		UpdatedAt:       mailbox.UpdatedAt,
	}
}

func FolderViews(folders []imap.Folder) []Folder {
	views := make([]Folder, 0, len(folders))
	for _, folder := range folders {
		views = append(views, Folder{Name: folder.Name, Delimiter: string(folder.Delimiter)})
	}
	return views
}
