<script setup lang="ts">
import { useId } from "vue";

withDefaults(
  defineProps<{
    placeholder?: string;
    ariaLabel?: string;
    enter?: boolean;
  }>(),
  {},
);

const model = defineModel<string>({ required: true });
const emit = defineEmits<{ enter: [] }>();
const autoId = useId();
</script>

<template>
  <div class="relative flex items-center">
    <span
      class="material-symbols-outlined text-[18px] text-light-outline dark:text-dark-outline absolute left-4 pointer-events-none"
      aria-hidden="true"
      >search</span
    >
    <input
      :id="autoId"
      :name="autoId"
      v-model="model"
      type="search"
      :aria-label="ariaLabel ?? placeholder"
      :placeholder="placeholder"
      class="w-full min-h-[44px] pl-10 pr-4 rounded-[6px] border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest text-light-on-surface dark:text-dark-on-surface font-body text-body-sm focus-visible:outline-none focus-visible:border-light-primary dark:focus-visible:border-dark-primary"
      @keyup.enter="emit('enter')"
    />
  </div>
</template>
