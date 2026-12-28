<script setup lang="ts">
import { computed } from "vue";

const props = withDefaults(
  defineProps<{
    tone?: "error" | "warning" | "success" | "info";
    layout?: "inline" | "banner";
    title?: string;
    message?: string;
    icon?: string;
  }>(),
  { tone: "error", layout: "inline" },
);

const TONES = {
  error: {
    card: "border-light-error dark:border-dark-error bg-light-error-container dark:bg-dark-error-container text-light-on-error-container dark:text-dark-on-error-container",
    icon: "error",
  },
  warning: {
    card: "border-light-warning dark:border-dark-warning bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container",
    icon: "info",
  },
  success: {
    card: "border-light-success dark:border-dark-success bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container",
    icon: "check_circle",
  },
  info: {
    card: "border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface",
    icon: "info",
  },
};

const tone = computed(() => TONES[props.tone]);
const iconName = computed(() => props.icon ?? tone.value.icon);
</script>

<template>
  <div
    v-if="layout === 'banner'"
    role="alert"
    class="rounded-md border p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
    :class="tone.card"
  >
    <div class="flex items-start gap-2">
      <span class="material-symbols-outlined text-[20px] shrink-0" aria-hidden="true">{{
        iconName
      }}</span>
      <div class="flex flex-col gap-1">
        <span v-if="title" class="font-title text-title-md">{{ title }}</span>
        <span v-if="$slots.default || message" class="font-mono text-mono-sm"
          ><slot>{{ message }}</slot></span
        >
      </div>
    </div>
    <slot name="action" />
  </div>

  <div
    v-else
    role="alert"
    class="rounded-[6px] border p-4 flex items-start gap-2"
    :class="tone.card"
  >
    <span class="material-symbols-outlined text-[18px] shrink-0" aria-hidden="true">{{
      iconName
    }}</span>
    <div class="min-w-0 flex flex-col gap-1">
      <span v-if="title" class="font-label text-label-md uppercase">{{ title }}</span>
      <span v-if="$slots.default || message" class="font-body text-body-sm"
        ><slot>{{ message }}</slot></span
      >
    </div>
  </div>
</template>
