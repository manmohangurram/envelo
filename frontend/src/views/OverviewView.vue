<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import AppStamp from "@/components/ui/AppStamp.vue";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppCard from "@/components/ui/AppCard.vue";
import AppEmptyState from "@/components/ui/AppEmptyState.vue";
import AppPageHeader from "@/components/ui/AppPageHeader.vue";
import AppTable from "@/components/ui/AppTable.vue";
import { api } from "@/lib/api";
import { relative, statusStamp, utcStamp } from "@/lib/format";
import type { Mailbox, Match, Parser } from "@/lib/types";
import { useToaster } from "@/composables/useToaster";

interface AttentionItem {
  key: string;
  tone: "ok" | "warn" | "bad" | "mute";
  icon: string;
  stamp: string;
  title: string;
  meta: string;
  action: { label: string; to?: string; run?: () => Promise<void> };
}

const router = useRouter();
const { push: toast } = useToaster();

const matches = ref<Match[]>([]);
const parsers = ref<Parser[]>([]);
const mailboxes = ref<Mailbox[]>([]);
const loading = ref(true);
const error = ref("");
const busyKey = ref<string | null>(null);

const today = computed(() => {
  const start = new Date();
  start.setUTCHours(0, 0, 0, 0);
  return matches.value.filter((match) => new Date(match.createdAt) >= start);
});

const deliveredToday = computed(
  () => today.value.filter((match) => match.status === "DELIVERED").length,
);
const failedToday = computed(
  () => today.value.filter((match) => match.status.startsWith("FAILED")).length,
);
const retrying = computed(
  () => matches.value.filter((match) => match.status === "RETRYING").length,
);
const running = computed(
  () => parsers.value.filter((parser) => parser.enabled && parser.state === "OK").length,
);
const recent = computed(() => matches.value.slice(0, 3));
const showEmpty = computed(() => parsers.value.length === 0 && matches.value.length === 0);

const attention = computed<AttentionItem[]>(() => {
  const items: AttentionItem[] = [];
  for (const match of matches.value) {
    if (match.status === "FAILED_DELIVERY") {
      items.push({
        key: `match-${match.id}`,
        tone: "bad",
        icon: "error",
        stamp: "Failed",
        title: `${match.parserName} · ${match.lastError || "Delivery failed"}`,
        meta: `Match #${match.id.slice(0, 8)} · ${match.attempts}/3 attempts exhausted · ${relative(match.createdAt)}`,
        action: { label: "Retry delivery", run: () => retryDelivery(match) },
      });
    } else if (match.status === "FAILED_EXTRACTION") {
      items.push({
        key: `match-${match.id}`,
        tone: "bad",
        icon: "error",
        stamp: "Failed",
        title: `${match.parserName} · ${match.lastError || "Template did not match the email"}`,
        meta: `Match #${match.id.slice(0, 8)} · ${relative(match.createdAt)}`,
        action: { label: "Open match", to: `/matches/${match.id}` },
      });
    }
    if (match.tied) {
      items.push({
        key: `tie-${match.id}`,
        tone: "warn",
        icon: "call_split",
        stamp: "Tie",
        title: `${match.parserName} · ${match.tiedWith.length} templates both completed on last email`,
        meta: `${match.tiedWith.join(" and ")} · Delete one to resolve`,
        action: { label: "Inspect templates", to: `/parsers/${match.parserId}` },
      });
    }
  }
  for (const parser of parsers.value) {
    if (parser.state === "INCOMPLETE") {
      items.push({
        key: `parser-${parser.id}`,
        tone: "warn",
        icon: "warning",
        stamp: "Incomplete",
        title: `${parser.name} · a template no longer maps every field`,
        meta: "Parser · open to fix",
        action: { label: "Open parser", to: `/parsers/${parser.id}` },
      });
    }
  }
  for (const mailbox of mailboxes.value) {
    if (mailbox.lastError) {
      items.push({
        key: `mailbox-${mailbox.id}`,
        tone: "bad",
        icon: "wifi_off",
        stamp: "IMAP Error",
        title: `${mailbox.label} (${mailbox.host}:${mailbox.port}) · ${mailbox.lastError}`,
        meta: mailbox.lastPolledAt
          ? `Last successful poll ${relative(mailbox.lastPolledAt)}`
          : "Never polled successfully",
        action: { label: "Test connection", run: () => testConnection(mailbox) },
      });
    }
  }
  return items;
});

