<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppCard from "@/components/ui/AppCard.vue";
import AppCheckbox from "@/components/ui/AppCheckbox.vue";
import AppEmptyState from "@/components/ui/AppEmptyState.vue";
import AppField from "@/components/ui/AppField.vue";
import AppInput from "@/components/ui/AppInput.vue";
import AppModal from "@/components/ui/AppModal.vue";
import AppPageHeader from "@/components/ui/AppPageHeader.vue";
import AppStamp from "@/components/ui/AppStamp.vue";
import { useToaster } from "@/composables/useToaster";
import { ApiError, api } from "@/lib/api";
import { relative } from "@/lib/format";
import type { Mailbox } from "@/lib/types";

interface StampSpec {
  tone: "ok" | "warn" | "bad" | "mute";
  icon: string;
  label: string;
}

const { push } = useToaster();

const mailboxes = ref<Mailbox[]>([]);
const loading = ref(true);
const error = ref("");
const busyId = ref("");
const testResults = ref<Record<string, { ok: boolean; detail: string }>>({});

const modalOpen = ref(false);
const editing = ref<Mailbox | null>(null);
const saving = ref(false);
const formError = ref("");

const form = reactive({
  label: "",
  host: "",
  port: 993,
  tls: "implicit",
  username: "",
  password: "",
  folders: "INBOX",
  pollIntervalSec: 300,
  enabled: true,
});

const implicitTls = ref(true);

const TLS_LABELS: Record<string, string> = {
  implicit: "TLS",
  starttls: "STARTTLS",
  none: "No TLS",
};

function setImplicit(checked: boolean): void {
  implicitTls.value = checked;
  if (checked) {
    form.tls = "implicit";
    if (form.port === 143 || !form.port) form.port = 993;
  } else {
    form.tls = "starttls";
    if (form.port === 993) form.port = 143;
  }
}

function stampFor(mailbox: Mailbox): StampSpec {
  if (!mailbox.enabled) return { tone: "mute", icon: "pause", label: "Paused" };
  if (mailbox.lastError) return { tone: "bad", icon: "wifi_off", label: "Error" };
  return { tone: "ok", icon: "check_circle", label: "Healthy" };
}

function tlsLabel(tls: string): string {
  return TLS_LABELS[tls] ?? tls;
}

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const { mailboxes: list } = await api.mailboxes();
    mailboxes.value = list;
  } catch (failure) {
    error.value = failure instanceof Error ? failure.message : "Could not load mailboxes.";
  } finally {
    loading.value = false;
  }
}

function openCreate(): void {
  editing.value = null;
  Object.assign(form, {
    label: "",
    host: "",
    port: 993,
    tls: "implicit",
    username: "",
    password: "",
    folders: "INBOX",
    pollIntervalSec: 300,
    enabled: true,
  });
  implicitTls.value = true;
  formError.value = "";
  modalOpen.value = true;
}

function openEdit(mailbox: Mailbox): void {
  editing.value = mailbox;
  Object.assign(form, {
    label: mailbox.label,
    host: mailbox.host,
    port: mailbox.port,
    tls: mailbox.tls,
    username: mailbox.username,
    password: "",
    folders: mailbox.folders.join(", "),
    pollIntervalSec: mailbox.pollIntervalSec,
    enabled: mailbox.enabled,
  });
  implicitTls.value = mailbox.tls === "implicit";
  formError.value = "";
  modalOpen.value = true;
}

async function save(): Promise<void> {
  formError.value = "";
  saving.value = true;
  const payload = {
    label: form.label,
    host: form.host,
    port: Number(form.port),
    tls: form.tls,
    username: form.username,
    password: form.password || undefined,
    folders: form.folders
      .split(",")
      .map((folder) => folder.trim())
      .filter(Boolean),
    pollIntervalSec: Number(form.pollIntervalSec),
    enabled: form.enabled,
  };

  try {
    if (editing.value) {
      await api.updateMailbox(editing.value.id, payload);
      clearTestResult(editing.value.id);
    } else {
      await api.createMailbox(payload);
    }
    push(editing.value ? "Mailbox saved." : "Mailbox added.");
    modalOpen.value = false;
    await load();
  } catch (failure) {
    formError.value = failure instanceof ApiError ? failure.message : "Could not save the mailbox.";
  } finally {
    saving.value = false;
  }
}

function clearTestResult(id: string): void {
  const next = { ...testResults.value };
  delete next[id];
  testResults.value = next;
}

async function test(mailbox: Mailbox): Promise<void> {
  busyId.value = mailbox.id;
  try {
    const { folders } = await api.testMailbox(mailbox.id);
    testResults.value = {
      ...testResults.value,
      [mailbox.id]: {
        ok: true,
        detail: `Connection test OK: ${folders.length} folder${folders.length === 1 ? "" : "s"} readable (read-only).`,
      },
    };
  } catch (failure) {
    const detail = failure instanceof ApiError ? failure.message : "The connection test failed.";
    testResults.value = { ...testResults.value, [mailbox.id]: { ok: false, detail } };
  } finally {
    busyId.value = "";
  }
}

onMounted(load);
</script>

