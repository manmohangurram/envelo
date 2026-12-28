<script setup lang="ts">
defineProps<{ icon: string; title: string; message: string }>();
</script>

<template>
  <div class="flex-1 flex flex-col items-center justify-center py-12 text-center gap-4">
    <span
      class="w-12 h-12 rounded-md bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant inline-flex items-center justify-center text-light-on-surface-variant dark:text-dark-on-surface-variant"
    >
      <span class="material-symbols-outlined text-[24px]" aria-hidden="true">{{ icon }}</span>
    </span>
    <h2 class="font-headline text-headline-md">{{ title }}</h2>
    <p
      class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant max-w-md"
    >
      {{ message }}
    </p>
    <slot />
  </div>
</template>
