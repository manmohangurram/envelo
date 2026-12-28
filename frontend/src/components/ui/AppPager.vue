<script setup lang="ts">
import AppButton from "@/components/ui/AppButton.vue";

defineProps<{ summary: string; hasPrevious: boolean; hasNext: boolean }>();
const emit = defineEmits<{ previous: []; next: [] }>();
</script>

<template>
  <div
    class="flex items-center justify-between pt-2 border-t border-light-outline-variant dark:border-dark-outline-variant"
  >
    <span
      class="font-mono text-mono-sm tabular-nums text-light-on-surface-variant dark:text-dark-on-surface-variant"
      >{{ summary }}</span
    >
    <div class="flex items-center gap-2">
      <AppButton
        variant="outline"
        :muted-disabled="true"
        :disabled="!hasPrevious"
        :class="
          hasPrevious ? 'bg-light-surface-container-low dark:bg-dark-surface-container-low' : ''
        "
        @click="emit('previous')"
      >
        Previous
      </AppButton>
      <AppButton
        variant="outline"
        :muted-disabled="true"
        :disabled="!hasNext"
        :class="hasNext ? 'bg-light-surface-container-low dark:bg-dark-surface-container-low' : ''"
        @click="emit('next')"
      >
        Next
      </AppButton>
    </div>
  </div>
</template>
