export type FieldType = "string" | "date";

export interface User {
  id: string;
  username: string;
}

export interface Mailbox {
  id: string;
  label: string;
  host: string;
  port: number;
  tls: "implicit" | "starttls" | "none";
  username: string;
  folders: string[];
  pollIntervalSec: number;
  enabled: boolean;
  lastPolledAt?: string;
  lastError?: string;
  createdAt: string;
  updatedAt: string;
}

export interface MailboxInput {
  label: string;
  host: string;
  port: number;
  tls: string;
  username: string;
  password?: string;
  folders: string[];
  pollIntervalSec: number;
  enabled?: boolean;
}

export interface Message {
  id: string;
  mailboxId: string;
  folder: string;
  messageId: string;
  from: string;
  to: string;
  cc: string;
  subject: string;
  sentAt: string;
  receivedAt: string;
}

export interface ParserField {
  key: string;
  type: FieldType;
}

export interface ParserCondition {
  field: string;
  operator: string;
  value: string;
}

export interface Segment {
  kind: "text" | "slot";
  value?: string;
  field?: string;
}

export interface ParserTemplate {
  id: string;
  name: string;
  segments: Segment[];
  complete: boolean;
  lastMatchedAt?: string;
  matchCount: number;
}

export type ParserState = "OK" | "INCOMPLETE" | "NO_TEMPLATES";

export interface Parser {
  id: string;
  name: string;
  enabled: boolean;
  notifierId: string;
  conditionsMode: "ALL" | "ANY";
  state: ParserState;
  payloadTemplate: string;
  mailboxIds: string[];
  fields: ParserField[];
  conditions: ParserCondition[];
  templates: ParserTemplate[];
  createdAt: string;
  updatedAt: string;
}

export interface ParserInput {
  name: string;
  enabled?: boolean;
  notifierId: string;
  conditionsMode: string;
  mailboxIds: string[];
  fields: ParserField[];
  conditions: ParserCondition[];
  templates: { name: string; segments: Segment[] }[];
  payloadTemplate?: string;
}

export type NotifierKind = "ntfy" | "webhook";

export interface Notifier {
  id: string;
  name: string;
  kind: NotifierKind;
  url: string;
  topic?: string;
  hasToken: boolean;
  enabled: boolean;
  lastError?: string;
  createdAt: string;
  updatedAt: string;
}

export interface NotifierInput {
  name: string;
  kind: NotifierKind;
  url: string;
  topic?: string;
  token?: string;
  enabled?: boolean;
}

export type MatchStatus =
  "PENDING_DELIVERY" | "RETRYING" | "DELIVERED" | "FAILED_DELIVERY" | "FAILED_EXTRACTION";

export interface Diagnostic {
  templateId?: string;
  templateName?: string;
  field?: string;
  anchor?: string;
  reason: string;
}

export interface Match {
  id: string;
  parserId: string;
  parserName: string;
  messageId: string;
  templateId?: string;
  status: MatchStatus;
  document?: Record<string, string>;
  tied: boolean;
  tiedWith: string[];
  diagnostics: Diagnostic[];
  attempts: number;
  lastError?: string;
  nextAttemptAt?: string;
  deliveredAt?: string;
  createdAt: string;
  mailboxId: string;
  mailboxName: string;
  folder: string;
  subject: string;
  from: string;
  receivedAt: string;
}

export interface Preview {
  conditionsPassed: boolean;
  failures: Diagnostic[];
  tiedWith: string[];
  templateId?: string;
  templateName?: string;
  document?: Record<string, string>;
  payload?: unknown;
  payloadError?: string;
  draft?: boolean;
}

export interface DeliveryOutcome {
  delivered: boolean;
  attempts: number;
  status: string;
  error?: string;
}

export interface Settings {
  retentionDays: number;
  version: string;
}

export interface PageCursors {
  nextCursor: string | null;
  prevCursor: string | null;
}

export interface Paged<T> extends PageCursors {
  items: T[];
  total: number;
  limit: number;
  offset: number;
}
