// Package mailboxservice owns IMAP accounts: validation, encryption at rest,
// and the connection test. It never returns a stored password.
package mailboxservice

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/mohan9182/envelo/internal/clock"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/imap"
	"github.com/mohan9182/envelo/internal/repo"
	"github.com/mohan9182/envelo/internal/secrets"
)

const (
	minPollIntervalSec = 60
	maxPollIntervalSec = 24 * 60 * 60
)

type Service struct {
	repo   repo.MailboxRepo
	cipher *secrets.Cipher
	opener imap.Opener
}

func New(mailboxRepo repo.MailboxRepo, cipher *secrets.Cipher, opener imap.Opener) *Service {
	return &Service{repo: mailboxRepo, cipher: cipher, opener: opener}
}

// Input is what the API accepts. Password is empty on update to mean "keep the stored
// one".
type Input struct {
	Label           string
	Host            string
	Port            int
	TLS             string
	Username        string
	Password        string
	Folders         []string
	PollIntervalSec int
	Enabled         *bool
}

func (s *Service) List(ctx context.Context) ([]repo.Mailbox, error) {
	mailboxes, err := s.repo.List(ctx)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	return mailboxes, nil
}

func (s *Service) Get(ctx context.Context, id string) (*repo.Mailbox, error) {
	mailbox, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	if mailbox == nil {
		return nil, apperrors.NotFound("mailbox_not_found", "That mailbox does not exist.")
	}
	return mailbox, nil
}

func (s *Service) Create(ctx context.Context, input Input) (*repo.Mailbox, error) {
	validated, err := validate(input, true)
	if err != nil {
		return nil, err
	}

	encrypted, err := s.cipher.Encrypt(validated.Password)
	if err != nil {
		return nil, apperrors.Internal(err)
	}

	now := clock.NowStamp()
	enabled := true
	if validated.Enabled != nil {
		enabled = *validated.Enabled
	}
	mailbox := repo.Mailbox{
		ID:              uuid.Must(uuid.NewV7()).String(),
		Label:           validated.Label,
		Host:            validated.Host,
		Port:            validated.Port,
		TLS:             validated.TLS,
		Username:        validated.Username,
		PasswordEnc:     encrypted,
		Folders:         validated.Folders,
		PollIntervalSec: validated.PollIntervalSec,
		Enabled:         enabled,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.Create(ctx, mailbox); err != nil {
		return nil, apperrors.Internal(err)
	}
	return &mailbox, nil
}

func (s *Service) Update(ctx context.Context, id string, input Input) (*repo.Mailbox, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	validated, err := validate(input, false)
	if err != nil {
		return nil, err
	}

	updated := *existing
	updated.Label = validated.Label
	updated.Host = validated.Host
	updated.Port = validated.Port
	updated.TLS = validated.TLS
	updated.Username = validated.Username
	updated.Folders = validated.Folders
	updated.PollIntervalSec = validated.PollIntervalSec
	updated.UpdatedAt = clock.NowStamp()
	if validated.Enabled != nil {
		updated.Enabled = *validated.Enabled
	}

	if validated.Password != "" {
		encrypted, err := s.cipher.Encrypt(validated.Password)
		if err != nil {
			return nil, apperrors.Internal(err)
		}
		updated.PasswordEnc = encrypted
	}

	if err := s.repo.Update(ctx, updated); err != nil {
		return nil, apperrors.Internal(err)
	}
	return &updated, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return apperrors.Internal(err)
	}
	return nil
}

// Test connects, authenticates and lists folders without storing anything, so a
// mailbox can be tried before it is saved or after it breaks.
func (s *Service) Test(ctx context.Context, id string) ([]imap.Folder, error) {
	mailbox, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	client, err := s.connect(ctx, mailbox)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	folders, err := client.Folders(ctx)
	if err != nil {
		return nil, apperrors.BadRequest("imap_test_failed", fmt.Sprintf("The server did not list folders: %v", err))
	}
	return folders, nil
}

func (s *Service) connect(ctx context.Context, mailbox *repo.Mailbox) (imap.Client, error) {
	password, err := s.cipher.Decrypt(mailbox.PasswordEnc)
	if err != nil {
		return nil, apperrors.Internal(err)
	}

	client, err := s.opener.Open(ctx, imap.Account{
		Host:     mailbox.Host,
		Port:     mailbox.Port,
		TLS:      mailbox.TLS,
		Username: mailbox.Username,
		Password: password,
	})
	if err != nil {
		return nil, apperrors.BadRequest("imap_connect_failed",
			fmt.Sprintf("Could not sign in to %s:%d — %v", mailbox.Host, mailbox.Port, err))
	}
	return client, nil
}

func validate(input Input, creating bool) (Input, error) {
	input.Label = strings.TrimSpace(input.Label)
	if input.Label == "" || len(input.Label) > 80 {
		return input, apperrors.BadRequest("invalid_label", "Give the mailbox a name under 80 characters.")
	}

	input.Host = strings.TrimSpace(input.Host)
	if input.Host == "" || strings.ContainsAny(input.Host, " /") {
		return input, apperrors.BadRequest("invalid_host", "Enter the IMAP host, for example imap.example.com.")
	}

	if input.Port < 1 || input.Port > 65535 {
		return input, apperrors.BadRequest("invalid_port", "The port must be between 1 and 65535.")
	}

	switch input.TLS {
	case "implicit", "starttls", "none":
	default:
		return input, apperrors.BadRequest("invalid_tls", "Choose implicit TLS, STARTTLS or none.")
	}

	input.Username = strings.TrimSpace(input.Username)
	if input.Username == "" {
		return input, apperrors.BadRequest("invalid_username", "Enter the mailbox username.")
	}

	if creating && input.Password == "" {
		return input, apperrors.BadRequest("missing_password", "Enter the mailbox password.")
	}

	folders, err := normalizeFolders(input.Folders)
	if err != nil {
		return input, err
	}
	input.Folders = folders

	if input.PollIntervalSec == 0 {
		input.PollIntervalSec = 300
	}
	if input.PollIntervalSec < minPollIntervalSec || input.PollIntervalSec > maxPollIntervalSec {
		return input, apperrors.BadRequest("invalid_interval", "Poll between every 1 minute and every 24 hours.")
	}

	return input, nil
}

func normalizeFolders(folders []string) ([]string, error) {
	if len(folders) == 0 {
		return []string{"INBOX"}, nil
	}

	seen := make(map[string]bool, len(folders))
	normalized := make([]string, 0, len(folders))
	for _, folder := range folders {
		folder = strings.TrimSpace(folder)
		if folder == "" {
			return nil, apperrors.BadRequest("invalid_folder", "A folder name cannot be empty.")
		}
		if seen[folder] {
			continue
		}
		seen[folder] = true
		normalized = append(normalized, folder)
	}
	return normalized, nil
}

// Connect opens a client for a stored mailbox, decrypting its password; the caller
// owns the client and must close it.
func (s *Service) Connect(ctx context.Context, mailbox *repo.Mailbox) (imap.Client, error) {
	return s.connect(ctx, mailbox)
}
