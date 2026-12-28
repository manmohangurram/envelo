<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import AuthShell from "@/components/AuthShell.vue";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppField from "@/components/ui/AppField.vue";
import AppInput from "@/components/ui/AppInput.vue";
import { useSession } from "@/composables/useSession";
import { ApiError } from "@/lib/api";

const router = useRouter();
const session = useSession();

const username = ref("");
const password = ref("");
const confirm = ref("");
const error = ref("");
const busy = ref(false);

async function submit(): Promise<void> {
  error.value = "";
  if (password.value.length < 12) {
    error.value = "Use at least 12 characters.";
    return;
  }
  if (password.value !== confirm.value) {
    error.value = "The two passwords do not match.";
    return;
  }

  busy.value = true;
  try {
    await session.setup(username.value, password.value);
    router.push("/");
  } catch (failure) {
    error.value = failure instanceof ApiError ? failure.message : "Setup failed.";
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <AuthShell>
    <div class="flex flex-col gap-1">
      <h1 class="font-headline text-headline-lg-mobile lg:text-headline-lg">
        Create your operator account
      </h1>
      <p
        class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
      >
        Read-only IMAP extraction and delivery console.
      </p>
    </div>

    <AppAlert v-if="error" title="Setup failed" :message="error" />

    <form class="flex flex-col gap-4" @submit.prevent="submit">
      <AppField label="Operator username" for-id="setup-username">
        <AppInput
          id="setup-username"
          v-model="username"
          variant="monoMd"
          autocomplete="username"
          required
        />
      </AppField>

      <AppField
        label="Password"
        for-id="setup-password"
        hint="Minimum 12 characters. Stored as an Argon2id hash in SQLite."
      >
        <AppInput
          id="setup-password"
          v-model="password"
          type="password"
          autocomplete="new-password"
          required
        />
      </AppField>

      <AppField label="Confirm password" for-id="setup-confirm">
        <AppInput
          id="setup-confirm"
          v-model="confirm"
          type="password"
          autocomplete="new-password"
          required
        />
      </AppField>

      <AppButton type="submit" size="lg" block class="mt-1" :loading="busy">
        {{ busy ? "Creating…" : "Create operator account" }}
      </AppButton>
    </form>
  </AuthShell>
</template>
