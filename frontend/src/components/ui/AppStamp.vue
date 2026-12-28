<script setup lang="ts">
import { computed } from "vue";

const props = defineProps<{
  tone?: "ok" | "warn" | "bad" | "mute";
  icon?: string;
}>();

const TONES = {
  ok: "bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container",
  warn: "bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container",
  bad: "bg-light-error-container dark:bg-dark-error-container text-light-on-error-container dark:text-dark-on-error-container",
  mute: "bg-light-surface-container-highest dark:bg-dark-surface-container-highest text-light-on-surface-variant dark:text-dark-on-surface-variant",
};

const classes = computed(() => [
  "inline-flex items-center gap-1 px-2 py-1 rounded-sm font-label text-label-sm uppercase whitespace-nowrap",
  TONES[props.tone ?? "mute"],
]);
</script>

<template>
  <span :class="classes">
    <span v-if="icon" class="material-symbols-outlined text-[14px]" aria-hidden="true">{{
      icon
    }}</span>
    <slot />
  </span>
</template>
