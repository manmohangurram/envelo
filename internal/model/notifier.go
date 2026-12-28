package model

import "github.com/mohan9182/envelo/internal/repo"

// Notifier is a destination on the wire; the token is never part of it, only a
// presence flag the editor needs.
type Notifier struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	URL       string `json:"url"`
	Topic     string `json:"topic,omitempty"`
	HasToken  bool   `json:"hasToken"`
	Enabled   bool   `json:"enabled"`
	LastError string `json:"lastError,omitempty"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type NotifierInput struct {
	Name    string  `json:"name"`
	Kind    string  `json:"kind"`
	URL     string  `json:"url"`
	Topic   string  `json:"topic"`
	Token   *string `json:"token"`
	Enabled *bool   `json:"enabled"`
}

func NotifierView(notifier repo.Notifier) Notifier {
	return Notifier{
		ID:        notifier.ID,
		Name:      notifier.Name,
		Kind:      notifier.Kind,
		URL:       notifier.URL,
		Topic:     notifier.Topic,
		HasToken:  notifier.TokenEnc != "",
		Enabled:   notifier.Enabled,
		LastError: notifier.LastError,
		CreatedAt: notifier.CreatedAt,
		UpdatedAt: notifier.UpdatedAt,
	}
}
