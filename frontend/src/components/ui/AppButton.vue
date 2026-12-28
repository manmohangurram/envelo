<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";

const props = withDefaults(
  defineProps<{
    variant?:
      | "primary"
      | "outline"
      | "error"
      | "error-outline"
      | "surface"
      | "surface-outline"
      | "surface-low"
      | "ghost";
    size?: "sm" | "md" | "lg";
    block?: boolean;
    to?: string;
    type?: "button" | "submit";
    icon?: string;
    iconSize?: number;
    disabled?: boolean;
    mutedDisabled?: boolean;
    loading?: boolean;
  }>(),
  { variant: "primary", size: "md", type: "button", iconSize: 16 },
);

const VARIANTS = {
  primary: "bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary",
  outline: "border border-light-outline-variant dark:border-dark-outline-variant",
  error: "bg-light-error dark:bg-dark-error text-light-on-error dark:text-dark-on-error",
  "error-outline":
    "border border-light-error dark:border-dark-error text-light-error dark:text-dark-error",
  surface: "bg-light-surface-container-high dark:bg-dark-surface-container-high",
  "surface-outline":
    "border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container-high dark:hover:bg-dark-surface-container-high",
  "surface-low":
    "border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low hover:bg-light-surface-container-high dark:hover:bg-dark-surface-container-high",
  ghost:
    "text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container-high dark:hover:bg-dark-surface-container-high",
};

const SIZES = {
  sm: "min-h-[40px] px-2 font-label text-label-sm uppercase",
  md: "min-h-[40px] px-4 font-label text-label-md",
  lg: "min-h-[44px] px-4 font-label text-label-md",
};

const classes = computed(() => [
  VARIANTS[props.variant],
  SIZES[props.size],
  props.block ? "w-full" : "",
]);
</script>

<template>
  <component
    :is="to ? RouterLink : 'button'"
    :to="to"
    :type="to ? undefined : type"
    :disabled="to ? undefined : disabled || loading"
    :aria-busy="loading || undefined"
    class="inline-flex items-center justify-center gap-2 rounded-[6px] whitespace-nowrap transition-colors duration-[120ms] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary focus-visible:ring-offset-2 focus-visible:ring-offset-light-surface dark:focus-visible:ring-offset-dark-surface disabled:opacity-60 disabled:cursor-not-allowed"
    :class="[
      classes,
      mutedDisabled
        ? 'disabled:opacity-100 disabled:text-light-outline dark:disabled:text-dark-outline'
        : '',
    ]"
  >
    <span
      v-if="icon"
      class="material-symbols-outlined"
      :style="{ fontSize: `${iconSize}px` }"
      aria-hidden="true"
      >{{ icon }}</span
    >
    <slot />
  </component>
</template>
