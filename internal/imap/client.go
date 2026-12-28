// Package imap is the mail-reading seam. The Client interface is declared here
// and consumed by the services; the go-imap adapter and the test fake both
// satisfy it, so no service ever needs a socket to be tested.
package imap

import (
	"context"
	"time"
)

// Account is what a connection needs, built from a mailbox row and the decrypted
// password, and never stored.
type Account struct {
	Host     string
	Port     int
	TLS      string // "implicit" | "starttls" | "none"
	Username string
	Password string
}

type Folder struct {
	Name      string
	Delimiter rune
}

type Selected struct {
	Folder      string
	UIDValidity uint32
	NumMessages uint32
	UIDNext     uint32
}

// Envelope is the stored part of a message: headers only, never the body.
type Envelope struct {
	UID       uint32
	MessageID string
	From      string
	To        string
	Cc        string
	Subject   string
	// SentAt is the message's own Date: header. Zero when the header is absent.
	SentAt time.Time
	// Date is when the server took delivery: INTERNALDATE when given, otherwise the
	// Date: header. Callers convert either to UTC before storing.
	Date time.Time
}

type Client interface {
	Folders(ctx context.Context) ([]Folder, error)
	// Select opens a folder and reports the epoch its UIDs belong to.
	Select(ctx context.Context, folder string) (Selected, error)
	// Headers returns envelopes with UID greater than afterUID, oldest first; a zero
	// afterUID returns the newest limit messages instead, which is what the first poll stores.
	Headers(ctx context.Context, afterUID uint32, limit int) ([]Envelope, error)
	// Body fetches the full message with BODY.PEEK[], so no flag is written.
	Body(ctx context.Context, uid uint32) ([]byte, error)
	Close() error
}

type Opener interface {
	Open(ctx context.Context, account Account) (Client, error)
}
