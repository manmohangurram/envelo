<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppCard from "@/components/ui/AppCard.vue";
import AppEmptyState from "@/components/ui/AppEmptyState.vue";
import AppField from "@/components/ui/AppField.vue";
import AppInput from "@/components/ui/AppInput.vue";
import AppModal from "@/components/ui/AppModal.vue";
import AppPageHeader from "@/components/ui/AppPageHeader.vue";
import { useToaster } from "@/composables/useToaster";
import { ApiError, api } from "@/lib/api";
import type { Notifier, NotifierKind, Parser } from "@/lib/types";

const { push } = useToaster();

const notifiers = ref<Notifier[]>([]);
const parsers = ref<Parser[]>([]);
const loading = ref(true);
const error = ref("");
const busyId = ref("");
const testResults = ref<Record<string, { ok: boolean; detail: string }>>({});

const modalOpen = ref(false);
const editing = ref<Notifier | null>(null);
const saving = ref(false);
const formError = ref("");

const form = reactive({
  name: "",
  kind: "webhook" as NotifierKind,
  url: "",
  topic: "",
  token: "",
  enabled: true,
});

const KINDS: { value: NotifierKind; label: string }[] = [
  { value: "ntfy", label: "ntfy" },
  { value: "webhook", label: "Webhook" },
];

function endpoint(notifier: Notifier): string {
  if (notifier.kind === "ntfy") {
    return `${notifier.url} · topic: ${notifier.topic ?? ""}`;
  }
  return notifier.url;
}

function usedBy(notifierId: string): number {
  return parsers.value.filter((parser) => parser.notifierId === notifierId).length;
}

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const [notifierList, parserList] = await Promise.all([
      api.notifiers(),
      api.parsers({ limit: 200 }),
    ]);
    notifiers.value = notifierList.notifiers;
    parsers.value = parserList.parsers;
  } catch (failure) {
    error.value = failure instanceof Error ? failure.message : "Could not load notifiers.";
  } finally {
    loading.value = false;
  }
}

function openCreate(): void {
  editing.value = null;
  Object.assign(form, { name: "", kind: "webhook", url: "", topic: "", token: "", enabled: true });
  formError.value = "";
  modalOpen.value = true;
}

function openEdit(notifier: Notifier): void {
  editing.value = notifier;
  Object.assign(form, {
    name: notifier.name,
    kind: notifier.kind,
    url: notifier.url,
    topic: notifier.topic ?? "",
    token: "",
    enabled: notifier.enabled,
  });
  formError.value = "";
  modalOpen.value = true;
}

async function save(): Promise<void> {
  formError.value = "";
  saving.value = true;
  const payload = {
    name: form.name,
    kind: form.kind,
    url: form.url,
    topic: form.kind === "ntfy" ? form.topic : "",
    token: form.token || undefined,
    enabled: form.enabled,
  };

  try {
    if (editing.value) {
      await api.updateNotifier(editing.value.id, payload);
      clearTestResult(editing.value.id);
    } else {
      await api.createNotifier(payload);
    }
    push(editing.value ? "Notifier saved." : "Notifier added.");
    modalOpen.value = false;
    await load();
  } catch (failure) {
    formError.value =
      failure instanceof ApiError ? failure.message : "Could not save the notifier.";
  } finally {
    saving.value = false;
  }
}

function clearTestResult(id: string): void {
  const next = { ...testResults.value };
  delete next[id];
  testResults.value = next;
}

async function test(notifier: Notifier): Promise<void> {
  busyId.value = notifier.id;
  try {
    const { result } = await api.testNotifier(notifier.id);
    const detail = result.ok
      ? `Send test OK: HTTP ${result.status}`
      : `Send test failed: ${result.detail || `HTTP ${result.status}`}`;
    testResults.value = { ...testResults.value, [notifier.id]: { ok: result.ok, detail } };
  } catch (failure) {
    const detail = failure instanceof ApiError ? failure.message : "The test could not run.";
    testResults.value = { ...testResults.value, [notifier.id]: { ok: false, detail } };
  } finally {
    busyId.value = "";
  }
}

onMounted(load);
</script>

