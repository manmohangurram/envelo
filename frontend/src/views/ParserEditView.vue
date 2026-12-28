<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import AppAlert from "@/components/ui/AppAlert.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppCard from "@/components/ui/AppCard.vue";
import AppCheckbox from "@/components/ui/AppCheckbox.vue";
import AppCodeBlock from "@/components/ui/AppCodeBlock.vue";
import AppConfirm from "@/components/ui/AppConfirm.vue";
import AppField from "@/components/ui/AppField.vue";
import AppIconButton from "@/components/ui/AppIconButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import AppModal from "@/components/ui/AppModal.vue";
import AppPageHeader from "@/components/ui/AppPageHeader.vue";
import AppSelect from "@/components/ui/AppSelect.vue";
import AppSegmented from "@/components/ui/AppSegmented.vue";
import AppStamp from "@/components/ui/AppStamp.vue";
import AppTextarea from "@/components/ui/AppTextarea.vue";

import { useToaster } from "@/composables/useToaster";
import { ApiError, api } from "@/lib/api";
import { compose, type Selection } from "@/lib/compose";
import { relative, statusStamp, utcShort } from "@/lib/format";
import { renderPayload, type PayloadContext } from "@/lib/payload";
import type {
  FieldType,
  Mailbox,
  Match,
  Message,
  Notifier,
  Parser,
  ParserInput,
  Preview,
  Segment,
} from "@/lib/types";

type StepKey = "match" | "extract" | "teach" | "deliver";

const STEPS: { key: StepKey; label: string }[] = [
  { key: "match", label: "1 · Match" },
  { key: "extract", label: "2 · Extract" },
  { key: "teach", label: "3 · Teach" },
  { key: "deliver", label: "4 · Deliver" },
];

const FIELDS = [
  { value: "from", label: "From" },
  { value: "to", label: "To" },
  { value: "cc", label: "CC" },
  { value: "subject", label: "Subject" },
];

const OPERATORS = [
  { value: "equals", label: "equals" },
  { value: "contains", label: "contains" },
  { value: "startsWith", label: "starts with" },
  { value: "endsWith", label: "ends with" },
  { value: "matches", label: "matches regex" },
];

const PAYLOAD_PLACEHOLDERS = [
  "{{data}}",
  "{{parser.name}}",
  "{{parser.id}}",
  "{{message.subject}}",
  "{{message.receivedAt}}",
];

const route = useRoute();
const router = useRouter();
const { push: toast } = useToaster();

const parserId = computed(() => (typeof route.params.id === "string" ? route.params.id : ""));

const activeStep = computed<StepKey>(() => {
  const value = route.query.step;
  if (value === "extract" || value === "teach" || value === "deliver") return value;
  return "match";
});

const loading = ref(true);
const saving = ref(false);
const deleting = ref(false);
const confirmOpen = ref(false);
const error = ref("");
const parser = ref<Parser | null>(null);
const mailboxes = ref<Mailbox[]>([]);
const notifiers = ref<Notifier[]>([]);
const evidence = ref<Match | null>(null);
const parserMatches = ref<Match[]>([]);

const teachMessages = ref<Message[]>([]);
const chosenMessage = ref<Message | null>(null);
const body = ref("");
const bodyLoading = ref(false);
const choosing = ref(false);
const pickerFilter = ref("");
const teachError = ref("");
const selections = ref<Selection[]>([]);
const pending = ref<{ start: number; end: number } | null>(null);
const preview = ref<Preview | null>(null);
const teachReadyFor = ref("");
const teachLoading = ref(false);
const bodyEl = ref<HTMLElement | null>(null);

const form = reactive({
  name: "",
  enabled: true,
  notifierId: "",
  conditionsMode: "ALL" as "ALL" | "ANY",
  mailboxIds: [] as string[],
  fields: [] as { key: string; type: FieldType }[],
  conditions: [] as { field: string; operator: string; value: string }[],
  payloadTemplate: "",
});

function keptTemplates(): { id: string; name: string; segments: Segment[] }[] {
  return (parser.value?.templates ?? []).map((template) => ({
    id: template.id,
    name: template.name,
    segments: template.segments,
  }));
}

