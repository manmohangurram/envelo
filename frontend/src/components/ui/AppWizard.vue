<script setup lang="ts">
import AppButton from "@/components/ui/AppButton.vue";
import AppThemeToggle from "@/components/ui/AppThemeToggle.vue";

// One shell for every multi-step flow: a fixed box, so the dialog does not jump
// when a step is shorter than the last one. The body scrolls; the footer stays.
const props = withDefaults(
  defineProps<{
    open: boolean;
    title: string;
    subtitle?: string;
    steps: string[];
    current: number;
    nextLabel?: string;
    finalLabel?: string;
    busy?: boolean;
    canNext?: boolean;
    canBack?: boolean;
  }>(),
  {
    nextLabel: "Continue",
    finalLabel: "",
    busy: false,
    canNext: true,
    canBack: true,
  },
);

const emit = defineEmits<{ close: []; back: []; next: []; finish: [] }>();

function next(): void {
  if (!props.canNext || props.busy) return;
  if (props.current >= props.steps.length - 1) emit("finish");
  else emit("next");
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
        role="dialog"
        aria-modal="true"
        :aria-label="title"
        class="w-full max-w-2xl max-h-[calc(100dvh-32px)] rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-high dark:bg-dark-surface-container-high p-6 flex flex-col gap-6"
      >
        <header class="flex items-center justify-between gap-4">
          <div class="min-w-0">
            <h2 class="font-headline text-headline-md">{{ title }}</h2>
            <p
              v-if="subtitle"
              class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >
              {{ subtitle }}
            </p>
          </div>
          <AppThemeToggle variant="outline" />
        </header>

        <ol class="flex flex-wrap items-center gap-2" aria-label="Steps">
          <li
            v-for="(label, index) in steps"
            :key="label"
            :aria-current="index === current ? 'step' : undefined"
            class="flex items-center gap-2"
          >
            <span
              class="inline-flex items-center gap-2 font-label text-label-sm uppercase"
              :class="
                index === current
                  ? 'text-light-primary dark:text-dark-primary'
                  : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'
              "
            >
              <span
                class="w-5 h-5 rounded-full border inline-flex items-center justify-center font-mono text-[10px]"
                :class="
                  index <= current
                    ? 'border-light-primary dark:border-dark-primary text-light-primary dark:text-dark-primary'
                    : 'border-light-outline-variant dark:border-dark-outline-variant text-light-outline dark:text-dark-outline'
                "
                >{{ index < current ? "✓" : index + 1 }}</span
              >
              {{ label }}
            </span>
            <span
              v-if="index < steps.length - 1"
              class="h-px w-5 bg-light-outline-variant dark:bg-dark-outline-variant"
              aria-hidden="true"
            />
          </li>
        </ol>

        <div class="min-h-0 flex-1 overflow-y-auto pr-1 flex flex-col gap-4">
          <slot />
        </div>

        <footer
          class="pt-4 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center gap-2"
        >
          <slot name="footer" />
          <AppButton
            v-if="current > 0"
            variant="outline"
            :disabled="!canBack || busy"
            @click="emit('back')"
          >
            Back
          </AppButton>
          <div class="grow" />
          <span
            class="font-mono text-mono-sm tabular-nums text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >Step {{ current + 1 }} of {{ steps.length }}</span
          >
          <AppButton :disabled="!canNext || busy" :loading="busy" @click="next">
            {{ current >= steps.length - 1 ? finalLabel || nextLabel : nextLabel }}
          </AppButton>
        </footer>
      </div>
    </div>
  </Teleport>
</template>
