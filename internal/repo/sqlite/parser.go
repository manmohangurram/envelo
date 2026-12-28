package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/repo"
)

type ParserRepo struct {
	dbs *db.DBs
}

func NewParserRepo(dbs *db.DBs) *ParserRepo {
	return &ParserRepo{dbs: dbs}
}

const parserColumns = `id, name, enabled, COALESCE(notifier_id, ''), conditions_mode, state,
	payload_template, created_at, updated_at`

func (r *ParserRepo) List(ctx context.Context, filter repo.ParserFilter) ([]repo.Parser, error) {
	query := `SELECT ` + parserColumns + ` FROM parsers`
	var args []any
	switch {
	case filter.Cursor == nil:
		query += ` ORDER BY name ASC, id ASC LIMIT ? OFFSET ?`
		args = append(args, limitOr(filter.Limit, 50), filter.Offset)
	case filter.Cursor.Direction == repo.CursorPrev:
		query += ` WHERE (name < ? OR (name = ? AND id < ?)) ORDER BY name DESC, id DESC LIMIT ?`
		args = append(args, filter.Cursor.Key, filter.Cursor.Key, filter.Cursor.ID, limitOr(filter.Limit, 50))
	default:
		query += ` WHERE (name > ? OR (name = ? AND id > ?)) ORDER BY name ASC, id ASC LIMIT ?`
		args = append(args, filter.Cursor.Key, filter.Cursor.Key, filter.Cursor.ID, limitOr(filter.Limit, 50))
	}

	rows, err := r.dbs.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing parsers: %w", err)
	}

	parsers := []repo.Parser{}
	for rows.Next() {
		parser, err := scanParser(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		parsers = append(parsers, *parser)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("listing parsers: %w", err)
	}
	// Closed before loading children: a query per parser inside an open result
	// set would hold two connections of the pool to do one job.
	rows.Close()

	if filter.Cursor != nil && filter.Cursor.Direction == repo.CursorPrev {
		for left, right := 0, len(parsers)-1; left < right; left, right = left+1, right-1 {
			parsers[left], parsers[right] = parsers[right], parsers[left]
		}
	}

	for i := range parsers {
		if err := r.loadChildren(ctx, &parsers[i]); err != nil {
			return nil, err
		}
	}
	return parsers, nil
}

func (r *ParserRepo) Count(ctx context.Context, _ repo.ParserFilter) (int, error) {
	var total int
	if err := r.dbs.Read.QueryRowContext(ctx, `SELECT count(*) FROM parsers`).Scan(&total); err != nil {
		return 0, fmt.Errorf("counting parsers: %w", err)
	}
	return total, nil
}

func (r *ParserRepo) Get(ctx context.Context, id string) (*repo.Parser, error) {
	row := r.dbs.Read.QueryRowContext(ctx, `SELECT `+parserColumns+` FROM parsers WHERE id = ?`, id)
	parser, err := scanParser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := r.loadChildren(ctx, parser); err != nil {
		return nil, err
	}
	return parser, nil
}

func (r *ParserRepo) Create(ctx context.Context, parser repo.Parser) error {
	tx, err := r.dbs.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning parser transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `INSERT INTO parsers
		(id, name, enabled, notifier_id, conditions_mode, state, payload_template, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		parser.ID, parser.Name, parser.Enabled, nullIfEmpty(parser.NotifierID),
		parser.ConditionsMode, parser.State, parser.PayloadTemplate,
		parser.CreatedAt, parser.UpdatedAt); err != nil {
		return fmt.Errorf("creating parser: %w", err)
	}
	if err := replaceTemplates(ctx, tx, parser); err != nil {
		return err
	}
	if err := insertChildren(ctx, tx, parser); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing parser: %w", err)
	}
	return nil
}

func (r *ParserRepo) Update(ctx context.Context, parser repo.Parser) error {
	tx, err := r.dbs.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning parser transaction: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `UPDATE parsers SET
		name = ?, enabled = ?, notifier_id = ?, conditions_mode = ?, state = ?,
		payload_template = ?, updated_at = ?
		WHERE id = ?`,
		parser.Name, parser.Enabled, nullIfEmpty(parser.NotifierID), parser.ConditionsMode,
		parser.State, parser.PayloadTemplate, parser.UpdatedAt, parser.ID)
	if err != nil {
		return fmt.Errorf("updating parser: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("updating parser: no parser %s", parser.ID)
	}

	// Children are replaced wholesale: the editor always sends the full set.
	if _, err := tx.ExecContext(ctx, `DELETE FROM parser_fields WHERE parser_id = ?`, parser.ID); err != nil {
		return fmt.Errorf("clearing fields: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM parser_conditions WHERE parser_id = ?`, parser.ID); err != nil {
		return fmt.Errorf("clearing conditions: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM parser_mailboxes WHERE parser_id = ?`, parser.ID); err != nil {
		return fmt.Errorf("clearing mailboxes: %w", err)
	}
	// Templates keep their rows when possible, because match rows point at them.
	if err := replaceTemplates(ctx, tx, parser); err != nil {
		return err
	}
	if err := insertChildren(ctx, tx, parser); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing parser: %w", err)
	}
	return nil
}

func (r *ParserRepo) Delete(ctx context.Context, id string) error {
	if _, err := r.dbs.Write.ExecContext(ctx, `DELETE FROM parsers WHERE id = ?`, id); err != nil {
		return fmt.Errorf("deleting parser: %w", err)
	}
	return nil
}