function toInput(): ParserInput {
  return {
    name: form.name,
    enabled: form.enabled,
    notifierId: form.notifierId,
    conditionsMode: form.conditionsMode,
    mailboxIds: form.mailboxIds,
    fields: form.fields.map((field) => ({ key: field.key, type: field.type })),
    conditions: form.conditions,
    templates: keptTemplates(),
    payloadTemplate: form.payloadTemplate,
  };
}

const evidenceStamp = computed(() => {
  const count = parser.value?.conditions.length ?? 0;
  return `Matched ${count}/${count}`;
});

const saveLabel = computed(() => {
  if (activeStep.value === "extract") return "Save fields";
  if (activeStep.value === "teach") return "Save template";
  if (activeStep.value === "deliver") return "Save delivery";
  return "Save changes";
});

const documentPreview = computed(() => {
  const shape: Record<string, string> = {};
  for (const field of form.fields) {
    shape[field.key || "(unnamed)"] = field.type;
  }
  return JSON.stringify(shape, null, 2);
});

const pickerMessages = computed(() => {
  const needle = pickerFilter.value.trim().toLowerCase();
  if (!needle) return teachMessages.value;
  return teachMessages.value.filter((message) =>
    (message.subject || "(no subject)").toLowerCase().includes(needle),
  );
});

const teachFields = computed(() => form.fields.filter((field) => field.key.trim() !== ""));

const unmappedFields = computed(() => {
  const mapped = new Set(selections.value.map((selection) => selection.field));
  return teachFields.value.filter((field) => !mapped.has(field.key));
});

const mappedFields = computed(() => {
  const mapped = new Set(selections.value.map((selection) => selection.field));
  return teachFields.value.filter((field) => mapped.has(field.key));
});

const draftNumber = computed(() => (parser.value?.templates.length ?? 0) + 1);
const draftLabel = computed(
  () => `Template #${draftNumber.value} · ${parser.value?.name ?? "Parser"}`,
);
const draftName = computed(() => `Template #${draftNumber.value}`);

const tieStamp = computed(() => {
  const tied = preview.value?.tiedWith ?? [];
  return tied.length ? `Tied with ${tied.join(", ")}` : "";
});

interface TeachChunk {
  text: string;
  field?: string;
  pending?: boolean;
}

const teachChunks = computed<TeachChunk[]>(() => {
  const spans: { start: number; end: number; field?: string; pending?: boolean }[] = [
    ...selections.value,
  ];
  if (pending.value) spans.push({ ...pending.value, pending: true });
  spans.sort((a, b) => a.start - b.start);

  const chunks: TeachChunk[] = [];
  let cursor = 0;
  for (const span of spans) {
    if (span.start < cursor) continue;
    if (span.start > cursor) chunks.push({ text: body.value.slice(cursor, span.start) });
    chunks.push({
      text: body.value.slice(span.start, span.end),
      field: span.field,
      pending: span.pending,
    });
    cursor = span.end;
  }
  if (cursor < body.value.length) chunks.push({ text: body.value.slice(cursor) });
  return chunks;
});

const liveDocument = computed(() => {
  const shape: Record<string, string | null> = {};
  for (const field of teachFields.value) {
    const selection = selections.value.find((item) => item.field === field.key);
    const captured = preview.value?.document?.[field.key];
    shape[field.key] =
      captured ?? (selection ? body.value.slice(selection.start, selection.end).trim() : null);
  }
  return JSON.stringify(shape, null, 2);
});

const derivedAnchors = computed(() => {
  if (selections.value.length === 0) return "Select text in the email to derive anchors.";
  try {
    return compose(body.value, selections.value)
      .map((segment) =>
        segment.kind === "slot" ? `{{${segment.field}}}` : JSON.stringify(segment.value ?? ""),
      )
      .join(" → ");
  } catch (failure) {
    return failure instanceof Error ? failure.message : "";
  }
});

