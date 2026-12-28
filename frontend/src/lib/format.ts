import type { MatchStatus, ParserState, Segment } from "./types";

const months = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

export function relative(iso: string | undefined, now = new Date()): string {
  if (!iso) return "—";
  const at = new Date(iso);
  const seconds = Math.round((now.getTime() - at.getTime()) / 1000);
  if (Number.isNaN(seconds)) return "—";
  if (seconds < 45) return "just now";
  if (seconds < 90) return "1m ago";
  const minutes = Math.round(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.round(minutes / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.round(hours / 24);
  if (days < 30) return `${days}d ago`;
  return utcDate(iso);
}

export function utcDate(iso: string | undefined): string {
  if (!iso) return "—";
  const at = new Date(iso);
  if (Number.isNaN(at.getTime())) return iso;
  return `${at.getUTCDate()} ${months[at.getUTCMonth()]} ${at.getUTCFullYear()}`;
}

export function utcClock(iso: string | undefined): string {
  if (!iso) return "—";
  const at = new Date(iso);
  if (Number.isNaN(at.getTime())) return iso;
  return `${at.getUTCDate()} ${months[at.getUTCMonth()]} ${pad(at.getUTCHours())}:${pad(at.getUTCMinutes())}:${pad(at.getUTCSeconds())} UTC`;
}

export function utcShort(iso: string | undefined): string {
  if (!iso) return "—";
  const at = new Date(iso);
  if (Number.isNaN(at.getTime())) return iso;
  return `${at.getUTCDate()} ${months[at.getUTCMonth()]} ${pad(at.getUTCHours())}:${pad(at.getUTCMinutes())} UTC`;
}

export function utcStamp(iso: string | undefined): string {
  if (!iso) return "—";
  const at = new Date(iso);
  if (Number.isNaN(at.getTime())) return iso;
  const time = `${pad(at.getUTCHours())}:${pad(at.getUTCMinutes())}:${pad(at.getUTCSeconds())}`;
  return `${utcDate(iso)} · ${time}Z`;
}

function pad(value: number): string {
  return String(value).padStart(2, "0");
}

export function statusLabel(status: MatchStatus): string {
  switch (status) {
    case "DELIVERED":
      return "delivered";
    case "PENDING_DELIVERY":
      return "pending";
    case "RETRYING":
      return "retrying";
    case "FAILED_DELIVERY":
      return "delivery failed";
    case "FAILED_EXTRACTION":
      return "extraction failed";
  }
}

export function statusTone(status: MatchStatus): "ok" | "warn" | "bad" | "mute" {
  switch (status) {
    case "DELIVERED":
      return "ok";
    case "PENDING_DELIVERY":
      return "mute";
    case "RETRYING":
      return "warn";
    case "FAILED_DELIVERY":
    case "FAILED_EXTRACTION":
      return "bad";
  }
}

export interface StatusStamp {
  tone: "ok" | "warn" | "bad" | "mute";
  icon: string;
  label: string;
}

export function statusStamp(status: MatchStatus): StatusStamp {
  switch (status) {
    case "DELIVERED":
      return { tone: "ok", icon: "check_circle", label: "Delivered" };
    case "PENDING_DELIVERY":
      return { tone: "mute", icon: "schedule", label: "Pending" };
    case "RETRYING":
      return { tone: "warn", icon: "sync", label: "Retrying" };
    case "FAILED_DELIVERY":
      return { tone: "bad", icon: "error", label: "Failed" };
    case "FAILED_EXTRACTION":
      return { tone: "bad", icon: "error", label: "Extraction failed" };
  }
}

export function stateLabel(state: ParserState): string {
  switch (state) {
    case "OK":
      return "running";
    case "INCOMPLETE":
      return "incomplete";
    case "NO_TEMPLATES":
      return "not taught";
  }
}

export function stateTone(state: ParserState): "ok" | "warn" | "mute" {
  switch (state) {
    case "OK":
      return "ok";
    case "INCOMPLETE":
      return "warn";
    case "NO_TEMPLATES":
      return "mute";
  }
}

export function segmentsText(segments: Segment[]): string {
  return segments
    .map((segment) =>
      segment.kind === "slot" ? `[${segment.field ?? "?"}]` : (segment.value ?? ""),
    )
    .join("");
}

export function conditionText(field: string, operator: string, value: string): string {
  return `${field} ${operator} “${value}”`;
}
