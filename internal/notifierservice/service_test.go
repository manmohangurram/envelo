package notifierservice

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/repo"
	sqliterepo "github.com/mohan9182/envelo/internal/repo/sqlite"
	"github.com/mohan9182/envelo/internal/secrets"
)

func newService(t *testing.T) (*Service, repo.NotifierRepo) {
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
	notifiers := sqliterepo.NewNotifierRepo(dbs)
	return New(notifiers, cipher, nil), notifiers
}

func webhookInput(token *string) Input {
	return Input{Name: "Ledger", Kind: "webhook", URL: "https://api.test/inbox", Token: token}
}

func TestATokenIsStoredEncryptedNeverInClear(t *testing.T) {
	svc, notifiers := newService(t)
	ctx := context.Background()

	token := "tk_live_secret"
	created, err := svc.Create(ctx, webhookInput(&token))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	stored, err := notifiers.Get(ctx, created.ID)
	if err != nil || stored == nil {
		t.Fatalf("reading notifier: %v", err)
	}
	if stored.TokenEnc == "" {
		t.Fatal("the token was not stored")
	}
	if strings.Contains(stored.TokenEnc, token) {
		t.Fatal("the token is stored in clear text")
	}
	if !strings.HasPrefix(stored.TokenEnc, "enc:v1:") {
		t.Fatalf("the token is not encrypted: %q", stored.TokenEnc)
	}
}

func TestAnUpdateKeepsTheTokenWhenItIsNotSent(t *testing.T) {
	svc, notifiers := newService(t)
	ctx := context.Background()

	token := "tk_live_secret"
	created, err := svc.Create(ctx, webhookInput(&token))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	before, _ := notifiers.Get(ctx, created.ID)

	if _, err := svc.Update(ctx, created.ID, webhookInput(nil)); err != nil {
		t.Fatalf("Update without a token: %v", err)
	}
	after, _ := notifiers.Get(ctx, created.ID)
	if after.TokenEnc != before.TokenEnc {
		t.Fatal("an update without a token replaced it")
	}

	// An empty token is the explicit "forget it" case.
	empty := ""
	if _, err := svc.Update(ctx, created.ID, webhookInput(&empty)); err != nil {
		t.Fatalf("Update with an empty token: %v", err)
	}
	cleared, _ := notifiers.Get(ctx, created.ID)
	if cleared.TokenEnc != "" {
		t.Fatalf("the token was not cleared: %q", cleared.TokenEnc)
	}
}

func TestValidationRejectsWhatCannotBeDelivered(t *testing.T) {
	svc, _ := newService(t)
	ctx := context.Background()

	cases := []struct {
		name  string
		input Input
	}{
		{"no name", Input{Kind: "webhook", URL: "https://api.test"}},
		{"unknown kind", Input{Name: "x", Kind: "carrier-pigeon", URL: "https://api.test"}},
		{"not a URL", Input{Name: "x", Kind: "webhook", URL: "api.test/inbox"}},
		{"ntfy without a topic", Input{Name: "x", Kind: "ntfy", URL: "https://ntfy.sh"}},
		{"ntfy with a slashed topic", Input{Name: "x", Kind: "ntfy", URL: "https://ntfy.sh", Topic: "a/b"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := svc.Create(ctx, testCase.input); err == nil {
				t.Fatal("an undeliverable notifier was saved")
			}
		})
	}
}

func TestATokenCannotBeSmuggledInTheURL(t *testing.T) {
	svc, _ := newService(t)

	_, err := svc.Create(context.Background(), Input{
		Name: "Phone", Kind: "ntfy", URL: "https://ntfy.sh", Topic: "envelo",
		Token: nil,
	})
	if err != nil {
		t.Fatalf("a plain ntfy notifier was refused: %v", err)
	}

	_, err = svc.Create(context.Background(), Input{
		Name: "Phone", Kind: "ntfy", URL: "https://ntfy.sh/?auth=tk_secret", Topic: "envelo",
	})
	if err == nil {
		t.Fatal("a token was accepted inside the URL, where it is stored in clear")
	}
}
