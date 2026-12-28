import { describe, expect, it } from "vitest";
import { renderPayload } from "./payload";

const ctx = {
  parserId: "p_1",
  parserName: "HDFC Card Spend",
  messageId: "m_1",
  subject: "Your card was used",
  receivedAt: "2026-11-29T14:22:08Z",
  data: { amount: "INR 4,500.00" },
};

describe("renderPayload", () => {
  it("injects quoted placeholders as text and bare data as JSON", () => {
    const rendered = renderPayload(
      `{
  "parser": "{{parser.name}}",
  "subject": "{{message.subject}}",
  "note": "card {{data.amount}}",
  "document": {{data}}
}`,
      ctx,
    );
    expect(JSON.parse(rendered)).toEqual({
      parser: "HDFC Card Spend",
      subject: "Your card was used",
      note: "card INR 4,500.00",
      document: { amount: "INR 4,500.00" },
    });
  });

  it("turns a quoted whole placeholder into its JSON value", () => {
    const rendered = renderPayload(`{"data": "{{data}}"}`, ctx);
    expect(JSON.parse(rendered)).toEqual({ data: { amount: "INR 4,500.00" } });
  });

  it("fails on unknown placeholders", () => {
    expect(() => renderPayload(`{"x": "{{match.id}}"}`, ctx)).toThrow("unknown placeholder");
  });
});
