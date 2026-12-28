<script setup lang="ts">
import { computed, useId } from "vue";

const props = withDefaults(
  defineProps<{
    id?: string;
    options?: { value: string; label: string }[];
    ariaLabel?: string;
    variant?: "body" | "bodySm" | "mono";
    size?: "md" | "lg";
    surface?: "low" | "lowest";
    padding?: "sm" | "mid" | "md";
  }>(),
  { variant: "bodySm", size: "md", surface: "low", padding: "sm" },
);

const model = defineModel<string>({ required: true });
const emit = defineEmits<{ change: [value: string] }>();
const autoId = useId();

const VARIANTS = {
  body: "font-body text-body-md",
  bodySm: "font-body text-body-sm",
  mono: "font-mono text-mono-sm",
};
const SIZES = { md: "min-h-[40px]", lg: "min-h-[44px]" };
const SURFACES = {
  low: "bg-light-surface-container-low dark:bg-dark-surface-container-low",
  lowest: "bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest",
};
const PADDING = { sm: "px-2 py-2", mid: "px-3 py-2", md: "px-4 py-2" };

const classes = computed(() => [
  VARIANTS[props.variant],
  SIZES[props.size],
  SURFACES[props.surface],
  PADDING[props.padding],
]);
</script>

<template>
  <select
    :id="id ?? autoId"
    :name="id ?? autoId"
    v-model="model"
    :aria-label="ariaLabel"
    class="ctl-select rounded-[6px] border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface focus-visible:outline-none focus-visible:border-light-primary dark:focus-visible:border-dark-primary"
    :class="classes"
    @change="emit('change', model)"
  >
    <option v-for="option in options" :key="option.value" :value="option.value">
      {{ option.label }}
    </option>
    <slot />
  </select>
</template>