const attentionCount = computed(
  () => `${attention.value.length} ${attention.value.length === 1 ? "item" : "items"}`,
);

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const [parserList, matchPage, mailboxList] = await Promise.all([
      api.parsers({ limit: 200 }),
      api.matches({ limit: 200 }),
      api.mailboxes(),
    ]);
    parsers.value = parserList.parsers;
    matches.value = matchPage.matches;
    mailboxes.value = mailboxList.mailboxes;
  } catch (failure) {
    error.value = failure instanceof Error ? failure.message : "Could not load the overview.";
  } finally {
    loading.value = false;
  }
}

async function retryDelivery(match: Match): Promise<void> {
  busyKey.value = `match-${match.id}`;
  try {
    const { delivery } = await api.retryMatch(match.id);
    if (delivery.delivered) toast("Delivery retried.", "ok");
    else toast(delivery.error || `Delivery still failing (${delivery.status}).`, "bad");
    await load();
  } catch (failure) {
    toast(failure instanceof Error ? failure.message : "Retry failed.", "bad");
  } finally {
    busyKey.value = null;
  }
}

async function testConnection(mailbox: Mailbox): Promise<void> {
  busyKey.value = `mailbox-${mailbox.id}`;
  try {
    await api.testMailbox(mailbox.id);
    toast(`${mailbox.label} connected.`, "ok");
    await load();
  } catch (failure) {
    toast(failure instanceof Error ? failure.message : "Connection failed.", "bad");
    await load();
  } finally {
    busyKey.value = null;
  }
}

function openMatch(id: string): void {
  router.push(`/matches/${id}`);
}

onMounted(load);
</script>

