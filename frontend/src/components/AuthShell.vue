<script setup lang="ts">
import { onMounted } from "vue";
import AppButton from "@/components/ui/AppButton.vue";
import { useTheme } from "@/composables/useTheme";
import { useVersion } from "@/composables/useVersion";

const { toggle: toggleTheme } = useTheme();
const { version, load } = useVersion();

onMounted(load);
</script>

<template>
  <div
    class="min-h-screen flex flex-col bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-body antialiased"
  >
    <header
      class="w-full px-4 lg:px-8 py-4 flex items-center justify-between border-b border-light-outline-variant dark:border-dark-outline-variant"
    >
      <div class="flex items-center gap-2">
        <span
          class="w-6 h-6 rounded-sm bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary inline-flex items-center justify-center"
        >
          <span class="material-symbols-outlined text-[15px]" aria-hidden="true">mail_lock</span>
        </span>
        <span class="font-headline text-title-md">Envelo</span>
      </div>
      <AppButton variant="surface-low" size="sm" class="px-4 gap-1" @click="toggleTheme">
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">contrast</span>
        <span>Theme</span>
      </AppButton>
    </header>

    <main class="flex-1 flex flex-col items-center justify-center px-4 lg:px-8 py-12">
      <div
        class="w-full max-w-sm rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low p-6 lg:p-8 flex flex-col gap-6"
      >
        <slot />
      </div>
    </main>

    <footer
      class="px-4 lg:px-8 py-4 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-between text-light-on-surface-variant dark:text-dark-on-surface-variant"
    >
      <span class="font-mono text-mono-sm">envelo.internal</span>
      <span class="font-mono text-mono-sm">{{ version || "dev" }}</span>
    </footer>
  </div>
</template>
