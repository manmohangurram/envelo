<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppEmptyState from "@/components/ui/AppEmptyState.vue";
import AppPageHeader from "@/components/ui/AppPageHeader.vue";
import AppPager from "@/components/ui/AppPager.vue";
import AppSelect from "@/components/ui/AppSelect.vue";
import AppStamp from "@/components/ui/AppStamp.vue";
import AppTable from "@/components/ui/AppTable.vue";
import { useCursorPage } from "@/composables/useCursorPage";
import { api } from "@/lib/api";
import { statusStamp, utcShort, utcStamp } from "@/lib/format";
import type { Match, Parser } from "@/lib/types";

const router = useRouter();

const matches = ref<Match[]>([]);
const parsers = ref<Parser[]>([]);
const status = ref("");
const parserId = ref("");
const limit = 25;
const loading = ref(true);
const error = ref("");

const pager = useCursorPage(limit);
const { queryParams, hasPrevious, hasNext } = pager;

const statusOptions = [
  { value: "", label: "All statuses" },
  { value: "DELIVERED", label: "Delivered" },
  { value: "PENDING_DELIVERY", label: "Pending" },
  { value: "RETRYING", label: "Retrying" },
  { value: "FAILED_DELIVERY", label: "Delivery failed" },
  { value: "FAILED_EXTRACTION", label: "Extraction failed" },
];

const parserOptions = computed(() => [
  { value: "", label: "All parsers" },
  ...parsers.value.map((parser) => ({ value: parser.id, label: parser.name })),
]);

const summary = computed(() => pager.summary(matches.value.length, "matches"));

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const [parserList, page] = await Promise.all([
      api.parsers({ limit: 200 }),
      api.matches({
        status: status.value,
        parser: parserId.value,
        ...queryParams.value,
      }),
    ]);
    parsers.value = parserList.parsers;
    matches.value = page.matches;
    pager.apply(page);
  } catch (failure) {
    error.value = failure instanceof Error ? failure.message : "Could not load matches.";
  } finally {
    loading.value = false;
  }
}

function filter(): void {
  pager.reset();
  load();
}

function goNext(): void {
  pager.next();
  load();
}

function goPrevious(): void {
  pager.previous();
  load();
}

function openMatch(id: string): void {
  router.push(`/matches/${id}`);
}

function shortWhen(iso: string | undefined): string {
  return utcShort(iso).replace(/ UTC$/, "");
}

onMounted(load);
</script>

<template>
  <AppPageHeader title="Matches" />

  <main class="flex-1 px-4 lg:px-8 py-6 flex flex-col gap-6">
    <div class="flex flex-wrap items-center gap-4">
      <div class="flex items-center gap-2">
        <span
          class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
          >Status</span
        >
        <AppSelect v-model="status" aria-label="Status" :options="statusOptions" @change="filter" />
      </div>
      <div class="flex items-center gap-2">
        <span
          class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
          >Parser</span
        >
        <AppSelect
          v-model="parserId"
          aria-label="Parser"
          :options="parserOptions"
          @change="filter"
        />
      </div>
    </div>

    <AppAlert v-if="error" layout="banner" title="Unable to load matches" :message="error">
      <template #action>
        <AppButton variant="error" @click="load">Retry</AppButton>
      </template>
    </AppAlert>

    <div
      v-else-if="loading"
      class="w-full rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low animate-pulse motion-reduce:animate-none"
    >
      <div
        class="h-10 border-b border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container dark:bg-dark-surface-container"
      />
      <div
        v-for="i in 5"
        :key="i"
        class="px-4 py-4 border-b last:border-b-0 border-light-outline-variant dark:border-dark-outline-variant flex gap-4"
      >
        <div
          class="h-4 w-40 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
        />
        <div
          class="h-4 flex-1 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
        />
        <div
          class="h-4 w-24 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
        />
      </div>
    </div>

    <AppEmptyState
      v-else-if="matches.length === 0"
      icon="output"
      title="No matches yet"
      message="A match appears the first time a parser's conditions pass on a stored message."
    />

    <template v-else>
      <AppTable
        :columns="[
          { label: 'Parser' },
          { label: 'Subject' },
          { label: 'Sender' },
          { label: 'Status' },
          { label: 'Attempts', align: 'right' },
          { label: 'When', align: 'right' },
        ]"
      >
        <tr
          v-for="match in matches"
          :key="match.id"
          tabindex="0"
          class="hover:bg-light-surface-container dark:hover:bg-dark-surface-container cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @click="openMatch(match.id)"
          @keydown.enter="openMatch(match.id)"
        >
          <td class="px-4 py-4 font-body text-body-md font-medium whitespace-nowrap">
            {{ match.parserName }}
          </td>
          <td class="px-4 py-4 max-w-[280px]">
            <span class="block truncate">{{ match.subject || "(no subject)" }}</span>
          </td>
          <td
            class="px-4 py-4 font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant whitespace-nowrap"
          >
            {{ match.from }}
          </td>
          <td class="px-4 py-4">
            <AppStamp
              :tone="statusStamp(match.status).tone"
              :icon="statusStamp(match.status).icon"
              >{{ statusStamp(match.status).label }}</AppStamp
            >
          </td>
          <td class="px-4 py-4 text-right font-mono text-mono-sm tabular-nums">
            {{ match.attempts }}
          </td>
          <td
            class="px-4 py-4 text-right font-mono text-mono-sm tabular-nums text-light-on-surface-variant dark:text-dark-on-surface-variant whitespace-nowrap"
            :title="utcStamp(match.createdAt)"
          >
            {{ shortWhen(match.createdAt) }}
          </td>
        </tr>
      </AppTable>

      <AppPager
        :summary="summary"
        :has-previous="hasPrevious"
        :has-next="hasNext"
        @previous="goPrevious"
        @next="goNext"
      />
    </template>
  </main>
</template>
