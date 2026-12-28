import { computed, ref } from "vue";
import {
  applyPage,
  goNextCursor,
  goPrevCursor,
  initialCursorState,
  pageSummary,
  type CursorState,
  type PageCursors,
} from "@/lib/paging";

export function useCursorPage(limit: number) {
  const state = ref<CursorState>(initialCursorState());

  const queryParams = computed(() =>
    state.value.cursor ? { limit, cursor: state.value.cursor } : { limit },
  );
  const hasPrevious = computed(() => state.value.prevCursor !== null);
  const hasNext = computed(() => state.value.nextCursor !== null);
  const total = computed(() => state.value.total);

  function reset(): void {
    state.value = initialCursorState();
  }

  function apply(page: PageCursors & { total: number }): void {
    state.value = applyPage(state.value, page);
  }

  function next(): void {
    state.value = goNextCursor(state.value);
  }

  function previous(): void {
    state.value = goPrevCursor(state.value);
  }

  function summary(count: number, noun: string): string {
    return pageSummary(state.value, count, limit, noun);
  }

  return { queryParams, hasPrevious, hasNext, total, reset, apply, next, previous, summary };
}
