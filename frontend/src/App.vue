<script setup lang="ts">
import { onMounted } from "vue";
import { useRoute } from "vue-router";
import AppShell from "@/components/AppShell.vue";
import AppToaster from "@/components/ui/AppToaster.vue";
import { useSession } from "@/composables/useSession";

const route = useRoute();
const session = useSession();

onMounted(() => {
  if (!session.ready.value) session.load();
});
</script>

<template>
  <AppShell v-if="!route.meta.bare && session.user.value">
    <router-view />
  </AppShell>
  <div v-else class="app bare">
    <router-view />
  </div>
  <AppToaster />
</template>
