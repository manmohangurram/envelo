<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppCard from "@/components/ui/AppCard.vue";
import AppField from "@/components/ui/AppField.vue";
import AppInput from "@/components/ui/AppInput.vue";
import AppModal from "@/components/ui/AppModal.vue";
import AppPageHeader from "@/components/ui/AppPageHeader.vue";
import { useSession } from "@/composables/useSession";
import { useToaster } from "@/composables/useToaster";
import { ApiError, api } from "@/lib/api";

const { push } = useToaster();
const router = useRouter();
const session = useSession();

const username = computed(() => session.user.value?.username ?? "operator");

const retention = ref(30);
const version = ref("");
const platform = ref("");
const messageCount = ref(0);
const matchCount = ref(0);
const loading = ref(true);
const saving = ref(false);
const error = ref("");

const passwordOpen = ref(false);
const current = ref("");
const next = ref("");
const repeat = ref("");
const passwordError = ref("");
const changing = ref(false);

async function signOut(): Promise<void> {
  await session.logout();
  router.push({ name: "login" });
}

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const [settingsResponse, health, messagePage, matchPage] = await Promise.all([
      api.settings(),
      api.health(),
      api.messages({ limit: 1 }),
      api.matches({ limit: 1 }),
    ]);
    retention.value = settingsResponse.settings.retentionDays;
    version.value = settingsResponse.settings.version;
    platform.value = health.platform ?? "";
    messageCount.value = messagePage.total;
    matchCount.value = matchPage.total;
  } catch (failure) {
    error.value = failure instanceof Error ? failure.message : "Could not load settings.";
  } finally {
    loading.value = false;
  }
}

async function save(): Promise<void> {
  error.value = "";
  saving.value = true;
  try {
    const { settings } = await api.updateSettings(Number(retention.value));
    retention.value = settings.retentionDays;
    push("Settings saved.");
  } catch (failure) {
    error.value = failure instanceof ApiError ? failure.message : "Could not save settings.";
  } finally {
    saving.value = false;
  }
}

function openPassword(): void {
  current.value = "";
  next.value = "";
  repeat.value = "";
  passwordError.value = "";
  passwordOpen.value = true;
}

async function changePassword(): Promise<void> {
  passwordError.value = "";
  if (next.value.length < 12) {
    passwordError.value = "Use at least 12 characters.";
    return;
  }
  if (next.value !== repeat.value) {
    passwordError.value = "The two passwords do not match.";
    return;
  }
  changing.value = true;
  try {
    await api.changePassword(current.value, next.value);
    passwordOpen.value = false;
    push("Password changed. Other sessions were signed out.");
  } catch (failure) {
    passwordError.value =
      failure instanceof ApiError ? failure.message : "Could not change the password.";
  } finally {
    changing.value = false;
  }
}

onMounted(load);
</script>

<template>
  <AppPageHeader title="Settings" />

  <main class="flex-1 px-4 lg:px-8 py-6 flex flex-col gap-8 max-w-3xl w-full">
    <AppAlert v-if="error" layout="banner" title="Unable to load settings" :message="error">
      <template #action>
        <AppButton variant="error" @click="load">Retry</AppButton>
      </template>
    </AppAlert>

    <div v-if="loading" class="flex flex-col gap-8 animate-pulse motion-reduce:animate-none">
      <div
        v-for="i in 3"
        :key="i"
        class="h-40 rounded-md bg-light-surface-container-high dark:bg-dark-surface-container-high"
      />
    </div>

    <template v-else>
      <AppCard padded>
        <h2 class="font-title text-title-md">Retention</h2>
        <div class="flex flex-col sm:flex-row sm:items-end gap-4">
          <AppField label="Retain records (days)" for-id="retention-days" class="max-w-[180px]">
            <AppInput
              id="retention-days"
              v-model.number="retention"
              type="number"
              min="1"
              max="3650"
              variant="monoMd"
              tabular
            />
          </AppField>
          <AppButton size="lg" :disabled="saving" @click="save">Save retention</AppButton>
        </div>
        <p
          class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant max-w-prose"
        >
          Deletes stored mail envelopes, match records, and delivery attempt logs older than
          {{ retention }} days. Parsers, templates, mailboxes, and notifiers are never deleted by
          retention.
        </p>
      </AppCard>

      <AppCard padded>
        <h2 class="font-title text-title-md">Operator account</h2>
        <div class="flex flex-wrap items-center justify-between gap-4">
          <div>
            <span class="block font-mono text-mono-md">{{ username }}</span>
            <span
              class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >Single-operator session</span
            >
          </div>
          <div class="flex items-center gap-2">
            <AppButton variant="outline" @click="openPassword">Change password</AppButton>
            <AppButton variant="error-outline" @click="signOut">Sign out</AppButton>
          </div>
        </div>
      </AppCard>

      <AppCard padded>
        <h2 class="font-title text-title-md">Instance &amp; storage</h2>
        <dl class="grid grid-cols-1 sm:grid-cols-2 gap-4 font-mono text-mono-sm">
          <div>
            <dt class="text-light-outline dark:text-dark-outline">Version</dt>
            <dd>envelo {{ version }}{{ platform ? ` (${platform})` : "" }}</dd>
          </div>
          <div>
            <dt class="text-light-outline dark:text-dark-outline">Database</dt>
            <dd>SQLite · WAL · single writer</dd>
          </div>
          <div>
            <dt class="text-light-outline dark:text-dark-outline">Stored envelopes</dt>
            <dd class="tabular-nums">{{ messageCount.toLocaleString("en-US") }} rows</dd>
          </div>
          <div>
            <dt class="text-light-outline dark:text-dark-outline">Stored matches</dt>
            <dd class="tabular-nums">{{ matchCount.toLocaleString("en-US") }} rows</dd>
          </div>
        </dl>
      </AppCard>
    </template>
  </main>

  <AppModal :open="passwordOpen" title="Change password" size="sm" @close="passwordOpen = false">
    <AppAlert tone="warning" layout="inline">
      Changing your password signs out every other active session immediately.
    </AppAlert>

    <form class="flex flex-col gap-4" @submit.prevent="changePassword">
      <AppAlert v-if="passwordError" layout="inline" :message="passwordError" />

      <AppField label="Current password" for-id="pw-current">
        <AppInput
          id="pw-current"
          v-model="current"
          type="password"
          required
          autocomplete="current-password"
        />
      </AppField>

      <AppField label="New password" for-id="pw-next">
        <AppInput
          id="pw-next"
          v-model="next"
          type="password"
          required
          autocomplete="new-password"
        />
      </AppField>

      <AppField label="Repeat new password" for-id="pw-repeat">
        <AppInput
          id="pw-repeat"
          v-model="repeat"
          type="password"
          required
          autocomplete="new-password"
        />
      </AppField>

      <footer
        class="pt-4 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-end gap-2"
      >
        <AppButton variant="outline" @click="passwordOpen = false">Cancel</AppButton>
        <AppButton type="submit" :disabled="changing">Update password</AppButton>
      </footer>
    </form>
  </AppModal>
</template>
