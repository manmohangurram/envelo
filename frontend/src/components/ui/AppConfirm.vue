<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, useId, watch } from "vue";
import AppThemeToggle from "@/components/ui/AppThemeToggle.vue";

const props = withDefaults(
  defineProps<{
    open: boolean;
    title: string;
    message: string;
    confirmLabel: string;
    busy?: boolean;
    icon?: string;
  }>(),
  { busy: false, icon: "delete_forever" },
);
const emit = defineEmits<{ close: []; confirm: [] }>();

const titleId = useId();
const descId = useId();
const dialog = ref<HTMLElement | null>(null);
let restore: HTMLElement | null = null;

watch(
  () => props.open,
  async (open) => {
    if (open) {
      restore = document.activeElement as HTMLElement | null;
      await nextTick();
      dialog.value?.querySelector<HTMLElement>("[data-autofocus]")?.focus();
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
        role="alertdialog"
        aria-modal="true"
        :aria-labelledby="titleId"
        :aria-describedby="descId"
        tabindex="-1"
        class="w-full max-w-md max-h-[calc(100dvh-32px)] overflow-y-auto rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-high dark:bg-dark-surface-container-high p-6 flex flex-col gap-6 focus:outline-none"
      >
        <header class="flex items-start justify-between gap-4">
          <div class="flex items-center gap-2 min-w-0">
            <span
              class="w-9 h-9 rounded-[6px] bg-light-error-container dark:bg-dark-error-container text-light-on-error-container dark:text-dark-on-error-container inline-flex items-center justify-center shrink-0"
            >
              <span class="material-symbols-outlined text-[20px]" aria-hidden="true">{{
                icon
              }}</span>
            </span>
            <h2 :id="titleId" class="font-headline text-headline-md">{{ title }}</h2>
          </div>
          <AppThemeToggle variant="outline" class="shrink-0" />
        </header>

        <p
          :id="descId"
          class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant"
        >
          {{ message }}
        </p>

        <footer
          class="pt-4 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-end gap-2"
        >
          <button
            type="button"
            data-autofocus
            class="min-h-[40px] px-4 rounded-[6px] border border-light-primary dark:border-dark-primary bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest font-label text-label-md focus:outline-none focus:ring-2 focus:ring-light-primary dark:focus:ring-dark-primary"
            @click="emit('close')"
          >
            Cancel
          </button>
          <button
            type="button"
            :disabled="busy"
            class="min-h-[40px] px-4 rounded-[6px] bg-light-error dark:bg-dark-error text-light-on-error dark:text-dark-on-error font-label text-label-md disabled:opacity-60"
            @click="emit('confirm')"
          >
            {{ confirmLabel }}
          </button>
        </footer>
      </div>
    </div>
  </Teleport>
</template>
