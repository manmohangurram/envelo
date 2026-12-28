<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import ParserWizard from "@/components/ParserWizard.vue";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppCard from "@/components/ui/AppCard.vue";
import AppEmptyState from "@/components/ui/AppEmptyState.vue";
import AppPageHeader from "@/components/ui/AppPageHeader.vue";
import AppPager from "@/components/ui/AppPager.vue";
import AppStamp from "@/components/ui/AppStamp.vue";
import { useCursorPage } from "@/composables/useCursorPage";
import { api } from "@/lib/api";
import { relative } from "@/lib/format";
import type { Mailbox, Match, Parser } from "@/lib/types";

interface StampSpec {
  tone: "ok" | "warn" | "bad" | "mute";
  icon: string;
  label: string;
}

interface TextSegment {
  text: string;
  mono?: boolean;
}

const FIELD_LABELS: Record<string, string> = {
  from: "From",
  to: "To",
  cc: "Cc",
  subject: "Subject",
};

const OPERATOR_LABELS: Record<string, string> = {
  equals: "equals",
  contains: "contains",
  startsWith: "starts with",
  endsWith: "ends with",
  matches: "matches",
};

const router = useRouter();

const parsers = ref<Parser[]>([]);
const allParsers = ref<Parser[]>([]);
const mailboxes = ref<Mailbox[]>([]);
const matches = ref<Match[]>([]);
const limit = 25;
const loading = ref(true);
const error = ref("");
const creating = ref(false);

const pager = useCursorPage(limit);
const { queryParams, hasPrevious, hasNext, total: pageTotal } = pager;

const latestByParser = computed(() => {
  const map = new Map<string, Match>();
  for (const match of matches.value) {
    if (!map.has(match.parserId)) map.set(match.parserId, match);
  }
  return map;
});

const tiedByParser = computed(() => {
  const map = new Map<string, Match>();
  for (const match of matches.value) {
    if (match.tied && !map.has(match.parserId)) map.set(match.parserId, match);
  }
  return map;
});

function stampFor(parser: Parser): StampSpec {
  if (parser.state !== "OK") {
    return { tone: "mute", icon: "pending", label: "Incomplete" };
  }
  if (!parser.enabled) {
    return { tone: "mute", icon: "pause", label: "Paused" };
  }
  const latest = latestByParser.value.get(parser.id);
  if (latest && latest.status.startsWith("FAILED")) {
    return { tone: "bad", icon: "error", label: "Failing" };
  }
  const tied = tiedByParser.value.get(parser.id);
  if (tied) {
    return {
      tone: "warn",
      icon: "call_split",
      label: `Tie · ${tied.tiedWith.length + 1} templates`,
    };
  }
  return { tone: "ok", icon: "check_circle", label: "Running" };
}

const stats = computed(() => {
  const counts = { tie: 0, failing: 0, healthy: 0, incomplete: 0, paused: 0 };
  for (const parser of allParsers.value) {
    const stamp = stampFor(parser);
    if (stamp.label.startsWith("Tie")) counts.tie++;
    else if (stamp.label === "Failing") counts.failing++;
    else if (stamp.label === "Running") counts.healthy++;
    else if (stamp.label === "Paused") counts.paused++;
    else counts.incomplete++;
  }
  const parts: string[] = [];
  if (counts.tie) parts.push(`${counts.tie} tie`);
  if (counts.failing) parts.push(`${counts.failing} failing`);
  parts.push(`${counts.healthy} healthy`);
  if (counts.incomplete) parts.push(`${counts.incomplete} incomplete`);
  if (counts.paused) parts.push(`${counts.paused} paused`);
  return parts.join(" · ");
});

const summary = computed(() => {
  const count = pageTotal.value;
  const mailboxCount = mailboxes.value.length;
  return `${count} parser${count === 1 ? "" : "s"} configured across ${mailboxCount} mailbox${mailboxCount === 1 ? "" : "es"}. Evaluated in order on each new message.`;
});

const pagerSummary = computed(() => pager.summary(parsers.value.length, "parsers"));

function lastMatch(parser: Parser): string | undefined {
  const latest = latestByParser.value.get(parser.id);
  return latest ? relative(latest.createdAt) : undefined;
}

function conditionSummary(parser: Parser): TextSegment[] {
  if (parser.conditions.length === 0) return [{ text: "Matches every message." }];
  const joiner = parser.conditionsMode === "ALL" ? "AND" : "OR";
  const segments: TextSegment[] = [{ text: `${parser.conditionsMode}: ` }];
  parser.conditions.forEach((condition, index) => {
    if (index > 0) segments.push({ text: ` ${joiner} ` });
    const field = FIELD_LABELS[condition.field] ?? condition.field;
    const operator = OPERATOR_LABELS[condition.operator] ?? condition.operator;
    segments.push({ text: `${field} ${operator} ` });
    const value = /\s/.test(condition.value) ? `"${condition.value}"` : condition.value;
    segments.push({ text: value, mono: true });
  });
  return segments;
}

