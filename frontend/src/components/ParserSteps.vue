<script setup lang="ts">
import { computed } from "vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppCheckbox from "@/components/ui/AppCheckbox.vue";
import AppField from "@/components/ui/AppField.vue";
import AppInput from "@/components/ui/AppInput.vue";
import AppSegmented from "@/components/ui/AppSegmented.vue";
import AppSelect from "@/components/ui/AppSelect.vue";
import AppTextarea from "@/components/ui/AppTextarea.vue";
import AppIconButton from "@/components/ui/AppIconButton.vue";
import type { FieldType, Mailbox, Notifier } from "@/lib/types";

// The three steps a parser is built from, shared by the create dialog and the
// editor so the two can never drift apart.
type Step = "match" | "extract" | "deliver";

export interface ParserForm {
  name: string;
  enabled: boolean;
  notifierId: string;
  conditionsMode: "ALL" | "ANY";
  mailboxIds: string[];
  fields: { key: string; type: FieldType }[];
  conditions: { field: string; operator: string; value: string }[];
  payloadTemplate: string;
}

const props = defineProps<{
  step: Step;
  form: ParserForm;
  mailboxes: Mailbox[];
  notifiers: Notifier[];
}>();

const notifierOptions = computed(() => [
  { value: "", label: "Choose a notifier…" },
  ...props.notifiers.map((notifier) => ({
    value: notifier.id,
    label: `${notifier.name} — ${notifier.kind}`,
  })),
]);

const conditionFields = [
  { value: "from", label: "from" },
  { value: "to", label: "to" },
  { value: "cc", label: "cc" },
  { value: "subject", label: "subject" },
];

const operators = [
  { value: "contains", label: "contains" },
  { value: "equals", label: "equals" },
  { value: "startsWith", label: "starts with" },
  { value: "endsWith", label: "ends with" },
  { value: "matches", label: "matches regex" },
];

const fieldTypes = [
  { value: "string", label: "string" },
  { value: "date", label: "date → UTC" },
];

function addCondition(): void {
  props.form.conditions.push({ field: "from", operator: "contains", value: "" });
}

function addField(): void {
  props.form.fields.push({ key: "", type: "string" });
}

function toggleMailbox(id: string): void {
  const index = props.form.mailboxIds.indexOf(id);
  if (index === -1) props.form.mailboxIds.push(id);
  else props.form.mailboxIds.splice(index, 1);
}
</script>

<template>
  <template v-if="step === 'match'">
    <AppField label="Name" for-id="parser-name">
      <AppInput id="parser-name" v-model="form.name" placeholder="IDFC card spend" />
    </AppField>

    <div class="flex items-center justify-between gap-4">
      <span
        class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
        >Conditions</span
      >
      <AppSegmented
        v-model="form.conditionsMode"
        label="Combine conditions"
        :options="[
          { value: 'ALL', label: 'ALL' },
          { value: 'ANY', label: 'ANY' },
        ]"
      />
    </div>

    <div
      v-for="(condition, index) in form.conditions"
      :key="index"
      class="grid grid-cols-12 gap-2 items-center p-2 rounded-[6px] border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low"
    >
      <AppSelect
        v-model="condition.field"
        :options="conditionFields"
        variant="bodySm"
        padding="mid"
        surface="lowest"
        class="col-span-3"
      />
      <AppSelect
        v-model="condition.operator"
        :options="operators"
        variant="bodySm"
        padding="mid"
        surface="lowest"
        class="col-span-3"
      />
      <AppInput
        v-model="condition.value"
        placeholder="value"
        variant="mono"
        size="sm"
        class="col-span-5"
      />
      <AppIconButton
        icon="delete"
        label="Remove condition"
        variant="danger-ghost"
        class="col-span-1"
        @click="form.conditions.splice(index, 1)"
      />
    </div>

    <div>
      <AppButton variant="surface-low" icon="add" @click="addCondition">Condition</AppButton>
    </div>

    <div class="pt-4 border-t border-light-outline-variant dark:border-dark-outline-variant">
      <p
        class="font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant mb-2"
      >
        Mailboxes
      </p>
      <div class="flex flex-col">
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
      </div>
    </div>
  </template>

  <template v-else-if="step === 'extract'">
    <div
      v-for="(field, index) in form.fields"
      :key="index"
      class="grid grid-cols-12 gap-2 items-center p-2 rounded-[6px] border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low"
    >
      <AppInput
        v-model="field.key"
        placeholder="key, e.g. amount"
        aria-label="Field key"
        variant="mono"
        size="sm"
        class="col-span-6"
      />
      <AppSelect
        v-model="field.type"
        :options="fieldTypes"
        aria-label="Field type"
        variant="mono"
        padding="mid"
        surface="lowest"
        class="col-span-5"
      />
      <AppIconButton
        icon="delete"
        label="Delete field"
        variant="danger-ghost"
        class="col-span-1"
        @click="form.fields.splice(index, 1)"
      />
    </div>
    <div>
      <AppButton variant="surface-low" icon="add" @click="addField">Field</AppButton>
    </div>
  </template>

  <template v-else>
    <AppField
      label="Notifier"
      for-id="notifier"
      hint="Where the document goes. Add one under Notifiers if the list is empty."
    >
      <AppSelect
        id="notifier"
        v-model="form.notifierId"
        :options="notifierOptions"
        size="lg"
        padding="md"
        surface="lowest"
      />
    </AppField>

    <AppField
      label="Payload template"
      for-id="payload"
      hint="Leave blank to use the default for the notifier kind."
    >
      <AppTextarea id="payload" v-model="form.payloadTemplate" :rows="6" spellcheck="false" />
    </AppField>
  </template>
</template>