function notifierLine(notifier: Notifier): string {
  if (notifier.kind === "ntfy") {
    const host = notifier.url.replace(/^https?:\/\//, "");
    return `${notifier.name} · ${host}${notifier.topic ? `/${notifier.topic}` : ""}`;
  }
  return `${notifier.name} · ${notifier.url}`;
}

const payloadPreview = computed<{ text: string; error: boolean }>(() => {
  const template = form.payloadTemplate.trim();
  if (!template) return { text: "Use the notifier's default payload.", error: false };
  const context: PayloadContext = {
    parserId: parserId.value,
    parserName: form.name,
    messageId: evidence.value?.messageId ?? "",
    subject: evidence.value?.subject ?? "",
    from: evidence.value?.from ?? "",
    receivedAt: evidence.value?.receivedAt ?? "",
    mailbox: evidence.value?.mailboxName ?? "",
    folder: evidence.value?.folder ?? "",
    data: evidence.value?.document ?? {},
  };
  try {
    return { text: renderPayload(template, context), error: false };
  } catch (failure) {
    return {
      text: failure instanceof Error ? failure.message : "Could not render the payload.",
      error: true,
    };
  }
});

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const [mailboxList, notifierList, { parser: loaded }, matchPage] = await Promise.all([
      api.mailboxes(),
      api.notifiers(),
      api.parser(parserId.value),
      api.matches({ parser: parserId.value, limit: 5 }),
    ]);
    mailboxes.value = mailboxList.mailboxes;
    notifiers.value = notifierList.notifiers;
    parser.value = loaded;
    parserMatches.value = matchPage.matches;
    evidence.value =
      matchPage.matches.find((match) => match.document !== undefined) ??
      matchPage.matches[0] ??
      null;
    form.name = loaded.name;
    form.enabled = loaded.enabled;
    form.notifierId = loaded.notifierId;
    form.conditionsMode = loaded.conditionsMode;
    form.mailboxIds = [...loaded.mailboxIds];
    form.fields = loaded.fields.map((field) => ({ key: field.key, type: field.type }));
    form.conditions = loaded.conditions.map((condition) => ({ ...condition }));
    form.payloadTemplate = loaded.payloadTemplate;
    teachReadyFor.value = "";
  } catch (failure) {
    error.value = failure instanceof Error ? failure.message : "Could not load the parser.";
  } finally {
    loading.value = false;
  }
  if (activeStep.value === "teach") void prepareTeach();
}

async function prepareTeach(): Promise<void> {
  if (!parser.value || loading.value || teachLoading.value) return;
  if (teachReadyFor.value === parser.value.id && chosenMessage.value) return;
  teachError.value = "";
  teachLoading.value = true;
  try {
    const page = await api.messages({ parser: parser.value.id, limit: 20 });
    teachMessages.value = page.messages;
    if (evidence.value) {
      try {
        const { message } = await api.message(evidence.value.messageId);
        await chooseMessage(message, false);
        teachReadyFor.value = parser.value.id;
        return;
      } catch {
        // fall through to the stored list
      }
    }
    if (teachMessages.value.length > 0) {
      await chooseMessage(teachMessages.value[0], false);
    } else {
      chosenMessage.value = null;
      body.value = "";
    }
    teachReadyFor.value = parser.value.id;
  } catch (failure) {
    teachError.value = failure instanceof Error ? failure.message : "Could not load the mail.";
  } finally {
    teachLoading.value = false;
  }
}

async function chooseMessage(message: Message, closePicker = true): Promise<void> {
  chosenMessage.value = message;
  if (closePicker) {
    choosing.value = false;
    pickerFilter.value = "";
  }
  selections.value = [];
  pending.value = null;
  preview.value = null;
  teachError.value = "";
  bodyLoading.value = true;
  try {
    const { body: text } = await api.messageBody(message.id);
    body.value = text;
  } catch (failure) {
    teachError.value =
      failure instanceof ApiError ? failure.message : "Could not fetch the message body.";
    body.value = "";
  } finally {
    bodyLoading.value = false;
  }
}

function captureSelection(): void {
  const element = bodyEl.value;
  const selection = window.getSelection();
  if (!element || !selection || selection.rangeCount === 0 || selection.isCollapsed) {
    pending.value = null;
    return;
  }
  const range = selection.getRangeAt(0);
  if (!element.contains(range.startContainer) || !element.contains(range.endContainer)) {
    pending.value = null;
    return;
  }
  const whole = document.createRange();
  whole.selectNodeContents(element);
  whole.setEnd(range.startContainer, range.startOffset);
  const start = whole.toString().length;

  const tail = document.createRange();
  tail.selectNodeContents(element);
  tail.setEnd(range.endContainer, range.endOffset);
  const end = tail.toString().length;

  pending.value = start < end ? { start, end } : { start: end, end: start };
}

