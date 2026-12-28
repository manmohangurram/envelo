<script setup lang="ts">
import { useToaster } from "@/composables/useToaster";

const { toasts, dismiss } = useToaster();

const TONES = {
  ok: {
    border: "border-light-success dark:border-dark-success",
    icon: "check_circle",
    tone: "text-light-success dark:text-dark-success",
  },
  warn: {
    border: "border-light-warning dark:border-dark-warning",
    icon: "warning",
    tone: "text-light-warning dark:text-dark-warning",
  },
  bad: {
    border: "border-light-error dark:border-dark-error",
    icon: "error",
    tone: "text-light-error dark:text-dark-error",
  },
};
</script>

<template>
  <div class="fixed bottom-4 right-4 z-[60] flex flex-col items-end gap-2" aria-live="polite">
    <div
      v-for="toast in toasts"
      :key="toast.id"
      role="status"
      class="w-full sm:w-auto sm:min-w-[340px] rounded-md border bg-light-surface-container-high dark:bg-dark-surface-container-high p-4 flex items-center justify-between gap-4"
      :class="TONES[toast.tone].border"
    >
      <div class="flex items-center gap-2">
        <span
          class="material-symbols-outlined text-[18px]"
          :class="TONES[toast.tone].tone"
          aria-hidden="true"
          >{{ TONES[toast.tone].icon }}</span
        >
        <span class="font-body text-body-md">{{ toast.message }}</span>
      </div>
      <button
        type="button"
        aria-label="Dismiss notification"
        class="inline-flex items-center justify-center w-8 h-8 rounded-[6px] text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container shrink-0"
        @click="dismiss(toast.id)"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">close</span>
      </button>
    </div>
  </div>
</template>
