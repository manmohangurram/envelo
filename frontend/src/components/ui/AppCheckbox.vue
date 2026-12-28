<script setup lang="ts">
import { useId } from "vue";

withDefaults(defineProps<{ label?: string; ariaLabel?: string; disabled?: boolean }>(), {});

const model = defineModel<boolean>({ required: true });
const autoId = useId();
</script>

<template>
  <label class="flex items-center gap-2 min-h-[40px]">
    <input
      :id="autoId"
      :name="autoId"
      type="checkbox"
      class="ctl-check"
      :checked="model"
      :disabled="disabled"
      :aria-label="label ? undefined : ariaLabel"
      @change="model = ($event.target as HTMLInputElement).checked"
    />
    <span v-if="label" class="font-body text-body-md">{{ label }}</span>
  </label>
</template>
