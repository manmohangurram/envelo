<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import ParserSteps, { type ParserForm } from "@/components/ParserSteps.vue";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppWizard from "@/components/ui/AppWizard.vue";
import { useToaster } from "@/composables/useToaster";
import { ApiError, api } from "@/lib/api";
import type { Mailbox, Notifier } from "@/lib/types";

// Creating a parser is a guided dialog, not a page: three steps, one box, the
// same fields the editor shows.
const props = defineProps<{ open: boolean }>();
const emit = defineEmits<{ close: []; created: [id: string] }>();

const { push } = useToaster();

const step = ref(0);
const saving = ref(false);
const error = ref("");
const mailboxes = ref<Mailbox[]>([]);
const notifiers = ref<Notifier[]>([]);

const form = reactive<ParserForm>({
  name: "",
  enabled: true,
  notifierId: "",
  conditionsMode: "ALL",
  mailboxIds: [],
  fields: [],
  conditions: [],
  payloadTemplate: "",
});

const steps = ["Match", "Extract", "Deliver"];

const matchReady = computed(
  () => form.name.trim() !== "" && form.mailboxIds.length > 0 && form.conditions.length > 0,
);
const extractReady = computed(() => form.fields.length > 0);
const deliverReady = computed(() => form.notifierId !== "");

const canNext = computed(
  () => [matchReady.value, extractReady.value, deliverReady.value][step.value] === true,
);

function reset(): void {
  step.value = 0;
  error.value = "";
  form.name = "";
  form.enabled = true;
  form.notifierId = "";
  form.conditionsMode = "ALL";
  form.mailboxIds = [];
  form.fields = [];
  form.conditions = [];
  form.payloadTemplate = "";
}

watch(
  () => props.open,
  async (open) => {
    if (!open) return;
    reset();
    try {
      const [mailboxList, notifierList] = await Promise.all([api.mailboxes(), api.notifiers()]);
      mailboxes.value = mailboxList.mailboxes;
      notifiers.value = notifierList.notifiers;
    } catch (failure) {
      error.value = failure instanceof Error ? failure.message : "Could not load the form.";
    }
  },
);

async function finish(): Promise<void> {
  error.value = "";
  saving.value = true;
  try {
    const { parser } = await api.createParser({
      name: form.name,
      enabled: form.enabled,
      notifierId: form.notifierId,
      conditionsMode: form.conditionsMode,
      mailboxIds: form.mailboxIds,
      fields: form.fields.map((field) => ({ key: field.key, type: field.type })),
      conditions: form.conditions,
      templates: [],
      payloadTemplate: form.payloadTemplate,
    });
    push("Parser created.");
    emit("created", parser.id);
  } catch (failure) {
    error.value = failure instanceof ApiError ? failure.message : "Could not create the parser.";
    step.value = 0;
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <AppWizard
    :open="open"
    title="New parser"
    subtitle="Watch mail, extract a document, deliver it."
    :steps="steps"
    :current="step"
    :busy="saving"
    :can-next="canNext"
    next-label="Continue"
    final-label="Create parser"
    @close="emit('close')"
    @back="step = Math.max(0, step - 1)"
    @next="step = Math.min(steps.length - 1, step + 1)"
    @finish="finish"
  >
    <AppAlert v-if="error" layout="inline" :message="error" />

    <p
      class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
    >
      {{
        step === 0
          ? "Which mail is this? Every row must pass when the mode is ALL."
          : step === 1
            ? "The fields that fix the document. A date field is normalised to UTC."
            : "Where the document goes, and the payload that wraps it."
      }}
    </p>

    <ParserSteps
      :step="step === 0 ? 'match' : step === 1 ? 'extract' : 'deliver'"
      :form="form"
      :mailboxes="mailboxes"
      :notifiers="notifiers"
    />
  </AppWizard>
</template>
