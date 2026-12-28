<script setup lang="ts">
import { computed, useId } from "vue";

const props = withDefaults(
  defineProps<{
    id?: string;
    type?: string;
    placeholder?: string;
    invalid?: boolean;
    required?: boolean;
    autocomplete?: string;
    min?: number | string;
    max?: number | string;
    variant?: "body" | "bodySm" | "mono" | "monoMd";
    size?: "md" | "sm";
    tabular?: boolean;
  }>(),
  { variant: "body", type: "text", size: "md" },
);

const [model, modifiers] = defineModel<string | number>({ required: true });
const autoId = useId();

const VARIANTS = {
  body: "font-body text-body-md",
  bodySm: "font-body text-body-sm",
  mono: "font-mono text-mono-sm",
  monoMd: "font-mono text-mono-md",
};

const classes = computed(() => [
  VARIANTS[props.variant],
  props.size === "sm" ? "min-h-[40px] px-2 py-2" : "min-h-[44px] px-4",
  props.tabular ? "tabular-nums" : "",
  props.invalid
    ? "border-light-error dark:border-dark-error focus-visible:ring-light-error/30 dark:focus-visible:ring-dark-error/30"
    : "border-light-outline-variant dark:border-dark-outline-variant focus-visible:border-light-primary dark:focus-visible:border-dark-primary focus-visible:ring-light-primary/30 dark:focus-visible:ring-dark-primary/30",
]);

function onInput(event: Event): void {
  const value = (event.target as HTMLInputElement).value;
  model.value = modifiers.number ? Number(value) : value;
}
</script>

<template>
  <input
    :id="id ?? autoId"
    :name="id ?? autoId"
    :value="model"
    class="w-full rounded-[6px] border bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest text-light-on-surface dark:text-dark-on-surface focus-visible:outline-none focus-visible:ring-2"
    :class="classes"
    :type="type"
    :placeholder="placeholder"
    :required="required"
    :autocomplete="autocomplete"
    :min="min"
    :max="max"
    @input="onInput"
  />
</template>
