<script setup lang="ts" generic="T extends string">
const model = defineModel<T>({ required: true });

defineProps<{
  options: { value: T; label: string }[];
  label: string;
}>();
</script>

<template>
  <div
    class="inline-flex rounded-[6px] border border-light-outline-variant dark:border-dark-outline-variant overflow-hidden"
    role="group"
    :aria-label="label"
  >
    <button
      v-for="option in options"
      :key="option.value"
      type="button"
      :aria-pressed="model === option.value"
      class="px-4 py-1 font-label text-label-sm uppercase transition-colors duration-[120ms] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      :class="
        model === option.value
          ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
          : 'bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface-variant dark:text-dark-on-surface-variant'
      "
      @click="model = option.value"
    >
      {{ option.label }}
    </button>
  </div>
</template>
