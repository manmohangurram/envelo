import type { Segment } from "./types";

export interface Selection {
  start: number;
  end: number;
  field: string;
}

const maxPrefixAnchor = 80;
const maxSuffixAnchor = 80;
const maxBetweenAnchor = 200;

/**
 * Mirrors the server's composer: selections sorted by position become slot
 * segments, and the text around them becomes anchors. Kept in step with
 * internal/extract/compose.go so a template built here is one the server would
 * have built.
 */
export function compose(body: string, selections: Selection[]): Segment[] {
  if (selections.length === 0) throw new Error("nothing is selected");

  const sorted = [...selections].sort((a, b) => a.start - b.start);
  for (let i = 1; i < sorted.length; i++) {
    const previous = sorted[i - 1];
    const current = sorted[i];
    if (current.start < previous.end) {
      throw new Error(`selections for “${previous.field}” and “${current.field}” overlap`);
    }
    if (current.start === previous.end) {
      throw new Error(
        `selections for “${previous.field}” and “${current.field}” touch; leave one character between them`,
      );
    }
  }

  const segments: Segment[] = [];
  const prefix = anchorBefore(body.slice(0, sorted[0].start), maxPrefixAnchor);
  if (prefix) segments.push({ kind: "text", value: prefix });

  sorted.forEach((selection, index) => {
    segments.push({ kind: "slot", field: selection.field });
    const last = index === sorted.length - 1;
    if (last) {
      const suffix = anchorAfter(body.slice(selection.end), maxSuffixAnchor);
      if (suffix) segments.push({ kind: "text", value: suffix });
      return;
    }
    const next = sorted[index + 1];
    let between = body.slice(selection.end, next.start).trim();
    if (between.length > maxBetweenAnchor) {
      between = between.slice(0, maxBetweenAnchor).trimEnd();
    }
    segments.push({ kind: "text", value: between });
  });

  return segments;
}

function anchorBefore(text: string, limit: number): string {
  let trimmed = text.trim();
  if (trimmed.length > limit) trimmed = trimmed.slice(trimmed.length - limit);
  return trimmed.trimStart();
}

function anchorAfter(text: string, limit: number): string {
  const newline = text.indexOf("\n");
  let line = newline >= 0 ? text.slice(0, newline) : text;
  line = line.trim();
  if (line.length > limit) line = line.slice(0, limit).trimEnd();
  return line;
}