<template>
  <AppPageHeader title="Mailboxes">
    <AppButton icon="add" @click="openCreate">Add mailbox</AppButton>
  </AppPageHeader>

  <main class="flex-1 px-4 lg:px-8 py-6 flex flex-col gap-6">
    <p
      class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
    >
      IMAP accounts are polled in read-only mode. Envelo never marks messages read, moves, flags, or
      deletes them.
    </p>

    <AppAlert v-if="error" layout="banner" title="Unable to load mailboxes" :message="error">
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
        class="h-[260px] rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
      />
    </div>

    <AppEmptyState
      v-else-if="mailboxes.length === 0"
      icon="dns"
      title="No mailboxes"
      message="Add an IMAP account to start storing envelopes."
    >
      <AppButton icon="add" size="lg" @click="openCreate">Add mailbox</AppButton>
    </AppEmptyState>

    <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-4 items-stretch">
      <AppCard
        v-for="mailbox in mailboxes"
        :key="mailbox.id"
        tag="article"
        class="flex flex-col justify-between"
      >
        <div class="p-6 flex flex-col gap-4">
          <header class="flex items-start justify-between gap-4">
            <div>
              <h2 class="font-title text-title-md">{{ mailbox.label }}</h2>
              <span
                class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
                >{{ mailbox.host }}:{{ mailbox.port }} · {{ tlsLabel(mailbox.tls) }}</span
              >
            </div>
            <AppStamp :tone="stampFor(mailbox).tone" :icon="stampFor(mailbox).icon">{{
              stampFor(mailbox).label
            }}</AppStamp>
          </header>

          <dl class="grid grid-cols-2 gap-2 font-mono text-mono-sm">
            <div>
              <dt class="text-light-outline dark:text-dark-outline">User</dt>
              <dd class="break-all">{{ mailbox.username }}</dd>
            </div>
            <div>
              <dt class="text-light-outline dark:text-dark-outline">Folders</dt>
              <dd>{{ mailbox.folders.length ? mailbox.folders.join(", ") : "—" }}</dd>
            </div>
            <div>
              <dt class="text-light-outline dark:text-dark-outline">Poll interval</dt>
              <dd class="tabular-nums">{{ mailbox.pollIntervalSec }}s</dd>
            </div>
            <div>
              <dt class="text-light-outline dark:text-dark-outline">Last poll</dt>
              <dd class="tabular-nums">
                {{ mailbox.lastPolledAt ? relative(mailbox.lastPolledAt) : "Never" }}
              </dd>
            </div>
          </dl>

          <div
            v-if="mailbox.lastError"
            class="p-2 rounded-[6px] bg-light-error-container dark:bg-dark-error-container font-mono text-mono-sm text-light-on-error-container dark:text-dark-on-error-container"
          >
            Last error: {{ mailbox.lastError }}
          </div>
          <div
            v-else-if="testResults[mailbox.id]"
            class="p-2 rounded-[6px] border font-mono text-mono-sm"
            :class="
              testResults[mailbox.id].ok
                ? 'bg-light-success-container/50 dark:bg-dark-success-container/40 border-light-success/30 dark:border-dark-success/30 text-light-on-success-container dark:text-dark-on-success-container'
                : 'bg-light-error-container dark:bg-dark-error-container border-light-error/30 dark:border-dark-error/30 text-light-on-error-container dark:text-dark-on-error-container'
            "
          >
            {{ testResults[mailbox.id].detail }}
          </div>
        </div>

        <footer
          class="px-6 py-2 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-end gap-2"
        >
          <AppButton variant="outline" @click="openEdit(mailbox)">Edit</AppButton>
          <AppButton variant="surface" :disabled="busyId === mailbox.id" @click="test(mailbox)">
            Test connection
          </AppButton>
        </footer>
      </AppCard>
    </div>
  </main>

  <AppModal
    :open="modalOpen"
    :title="editing ? 'Edit mailbox' : 'Add mailbox'"
    @close="modalOpen = false"
  >
    <form class="flex flex-col gap-4" @submit.prevent="save">
      <AppAlert v-if="formError" layout="inline" :message="formError" />

      <AppField label="Label" for-id="mailbox-label">
        <AppInput id="mailbox-label" v-model="form.label" required />
      </AppField>

      <div class="grid grid-cols-12 gap-2">
        <AppField label="IMAP Host" for-id="mailbox-host" class="col-span-8">
          <AppInput id="mailbox-host" v-model="form.host" variant="mono" required />
        </AppField>
        <AppField label="Port" for-id="mailbox-port" class="col-span-4">
          <AppInput
            id="mailbox-port"
            v-model.number="form.port"
            type="number"
            min="1"
            max="65535"
            variant="mono"
            tabular
          />
        </AppField>
      </div>

      <AppCheckbox
        :model-value="implicitTls"
        label="Use implicit TLS"
        @update:model-value="setImplicit"
      />

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <AppField label="Username" for-id="mailbox-username">
          <AppInput
            id="mailbox-username"
            v-model="form.username"
            variant="mono"
            autocomplete="off"
            required
          />
        </AppField>
        <AppField label="App password (write-only)" for-id="mailbox-password">
          <AppInput
            id="mailbox-password"
            v-model="form.password"
            variant="bodySm"
            type="password"
            autocomplete="new-password"
            :placeholder="editing ? 'Stored — leave blank to keep' : 'Stored encrypted'"
          />
        </AppField>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <AppField label="Folders" for-id="mailbox-folders">
          <AppInput
            id="mailbox-folders"
            v-model="form.folders"
            variant="mono"
            placeholder="INBOX, Bills"
          />
        </AppField>
        <AppField label="Poll interval (seconds)" for-id="mailbox-interval">
          <AppInput
            id="mailbox-interval"
            v-model.number="form.pollIntervalSec"
            type="number"
            variant="mono"
            tabular
            min="60"
            max="86400"
          />
        </AppField>
      </div>

      <footer
        class="pt-4 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-end gap-2"
      >
        <AppButton variant="outline" @click="modalOpen = false">Cancel</AppButton>
        <AppButton type="submit" :disabled="saving">Save mailbox</AppButton>
      </footer>
    </form>
  </AppModal>
</template>
