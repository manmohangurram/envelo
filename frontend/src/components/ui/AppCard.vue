<script setup lang="ts">
withDefaults(
  defineProps<{
    tone?: "low" | "lowest" | "high";
    padded?: boolean;
    divided?: boolean;
    tag?: string;
  }>(),
  { tone: "low", padded: false, divided: false, tag: "div" },
);
</script>

<template>
  <component
    :is="tag"
    class="border border-light-outline-variant dark:border-dark-outline-variant"
    :class="[
      tone === 'low'
        ? 'bg-light-surface-container-low dark:bg-dark-surface-container-low'
        : tone === 'lowest'
          ? 'bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest'
          : 'bg-light-surface-container-high dark:bg-dark-surface-container-high',
      tone === 'high' ? 'rounded-md' : 'rounded-md',
      padded ? 'p-6 flex flex-col gap-4' : '',
      divided ? 'divide-y divide-light-outline-variant dark:divide-dark-outline-variant' : '',
    ]"
  >
    <slot />
  </component>
</template>
