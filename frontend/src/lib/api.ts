import type {
  DeliveryOutcome,
  Mailbox,
  MailboxInput,
  Match,
  Message,
  Notifier,
  NotifierInput,
  Paged,
  Parser,
  ParserInput,
  Preview,
  Segment,
  Settings,
  User,
} from "./types";

const base = import.meta.env.DEV ? "http://localhost:8080" : "";

export class ApiError extends Error {
  readonly code: string;
  readonly status: number;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.code = code;
    this.status = status;
  }
}

interface RequestOptions {
  method?: string;
  body?: unknown;
  idempotent?: boolean;
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = {};
  if (options.body !== undefined) headers["Content-Type"] = "application/json";
  // One key per submit intent: the server replays its first answer, so a
  // double-click cannot create two rows.
  if (options.idempotent) headers["Idempotency-Key"] = crypto.randomUUID();

  const response = await fetch(base + path, {
    method: options.method ?? "GET",
    credentials: "include",
    headers,
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  });

  if (response.status === 204) return undefined as T;

  const text = await response.text();
  const data = text ? JSON.parse(text) : undefined;
  if (!response.ok) {
    throw new ApiError(
      response.status,
      data?.code ?? "unknown",
      data?.message ?? "Request failed.",
    );
  }
  return data as T;
}

function query(params: Record<string, string | number | undefined>): string {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== "") search.set(key, String(value));
  }
  const encoded = search.toString();
  return encoded ? `?${encoded}` : "";
}

export const api = {
  health: () =>
    request<{ status: string; version: string; platform?: string; time: string }>("/api/health"),
  me: () => request<{ setupRequired: boolean; user: User | null }>("/api/auth/me"),
  setup: (username: string, password: string) =>
    request<{ user: User }>("/api/setup", { method: "POST", body: { username, password } }),
  login: (username: string, password: string) =>
    request<{ user: User }>("/api/auth/login", { method: "POST", body: { username, password } }),
  logout: () => request<void>("/api/auth/logout", { method: "POST" }),
  changePassword: (current: string, next: string) =>
    request<void>("/api/auth/password", { method: "PUT", body: { current, next } }),

  mailboxes: () => request<{ mailboxes: Mailbox[] }>("/api/mailboxes"),
  mailbox: (id: string) => request<{ mailbox: Mailbox }>(`/api/mailboxes/${id}`),
  createMailbox: (input: MailboxInput) =>
    request<{ mailbox: Mailbox }>("/api/mailboxes", {
      method: "POST",
      body: input,
      idempotent: true,
    }),
  updateMailbox: (id: string, input: MailboxInput) =>
    request<{ mailbox: Mailbox }>(`/api/mailboxes/${id}`, { method: "PUT", body: input }),
  deleteMailbox: (id: string) => request<void>(`/api/mailboxes/${id}`, { method: "DELETE" }),
  testMailbox: (id: string) =>
    request<{ folders: { name: string; delimiter: string }[] }>(`/api/mailboxes/${id}/test`, {
      method: "POST",
    }),
  pollMailbox: (id: string) =>
    request<{
      stored: number;
      skipped: boolean;
      folders: { folder: string; stored: number; reset: boolean; error: string }[];
    }>(`/api/mailboxes/${id}/poll`, { method: "POST" }),

  messages: (
    params: {
      mailbox?: string;
      parser?: string;
      q?: string;
      limit?: number;
      offset?: number;
      cursor?: string;
    } = {},
  ) =>
    request<{
      messages: Message[];
      total: number;
      limit: number;
      offset: number;
      nextCursor: string | null;
      prevCursor: string | null;
    }>(`/api/messages${query(params)}`),
  message: (id: string) => request<{ message: Message }>(`/api/messages/${id}`),
  messageBody: (id: string) => request<{ body: string }>(`/api/messages/${id}/body`),

  parsers: (params: { limit?: number; offset?: number; cursor?: string } = {}) =>
    request<{
      parsers: Parser[];
      total: number;
      limit: number;
      offset: number;
      nextCursor: string | null;
      prevCursor: string | null;
    }>(`/api/parsers${query(params)}`),
  parser: (id: string) => request<{ parser: Parser }>(`/api/parsers/${id}`),
  createParser: (input: ParserInput) =>
    request<{ parser: Parser }>("/api/parsers", { method: "POST", body: input, idempotent: true }),
  updateParser: (id: string, input: ParserInput) =>
    request<{ parser: Parser }>(`/api/parsers/${id}`, { method: "PUT", body: input }),
  deleteParser: (id: string) => request<void>(`/api/parsers/${id}`, { method: "DELETE" }),
  addTemplate: (id: string, name: string, segments: Segment[]) =>
    request<{ parser: Parser }>(`/api/parsers/${id}/templates`, {
      method: "POST",
      body: { name, segments },
      idempotent: true,
    }),
  deleteTemplate: (id: string, templateId: string) =>
    request<{ parser: Parser }>(`/api/parsers/${id}/templates/${templateId}`, { method: "DELETE" }),
  preview: (id: string, messageId: string, draft?: { name: string; segments: Segment[] }) =>
    request<Preview>(`/api/parsers/${id}/preview`, {
      method: "POST",
      body: draft ? { messageId, draft } : { messageId },
    }),

  matches: (
    params: {
      parser?: string;
      status?: string;
      limit?: number;
      offset?: number;
      cursor?: string;
    } = {},
  ) =>
    request<{
      matches: Match[];
      total: number;
      limit: number;
      offset: number;
      nextCursor: string | null;
      prevCursor: string | null;
    }>(`/api/matches${query(params)}`),
  match: (id: string) => request<{ match: Match }>(`/api/matches/${id}`),
  retryMatch: (id: string) =>
    request<{ delivery: DeliveryOutcome }>(`/api/matches/${id}/retry`, { method: "POST" }),

  notifiers: () => request<{ notifiers: Notifier[] }>("/api/notifiers"),
  createNotifier: (input: NotifierInput) =>
    request<{ notifier: Notifier }>("/api/notifiers", {
      method: "POST",
      body: input,
      idempotent: true,
    }),
  updateNotifier: (id: string, input: NotifierInput) =>
    request<{ notifier: Notifier }>(`/api/notifiers/${id}`, { method: "PUT", body: input }),
  deleteNotifier: (id: string) => request<void>(`/api/notifiers/${id}`, { method: "DELETE" }),
  testNotifier: (id: string) =>
    request<{ result: { ok: boolean; status: number; detail: string } }>(
      `/api/notifiers/${id}/test`,
      {
        method: "POST",
      },
    ),

  settings: () => request<{ settings: Settings }>("/api/settings"),
  updateSettings: (retentionDays: number) =>
    request<{ settings: Settings }>("/api/settings", { method: "PUT", body: { retentionDays } }),
};
