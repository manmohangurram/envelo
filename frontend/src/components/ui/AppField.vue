<script setup lang="ts">
defineProps<{
  label: string;
  hint?: string;
  error?: string;
  forId?: string;
}>();
</script>

<template>
  <label class="flex flex-col gap-1" :for="forId">
    <span
      class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
      >{{ label }}</span
    >
    <slot />
    <span v-if="error" class="font-body text-body-sm text-light-error dark:text-dark-error">{{
      error
    }}</span>
    <span
      v-else-if="hint"
      class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
      >{{ hint }}</span
    >
  </label>
</template>