// replaceTemplates upserts the templates present and deletes the ones the editor
// removed; their match counters survive because the upsert only rewrites the name,
// segments and completeness.
func replaceTemplates(ctx context.Context, tx *sql.Tx, parser repo.Parser) error {
	keep := make(map[string]bool, len(parser.Templates))
	for _, template := range parser.Templates {
		keep[template.ID] = true
		if _, err := tx.ExecContext(ctx, `INSERT INTO parser_templates
			(id, parser_id, name, segments, complete, created_at)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET
				name = excluded.name,
				segments = excluded.segments,
				complete = excluded.complete`,
			template.ID, parser.ID, template.Name, template.Segments, template.Complete,
			template.CreatedAt); err != nil {
			return fmt.Errorf("saving template: %w", err)
		}
	}

	rows, err := tx.QueryContext(ctx, `SELECT id FROM parser_templates WHERE parser_id = ?`, parser.ID)
	if err != nil {
		return fmt.Errorf("listing templates: %w", err)
	}
	var remove []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("reading template id: %w", err)
		}
		if !keep[id] {
			remove = append(remove, id)
		}
	}
	rows.Close()

	for _, id := range remove {
		if _, err := tx.ExecContext(ctx, `DELETE FROM parser_templates WHERE id = ?`, id); err != nil {
			return fmt.Errorf("deleting template: %w", err)
		}
	}
	return nil
}

func insertChildren(ctx context.Context, tx *sql.Tx, parser repo.Parser) error {
	for i, field := range parser.Fields {
		if _, err := tx.ExecContext(ctx, `INSERT INTO parser_fields
			(id, parser_id, key, type, position) VALUES (?, ?, ?, ?, ?)`,
			field.ID, parser.ID, field.Key, field.Type, i); err != nil {
			return fmt.Errorf("inserting field %q: %w", field.Key, err)
		}
	}
	for i, condition := range parser.Conditions {
		if _, err := tx.ExecContext(ctx, `INSERT INTO parser_conditions
			(id, parser_id, field, operator, value, position) VALUES (?, ?, ?, ?, ?, ?)`,
			condition.ID, parser.ID, condition.Field, condition.Operator, condition.Value, i); err != nil {
			return fmt.Errorf("inserting condition: %w", err)
		}
	}
	for _, mailboxID := range parser.MailboxIDs {
		if _, err := tx.ExecContext(ctx, `INSERT INTO parser_mailboxes (parser_id, mailbox_id)
			VALUES (?, ?)`, parser.ID, mailboxID); err != nil {
			return fmt.Errorf("linking mailbox %s: %w", mailboxID, err)
		}
	}
	return nil
}

func (r *ParserRepo) loadChildren(ctx context.Context, parser *repo.Parser) error {
	rows, err := r.dbs.Read.QueryContext(ctx, `SELECT id, key, type, position
		FROM parser_fields WHERE parser_id = ? ORDER BY position`, parser.ID)
	if err != nil {
		return fmt.Errorf("loading fields: %w", err)
	}
	for rows.Next() {
		var field repo.ParserField
		if err := rows.Scan(&field.ID, &field.Key, &field.Type, &field.Position); err != nil {
			rows.Close()
			return fmt.Errorf("reading field: %w", err)
		}
		parser.Fields = append(parser.Fields, field)
	}
	rows.Close()

	rows, err = r.dbs.Read.QueryContext(ctx, `SELECT id, field, operator, value, position
		FROM parser_conditions WHERE parser_id = ? ORDER BY position`, parser.ID)
	if err != nil {
		return fmt.Errorf("loading conditions: %w", err)
	}
	for rows.Next() {
		var condition repo.ParserCondition
		if err := rows.Scan(&condition.ID, &condition.Field, &condition.Operator,
			&condition.Value, &condition.Position); err != nil {
			rows.Close()
			return fmt.Errorf("reading condition: %w", err)
		}
		parser.Conditions = append(parser.Conditions, condition)
	}
	rows.Close()

	rows, err = r.dbs.Read.QueryContext(ctx, `SELECT id, name, segments, complete,
		COALESCE(last_matched_at, ''), match_count, created_at
		FROM parser_templates WHERE parser_id = ? ORDER BY created_at DESC, id DESC`, parser.ID)
	if err != nil {
		return fmt.Errorf("loading templates: %w", err)
	}
	for rows.Next() {
		var template repo.ParserTemplate
		if err := rows.Scan(&template.ID, &template.Name, &template.Segments, &template.Complete,
			&template.LastMatchedAt, &template.MatchCount, &template.CreatedAt); err != nil {
			rows.Close()
			return fmt.Errorf("reading template: %w", err)
		}
		parser.Templates = append(parser.Templates, template)
	}
	rows.Close()

	rows, err = r.dbs.Read.QueryContext(ctx, `SELECT mailbox_id
		FROM parser_mailboxes WHERE parser_id = ? ORDER BY mailbox_id`, parser.ID)
	if err != nil {
		return fmt.Errorf("loading parser mailboxes: %w", err)
	}
	for rows.Next() {
		var mailboxID string
		if err := rows.Scan(&mailboxID); err != nil {
			rows.Close()
			return fmt.Errorf("reading parser mailbox: %w", err)
		}
		parser.MailboxIDs = append(parser.MailboxIDs, mailboxID)
	}
	rows.Close()

	return nil
}

func scanParser(row rowScanner) (*repo.Parser, error) {
	var parser repo.Parser
	if err := row.Scan(&parser.ID, &parser.Name, &parser.Enabled, &parser.NotifierID,
		&parser.ConditionsMode, &parser.State, &parser.PayloadTemplate,
		&parser.CreatedAt, &parser.UpdatedAt); err != nil {
		return nil, err
	}
	return &parser, nil
}
