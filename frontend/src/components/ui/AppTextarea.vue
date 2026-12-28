<script setup lang="ts">
import { useId } from "vue";

withDefaults(
  defineProps<{
    id?: string;
    placeholder?: string;
    rows?: number;
    required?: boolean;
    ariaLabel?: string;
  }>(),
  { rows: 6 },
);

const model = defineModel<string>({ required: true });
const autoId = useId();
</script>

<template>
  <textarea
    :id="id ?? autoId"
    :name="id ?? autoId"
    v-model="model"
    :rows="rows"
    :placeholder="placeholder"
    :required="required"
    :aria-label="ariaLabel"
    class="w-full px-4 py-2 rounded-[6px] border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm focus-visible:outline-none focus-visible:border-light-primary dark:focus-visible:border-dark-primary"
  />
</template>