function assignField(key: string): void {
  if (!pending.value) return;
  if (selections.value.some((selection) => selection.field === key)) {
    teachError.value = `“${key}” is already mapped in this template.`;
    return;
  }
  const overlaps = selections.value.some(
    (selection) => pending.value!.start < selection.end && pending.value!.end > selection.start,
  );
  if (overlaps) {
    teachError.value = "That selection overlaps one you already mapped.";
    return;
  }
  selections.value = [...selections.value, { ...pending.value, field: key }];
  pending.value = null;
  teachError.value = "";
  window.getSelection()?.removeAllRanges();
}

let previewTimer: ReturnType<typeof setTimeout> | undefined;

async function runPreview(): Promise<void> {
  if (!chosenMessage.value || selections.value.length === 0) {
    preview.value = null;
    return;
  }
  try {
    preview.value = await api.preview(parserId.value, chosenMessage.value.id, {
      name: draftName.value,
      segments: compose(body.value, selections.value),
    });
  } catch {
    preview.value = null;
  }
}

watch([selections, body, chosenMessage], () => {
  clearTimeout(previewTimer);
  if (!chosenMessage.value || selections.value.length === 0) {
    preview.value = null;
    return;
  }
  previewTimer = setTimeout(runPreview, 250);
});

watch(
  () => [activeStep.value, parser.value?.id] as const,
  ([step, id]) => {
    if (step === "teach" && id) prepareTeach();
  },
);

onBeforeUnmount(() => clearTimeout(previewTimer));

async function saveTemplate(): Promise<void> {
  teachError.value = "";
  if (!chosenMessage.value) {
    teachError.value = "Choose an email first.";
    return;
  }
  if (unmappedFields.value.length > 0) {
    teachError.value = `Still to map: ${unmappedFields.value.map((field) => field.key).join(", ")}.`;
    return;
  }
  if (selections.value.length === 0) {
    teachError.value = "Highlight a value in the email and assign it to a field.";
    return;
  }
  saving.value = true;
  try {
    const { parser: updated } = await api.addTemplate(
      parserId.value,
      draftName.value,
      compose(body.value, selections.value),
    );
    parser.value = updated;
    toast("Template saved.", "ok");
    selections.value = [];
    pending.value = null;
    preview.value = null;
  } catch (failure) {
    teachError.value =
      failure instanceof ApiError ? failure.message : "Could not save the template.";
  } finally {
    saving.value = false;
  }
}

async function save(): Promise<void> {
  if (activeStep.value === "teach") {
    await saveTemplate();
    return;
  }
  error.value = "";
  saving.value = true;
  try {
    const { parser: updated } = await api.updateParser(parserId.value, toInput());
    parser.value = updated;
    toast("Parser saved.", "ok");
  } catch (failure) {
    error.value = failure instanceof ApiError ? failure.message : "Could not save.";
  } finally {
    saving.value = false;
  }
}

function addCondition(): void {
  form.conditions.push({ field: "from", operator: "equals", value: "" });
}

function addField(): void {
  form.fields.push({ key: "", type: "string" });
}

function toggleMailbox(id: string): void {
  const index = form.mailboxIds.indexOf(id);
  if (index === -1) form.mailboxIds.push(id);
  else form.mailboxIds.splice(index, 1);
}

const deleteMessage = computed(() => {
  const templates = parser.value?.templates.length ?? 0;
  const fieldCount = parser.value?.fields.length ?? 0;
  const conditionCount = parser.value?.conditions.length ?? 0;
  const taught = templates === 1 ? "1 taught template" : `${templates} taught templates`;
  return `Its ${conditionCount} condition${conditionCount === 1 ? "" : "s"}, ${fieldCount} field${fieldCount === 1 ? "" : "s"}, ${taught}, and its match history will be permanently removed; stored mail envelopes will survive.`;
});

async function deleteParser(): Promise<void> {
  deleting.value = true;
  try {
    await api.deleteParser(parserId.value);
    confirmOpen.value = false;
    toast("Parser deleted.");
    router.push("/parsers");
  } catch (failure) {
    error.value = failure instanceof ApiError ? failure.message : "Could not delete the parser.";
    confirmOpen.value = false;
  } finally {
    deleting.value = false;
  }
}

onMounted(load);
</script>