<template>
  <AppPageHeader title="Dashboard" truncate />

  <main class="flex-1 px-4 lg:px-8 py-6 flex flex-col gap-8">
    <AppAlert
      v-if="error"
      layout="banner"
      title="Unable to load dashboard summary"
      :message="error"
    >
      <template #action>
        <AppButton variant="error" @click="load">Retry</AppButton>
      </template>
    </AppAlert>

    <div v-else-if="loading" class="flex flex-col gap-8 animate-pulse motion-reduce:animate-none">
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
        <div
          class="lg:col-span-5 h-[132px] rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
        />
        <div class="lg:col-span-7 grid grid-cols-3 gap-4">
          <div
            class="h-[132px] rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
          <div
            class="h-[132px] rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
          <div
            class="h-[132px] rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
        </div>
      </div>
      <div
        class="h-[220px] rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
      />
    </div>

    <AppEmptyState
      v-else-if="showEmpty"
      icon="inbox"
      title="No parsers running yet"
      message="Connect a mailbox and create your first parser to start extracting JSON documents from incoming mail."
    >
      <AppButton to="/parsers" icon="add" size="lg">Create parser</AppButton>
    </AppEmptyState>

    <div v-else class="flex flex-col gap-8">
      <section class="grid grid-cols-1 lg:grid-cols-12 gap-4 items-stretch">
        <AppCard tag="article" class="lg:col-span-5 p-6 flex flex-col justify-between gap-4">
          <span
            class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >Documents delivered today</span
          >
          <div class="flex items-baseline gap-4">
            <span
              class="font-display text-display-xl-mobile lg:text-display-xl tabular-nums text-light-on-surface dark:text-dark-on-surface"
              >{{ deliveredToday }}</span
            >
            <span
              class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >since 00:00 UTC</span
            >
          </div>
        </AppCard>

        <div class="lg:col-span-7 grid grid-cols-3 gap-4">
          <AppCard tag="article" class="p-6 flex flex-col justify-between gap-2">
            <span
              class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >Failed</span
            >
            <div class="flex items-center justify-between gap-2">
              <span
                class="font-headline text-headline-lg-mobile lg:text-headline-lg tabular-nums text-light-error dark:text-dark-error"
                >{{ failedToday }}</span
              >
              <span
                class="inline-flex items-center gap-1 px-2 py-1 rounded-sm bg-light-error-container dark:bg-dark-error-container text-light-on-error-container dark:text-dark-on-error-container font-label text-label-sm uppercase"
              >
                <span class="material-symbols-outlined text-[14px]" aria-hidden="true">error</span>
                <span class="hidden sm:inline">Action</span>
              </span>
            </div>
          </AppCard>
          <AppCard tag="article" class="p-6 flex flex-col justify-between gap-2">
            <span
              class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >Retrying</span
            >
            <div class="flex items-center justify-between gap-2">
              <span
                class="font-headline text-headline-lg-mobile lg:text-headline-lg tabular-nums text-light-warning dark:text-dark-warning"
                >{{ retrying }}</span
              >
              <span
                class="inline-flex items-center gap-1 px-2 py-1 rounded-sm bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container font-label text-label-sm uppercase"
              >
                <span class="material-symbols-outlined text-[14px]" aria-hidden="true">sync</span>
                <span class="hidden sm:inline">Queued</span>
              </span>
            </div>
          </AppCard>
          <AppCard tag="article" class="p-6 flex flex-col justify-between gap-2">
            <span
              class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >Parsers running</span
            >
            <div class="flex items-center justify-between gap-2">
              <span
                class="font-headline text-headline-lg-mobile lg:text-headline-lg tabular-nums"
                >{{ running }}</span
              >
              <span
                class="inline-flex items-center gap-1 px-2 py-1 rounded-sm bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container font-label text-label-sm uppercase"
              >
                <span class="material-symbols-outlined text-[14px]" aria-hidden="true"
                  >play_arrow</span
                >
                <span class="hidden sm:inline">Active</span>
              </span>
            </div>
          </AppCard>
        </div>
      </section>

      <section v-if="attention.length" class="flex flex-col gap-4">
        <div class="flex items-center justify-between">
          <h2 class="font-title text-title-md">Needs attention</h2>
          <span
            class="font-mono text-mono-sm tabular-nums text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >{{ attentionCount }}</span
          >
        </div>
        <AppCard divided>
          <div
            v-for="item in attention"
            :key="item.key"
            class="p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
          >
            <div class="flex items-start gap-4 min-w-0">
              <AppStamp :tone="item.tone" :icon="item.icon" class="shrink-0">{{
                item.stamp
              }}</AppStamp>
              <div class="min-w-0 flex flex-col gap-1">
                <span class="font-body text-body-md font-medium truncate">{{ item.title }}</span>
                <span
                  class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate"
                  >{{ item.meta }}</span
                >
              </div>
            </div>
            <AppButton v-if="item.action.to" :to="item.action.to" variant="surface-outline">{{
              item.action.label
            }}</AppButton>
            <AppButton
              v-else
              variant="surface-outline"
              :disabled="busyKey === item.key"
              @click="item.action.run?.()"
            >
              {{ item.action.label }}
            </AppButton>
          </div>
        </AppCard>
      </section>

      <section class="flex flex-col gap-4">
        <div class="flex items-center justify-between">
          <h2 class="font-title text-title-md">Most recent matches</h2>
          <router-link
            to="/matches"
            class="font-label text-label-md uppercase text-light-primary dark:text-dark-primary hover:underline"
            >View all matches</router-link
          >
        </div>
        <AppTable
          :columns="[
            { label: 'Parser' },
            { label: 'Subject' },
            { label: 'Status' },
            { label: 'When', align: 'right' },
          ]"
        >
          <tr
            v-for="match in recent"
            :key="match.id"
            tabindex="0"
            class="cursor-pointer hover:bg-light-surface-container dark:hover:bg-dark-surface-container transition-colors duration-[120ms] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            @click="openMatch(match.id)"
            @keydown.enter="openMatch(match.id)"
          >
            <td class="px-4 py-4 font-body text-body-md font-medium whitespace-nowrap">
              {{ match.parserName }}
            </td>
            <td class="px-4 py-4 max-w-[360px]">
              <span class="block truncate font-body text-body-md">{{
                match.subject || "(no subject)"
              }}</span>
            </td>
            <td class="px-4 py-4">
              <AppStamp
                :tone="statusStamp(match.status).tone"
                :icon="statusStamp(match.status).icon"
                >{{ statusStamp(match.status).label }}</AppStamp
              >
            </td>
            <td
              class="px-4 py-4 text-right font-mono text-mono-sm tabular-nums text-light-on-surface-variant dark:text-dark-on-surface-variant whitespace-nowrap"
              :title="utcStamp(match.receivedAt)"
            >
              {{ relative(match.receivedAt) }}
            </td>
          </tr>
          <tr v-if="recent.length === 0">
            <td
              colspan="4"
              class="px-4 py-4 font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >
              No matches yet.
            </td>
          </tr>
        </AppTable>
      </section>
    </div>
  </main>
</template>
