<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppEmptyState from "@/components/ui/AppEmptyState.vue";
import AppPageHeader from "@/components/ui/AppPageHeader.vue";
import AppPager from "@/components/ui/AppPager.vue";
import AppSearchInput from "@/components/ui/AppSearchInput.vue";
import AppSelect from "@/components/ui/AppSelect.vue";
import AppTable from "@/components/ui/AppTable.vue";
import { useCursorPage } from "@/composables/useCursorPage";
import { api } from "@/lib/api";
import { utcShort, utcStamp } from "@/lib/format";
import type { Mailbox, Message } from "@/lib/types";

const router = useRouter();

const messages = ref<Message[]>([]);
const mailboxes = ref<Mailbox[]>([]);
const mailboxId = ref("");
const query = ref("");
const limit = 50;
const loading = ref(true);
const error = ref("");

const pager = useCursorPage(limit);
const { queryParams, hasPrevious, hasNext } = pager;

const mailboxOptions = computed(() => [
  { value: "", label: "All mailboxes" },
  ...mailboxes.value.map((mailbox) => ({ value: mailbox.id, label: mailbox.label })),
]);

const summary = computed(() => pager.summary(messages.value.length, "stored messages"));

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const [mailboxList, page] = await Promise.all([
      api.mailboxes(),
      api.messages({ mailbox: mailboxId.value, q: query.value, ...queryParams.value }),
    ]);
    mailboxes.value = mailboxList.mailboxes;
    messages.value = page.messages;
    pager.apply(page);
  } catch (failure) {
    error.value = failure instanceof Error ? failure.message : "Could not load mail.";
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

function openMessage(id: string): void {
  router.push(`/mail/${id}`);
}

function shortWhen(iso: string | undefined): string {
  return utcShort(iso).replace(/ UTC$/, "");
}

let searchTimer: ReturnType<typeof setTimeout> | undefined;

watch(query, () => {
  clearTimeout(searchTimer);
  searchTimer = setTimeout(filter, 300);
});

onBeforeUnmount(() => clearTimeout(searchTimer));

onMounted(load);
</script>

<template>
  <AppPageHeader title="Mail" />

  <main class="flex-1 px-4 lg:px-8 py-6 flex flex-col gap-6">
    <div class="flex flex-wrap items-center gap-4">
      <AppSelect
        v-model="mailboxId"
        aria-label="Mailbox filter"
        :options="mailboxOptions"
        variant="bodySm"
        size="lg"
        surface="low"
        @change="filter"
      />
      <AppSearchInput
        v-model="query"
        placeholder="Search stored subjects or senders..."
        aria-label="Search stored subjects or senders"
        class="flex-1 min-w-[220px] max-w-md"
        @enter="filter"
      />
      <span
        class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
        >Envelope metadata only · bodies fetched on open</span
      >
    </div>

    <AppAlert v-if="error" layout="banner" title="Unable to load mail" :message="error">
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
          class="h-4 w-44 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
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
      v-else-if="messages.length === 0"
      icon="inbox"
      title="No mail stored"
      message="Poll a mailbox to fetch envelopes. The first poll stores the newest twenty."
    >
      <AppButton to="/mailboxes" size="lg">Go to mailboxes</AppButton>
    </AppEmptyState>

    <template v-else>
      <AppTable
        :columns="[
          { label: 'Sender' },
          { label: 'Subject' },
          { label: 'Folder' },
          { label: 'Received', align: 'right' },
        ]"
      >
        <tr
          v-for="message in messages"
          :key="message.id"
          tabindex="0"
          class="hover:bg-light-surface-container dark:hover:bg-dark-surface-container cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @click="openMessage(message.id)"
          @keydown.enter="openMessage(message.id)"
        >
          <td class="px-4 py-4 font-mono text-mono-sm whitespace-nowrap">
            {{ message.from }}
          </td>
          <td class="px-4 py-4 max-w-[360px]">
            <span class="block truncate">{{ message.subject || "(no subject)" }}</span>
          </td>
          <td
            class="px-4 py-4 font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
          >
            {{ message.folder }}
          </td>
          <td
            class="px-4 py-4 text-right font-mono text-mono-sm tabular-nums text-light-on-surface-variant dark:text-dark-on-surface-variant whitespace-nowrap"
            :title="utcStamp(message.receivedAt)"
          >
            {{ shortWhen(message.receivedAt) }}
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
