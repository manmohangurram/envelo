import { describe, expect, it } from "vitest";
import {
  applyPage,
  goNextCursor,
  goPrevCursor,
  initialCursorState,
  pageRange,
  pageSummary,
} from "./paging";

describe("cursor paging", () => {
  it("walks next and prev with the tokens the server returned", () => {
    let state = initialCursorState();
    state = applyPage(state, { nextCursor: "n1", prevCursor: null, total: 5 });
    expect(state.cursor).toBeNull();

    state = goNextCursor(state);
    expect(state).toMatchObject({ cursor: "n1", pageIndex: 1 });
    state = applyPage(state, { nextCursor: "n2", prevCursor: "p1", total: 5 });

    state = goNextCursor(state);
    expect(state).toMatchObject({ cursor: "n2", pageIndex: 2 });
    state = applyPage(state, { nextCursor: null, prevCursor: "p2", total: 5 });

    state = goPrevCursor(state);
    expect(state).toMatchObject({ cursor: "p2", pageIndex: 1 });
  });

  it("ignores navigation when the edge token is missing", () => {
    const state = applyPage(initialCursorState(), {
      nextCursor: null,
      prevCursor: null,
      total: 0,
    });
    expect(goNextCursor(state)).toBe(state);
    expect(goPrevCursor(state)).toBe(state);
  });

  it("reports the visible range and summary from the page index", () => {
    const state = { ...initialCursorState(), pageIndex: 1, total: 142 };
    expect(pageRange(state, 50, 50)).toEqual({ start: 51, end: 100 });
    expect(pageRange({ ...state, pageIndex: 2 }, 42, 50)).toEqual({ start: 101, end: 142 });
    expect(pageRange(initialCursorState(), 0, 50)).toEqual({ start: 0, end: 0 });
    expect(pageSummary(state, 50, 50, "stored messages")).toBe(
      "Showing 51–100 of 142 stored messages",
    );
  });
});
