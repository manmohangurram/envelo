export interface PayloadContext {
  parserId: string;
  parserName: string;
  messageId: string;
  messageMessageId?: string;
  from?: string;
  to?: string;
  cc?: string;
  subject?: string;
  sentAt?: string;
  receivedAt?: string;
  mailbox?: string;
  folder?: string;
  uid?: string;
  data?: Record<string, string>;
}

const MESSAGE_FIELDS = new Set([
  "id",
  "messageId",
  "from",
  "to",
  "cc",
  "subject",
  "sentAt",
  "receivedAt",
  "mailbox",
  "folder",
  "uid",
]);

/**
 * Mirrors the server's payload renderer: a quoted literal that is exactly one
 * placeholder becomes a JSON value, a placeholder inside a longer string is
 * escaped text, and a bare placeholder is a JSON value.
 */
export function renderPayload(template: string, ctx: PayloadContext): string {
  const textOf = (name: string): string => {
    if (name === "parser.id") return ctx.parserId;
    if (name === "parser.name") return ctx.parserName;
    if (name === "data") return JSON.stringify(ctx.data ?? {});
    if (name.startsWith("message.")) {
      const field = name.slice("message.".length);
      if (!MESSAGE_FIELDS.has(field)) throw new Error(`unknown placeholder {{${name}}}`);
      const map: Record<string, string | undefined> = {
        id: ctx.messageId,
        messageId: ctx.messageMessageId,
        from: ctx.from,
        to: ctx.to,
        cc: ctx.cc,
        subject: ctx.subject,
        sentAt: ctx.sentAt,
        receivedAt: ctx.receivedAt,
        mailbox: ctx.mailbox,
        folder: ctx.folder,
        uid: ctx.uid,
      };
      return map[field] ?? "";
    }
    if (name.startsWith("data.")) {
      const field = name.slice("data.".length);
      const value = ctx.data?.[field];
      if (value === undefined) throw new Error(`{{${name}}} is not in the document`);
      return value;
    }
    throw new Error(`unknown placeholder {{${name}}}`);
  };

  const encode = (name: string): string =>
    name === "data" ? JSON.stringify(ctx.data ?? {}) : JSON.stringify(textOf(name));

  let out = "";
  let inString = false;
  for (let i = 0; i < template.length;) {
    const char = template[i];

    if (!inString && char === '"') {
      const literal = wholeLiteral(template.slice(i));
      if (literal) {
        out += encode(literal.name);
        i += literal.width;
        continue;
      }
      inString = true;
      out += char;
      i++;
      continue;
    }

    if (inString) {
      if (char === "\\") {
        out += template.slice(i, i + 2);
        i += 2;
      } else if (char === '"') {
        inString = false;
        out += char;
        i++;
      } else if (template.startsWith("{{", i)) {
        const end = template.indexOf("}}", i);
        if (end < 0) throw new Error("the payload has an unclosed placeholder");
        const name = template.slice(i + 2, end).trim();
        out += JSON.stringify(textOf(name)).slice(1, -1);
        i = end + 2;
      } else {
        out += char;
        i++;
      }
      continue;
    }

    if (template.startsWith("{{", i)) {
      const end = template.indexOf("}}", i);
      if (end < 0) throw new Error("the payload has an unclosed placeholder");
      const name = template.slice(i + 2, end).trim();
      out += encode(name);
      i = end + 2;
      continue;
    }

    out += char;
    i++;
  }

  try {
    JSON.parse(out);
  } catch {
    throw new Error("the payload is not valid JSON after injection");
  }
  return out;
}

function wholeLiteral(text: string): { name: string; width: number } | null {
  if (text.length < 6 || text[0] !== '"') return null;
  const rest = text.slice(1);
  const trimmed = rest.replace(/^ +/, "");
  const offset = rest.length - trimmed.length;
  if (!trimmed.startsWith("{{")) return null;
  const end = trimmed.indexOf("}}");
  if (end < 0) return null;
  const name = trimmed.slice(2, end).trim();
  if (name === "" || /[{}]/.test(name)) return null;
  const afterRaw = trimmed.slice(end + 2);
  const after = afterRaw.replace(/^ +/, "");
  if (!after.startsWith('"')) return null;
  return {
    name,
    width: 1 + offset + end + 2 + (afterRaw.length - after.length) + 1,
  };
}
