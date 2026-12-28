<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";

const props = withDefaults(
  defineProps<{
    icon: string;
    label: string;
    variant?: "outline" | "surface" | "error" | "ghost" | "danger-ghost";
    size?: "xs" | "md" | "lg";
    iconSize?: number;
    to?: string;
    type?: "button" | "submit";
    disabled?: boolean;
  }>(),
  { variant: "outline", size: "md", iconSize: 18, type: "button" },
);

const VARIANTS = {
  outline:
    "border border-light-outline-variant dark:border-dark-outline-variant hover:bg-light-surface-container-high dark:hover:bg-dark-surface-container-high",
  surface:
    "border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low",
  error: "border border-light-error dark:border-dark-error text-light-error dark:text-dark-error",
  ghost:
    "text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container-high dark:hover:bg-dark-surface-container-high",
  "danger-ghost":
    "text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-error dark:hover:text-dark-error",
};

const SIZES = { xs: "w-8 h-8", md: "w-10 h-10", lg: "w-11 h-11" };

const classes = computed(() => [VARIANTS[props.variant], SIZES[props.size]]);
</script>

<template>
  <component
    :is="to ? RouterLink : 'button'"
    :to="to"
    :type="to ? undefined : type"
    :disabled="to ? undefined : disabled"
    :aria-label="label"
    class="inline-flex items-center justify-center rounded-[6px] shrink-0 transition-colors duration-[120ms] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary focus-visible:ring-offset-2 focus-visible:ring-offset-light-surface dark:focus-visible:ring-offset-dark-surface disabled:opacity-60 disabled:cursor-not-allowed"
    :class="classes"
  >
    <span
      class="material-symbols-outlined"
      :style="{ fontSize: `${iconSize}px` }"
      aria-hidden="true"
      >{{ icon }}</span
    >
  </component>
</template>
