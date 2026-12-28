<script setup lang="ts">
import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import AuthShell from "@/components/AuthShell.vue";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppField from "@/components/ui/AppField.vue";
import AppInput from "@/components/ui/AppInput.vue";
import { useSession } from "@/composables/useSession";
import { ApiError } from "@/lib/api";

const route = useRoute();
const router = useRouter();
const session = useSession();

const username = ref("");
const password = ref("");
const error = ref("");
const busy = ref(false);

async function submit(): Promise<void> {
  error.value = "";
  busy.value = true;
  try {
    await session.login(username.value, password.value);
    const next = typeof route.query.next === "string" ? route.query.next : "/";
    router.push(next);
  } catch (failure) {
    error.value = failure instanceof ApiError ? failure.message : "Sign-in failed.";
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <AuthShell>
    <div class="flex flex-col gap-1">
      <h1 class="font-headline text-headline-lg-mobile lg:text-headline-lg">Sign in</h1>
      <p
        class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
      >
        Read-only IMAP extraction and delivery console.
      </p>
    </div>

    <AppAlert v-if="error" title="Sign in failed" :message="error" />

    <form class="flex flex-col gap-4" @submit.prevent="submit">
      <AppField label="Username" for-id="login-username">
        <AppInput
          id="login-username"
          v-model="username"
          variant="monoMd"
          autocomplete="username"
          required
        />
      </AppField>

      <AppField label="Password" for-id="login-password" :hint="error ? undefined : undefined">
        <AppInput
          id="login-password"
          v-model="password"
          type="password"
          autocomplete="current-password"
          required
          :invalid="!!error"
        />
        <span v-if="error" class="font-body text-body-sm text-light-error dark:text-dark-error"
          >Password did not match.</span
        >
      </AppField>

      <AppButton type="submit" size="lg" block class="mt-1" :loading="busy">
        {{ busy ? "Signing in…" : "Sign in" }}
      </AppButton>
    </form>
  </AuthShell>
</template>