<template>
  <AppPageHeader
    variant="tabs"
    :title="form.name || 'Parser'"
    back-to="/parsers"
    back-label="Back to Parsers"
    truncate
  >
    <AppIconButton
      v-if="parser"
      icon="delete"
      label="Delete parser"
      variant="error"
      @click="confirmOpen = true"
    />
    <AppButton :disabled="saving || loading" @click="save">
      {{ saving ? "Saving…" : saveLabel }}
    </AppButton>
    <template #below>
      <nav aria-label="Parser steps" class="flex items-center gap-6 overflow-x-auto">
        <router-link
          v-for="step in STEPS"
          :key="step.key"
          :to="{ query: { ...route.query, step: step.key } }"
          :aria-current="activeStep === step.key ? 'page' : undefined"
          class="pb-2 border-b-2 font-label text-label-md uppercase whitespace-nowrap"
          :class="
            activeStep === step.key
              ? 'border-light-primary dark:border-dark-primary text-light-primary dark:text-dark-primary'
              : 'border-transparent text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'
          "
          >{{ step.label }}</router-link
        >
      </nav>
    </template>
  </AppPageHeader>

  <main class="flex-1 grid grid-cols-1 lg:grid-cols-12">
    <section
      class="lg:col-span-7 px-4 lg:px-8 py-6 flex flex-col border-b lg:border-b-0 lg:border-r border-light-outline-variant dark:border-dark-outline-variant"
      :class="activeStep === 'extract' || activeStep === 'teach' ? 'gap-4' : 'gap-6'"
    >
      <AppAlert v-if="error" layout="inline" :message="error" />

      <div v-if="loading" class="flex flex-col gap-6 animate-pulse motion-reduce:animate-none">
        <div
          class="h-5 w-32 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
        />
        <div
          class="h-11 w-full max-w-md rounded-[6px] bg-light-surface-container-high dark:bg-dark-surface-container-high"
        />
        <div
          class="h-11 w-full rounded-[6px] bg-light-surface-container-high dark:bg-dark-surface-container-high"
        />
        <div
          class="h-11 w-full rounded-[6px] bg-light-surface-container-high dark:bg-dark-surface-container-high"
        />
      </div>

      <template v-else-if="activeStep === 'match'">
        <AppField label="Parser name" for-id="parser-name" class="max-w-md">
          <AppInput id="parser-name" v-model="form.name" />
        </AppField>

        <div class="flex flex-col gap-4">
          <div class="flex items-center justify-between gap-4">
            <span
              class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >Conditions</span
            >
            <AppSegmented
              v-model="form.conditionsMode"
              label="Condition combinator"
              :options="[
                { value: 'ALL', label: 'ALL' },
                { value: 'ANY', label: 'ANY' },
              ]"
            />
          </div>

          <div class="flex flex-col gap-2">
            <div
              v-for="(condition, index) in form.conditions"
              :key="index"
              class="grid grid-cols-1 sm:grid-cols-12 gap-2 items-center p-2 rounded-[6px] border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low"
            >
              <AppSelect
                v-model="condition.field"
                aria-label="Field"
                :options="FIELDS"
                variant="bodySm"
                size="md"
                padding="mid"
                surface="lowest"
                class="sm:col-span-3"
              />
              <AppSelect
                v-model="condition.operator"
                aria-label="Operator"
                :options="OPERATORS"
                variant="bodySm"
                size="md"
                padding="mid"
                surface="lowest"
                class="sm:col-span-3"
              />
              <AppInput
                v-model="condition.value"
                aria-label="Value"
                variant="mono"
                size="sm"
                class="sm:col-span-5"
              />
              <AppIconButton
                icon="delete"
                label="Remove condition"
                variant="danger-ghost"
                class="sm:col-span-1"
                @click="form.conditions.splice(index, 1)"
              />
            </div>
          </div>

          <div>
            <AppButton variant="surface-low" icon="add" @click="addCondition">
              Add condition
            </AppButton>
          </div>
        </div>

        <div
          class="grid grid-cols-1 sm:grid-cols-2 gap-6 pt-4 border-t border-light-outline-variant dark:border-dark-outline-variant"
        >
          <fieldset class="flex flex-col gap-2">
            <legend
              class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant mb-1"
            >
              Mailboxes watched
            </legend>
            <AppCheckbox
              v-for="mailbox in mailboxes"
              :key="mailbox.id"
              :model-value="form.mailboxIds.includes(mailbox.id)"
              :label="mailbox.label"
              @update:model-value="toggleMailbox(mailbox.id)"
            />
            <span
              v-if="mailboxes.length === 0"
              class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >No mailboxes yet.</span
            >
          </fieldset>

          <AppField label="Notifier" for-id="parser-notifier">
            <AppSelect
              id="parser-notifier"
              v-model="form.notifierId"
              variant="body"
              size="lg"
              padding="md"
              surface="lowest"
            >
              <option value="" disabled>Choose a notifier…</option>
              <option v-for="notifier in notifiers" :key="notifier.id" :value="notifier.id">
                {{ notifier.name }} ({{ notifier.kind }})
              </option>
            </AppSelect>
          </AppField>
        </div>
      </template>

      <template v-else-if="activeStep === 'extract'">
        <div class="flex items-center justify-between gap-4">
          <div>
            <h2 class="font-title text-title-md">Document fields</h2>
            <p
              class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >
              Order determines JSON key order and anchor matching sequence.
            </p>
          </div>
          <AppButton variant="surface-low" icon="add" class="shrink-0" @click="addField">
            Add field
          </AppButton>
        </div>

        <div class="flex flex-col gap-2">
          <div
            v-for="(field, index) in form.fields"
            :key="index"
            class="p-2 rounded-[6px] border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low grid grid-cols-12 gap-2 items-center"
          >
            <div
              class="col-span-1 flex items-center justify-center text-light-outline dark:text-dark-outline"
            >
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true"
                >drag_indicator</span
              >
            </div>
            <AppInput
              v-model="field.key"
              aria-label="Field key"
              variant="mono"
              size="sm"
              class="col-span-5"
            />
            <AppSelect
              v-model="field.type"
              aria-label="Field type"
              variant="mono"
              size="md"
              padding="mid"
              surface="lowest"
              class="col-span-5"
            >
              <option value="string">string</option>
              <option value="date">date</option>
            </AppSelect>
            <AppIconButton
              icon="delete"
              label="Delete field"
              variant="danger-ghost"
              class="col-span-1"
              @click="form.fields.splice(index, 1)"
            />
          </div>
          <p
            v-if="form.fields.length === 0"
            class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
          >
            No fields yet. Add the keys the document should contain.
          </p>
        </div>
      </template>

      <template v-else-if="activeStep === 'teach'">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <span
              class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >{{ draftLabel }}</span
            >
            <AppStamp v-if="tieStamp" tone="warn" icon="call_split">{{ tieStamp }}</AppStamp>
          </div>
          <AppButton variant="surface-low" size="sm" @click="choosing = true">
            Choose another email
          </AppButton>
        </div>

        <AppAlert v-if="teachError" layout="inline" :message="teachError" />

        <div
          class="p-2 rounded-[6px] border border-light-primary dark:border-dark-primary bg-light-surface-container-low dark:bg-dark-surface-container-low flex flex-wrap items-center justify-between gap-2"
        >
          <span class="font-body text-body-sm"
            >Highlight text in the email below, then assign it to a field:</span
          >
          <div class="flex flex-wrap items-center gap-1">
            <button
              v-for="field in unmappedFields"
              :key="field.key"
              type="button"
              :disabled="!pending"
              class="px-2 py-1 rounded-[6px] bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary font-mono text-mono-sm disabled:opacity-50"
              @click="assignField(field.key)"
            >
              Assign → {{ field.key }}
            </button>
          </div>
        </div>

        <div
          v-if="bodyLoading"
          class="rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest p-6 flex flex-col gap-3 animate-pulse motion-reduce:animate-none"
        >
          <div
            class="h-4 w-3/4 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
          <div
            class="h-4 w-full rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
          <div
            class="h-4 w-2/3 rounded-sm bg-light-surface-container-high dark:bg-dark-surface-container-high"
          />
        </div>
        <div
          v-else-if="chosenMessage && body"
          ref="bodyEl"
          class="rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest p-6 font-mono text-mono-md leading-relaxed whitespace-pre-wrap select-text"
          @mouseup="captureSelection"
          @keyup="captureSelection"
        >
          <template v-for="(chunk, index) in teachChunks" :key="index">
            <template v-if="chunk.field">
              <mark class="slot-mark">{{ chunk.text }}</mark>
              <span class="slot-label" :data-field="chunk.field" aria-hidden="true"></span>
            </template>
            <span
              v-else-if="chunk.pending"
              class="px-2 py-0 rounded-sm border border-dashed border-light-outline dark:border-dark-outline text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >{{ chunk.text }}</span
            >
            <template v-else>{{ chunk.text }}</template>
          </template>
        </div>
        <p
          v-else
          class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
        >
          No stored mail to teach from. Poll a mailbox first.
        </p>
      </template>

      <template v-else>
        <AppField label="Notifier" for-id="deliver-notifier" class="max-w-md">
          <AppSelect
            id="deliver-notifier"
            v-model="form.notifierId"
            variant="body"
            size="lg"
            padding="md"
            surface="lowest"
          >
            <option value="" disabled>Choose a notifier…</option>
            <option v-for="notifier in notifiers" :key="notifier.id" :value="notifier.id">
              {{ notifierLine(notifier) }}
            </option>
          </AppSelect>
        </AppField>

        <div class="flex flex-col gap-2">
          <div class="flex items-center justify-between">
            <span
              class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >Payload template</span
            >
            <span
              class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >application/json</span
            >
          </div>
          <AppTextarea
            v-model="form.payloadTemplate"
            :rows="8"
            aria-label="Payload template"
            spellcheck="false"
          />
          <div class="flex flex-wrap gap-1 pt-1">
            <span
              class="font-label text-label-sm uppercase text-light-outline dark:text-dark-outline mr-1 self-center"
              >Placeholders:</span
            >
            <code
              v-for="placeholder in PAYLOAD_PLACEHOLDERS"
              :key="placeholder"
              class="px-2 py-1 rounded-sm bg-light-surface-container dark:bg-dark-surface-container font-mono text-mono-sm"
              >{{ placeholder }}</code
            >
          </div>
        </div>
      </template>
    </section>

    <aside
      class="lg:col-span-5 bg-light-surface-container-low dark:bg-dark-surface-container-low px-4 lg:px-8 py-6 flex flex-col"
      :class="activeStep === 'teach' || activeStep === 'deliver' ? 'gap-6' : 'gap-4'"
    >
      <template v-if="activeStep === 'match'">
        <div class="flex items-center justify-between gap-4">
          <span
            class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >Evidence · Last passing mail</span
          >
          <AppStamp v-if="evidence" tone="ok" icon="check_circle">{{ evidenceStamp }}</AppStamp>
        </div>

        <AppCard v-if="evidence" tone="lowest" class="p-4 flex flex-col gap-2">
          <div
            class="flex flex-col gap-1 border-b border-light-outline-variant dark:border-dark-outline-variant pb-2"
          >
            <span
              class="font-label text-label-sm uppercase text-light-outline dark:text-dark-outline"
              >Subject</span
            >
            <span class="font-body text-body-md font-medium">{{
              evidence.subject || "(no subject)"
            }}</span>
          </div>
          <div class="grid grid-cols-2 gap-2">
            <div>
              <span
                class="block font-label text-label-sm uppercase text-light-outline dark:text-dark-outline"
                >From</span
              >
              <span class="font-mono text-mono-sm break-all">{{ evidence.from }}</span>
            </div>
            <div>
              <span
                class="block font-label text-label-sm uppercase text-light-outline dark:text-dark-outline"
                >Received</span
              >
              <span class="font-mono text-mono-sm tabular-nums">{{
                utcShort(evidence.receivedAt)
              }}</span>
            </div>
            <div>
              <span
                class="block font-label text-label-sm uppercase text-light-outline dark:text-dark-outline"
                >Mailbox</span
              >
              <span class="font-body text-body-sm">{{ evidence.mailboxName }}</span>
            </div>
            <div>
              <span
                class="block font-label text-label-sm uppercase text-light-outline dark:text-dark-outline"
                >Folder</span
              >
              <span class="font-mono text-mono-sm">{{ evidence.folder }}</span>
            </div>
          </div>
        </AppCard>
        <p
          v-else-if="!loading"
          class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
        >
          No passing mail yet. Poll a mailbox or save the conditions to see evidence here.
        </p>
      </template>

      <template v-else-if="activeStep === 'extract'">
        <span
          class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
          >Document shape preview</span
        >
        <AppCodeBlock>{{ documentPreview }}</AppCodeBlock>
      </template>

      <template v-else-if="activeStep === 'teach'">
        <div class="flex flex-col gap-2">
          <div class="flex items-center justify-between">
            <span
              class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
              >Unmapped fields</span
            >
            <span
              class="font-mono text-mono-sm tabular-nums"
              :class="
                unmappedFields.length > 0
                  ? 'text-light-warning dark:text-dark-warning'
                  : 'text-light-success dark:text-dark-success'
              "
              >{{ unmappedFields.length }} remaining</span
            >
          </div>
          <div class="flex flex-wrap gap-1">
            <span
              v-for="field in unmappedFields"
              :key="field.key"
              class="inline-flex items-center gap-1 px-2 py-1 rounded-sm bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container font-mono text-mono-sm"
              >{{ field.key }} ({{ field.type }})</span
            >
            <span
              v-for="field in mappedFields"
              :key="field.key"
              class="inline-flex items-center gap-1 px-2 py-1 rounded-sm bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container font-mono text-mono-sm"
              >{{ field.key }} ✓</span
            >
          </div>
        </div>

        <div class="flex flex-col gap-2">
          <span
            class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >Document building live</span
          >
          <AppCodeBlock>{{ liveDocument }}</AppCodeBlock>
        </div>

        <div
          class="flex flex-col gap-1 pt-4 border-t border-light-outline-variant dark:border-dark-outline-variant"
        >
          <span
            class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >Derived anchors</span
          >
          <p
            class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
          >
            {{ derivedAnchors }}
          </p>
        </div>
      </template>

      <template v-else>
        <div class="flex flex-col gap-2">
          <span
            class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >Rendered payload</span
          >
          <AppCodeBlock
            :class="
              payloadPreview.error
                ? 'text-light-error dark:text-dark-error'
                : 'text-light-on-surface dark:text-dark-on-surface'
            "
            >{{ payloadPreview.text }}</AppCodeBlock
          >
        </div>

        <div class="flex flex-col gap-2">
          <span
            class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >Last few attempts</span
          >
          <AppCard tone="lowest" divided>
            <div
              v-for="match in parserMatches.slice(0, 3)"
              :key="match.id"
              class="p-2 flex items-center justify-between gap-2"
            >
              <AppStamp
                :tone="statusStamp(match.status).tone"
                :icon="statusStamp(match.status).icon"
                >{{ statusStamp(match.status).label }}</AppStamp
              >
              <span
                class="font-mono text-mono-sm tabular-nums text-light-on-surface-variant dark:text-dark-on-surface-variant"
                >{{ match.attempts }} attempt{{ match.attempts === 1 ? "" : "s" }} ·
                {{ relative(match.deliveredAt ?? match.createdAt) }}</span
              >
            </div>
            <p
              v-if="parserMatches.length === 0"
              class="p-2 font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >
              No delivery attempts yet.
            </p>
          </AppCard>
        </div>
      </template>
    </aside>
  </main>

  <AppModal
    :open="choosing"
    title="Choose a stored email to teach from"
    subtitle="Showing recent stored messages that pass this parser's conditions."
    size="lg"
    gap="md"
    @close="choosing = false"
  >
    <AppSearchInput
      v-model="pickerFilter"
      aria-label="Filter matching messages by subject"
      placeholder="Filter matching messages by subject..."
    />

    <AppCard tone="lowest" divided>
      <button
        v-for="message in pickerMessages"
        :key="message.id"
        type="button"
        class="w-full text-left p-4 flex items-center justify-between gap-4 hover:bg-light-surface-container dark:hover:bg-dark-surface-container"
        @click="chooseMessage(message)"
      >
        <span class="min-w-0 flex flex-col gap-1">
          <span class="font-body text-body-md font-medium truncate">{{
            message.subject || "(no subject)"
          }}</span>
          <span
            class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate"
            >{{ message.from }} · {{ utcShort(message.receivedAt) }}</span
          >
        </span>
        <span
          class="font-label text-label-sm uppercase text-light-primary dark:text-dark-primary shrink-0"
          >Use email</span
        >
      </button>
      <p
        v-if="pickerMessages.length === 0"
        class="p-4 font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
      >
        {{
          teachMessages.length === 0
            ? "No stored mail matches this parser's conditions yet."
            : "No matching messages."
        }}
      </p>
    </AppCard>
  </AppModal>

  <AppConfirm
    :open="confirmOpen"
    :title="`Delete &quot;${parser?.name ?? ''}&quot;?`"
    :message="deleteMessage"
    confirm-label="Delete parser"
    :busy="deleting"
    @close="confirmOpen = false"
    @confirm="deleteParser"
  />
</template>
