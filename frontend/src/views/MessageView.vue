<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppCard from "@/components/ui/AppCard.vue";
import AppPageHeader from "@/components/ui/AppPageHeader.vue";
import AppStamp from "@/components/ui/AppStamp.vue";
import { ApiError, api } from "@/lib/api";
import { utcClock, utcDate } from "@/lib/format";
import type { Mailbox, Match, Message, Parser } from "@/lib/types";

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

const route = useRoute();

const message = ref<Message | null>(null);
const mailboxes = ref<Mailbox[]>([]);
const parsers = ref<Parser[]>([]);
const matches = ref<Match[]>([]);
const body = ref("");
const loading = ref(true);
const error = ref("");
const bodyLoading = ref(false);
const bodyError = ref("");

const mailboxLabel = computed(
  () =>
    mailboxes.value.find((mailbox) => mailbox.id === message.value?.mailboxId)?.label ?? "Mailbox",
);

const evaluations = computed(() =>
  matches.value
    .filter((match) => match.messageId === message.value?.id)
    .map((match) => ({
      match,
      parser: parsers.value.find((parser) => parser.id === match.parserId),
    }))
    .filter((entry): entry is { match: Match; parser: Parser } => entry.parser !== undefined),
);

function conditionSummary(parser: Parser): string {
  if (parser.conditions.length === 0) return "Matches every message.";
  const joiner = parser.conditionsMode === "ALL" ? " AND " : " OR ";
  return parser.conditions
    .map((condition) => {
      const field = FIELD_LABELS[condition.field] ?? condition.field;
      const operator = OPERATOR_LABELS[condition.operator] ?? condition.operator;
      const value = /\s/.test(condition.value) ? `"${condition.value}"` : condition.value;
      return `${field} ${operator} ${value}`;
    })
    .join(joiner);
}

function evaluationText(parser: Parser): string {
  const count = parser.conditions.length;
  if (count === 0) return "Matches every message.";
  const noun = count === 1 ? "condition" : "conditions";
  const prefix =
    parser.conditionsMode === "ALL"
      ? `Passed all ${count} ${noun}`
      : `Passed any of ${count} ${noun}`;
  return `${prefix} (${conditionSummary(parser)}).`;
}

function receivedLabel(iso: string): string {
  return `${utcDate(iso)} · ${utcClock(iso).replace(/ UTC$/, "")} UTC`;
}

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  bodyError.value = "";
  try {
    const [messageResponse, mailboxList, parserList, matchPage] = await Promise.all([
      api.message(String(route.params.id)),
      api.mailboxes(),
      api.parsers({ limit: 200 }),
      api.matches({ limit: 200 }),
    ]);
    message.value = messageResponse.message;
    mailboxes.value = mailboxList.mailboxes;
    parsers.value = parserList.parsers;
    matches.value = matchPage.matches;
  } catch (failure) {
    error.value = failure instanceof Error ? failure.message : "Could not load the message.";
    loading.value = false;
    return;
  }
  loading.value = false;

  bodyLoading.value = true;
  try {
    const { body: text } = await api.messageBody(String(route.params.id));
    body.value = text;
  } catch (failure) {
    bodyError.value = failure instanceof ApiError ? failure.message : "Could not fetch the body.";
  } finally {
    bodyLoading.value = false;
  }
}

onMounted(load);
</script>

<template>
  <AppPageHeader title="Message" back-to="/mail" back-label="Back to Mail" truncate />

  <main class="flex-1 grid grid-cols-1 lg:grid-cols-12">
    <div v-if="error" class="lg:col-span-12 p-4 lg:p-8">
      <AppAlert layout="banner" title="Unable to load this message" :message="error">
        <template #action>
          <AppButton variant="error" @click="load">Reload</AppButton>
        </template>
      </AppAlert>
    </div>

    <template v-else>
      <section
        class="lg:col-span-7 px-4 lg:px-8 py-6 flex flex-col gap-6 border-b lg:border-b-0 lg:border-r border-light-outline-variant dark:border-dark-outline-variant"
      >
        <div v-if="loading" class="flex flex-col gap-6 animate-pulse motion-reduce:animate-none">
          <div
            class="h-32 w-full rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
          <div
            class="h-4 w-72 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
          <div
            class="h-48 w-full rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
        </div>

        <template v-else-if="message">
          <AppCard padded>
            <h2 class="font-title text-title-md">{{ message.subject || "(no subject)" }}</h2>
            <dl class="grid grid-cols-1 sm:grid-cols-2 gap-2 font-mono text-mono-sm">
              <div>
                <dt class="text-light-outline dark:text-dark-outline">From</dt>
                <dd class="break-all">{{ message.from }}</dd>
              </div>
              <div>
                <dt class="text-light-outline dark:text-dark-outline">To</dt>
                <dd class="break-all">{{ message.to || "—" }}</dd>
              </div>
              <div>
                <dt class="text-light-outline dark:text-dark-outline">Mailbox · Folder</dt>
                <dd>{{ mailboxLabel }} · {{ message.folder }}</dd>
              </div>
              <div>
                <dt class="text-light-outline dark:text-dark-outline">Received</dt>
                <dd class="tabular-nums">{{ receivedLabel(message.receivedAt) }}</dd>
              </div>
            </dl>
          </AppCard>

          <div class="flex flex-col gap-2">
            <div class="flex items-center justify-between gap-4">
              <span
                class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
                >Body (fetched live over IMAP, not stored)</span
              >
              <span
                class="font-mono text-mono-sm text-light-primary dark:text-dark-primary shrink-0"
                >Plain text</span
              >
            </div>

            <AppAlert v-if="bodyError" layout="banner" :message="bodyError">
              <template #action>
                <AppButton variant="error" @click="load">Retry</AppButton>
              </template>
            </AppAlert>

            <div
              v-else-if="bodyLoading"
              class="h-56 w-full rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high animate-pulse motion-reduce:animate-none"
            />

            <pre
              v-else
              class="rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest p-6 font-mono text-mono-md whitespace-pre-wrap text-light-on-surface dark:text-dark-on-surface"
              >{{ body }}</pre>
          </div>
        </template>
      </section>

      <aside
        class="lg:col-span-5 bg-light-surface-container-low dark:bg-dark-surface-container-low px-4 lg:px-8 py-6 flex flex-col gap-4"
      >
        <span
          class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
          >Parser evaluation</span
        >

        <div v-if="loading" class="flex flex-col gap-4 animate-pulse motion-reduce:animate-none">
          <div
            class="h-24 w-full rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
        </div>

        <template v-else-if="message">
          <AppCard
            v-for="entry in evaluations"
            :key="entry.match.id"
            tone="lowest"
            class="p-4 flex flex-col gap-2"
          >
            <div class="flex items-center justify-between gap-4">
              <span class="font-title text-title-md">{{ entry.parser.name }}</span>
              <AppStamp tone="ok">Matched</AppStamp>
            </div>
            <p
              class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >
              {{ evaluationText(entry.parser) }}
            </p>
          </AppCard>

          <AppCard
            v-if="evaluations.length === 0"
            tone="lowest"
            class="p-4 font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
          >
            No parser has evaluated this message yet.
          </AppCard>
        </template>
      </aside>
    </template>
  </main>
</template>
