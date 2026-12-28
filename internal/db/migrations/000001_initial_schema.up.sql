-- Envelo baseline schema. Envelopes are stored; bodies never are.
-- Timestamps are UTC strings; ids are UUIDv7 in text.

CREATE TABLE users (
  id                  TEXT PRIMARY KEY,
  username            TEXT NOT NULL UNIQUE,
  password_hash       TEXT NOT NULL,
  created_at          TEXT NOT NULL,
  password_changed_at TEXT NOT NULL
);

CREATE TABLE sessions (
  id         TEXT PRIMARY KEY,
  user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE INDEX sessions_user ON sessions (user_id);
CREATE INDEX sessions_expiry ON sessions (expires_at);

CREATE TABLE mailboxes (
  id                 TEXT PRIMARY KEY,
  label              TEXT NOT NULL,
  host               TEXT NOT NULL,
  port               INTEGER NOT NULL,
  tls                TEXT NOT NULL DEFAULT 'implicit',
  username           TEXT NOT NULL,
  password_enc       TEXT NOT NULL,
  folders            TEXT NOT NULL DEFAULT '["INBOX"]',
  poll_interval_sec  INTEGER NOT NULL DEFAULT 300,
  enabled            INTEGER NOT NULL DEFAULT 1,
  last_polled_at     TEXT,
  last_error         TEXT,
  created_at         TEXT NOT NULL,
  updated_at         TEXT NOT NULL
);

-- One row per configured folder: UIDs are per folder, so the cursor and its
-- epoch must be too. last_polled_at and last_error on mailboxes stay as the
-- summary the mailbox card shows.
CREATE TABLE mailbox_folders (
  mailbox_id        TEXT NOT NULL REFERENCES mailboxes(id) ON DELETE CASCADE,
  folder            TEXT NOT NULL,
  cursor_uid        INTEGER NOT NULL DEFAULT 0,
  cursor_uidvalidity INTEGER NOT NULL DEFAULT 0,
  last_polled_at    TEXT,
  last_error        TEXT,
  PRIMARY KEY (mailbox_id, folder)
);

CREATE TABLE notifiers (
  id         TEXT PRIMARY KEY,
  name       TEXT NOT NULL,
  kind       TEXT NOT NULL,
  url        TEXT NOT NULL,
  topic      TEXT NOT NULL DEFAULT '',
  token_enc  TEXT NOT NULL DEFAULT '',
  enabled    INTEGER NOT NULL DEFAULT 1,
  last_error TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE parsers (
  id               TEXT PRIMARY KEY,
  name             TEXT NOT NULL,
  enabled          INTEGER NOT NULL DEFAULT 1,
  notifier_id      TEXT REFERENCES notifiers(id) ON DELETE SET NULL,
  conditions_mode  TEXT NOT NULL DEFAULT 'ALL',
  state            TEXT NOT NULL DEFAULT 'NO_TEMPLATES',
  payload_template TEXT NOT NULL DEFAULT '',
  created_at       TEXT NOT NULL,
  updated_at       TEXT NOT NULL
);

CREATE TABLE parser_mailboxes (
  parser_id  TEXT NOT NULL REFERENCES parsers(id) ON DELETE CASCADE,
  mailbox_id TEXT NOT NULL REFERENCES mailboxes(id) ON DELETE CASCADE,
  PRIMARY KEY (parser_id, mailbox_id)
);

CREATE TABLE parser_fields (
  id        TEXT PRIMARY KEY,
  parser_id TEXT NOT NULL REFERENCES parsers(id) ON DELETE CASCADE,
  key       TEXT NOT NULL,
  type      TEXT NOT NULL DEFAULT 'string',
  position  INTEGER NOT NULL DEFAULT 0,
  UNIQUE (parser_id, key)
);

CREATE INDEX parser_fields_order ON parser_fields (parser_id, position);

CREATE TABLE parser_conditions (
  id        TEXT PRIMARY KEY,
  parser_id TEXT NOT NULL REFERENCES parsers(id) ON DELETE CASCADE,
  field     TEXT NOT NULL,
  operator  TEXT NOT NULL,
  value     TEXT NOT NULL,
  position  INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX parser_conditions_order ON parser_conditions (parser_id, position);

CREATE TABLE parser_templates (
  id              TEXT PRIMARY KEY,
  parser_id       TEXT NOT NULL REFERENCES parsers(id) ON DELETE CASCADE,
  name            TEXT NOT NULL,
  segments        TEXT NOT NULL,
  complete        INTEGER NOT NULL DEFAULT 1,
  last_matched_at TEXT,
  match_count     INTEGER NOT NULL DEFAULT 0,
  created_at      TEXT NOT NULL
);

CREATE INDEX parser_templates_order ON parser_templates (parser_id, created_at);

CREATE TABLE messages (
  id          TEXT PRIMARY KEY,
  mailbox_id  TEXT NOT NULL REFERENCES mailboxes(id) ON DELETE CASCADE,
  folder      TEXT NOT NULL,
  uidvalidity INTEGER NOT NULL,
  uid         INTEGER NOT NULL,
  message_id  TEXT NOT NULL DEFAULT '',
  from_addr   TEXT NOT NULL DEFAULT '',
  to_addr     TEXT NOT NULL DEFAULT '',
  cc_addr     TEXT NOT NULL DEFAULT '',
  subject     TEXT NOT NULL DEFAULT '',
  -- Both timestamps are RFC 3339 UTC. sent_at is the message's own Date:
  -- header; received_at is when the server took delivery (INTERNALDATE), and
  -- falls back to sent_at when the server gives none.
  sent_at     TEXT NOT NULL DEFAULT '',
  received_at TEXT NOT NULL,
  stored_at   TEXT NOT NULL,
  -- Set once the evaluator has run over this envelope. A crash between storing
  -- and evaluating leaves it NULL, and the next poll of that folder picks it up.
  evaluated_at TEXT,
  UNIQUE (mailbox_id, folder, uidvalidity, uid)
);

CREATE INDEX messages_received ON messages (mailbox_id, folder, received_at DESC);
CREATE INDEX messages_stored ON messages (stored_at);
CREATE INDEX messages_pending ON messages (mailbox_id, folder, received_at)
  WHERE evaluated_at IS NULL;

CREATE TABLE matches (
  id              TEXT PRIMARY KEY,
  parser_id       TEXT NOT NULL REFERENCES parsers(id) ON DELETE CASCADE,
  message_id      TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
  template_id     TEXT REFERENCES parser_templates(id) ON DELETE SET NULL,
  status          TEXT NOT NULL,
  document        TEXT NOT NULL DEFAULT '',
  tied            INTEGER NOT NULL DEFAULT 0,
  tied_with       TEXT NOT NULL DEFAULT '[]',
  diagnostics     TEXT NOT NULL DEFAULT '[]',
  attempts        INTEGER NOT NULL DEFAULT 0,
  last_error      TEXT,
  next_attempt_at TEXT,
  delivered_at    TEXT,
  created_at      TEXT NOT NULL,
  UNIQUE (parser_id, message_id)
);

CREATE INDEX matches_created ON matches (created_at DESC);
CREATE INDEX matches_status ON matches (status, next_attempt_at);

CREATE TABLE settings (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

-- One row per Idempotency-Key a client sent. status 0 means the first request is
-- still running; a later request with the same key must not run it again.
CREATE TABLE idempotency (
  key          TEXT PRIMARY KEY,
  method       TEXT NOT NULL,
  path         TEXT NOT NULL,
  request_hash TEXT NOT NULL,
  status       INTEGER NOT NULL DEFAULT 0,
  response     TEXT,
  created_at   TEXT NOT NULL
);

CREATE INDEX idempotency_created ON idempotency (created_at);
