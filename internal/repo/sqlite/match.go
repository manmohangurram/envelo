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

type MatchRepo struct {
	dbs *db.DBs
}

func NewMatchRepo(dbs *db.DBs) *MatchRepo {
	return &MatchRepo{dbs: dbs}
}

const matchSelect = `SELECT
	m.id, m.parser_id, m.message_id, COALESCE(m.template_id, ''), m.status, m.document,
	m.tied, m.tied_with, m.diagnostics, m.attempts, COALESCE(m.last_error, ''),
	COALESCE(m.next_attempt_at, ''), COALESCE(m.delivered_at, ''), m.created_at,
	p.name, msg.subject, msg.from_addr, msg.received_at, msg.folder, msg.mailbox_id,
	mb.label
	FROM matches m
	JOIN parsers p ON p.id = m.parser_id
	JOIN messages msg ON msg.id = m.message_id
	JOIN mailboxes mb ON mb.id = msg.mailbox_id`

func (r *MatchRepo) Insert(ctx context.Context, match repo.Match) (bool, error) {
	// A failed extraction is the only verdict a re-evaluation may replace: a new
	// template is the repair path, while every other status is a delivery fact.
	res, err := r.dbs.Write.ExecContext(ctx, `INSERT INTO matches
		(id, parser_id, message_id, template_id, status, document, tied, tied_with,
		 diagnostics, attempts, last_error, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (parser_id, message_id) DO UPDATE SET
			template_id = excluded.template_id,
			status = excluded.status,
			document = excluded.document,
			tied = excluded.tied,
			tied_with = excluded.tied_with,
			diagnostics = excluded.diagnostics
		WHERE matches.status = 'FAILED_EXTRACTION'`,
		match.ID, match.ParserID, match.MessageID, nullIfEmpty(match.TemplateID),
		match.Status, match.Document, match.Tied, match.TiedWith, match.Diagnostics,
		match.Attempts, nullIfEmpty(match.LastError), match.CreatedAt)
	if err != nil {
		return false, fmt.Errorf("storing match: %w", err)
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

func (r *MatchRepo) List(ctx context.Context, filter repo.MatchFilter) ([]repo.MatchRow, error) {
	query, args := matchQuery(filter)
	if cursor := filter.Cursor; cursor != nil {
		if cursor.Direction == repo.CursorPrev {
			query += " ORDER BY m.created_at ASC, m.id ASC LIMIT ?"
		} else {
			query += " ORDER BY m.created_at DESC, m.id DESC LIMIT ?"
		}
		args = append(args, limitOr(filter.Limit, 50))
	} else {
		query += " ORDER BY m.created_at DESC, m.id DESC LIMIT ? OFFSET ?"
		args = append(args, limitOr(filter.Limit, 50), filter.Offset)
	}

	rows, err := r.dbs.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing matches: %w", err)
	}
	defer rows.Close()

	matches := []repo.MatchRow{}
	for rows.Next() {
		match, err := scanMatchRow(rows)
		if err != nil {
			return nil, err
		}
		matches = append(matches, *match)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing matches: %w", err)
	}
	if cursor := filter.Cursor; cursor != nil && cursor.Direction == repo.CursorPrev {
		for left, right := 0, len(matches)-1; left < right; left, right = left+1, right-1 {
			matches[left], matches[right] = matches[right], matches[left]
		}
	}
	return matches, nil
}

func (r *MatchRepo) Count(ctx context.Context, filter repo.MatchFilter) (int, error) {
	where, args := matchWhere(filter, false)
	var total int
	if err := r.dbs.Read.QueryRowContext(ctx, `SELECT count(*) FROM matches m`+where, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("counting matches: %w", err)
	}
	return total, nil
}

func (r *MatchRepo) Get(ctx context.Context, id string) (*repo.MatchRow, error) {
	row := r.dbs.Read.QueryRowContext(ctx, matchSelect+` WHERE m.id = ?`, id)
	match, err := scanMatchRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return match, err
}

const deliverySelect = `SELECT
	m.id, m.status, m.attempts, m.parser_id, p.name, p.payload_template,
	COALESCE(p.notifier_id, ''), m.document,
	msg.id, msg.message_id, msg.from_addr, msg.to_addr, msg.cc_addr, msg.subject,
	msg.sent_at, msg.received_at, mb.label, msg.folder, msg.uid
	FROM matches m
	JOIN parsers p ON p.id = m.parser_id
	JOIN messages msg ON msg.id = m.message_id
	JOIN mailboxes mb ON mb.id = msg.mailbox_id`

func (r *MatchRepo) ListDue(ctx context.Context, before string, limit int) ([]repo.Delivery, error) {
	rows, err := r.dbs.Read.QueryContext(ctx, deliverySelect+`
		WHERE m.status IN ('PENDING_DELIVERY', 'RETRYING')
		AND (m.next_attempt_at IS NULL OR m.next_attempt_at <= ?)
		ORDER BY m.created_at LIMIT ?`, before, limitOr(limit, 20))
	if err != nil {
		return nil, fmt.Errorf("listing due matches: %w", err)
	}
	defer rows.Close()

	due := []repo.Delivery{}
	for rows.Next() {
		delivery, err := scanDelivery(rows)
		if err != nil {
			return nil, err
		}
		due = append(due, *delivery)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing due matches: %w", err)
	}
	return due, nil
}

func (r *MatchRepo) GetDelivery(ctx context.Context, id string) (*repo.Delivery, error) {
	row := r.dbs.Read.QueryRowContext(ctx, deliverySelect+` WHERE m.id = ?`, id)
	delivery, err := scanDelivery(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return delivery, err
}

func (r *MatchRepo) MarkDelivered(ctx context.Context, id, stamp string) error {
	_, err := r.dbs.Write.ExecContext(ctx, `UPDATE matches SET
		status = 'DELIVERED', delivered_at = ?, attempts = attempts + 1,
		last_error = NULL, next_attempt_at = NULL
		WHERE id = ?`, stamp, id)
	return wrap("marking match delivered", err)
}

func (r *MatchRepo) MarkRetry(ctx context.Context, id string, attempts int, nextAttemptAt, lastError string) error {
	_, err := r.dbs.Write.ExecContext(ctx, `UPDATE matches SET
		status = 'RETRYING', attempts = ?, next_attempt_at = ?, last_error = ?
		WHERE id = ?`, attempts, nextAttemptAt, lastError, id)
	return wrap("scheduling a retry", err)
}

func (r *MatchRepo) MarkFailed(ctx context.Context, id string, attempts int, lastError string) error {
	_, err := r.dbs.Write.ExecContext(ctx, `UPDATE matches SET
		status = 'FAILED_DELIVERY', attempts = ?, next_attempt_at = NULL, last_error = ?
		WHERE id = ?`, attempts, lastError, id)
	return wrap("marking match failed", err)
}

func (r *MatchRepo) Requeue(ctx context.Context, id, leaseUntil string) error {
	// The lease keeps the background loop away from the match while the manual
	// attempt runs, and makes an interrupted retry due again afterwards.
	res, err := r.dbs.Write.ExecContext(ctx, `UPDATE matches SET
		status = 'PENDING_DELIVERY', attempts = 0, next_attempt_at = ?, last_error = NULL
		WHERE id = ? AND status = 'FAILED_DELIVERY'`, leaseUntil, id)
	if err != nil {
		return fmt.Errorf("reopening match: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("reopening match: %s is not a failed delivery", id)
	}
	return nil
}

func scanDelivery(row rowScanner) (*repo.Delivery, error) {
	var delivery repo.Delivery
	if err := row.Scan(
		&delivery.MatchID, &delivery.Status, &delivery.Attempts, &delivery.ParserID,
		&delivery.ParserName, &delivery.PayloadTemplate, &delivery.NotifierID,
		&delivery.Document, &delivery.MessageID, &delivery.MessageMail, &delivery.From,
		&delivery.To, &delivery.Cc, &delivery.Subject, &delivery.SentAt, &delivery.ReceivedAt,
		&delivery.Mailbox, &delivery.Folder, &delivery.UID,
	); err != nil {
		return nil, err
	}
	return &delivery, nil
}

func wrap(action string, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}

func matchQuery(filter repo.MatchFilter) (string, []any) {
	where, args := matchWhere(filter, true)
	return matchSelect + where, args
}

func matchWhere(filter repo.MatchFilter, withCursor bool) (string, []any) {
	var clauses []string
	var args []any
	if filter.ParserID != "" {
		clauses = append(clauses, "m.parser_id = ?")
		args = append(args, filter.ParserID)
	}
	if filter.Status != "" {
		clauses = append(clauses, "m.status = ?")
		args = append(args, filter.Status)
	}
	if withCursor && filter.Cursor != nil {
		cursor := filter.Cursor
		if cursor.Direction == repo.CursorPrev {
			clauses = append(clauses, "(m.created_at > ? OR (m.created_at = ? AND m.id > ?))")
		} else {
			clauses = append(clauses, "(m.created_at < ? OR (m.created_at = ? AND m.id < ?))")
		}
		args = append(args, cursor.Key, cursor.Key, cursor.ID)
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func scanMatchRow(row rowScanner) (*repo.MatchRow, error) {
	var match repo.MatchRow
	if err := row.Scan(
		&match.ID, &match.ParserID, &match.MessageID, &match.TemplateID, &match.Status,
		&match.Document, &match.Tied, &match.TiedWith, &match.Diagnostics, &match.Attempts,
		&match.LastError, &match.NextAttemptAt, &match.DeliveredAt, &match.CreatedAt,
		&match.ParserName, &match.Subject, &match.From, &match.ReceivedAt, &match.Folder,
		&match.MailboxID, &match.MailboxName,
	); err != nil {
		return nil, err
	}
	return &match, nil
}
