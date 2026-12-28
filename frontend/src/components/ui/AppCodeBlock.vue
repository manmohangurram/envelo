<script setup lang="ts">
withDefaults(defineProps<{ padded?: boolean }>(), { padded: true });
</script>

<template>
  <pre
    class="rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest font-mono text-mono-sm overflow-x-auto text-light-on-surface dark:text-dark-on-surface"
    :class="padded ? 'p-4' : ''"
  ><slot /></pre>
</template>
