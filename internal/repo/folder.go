package repo

import "context"

// FolderState is one folder's cursor. UIDs are only meaningful inside the epoch
// (UIDVALIDITY) that produced them, so both are stored together.
type FolderState struct {
	MailboxID         string
	Folder            string
	CursorUID         uint32
	CursorUIDValidity uint32
	LastPolledAt      string
	LastError         string
}

type FolderStateRepo interface {
	List(ctx context.Context, mailboxID string) ([]FolderState, error)
	Get(ctx context.Context, mailboxID, folder string) (*FolderState, error)
	Upsert(ctx context.Context, state FolderState) error
}