// The head stats summarise every parser, so when the list is paged they walk
// the remaining cursor pages once instead of counting the visible page only.
async function allParsersForStats(): Promise<Parser[]> {
  const all: Parser[] = [];
  let cursor: string | null = null;
  for (;;) {
    const chunk = await api.parsers(cursor ? { limit: 200, cursor } : { limit: 200 });
    all.push(...chunk.parsers);
    cursor = chunk.nextCursor;
    if (!cursor) return all;
  }
}

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const [parserPage, mailboxList, matchPage] = await Promise.all([
      api.parsers(queryParams.value),
      api.mailboxes(),
      api.matches({ limit: 200 }),
    ]);
    parsers.value = parserPage.parsers;
    pager.apply(parserPage);
    mailboxes.value = mailboxList.mailboxes;
    matches.value = matchPage.matches;
    allParsers.value =
      parserPage.total > parserPage.parsers.length
        ? await allParsersForStats()
        : parserPage.parsers;
  } catch (failure) {
    error.value = failure instanceof Error ? failure.message : "Could not load parsers.";
  } finally {
    loading.value = false;
  }
}

function goNext(): void {
  pager.next();
  load();
}

function goPrevious(): void {
  pager.previous();
  load();
}

onMounted(load);
</script>

<template>
  <AppPageHeader title="Parsers" truncate>
    <AppButton icon="add" @click="creating = true">Create parser</AppButton>
  </AppPageHeader>

  <ParserWizard
    :open="creating"
    @close="creating = false"
    @created="(id) => router.push(`/parsers/${id}`)"
  />

  <main class="flex-1 px-4 lg:px-8 py-6 flex flex-col gap-6">
    <AppAlert v-if="error" layout="banner" title="Unable to load parsers" :message="error">
      <template #action>
        <AppButton variant="error" @click="load">Retry</AppButton>
      </template>
    </AppAlert>

    <div v-else-if="loading" class="flex flex-col gap-6 animate-pulse motion-reduce:animate-none">
      <div
        class="h-5 w-72 max-w-full rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
      />
      <div
        class="rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low divide-y divide-light-outline-variant dark:divide-dark-outline-variant"
      >
        <div v-for="i in 4" :key="i" class="p-6 flex flex-col gap-2">
          <div
            class="h-5 w-48 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
          <div
            class="h-4 w-96 max-w-full rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
        </div>
      </div>
    </div>

    <AppEmptyState
      v-else-if="parsers.length === 0"
      icon="schema"
      title="No parsers yet"
      message="A parser declares the fields it extracts, the conditions that select mail, and how it delivers."
    >
      <AppButton icon="add" size="lg" @click="creating = true">Create parser</AppButton>
    </AppEmptyState>

    <template v-else>
      <div class="flex flex-wrap items-center justify-between gap-4">
        <p
          class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
        >
          {{ summary }}
        </p>
        <span
          class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
          >{{ stats }}</span
        >
      </div>

      <AppCard divided>
        <router-link
          v-for="parser in parsers"
          :key="parser.id"
          :to="`/parsers/${parser.id}`"
          class="p-6 flex flex-col lg:flex-row lg:items-center justify-between gap-4 hover:bg-light-surface-container dark:hover:bg-dark-surface-container transition-colors duration-[120ms]"
        >
          <div class="flex flex-col gap-1 min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="font-title text-title-md">{{ parser.name }}</span>
              <AppStamp :tone="stampFor(parser).tone" :icon="stampFor(parser).icon">{{
                stampFor(parser).label
              }}</AppStamp>
            </div>
            <p
              class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate"
            >
              <span
                v-for="(segment, index) in conditionSummary(parser)"
                :key="index"
                :class="segment.mono ? 'font-mono' : ''"
                >{{ segment.text }}</span
              >
            </p>
          </div>
          <div class="flex items-center gap-8 shrink-0">
            <div class="flex flex-col items-end">
              <span
                class="font-label text-label-sm uppercase text-light-outline dark:text-dark-outline"
                >Templates</span
              >
              <span class="font-mono text-mono-md tabular-nums">{{ parser.templates.length }}</span>
            </div>
            <div class="flex flex-col items-end min-w-[96px]">
              <span
                class="font-label text-label-sm uppercase text-light-outline dark:text-dark-outline"
                >Last match</span
              >
              <span
                v-if="lastMatch(parser)"
                class="font-mono text-mono-sm tabular-nums text-light-on-surface-variant dark:text-dark-on-surface-variant"
                >{{ lastMatch(parser) }}</span
              >
              <span
                v-else
                class="font-mono text-mono-sm tabular-nums text-light-outline dark:text-dark-outline"
                >Never</span
              >
            </div>
            <span
              class="material-symbols-outlined text-[18px] text-light-on-surface-variant dark:text-dark-on-surface-variant"
              aria-hidden="true"
              >arrow_forward</span
            >
          </div>
        </router-link>
      </AppCard>

      <AppPager
        v-if="pageTotal > limit"
        :summary="pagerSummary"
        :has-previous="hasPrevious"
        :has-next="hasNext"
        @previous="goPrevious"
        @next="goNext"
      />
    </template>
  </main>
</template>
