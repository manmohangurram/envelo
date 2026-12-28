<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId, watch } from "vue";
import AppIconButton from "@/components/ui/AppIconButton.vue";
import AppThemeToggle from "@/components/ui/AppThemeToggle.vue";

const props = withDefaults(
  defineProps<{
    open: boolean;
    title: string;
    subtitle?: string;
    size?: "sm" | "md" | "lg";
    gap?: "md" | "lg";
  }>(),
  { size: "md", gap: "lg" },
);
const emit = defineEmits<{ close: [] }>();

const titleId = useId();
const dialog = ref<HTMLElement | null>(null);
let restore: HTMLElement | null = null;

const width = computed(() => ({ sm: "max-w-md", md: "max-w-lg", lg: "max-w-2xl" })[props.size]);

watch(
  () => props.open,
  async (open) => {
    if (open) {
      restore = document.activeElement as HTMLElement | null;
      await nextTick();
      dialog.value?.focus();
      document.addEventListener("keydown", onKey, true);
    } else {
      document.removeEventListener("keydown", onKey, true);
      restore?.focus?.();
    }
  },
);

onBeforeUnmount(() => document.removeEventListener("keydown", onKey, true));

function onKey(event: KeyboardEvent): void {
  if (event.key === "Escape") {
    event.stopPropagation();
    emit("close");
    return;
  }
  if (event.key !== "Tab" || !dialog.value) return;

  const focusable = Array.from(
    dialog.value.querySelectorAll<HTMLElement>(
      'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])',
    ),
  ).filter((element) => !element.hasAttribute("disabled"));
  if (focusable.length === 0) return;

  const first = focusable[0];
  const last = focusable[focusable.length - 1];
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault();
    first.focus();
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-30 bg-black/60 flex items-center justify-center p-4"
      @click.self="emit('close')"
    >
      <div
        ref="dialog"
        role="dialog"
        aria-modal="true"
        :aria-labelledby="titleId"
        tabindex="-1"
        class="w-full max-h-[calc(100dvh-32px)] overflow-y-auto rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-high dark:bg-dark-surface-container-high p-6 flex flex-col focus:outline-none"
        :class="[width, props.gap === 'md' ? 'gap-4' : 'gap-6']"
      >
        <header class="flex items-center justify-between gap-4">
          <div class="min-w-0">
            <h2 :id="titleId" class="font-headline text-headline-md">{{ title }}</h2>
            <p
              v-if="subtitle"
              class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >
              {{ subtitle }}
            </p>
          </div>
          <div class="flex items-center gap-1">
            <AppThemeToggle variant="outline" />
            <AppIconButton
              icon="close"
              label="Close dialog"
              variant="outline"
              @click="emit('close')"
            />
          </div>
        </header>

        <slot />

        <footer
          v-if="$slots.footer"
          class="pt-4 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-end gap-2"
        >
          <slot name="footer" />
        </footer>
      </div>
    </div>
  </Teleport>
</template>
