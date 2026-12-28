import { describe, expect, it } from "vitest";
import {
  relative,
  segmentsText,
  statusLabel,
  statusStamp,
  utcClock,
  utcShort,
  utcStamp,
} from "./format";

describe("relative", () => {
  const now = new Date("2026-11-29T12:00:00Z");

  it("says just now under a minute", () => {
    expect(relative("2026-11-29T11:59:30Z", now)).toBe("just now");
  });

  it("counts minutes and hours", () => {
    expect(relative("2026-11-29T11:58:00Z", now)).toBe("2m ago");
    expect(relative("2026-11-29T09:00:00Z", now)).toBe("3h ago");
  });

  it("falls back to a date", () => {
    expect(relative("2026-10-01T09:00:00Z", now)).toBe("1 Oct 2026");
  });

  it("handles a missing value", () => {
    expect(relative(undefined, now)).toBe("—");
  });
});

describe("utcStamp", () => {
  it("renders UTC, never the local offset", () => {
    expect(utcStamp("2026-11-29T05:44:00Z")).toBe("29 Nov 2026 · 05:44:00Z");
    expect(utcStamp("2026-11-29T11:14:00+05:30")).toBe("29 Nov 2026 · 05:44:00Z");
  });
});

describe("utcShort", () => {
  it("renders day, month, time and UTC", () => {
    expect(utcShort("2026-11-29T14:22:00Z")).toBe("29 Nov 14:22 UTC");
  });
});

describe("utcClock", () => {
  it("renders day, month, seconds and UTC", () => {
    expect(utcClock("2026-11-29T14:12:04Z")).toBe("29 Nov 14:12:04 UTC");
  });
});

describe("statusLabel", () => {
  it("names every delivery state", () => {
    expect(statusLabel("DELIVERED")).toBe("delivered");
    expect(statusLabel("FAILED_EXTRACTION")).toBe("extraction failed");
  });
});

describe("statusStamp", () => {
  it("pairs a status with a tone, icon and word", () => {
    expect(statusStamp("DELIVERED")).toEqual({
      tone: "ok",
      icon: "check_circle",
      label: "Delivered",
    });
    expect(statusStamp("FAILED_DELIVERY").tone).toBe("bad");
    expect(statusStamp("RETRYING").icon).toBe("sync");
  });
});

describe("segmentsText", () => {
  it("shows slots as bracketed fields", () => {
    expect(
      segmentsText([
        { kind: "text", value: "INR " },
        { kind: "slot", field: "amount" },
        { kind: "text", value: " at " },
        { kind: "slot", field: "merchant" },
      ]),
    ).toBe("INR [amount] at [merchant]");
  });
});
