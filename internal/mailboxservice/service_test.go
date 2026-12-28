package mailboxservice

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mohan9182/envelo/internal/db"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/imap"
	sqliterepo "github.com/mohan9182/envelo/internal/repo/sqlite"
	"github.com/mohan9182/envelo/internal/secrets"
)

func newService(t *testing.T) (*Service, *imap.FakeClient, *imap.FakeOpener) {
	t.Helper()

	dbs, err := db.Open(filepath.Join(t.TempDir(), "envelo.db"))
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	t.Cleanup(func() { dbs.Close() })

	cipher, err := secrets.New([]byte("0123456789012345678901234567890123"))
	if err != nil {
		t.Fatalf("creating cipher: %v", err)
	}

	fake := &imap.FakeClient{
		FoldersList: []imap.Folder{{Name: "INBOX", Delimiter: '/'}, {Name: "Bills", Delimiter: '/'}},
		Bodies:      map[uint32][]byte{},
	}
	opener := &imap.FakeOpener{Client: fake}

	mailboxRepo := sqliterepo.NewMailboxRepo(dbs)
	return New(mailboxRepo, cipher, opener), fake, opener
}

func sampleInput() Input {
	return Input{
		Label:           "HDFC primary",
		Host:            "imap.hdfcbank.com",
		Port:            993,
		TLS:             "implicit",
		Username:        "me@example.com",
		Password:        "app-password-2483",
		PollIntervalSec: 300,
	}
}

func TestCreateEncryptsThePassword(t *testing.T) {
	svc, _, opener := newService(t)
	ctx := context.Background()

	mailbox, err := svc.Create(ctx, sampleInput())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if !strings.HasPrefix(mailbox.PasswordEnc, "enc:v1:") {
		t.Fatalf("password is not encrypted: %q", mailbox.PasswordEnc)
	}
	if strings.Contains(mailbox.PasswordEnc, "app-password") {
		t.Fatal("the ciphertext contains the password")
	}
	if !mailbox.Enabled {
		t.Fatal("a new mailbox should start enabled")
	}
	if len(mailbox.Folders) != 1 || mailbox.Folders[0] != "INBOX" {
		t.Fatalf("folders = %v, want [INBOX]", mailbox.Folders)
	}

	if _, err := svc.Test(ctx, mailbox.ID); err != nil {
		t.Fatalf("Test: %v", err)
	}
	if len(opener.Accounts) != 1 {
		t.Fatalf("opener was called %d times", len(opener.Accounts))
	}
	if opener.Accounts[0].Password != "app-password-2483" {
		t.Fatalf("the connection used %q", opener.Accounts[0].Password)
	}
}

func TestValidation(t *testing.T) {
	svc, _, _ := newService(t)
	ctx := context.Background()

	cases := []struct {
		name   string
		mutate func(*Input)
		code   string
	}{
		{"no label", func(in *Input) { in.Label = " " }, "invalid_label"},
		{"no host", func(in *Input) { in.Host = "" }, "invalid_host"},
		{"host with a space", func(in *Input) { in.Host = "imap hdfc" }, "invalid_host"},
		{"port zero", func(in *Input) { in.Port = 0 }, "invalid_port"},
		{"port too large", func(in *Input) { in.Port = 70000 }, "invalid_port"},
		{"unknown tls", func(in *Input) { in.TLS = "ssl3" }, "invalid_tls"},
		{"no username", func(in *Input) { in.Username = "" }, "invalid_username"},
		{"no password", func(in *Input) { in.Password = "" }, "missing_password"},
		{"interval too short", func(in *Input) { in.PollIntervalSec = 5 }, "invalid_interval"},
		{"empty folder", func(in *Input) { in.Folders = []string{"INBOX", " "} }, "invalid_folder"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := sampleInput()
			testCase.mutate(&input)

			_, err := svc.Create(ctx, input)
			if err == nil {
				t.Fatal("Create accepted invalid input")
			}
			typed := apperrors.From(err)
			if typed.Code != testCase.code {
				t.Fatalf("code = %q, want %q", typed.Code, testCase.code)
			}
		})
	}
}

func TestUpdateWithoutPasswordKeepsTheStoredOne(t *testing.T) {
	svc, _, opener := newService(t)
	ctx := context.Background()

	mailbox, err := svc.Create(ctx, sampleInput())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	update := sampleInput()
	update.Label = "HDFC main"
	update.Password = ""

	updated, err := svc.Update(ctx, mailbox.ID, update)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Label != "HDFC main" {
		t.Fatalf("label = %q", updated.Label)
	}
	if updated.PasswordEnc != mailbox.PasswordEnc {
		t.Fatal("the stored password changed when the field was left blank")
	}

	if _, err := svc.Test(ctx, mailbox.ID); err != nil {
		t.Fatalf("Test: %v", err)
	}
	if got := opener.Accounts[len(opener.Accounts)-1].Password; got != "app-password-2483" {
		t.Fatalf("the connection used %q", got)
	}
}

func TestUpdateWithPasswordReplacesIt(t *testing.T) {
	svc, _, opener := newService(t)
	ctx := context.Background()

	mailbox, err := svc.Create(ctx, sampleInput())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	update := sampleInput()
	update.Password = "a-new-app-password"
	if _, err := svc.Update(ctx, mailbox.ID, update); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if _, err := svc.Test(ctx, mailbox.ID); err != nil {
		t.Fatalf("Test: %v", err)
	}
	if got := opener.Accounts[len(opener.Accounts)-1].Password; got != "a-new-app-password" {
		t.Fatalf("the connection used %q", got)
	}
}

func TestTestReportsAFailedLoginAsABadRequest(t *testing.T) {
	svc, _, opener := newService(t)
	ctx := context.Background()

	mailbox, err := svc.Create(ctx, sampleInput())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	opener.Error = errors.New("IMAP auth failed")
	if _, err := svc.Test(ctx, mailbox.ID); err == nil {
		t.Fatal("Test succeeded although the connection failed")
	} else if typed := apperrors.From(err); typed.Code != "imap_connect_failed" {
		t.Fatalf("code = %q", typed.Code)
	}
}

func TestTestClosesTheConnection(t *testing.T) {
	svc, fake, _ := newService(t)
	ctx := context.Background()

	mailbox, err := svc.Create(ctx, sampleInput())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := svc.Test(ctx, mailbox.ID); err != nil {
		t.Fatalf("Test: %v", err)
	}
	if !fake.Closed {
		t.Fatal("the connection was left open")
	}
}

func TestDeleteRemovesTheMailbox(t *testing.T) {
	svc, _, _ := newService(t)
	ctx := context.Background()

	mailbox, err := svc.Create(ctx, sampleInput())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := svc.Delete(ctx, mailbox.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.Get(ctx, mailbox.ID); err == nil {
		t.Fatal("the mailbox still exists")
	} else if typed := apperrors.From(err); typed.Status != 404 {
		t.Fatalf("status = %d", typed.Status)
	}
}
