<script setup lang="ts">
import AppIconButton from "@/components/ui/AppIconButton.vue";
import AppThemeToggle from "@/components/ui/AppThemeToggle.vue";
import { useNav } from "@/composables/useNav";

withDefaults(
  defineProps<{
    title: string;
    backTo?: string;
    backLabel?: string;
    menu?: boolean;
    truncate?: boolean;
    variant?: "page" | "tabs";
  }>(),
  { menu: true, truncate: false, variant: "page" },
);

const { openNav } = useNav();
</script>

<template>
  <header
    class="sticky top-0 z-20 px-4 lg:px-8 border-b border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface"
    :class="
      variant === 'tabs'
        ? 'pt-4 flex flex-col gap-4'
        : 'py-4 flex items-center justify-between gap-4'
    "
  >
    <template v-if="variant === 'tabs'">
      <div class="flex items-center justify-between gap-4">
        <div class="flex items-center gap-2 min-w-0">
          <AppIconButton
            v-if="backTo"
            :to="backTo"
            :label="backLabel ?? 'Back'"
            icon="arrow_back"
            variant="outline"
          />
          <AppIconButton
            v-else-if="menu"
            icon="menu"
            label="Open navigation"
            size="lg"
            :icon-size="20"
            class="lg:hidden"
            @click="openNav"
          />
          <h1
            class="font-headline text-headline-lg-mobile lg:text-headline-lg"
            :class="truncate ? 'truncate' : ''"
          >
            {{ title }}
          </h1>
          <slot name="badge" />
        </div>
        <div class="flex items-center gap-2 shrink-0">
          <AppThemeToggle />
          <slot />
        </div>
      </div>
      <slot name="below" />
    </template>

    <template v-else>
      <div class="flex items-center gap-2 min-w-0">
        <AppIconButton
          v-if="backTo"
          :to="backTo"
          :label="backLabel ?? 'Back'"
          icon="arrow_back"
          variant="outline"
        />
        <AppIconButton
          v-else-if="menu"
          icon="menu"
          label="Open navigation"
          size="lg"
          :icon-size="20"
          class="lg:hidden"
          @click="openNav"
        />
        <h1
          class="font-headline text-headline-lg-mobile lg:text-headline-lg"
          :class="truncate ? 'truncate' : ''"
        >
          {{ title }}
        </h1>
        <slot name="badge" />
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <AppThemeToggle />
        <slot />
      </div>
    </template>
  </header>
</template>
