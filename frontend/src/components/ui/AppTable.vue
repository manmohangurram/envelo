<script setup lang="ts">
defineProps<{ columns: { label: string; align?: "left" | "right" }[] }>();
</script>

<template>
  <div
    class="w-full overflow-x-auto rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low"
  >
    <table class="w-full text-left border-collapse">
      <thead>
        <tr
          class="border-b border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container dark:bg-dark-surface-container"
        >
          <th
            v-for="column in columns"
            :key="column.label"
            scope="col"
            class="px-4 py-2 font-label text-label-md uppercase text-light-on-surface-variant dark:text-dark-on-surface-variant"
            :class="column.align === 'right' ? 'text-right' : ''"
          >
            {{ column.label }}
          </th>
        </tr>
      </thead>
      <tbody class="divide-y divide-light-outline-variant dark:divide-dark-outline-variant">
        <slot />
      </tbody>
    </table>
  </div>
</template>
