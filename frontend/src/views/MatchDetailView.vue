<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppCard from "@/components/ui/AppCard.vue";
import AppPageHeader from "@/components/ui/AppPageHeader.vue";
import AppStamp from "@/components/ui/AppStamp.vue";
import { useToaster } from "@/composables/useToaster";
import { ApiError, api } from "@/lib/api";
import { statusStamp, utcClock, utcStamp } from "@/lib/format";
import type { Match } from "@/lib/types";

const route = useRoute();
const { push: toast } = useToaster();

const match = ref<Match | null>(null);
const loading = ref(true);
const error = ref("");
const retrying = ref(false);
const templateName = ref("");
const parserFieldCount = ref(0);

const canRetry = computed(() => match.value?.status === "FAILED_DELIVERY");

const title = computed(() => (match.value ? `Match #${match.value.id.slice(0, 8)}` : "Match"));

const documentJson = computed(() =>
  match.value?.document ? JSON.stringify(match.value.document) : "",
);

const documentBytes = computed(() =>
  documentJson.value ? new TextEncoder().encode(documentJson.value).length : 0,
);

const extractedCount = computed(() =>
  match.value?.document ? Object.keys(match.value.document).length : 0,
);

const fieldCount = computed(() => parserFieldCount.value || extractedCount.value);

const attempts = computed(() => {
  const current = match.value;
  if (!current || current.attempts === 0) return [];
  const stamp = statusStamp(current.status);
  return [
    {
      number: current.attempts,
      label: stamp.label,
      at: current.deliveredAt ?? current.createdAt,
      error: current.status === "DELIVERED" ? "" : (current.lastError ?? ""),
    },
  ];
});

const diagnostics = computed(() => {
  const current = match.value;
  if (!current) return [];
  const lines = current.diagnostics.map(
    (item) =>
      `${item.templateName ?? "template"}${item.field ? ` · ${item.field}` : ""}: ${item.reason}`,
  );
  if (current.tiedWith.length) lines.push(`Tied with: ${current.tiedWith.join(", ")}`);
  return lines;
});

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const { match: loaded } = await api.match(String(route.params.id));
    match.value = loaded;
    try {
      const { parser } = await api.parser(loaded.parserId);
      parserFieldCount.value = parser.fields.length;
      templateName.value =
        parser.templates.find((template) => template.id === loaded.templateId)?.name ?? "";
    } catch {
      templateName.value = "";
    }
  } catch (failure) {
    error.value = failure instanceof Error ? failure.message : "Could not load the match.";
  } finally {
    loading.value = false;
  }
}

async function retry(): Promise<void> {
  if (!match.value) return;
  retrying.value = true;
  error.value = "";
  try {
    const { delivery } = await api.retryMatch(match.value.id);
    toast(
      delivery.delivered ? "Delivered." : `Still failing: ${delivery.error ?? delivery.status}`,
      delivery.delivered ? "ok" : "bad",
    );
    await load();
  } catch (failure) {
    error.value = failure instanceof ApiError ? failure.message : "Could not retry.";
  } finally {
    retrying.value = false;
  }
}

onMounted(load);
</script>

<template>
  <AppPageHeader :title="title" back-to="/matches" back-label="Back to Matches" truncate>
    <template #badge>
      <AppStamp
        v-if="match"
        :tone="statusStamp(match.status).tone"
        :icon="statusStamp(match.status).icon"
        class="shrink-0"
        >{{ statusStamp(match.status).label }}</AppStamp
      >
    </template>
    <AppButton v-if="canRetry" icon="replay" :disabled="retrying" @click="retry">
      Retry delivery
    </AppButton>
  </AppPageHeader>

  <main class="flex-1 grid grid-cols-1 lg:grid-cols-12">
    <div v-if="error" class="lg:col-span-12 p-4 lg:p-8">
      <AppAlert layout="banner" title="Unable to load this match" :message="error">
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
            class="h-4 w-64 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
          <div
            class="h-28 w-full rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
          <div
            class="h-4 w-40 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
          <div
            class="h-24 w-full rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
        </div>

        <template v-else-if="match">
          <div class="flex flex-col gap-2">
            <div class="flex items-center justify-between gap-4">
              <span
                class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
                >Delivered JSON document (byte-for-byte)</span
              >
              <span
                class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0"
                >{{ documentBytes }} bytes</span
              >
            </div>
            <pre
              class="rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest p-4 font-mono text-mono-sm overflow-x-auto text-light-on-surface dark:text-dark-on-surface"
              >{{ documentJson || "No document was produced." }}</pre>
          </div>

          <div class="flex flex-col gap-2">
            <span
              class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >Delivery attempts</span
            >
            <AppCard divided>
              <div
                v-for="attempt in attempts"
                :key="attempt.number"
                class="p-4 flex flex-col gap-1"
              >
                <div class="flex items-center justify-between gap-4">
                  <span class="font-mono text-mono-sm font-medium"
                    >Attempt #{{ attempt.number }} · {{ attempt.label }}</span
                  >
                  <span
                    class="font-mono text-mono-sm tabular-nums text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0"
                    :title="utcStamp(attempt.at)"
                    >{{ utcClock(attempt.at) }}</span
                  >
                </div>
                <span
                  v-if="attempt.error"
                  class="font-mono text-mono-sm text-light-error dark:text-dark-error"
                  >{{ attempt.error }}</span
                >
              </div>
              <p
                v-if="attempts.length === 0"
                class="p-4 font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >
                No delivery attempts yet.
              </p>
            </AppCard>
          </div>
        </template>
      </section>

      <aside
        class="lg:col-span-5 bg-light-surface-container-low dark:bg-dark-surface-container-low px-4 lg:px-8 py-6 flex flex-col gap-6"
      >
        <div v-if="loading" class="flex flex-col gap-6 animate-pulse motion-reduce:animate-none">
          <div class="flex flex-col gap-1">
            <div
              class="h-4 w-40 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
            />
            <div
              class="h-20 w-full rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
            />
          </div>
          <div class="flex flex-col gap-1">
            <div
              class="h-4 w-56 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
            />
            <div
              class="h-20 w-full rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
            />
          </div>
        </div>

        <template v-else-if="match">
          <div class="flex flex-col gap-1">
            <span
              class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >Matched template</span
            >
            <AppCard tone="lowest" class="p-4 flex flex-col gap-1">
              <span class="font-title text-title-md"
                >{{ match.parserName }} · {{ templateName || "No template" }}</span
              >
              <span
                class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
                >{{ extractedCount }}/{{ fieldCount }} fields extracted ·
                {{ match.tiedWith.length }} {{ match.tiedWith.length === 1 ? "tie" : "ties" }}</span
              >
            </AppCard>
          </div>

          <div class="flex flex-col gap-1">
            <span
              class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >Extraction diagnostics (when empty)</span
            >
            <AppCard
              tone="lowest"
              class="p-4 font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant flex flex-col gap-1"
            >
              <span v-if="diagnostics.length === 0">No extraction failures on this match.</span>
              <span v-for="(line, index) in diagnostics" :key="index">{{ line }}</span>
            </AppCard>
          </div>
        </template>
      </aside>
    </template>
  </main>
</template>
