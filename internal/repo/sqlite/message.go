package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/repo"
)

type MessageRepo struct {
	dbs *db.DBs
}

func NewMessageRepo(dbs *db.DBs) *MessageRepo {
	return &MessageRepo{dbs: dbs}
}

const messageColumns = `id, mailbox_id, folder, uidvalidity, uid, message_id,
	from_addr, to_addr, cc_addr, subject, sent_at, received_at, stored_at, COALESCE(evaluated_at, '')`

func (r *MessageRepo) Insert(ctx context.Context, message repo.Message) (bool, error) {
	res, err := r.dbs.Write.ExecContext(ctx, `INSERT OR IGNORE INTO messages
		(id, mailbox_id, folder, uidvalidity, uid, message_id, from_addr, to_addr, cc_addr,
		 subject, sent_at, received_at, stored_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		message.ID, message.MailboxID, message.Folder, message.UIDValidity, message.UID,
		message.MessageID, message.From, message.To, message.Cc, message.Subject,
		message.SentAt, message.ReceivedAt, message.StoredAt)
	if err != nil {
		return false, fmt.Errorf("storing message: %w", err)
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

func (r *MessageRepo) List(ctx context.Context, filter repo.MessageFilter) ([]repo.Message, error) {
	query, args := messageQuery(filter, messageColumns)
	if cursor := filter.Cursor; cursor != nil {
		if cursor.Direction == repo.CursorPrev {
			query += " ORDER BY received_at ASC, id ASC LIMIT ?"
		} else {
			query += " ORDER BY received_at DESC, id DESC LIMIT ?"
		}
		args = append(args, limitOr(filter.Limit, 50))
	} else {
		query += " ORDER BY received_at DESC, id DESC LIMIT ? OFFSET ?"
		args = append(args, limitOr(filter.Limit, 50), filter.Offset)
	}

	rows, err := r.dbs.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing messages: %w", err)
	}
	defer rows.Close()

	messages := []repo.Message{}
	for rows.Next() {
		message, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		messages = append(messages, *message)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing messages: %w", err)
	}
	if cursor := filter.Cursor; cursor != nil && cursor.Direction == repo.CursorPrev {
		for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
			messages[left], messages[right] = messages[right], messages[left]
		}
	}
	return messages, nil
}

func (r *MessageRepo) Count(ctx context.Context, filter repo.MessageFilter) (int, error) {
	clauses, args := messageWhere(filter, false)
	query := "SELECT count(*) FROM messages"
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	var total int
	if err := r.dbs.Read.QueryRowContext(ctx, query, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("counting messages: %w", err)
	}
	return total, nil
}

func (r *MessageRepo) Get(ctx context.Context, id string) (*repo.Message, error) {
	row := r.dbs.Read.QueryRowContext(ctx, `SELECT `+messageColumns+` FROM messages WHERE id = ?`, id)
	message, err := scanMessage(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return message, err
}

func (r *MessageRepo) DeleteBefore(ctx context.Context, storedBefore string) (int, error) {
	// A message with a delivery still in flight is never deleted, whatever the
	// retention setting says: the retention sweep is not allowed to drop a match.
	res, err := r.dbs.Write.ExecContext(ctx, `DELETE FROM messages
		WHERE stored_at < ?
		AND NOT EXISTS (
			SELECT 1 FROM matches m
			WHERE m.message_id = messages.id
			AND m.status IN ('PENDING_DELIVERY', 'RETRYING')
		)`, storedBefore)
	if err != nil {
		return 0, fmt.Errorf("deleting old messages: %w", err)
	}
	affected, _ := res.RowsAffected()
	return int(affected), nil
}

func (r *MessageRepo) PendingForEval(ctx context.Context, mailboxID, folder string, uidValidity uint32, limit int) ([]repo.Message, error) {
	rows, err := r.dbs.Read.QueryContext(ctx, `SELECT `+messageColumns+` FROM messages
		WHERE mailbox_id = ? AND folder = ? AND uidvalidity = ? AND evaluated_at IS NULL
		ORDER BY received_at LIMIT ?`,
		mailboxID, folder, uidValidity, limitOr(limit, 50))
	if err != nil {
		return nil, fmt.Errorf("listing pending messages: %w", err)
	}
	defer rows.Close()

	messages := []repo.Message{}
	for rows.Next() {
		message, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		messages = append(messages, *message)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing pending messages: %w", err)
	}
	return messages, nil
}

func (r *MessageRepo) MarkEvaluated(ctx context.Context, id, stamp string) error {
	if _, err := r.dbs.Write.ExecContext(ctx,
		`UPDATE messages SET evaluated_at = ? WHERE id = ?`, stamp, id); err != nil {
		return fmt.Errorf("marking message evaluated: %w", err)
	}
	return nil
}

func (r *MessageRepo) ResetEvaluated(ctx context.Context, mailboxIDs []string) (int, error) {
	if len(mailboxIDs) == 0 {
		return 0, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(mailboxIDs)), ",")
	args := make([]any, 0, len(mailboxIDs))
	for _, id := range mailboxIDs {
		args = append(args, id)
	}
	res, err := r.dbs.Write.ExecContext(ctx,
		`UPDATE messages SET evaluated_at = NULL WHERE mailbox_id IN (`+placeholders+`)`, args...)
	if err != nil {
		return 0, fmt.Errorf("requeueing messages: %w", err)
	}
	affected, _ := res.RowsAffected()
	return int(affected), nil
}

func messageQuery(filter repo.MessageFilter, columns string) (string, []any) {
	clauses, args := messageWhere(filter, true)
	sqlText := "SELECT " + columns + " FROM messages"
	if len(clauses) > 0 {
		sqlText += " WHERE " + strings.Join(clauses, " AND ")
	}
	return sqlText, args
}

func messageWhere(filter repo.MessageFilter, withCursor bool) ([]string, []any) {
	var clauses []string
	var args []any

	if filter.MailboxID != "" {
		clauses = append(clauses, "mailbox_id = ?")
		args = append(args, filter.MailboxID)
	}
	if query := strings.TrimSpace(filter.Query); query != "" {
		clauses = append(clauses, "(subject LIKE ? OR from_addr LIKE ?)")
		like := "%" + query + "%"
		args = append(args, like, like)
	}
	if withCursor && filter.Cursor != nil {
		cursor := filter.Cursor
		if cursor.Direction == repo.CursorPrev {
			clauses = append(clauses, "(received_at > ? OR (received_at = ? AND id > ?))")
		} else {
			clauses = append(clauses, "(received_at < ? OR (received_at = ? AND id < ?))")
		}
		args = append(args, cursor.Key, cursor.Key, cursor.ID)
	}
	return clauses, args
}

func limitOr(limit, fallback int) int {
	if limit <= 0 {
		return fallback
	}
	if limit > 201 {
		return 201
	}
	return limit
}

func scanMessage(row rowScanner) (*repo.Message, error) {
	var message repo.Message
	if err := row.Scan(
		&message.ID, &message.MailboxID, &message.Folder, &message.UIDValidity, &message.UID,
		&message.MessageID, &message.From, &message.To, &message.Cc, &message.Subject,
		&message.SentAt, &message.ReceivedAt, &message.StoredAt, &message.EvaluatedAt,
	); err != nil {
		return nil, err
	}
	return &message, nil
}