<template>
  <AppPageHeader title="Notifiers">
    <AppButton icon="add" @click="openCreate">Add notifier</AppButton>
  </AppPageHeader>

  <main class="flex-1 px-4 lg:px-8 py-6 flex flex-col gap-6">
    <AppAlert v-if="error" layout="banner" title="Unable to load notifiers" :message="error">
      <template #action>
        <AppButton variant="error" @click="load">Retry</AppButton>
      </template>
    </AppAlert>

    <div
      v-else-if="loading"
      class="grid grid-cols-1 lg:grid-cols-2 gap-4 items-stretch animate-pulse motion-reduce:animate-none"
    >
      <div
        v-for="i in 2"
        :key="i"
        class="h-[220px] rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
      />
    </div>

    <AppEmptyState
      v-else-if="notifiers.length === 0"
      icon="send"
      title="No notifiers"
      message="Add a webhook or an ntfy topic so parsers have somewhere to deliver."
    >
      <AppButton icon="add" size="lg" @click="openCreate">Add notifier</AppButton>
    </AppEmptyState>

    <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-4 items-stretch">
      <AppCard
        v-for="notifier in notifiers"
        :key="notifier.id"
        tag="article"
        class="flex flex-col justify-between"
      >
        <div class="p-6 flex flex-col gap-4">
          <header class="flex items-start justify-between gap-4">
            <div class="min-w-0">
              <h2 class="font-title text-title-md">{{ notifier.name }}</h2>
              <span
                class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant break-all"
                >{{ endpoint(notifier) }}</span
              >
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <span
                class="px-2 py-1 rounded-sm bg-light-surface-container-highest dark:bg-dark-surface-container-highest font-label text-label-sm uppercase"
                >{{ notifier.kind }}</span
              >
              <span
                v-if="!notifier.enabled"
                class="px-2 py-1 rounded-sm bg-light-surface-container-highest dark:bg-dark-surface-container-highest text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm uppercase"
                >Paused</span
              >
            </div>
          </header>

          <dl class="grid grid-cols-2 gap-2 font-mono text-mono-sm">
            <div>
              <dt class="text-light-outline dark:text-dark-outline">
                {{ notifier.kind === "webhook" ? "Bearer token" : "Access token" }}
              </dt>
              <dd>{{ notifier.hasToken ? "Stored (write-only)" : "None stored" }}</dd>
            </div>
            <div>
              <dt class="text-light-outline dark:text-dark-outline">Used by</dt>
              <dd class="tabular-nums">
                {{ usedBy(notifier.id) }} parser{{ usedBy(notifier.id) === 1 ? "" : "s" }}
              </dd>
            </div>
          </dl>

          <div
            v-if="testResults[notifier.id]"
            class="p-2 rounded-[6px] font-mono text-mono-sm"
            :class="
              testResults[notifier.id].ok
                ? 'bg-light-success-container/50 dark:bg-dark-success-container/40 text-light-on-success-container dark:text-dark-on-success-container'
                : 'bg-light-error-container dark:bg-dark-error-container text-light-on-error-container dark:text-dark-on-error-container'
            "
          >
            {{ testResults[notifier.id].detail }}
          </div>
          <div
            v-else-if="notifier.lastError"
            class="p-2 rounded-[6px] bg-light-error-container dark:bg-dark-error-container font-mono text-mono-sm text-light-on-error-container dark:text-dark-on-error-container"
          >
            Last error: {{ notifier.lastError }}
          </div>
        </div>

        <footer
          class="px-6 py-2 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-end gap-2"
        >
          <AppButton variant="outline" @click="openEdit(notifier)">Edit</AppButton>
          <AppButton variant="surface" :disabled="busyId === notifier.id" @click="test(notifier)">
            Send test
          </AppButton>
        </footer>
      </AppCard>
    </div>
  </main>

  <AppModal
    :open="modalOpen"
    :title="editing ? 'Edit notifier' : 'Add notifier'"
    @close="modalOpen = false"
  >
    <form class="flex flex-col gap-4" @submit.prevent="save">
      <AppAlert v-if="formError" layout="inline" :message="formError" />

      <div class="flex flex-col gap-1">
        <span
          class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
          >Kind</span
        >
        <div class="grid grid-cols-2 gap-2" role="group" aria-label="Kind">
          <AppButton
            v-for="kind in KINDS"
            :key="kind.value"
            :variant="form.kind === kind.value ? 'primary' : 'outline'"
            size="lg"
            block
            class="uppercase"
            :class="
              form.kind === kind.value
                ? ''
                : 'bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest'
            "
            :aria-pressed="form.kind === kind.value"
            @click="form.kind = kind.value"
          >
            {{ kind.label }}
          </AppButton>
        </div>
      </div>

      <AppField label="Name" for-id="notifier-name">
        <AppInput id="notifier-name" v-model="form.name" required />
      </AppField>

      <div v-if="form.kind === 'ntfy'" class="flex flex-col gap-4">
        <AppField label="ntfy Server" for-id="notifier-ntfy-url">
          <AppInput
            id="notifier-ntfy-url"
            v-model="form.url"
            type="url"
            variant="mono"
            placeholder="https://ntfy.sh"
            required
          />
        </AppField>
        <AppField label="Topic" for-id="notifier-topic">
          <AppInput
            id="notifier-topic"
            v-model="form.topic"
            variant="mono"
            placeholder="envelo-me"
            required
          />
        </AppField>
      </div>

      <div v-else class="flex flex-col gap-4">
        <AppField label="Webhook URL" for-id="notifier-webhook-url">
          <AppInput
            id="notifier-webhook-url"
            v-model="form.url"
            type="url"
            variant="mono"
            placeholder="https://"
            required
          />
        </AppField>
      </div>

      <AppField label="Access token (write-only)" for-id="notifier-token">
        <AppInput
          id="notifier-token"
          v-model="form.token"
          variant="bodySm"
          type="password"
          autocomplete="new-password"
          placeholder="Stored — leave blank to keep"
        />
      </AppField>

      <footer
        class="pt-4 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-end gap-2"
      >
        <AppButton variant="outline" @click="modalOpen = false">Cancel</AppButton>
        <AppButton type="submit" :disabled="saving">Save notifier</AppButton>
      </footer>
    </form>
  </AppModal>
</template>
