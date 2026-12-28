import { describe, expect, it } from "vitest";
import { compose } from "./compose";

const body = "Your card was used for INR 4,500.00 at AMAZON on 29 Nov 2026.";

function slice(text: string): number {
  return body.indexOf(text);
}

describe("compose", () => {
  it("turns two selections into anchors and slots", () => {
    const amount = "4,500.00";
    const merchant = "AMAZON";
    const start = slice(amount);
    const merchantStart = slice(merchant);

    const segments = compose(body, [
      { start, end: start + amount.length, field: "amount" },
      { start: merchantStart, end: merchantStart + merchant.length, field: "merchant" },
    ]);

    expect(segments).toEqual([
      { kind: "text", value: "Your card was used for INR" },
      { kind: "slot", field: "amount" },
      { kind: "text", value: "at" },
      { kind: "slot", field: "merchant" },
      { kind: "text", value: "on 29 Nov 2026." },
    ]);
  });

  it("sorts selections made out of order", () => {
    const amount = "4,500.00";
    const merchant = "AMAZON";
    const a = slice(amount);
    const m = slice(merchant);

    const segments = compose(body, [
      { start: m, end: m + merchant.length, field: "merchant" },
      { start: a, end: a + amount.length, field: "amount" },
    ]);

    expect(segments.map((segment) => segment.kind)).toEqual([
      "text",
      "slot",
      "text",
      "slot",
      "text",
    ]);
  });

  it("refuses overlapping and touching selections", () => {
    expect(() =>
      compose(body, [
        { start: 0, end: 10, field: "a" },
        { start: 5, end: 12, field: "b" },
      ]),
    ).toThrow(/overlap/);

    expect(() =>
      compose(body, [
        { start: 0, end: 10, field: "a" },
        { start: 10, end: 12, field: "b" },
      ]),
    ).toThrow(/touch/);
  });

  it("refuses an empty selection set", () => {
    expect(() => compose(body, [])).toThrow(/nothing is selected/);
  });
});
