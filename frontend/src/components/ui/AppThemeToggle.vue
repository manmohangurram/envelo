<script setup lang="ts">
import AppIconButton from "@/components/ui/AppIconButton.vue";
import { useTheme } from "@/composables/useTheme";

withDefaults(defineProps<{ variant?: "surface" | "outline" }>(), { variant: "surface" });

const { toggle } = useTheme();
</script>

<template>
  <AppIconButton
    icon="contrast"
    label="Toggle color theme"
    :variant="variant"
    :icon-size="18"
    @click="toggle"
  />
</template>
