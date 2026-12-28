export interface PageCursors {
  nextCursor: string | null;
  prevCursor: string | null;
}

export interface CursorState {
  cursor: string | null;
  nextCursor: string | null;
  prevCursor: string | null;
  pageIndex: number;
  total: number;
}

export function initialCursorState(): CursorState {
  return { cursor: null, nextCursor: null, prevCursor: null, pageIndex: 0, total: 0 };
}

export function applyPage(state: CursorState, page: PageCursors & { total: number }): CursorState {
  return {
    ...state,
    nextCursor: page.nextCursor,
    prevCursor: page.prevCursor,
    total: page.total,
  };
}

export function goNextCursor(state: CursorState): CursorState {
  if (!state.nextCursor) return state;
  return { ...state, cursor: state.nextCursor, pageIndex: state.pageIndex + 1 };
}

export function goPrevCursor(state: CursorState): CursorState {
  if (!state.prevCursor) return state;
  return {
    ...state,
    cursor: state.prevCursor,
    pageIndex: Math.max(0, state.pageIndex - 1),
  };
}

export function pageRange(
  state: CursorState,
  count: number,
  limit: number,
): { start: number; end: number } {
  if (state.total === 0 || count === 0) return { start: 0, end: 0 };
  const start = state.pageIndex * limit + 1;
  return { start, end: Math.min(start + count - 1, state.total) };
}

export function pageSummary(
  state: CursorState,
  count: number,
  limit: number,
  noun: string,
): string {
  const { start, end } = pageRange(state, count, limit);
  return `Showing ${start}–${end} of ${state.total.toLocaleString("en-US")} ${noun}`;
}
