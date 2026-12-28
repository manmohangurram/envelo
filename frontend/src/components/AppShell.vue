<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { api } from "@/lib/api";
import { useNav } from "@/composables/useNav";
import { useSession } from "@/composables/useSession";
import { useVersion } from "@/composables/useVersion";

type CountKey = "parsers" | "mailboxes" | "notifiers";

interface NavItem {
  to: string;
  label: string;
  icon: string;
  countKey?: CountKey;
}

const primaryNav: NavItem[] = [
  { to: "/", label: "Dashboard", icon: "dashboard" },
  { to: "/parsers", label: "Parsers", icon: "schema", countKey: "parsers" },
  { to: "/matches", label: "Matches", icon: "output" },
  { to: "/mail", label: "Mail", icon: "inbox" },
];

const systemNav: NavItem[] = [
  { to: "/mailboxes", label: "Mailboxes", icon: "dns", countKey: "mailboxes" },
  { to: "/notifiers", label: "Notifiers", icon: "send", countKey: "notifiers" },
  { to: "/settings", label: "Settings", icon: "tune" },
];

const route = useRoute();
const session = useSession();
const { version, load: loadVersion } = useVersion();
const { navOpen, closeNav } = useNav();

const counts = ref<Record<CountKey, number>>({ parsers: 0, mailboxes: 0, notifiers: 0 });

const username = computed(() => session.user.value?.username ?? "operator");

function isActive(to: string): boolean {
  if (to === "/") return route.path === "/";
  return route.path === to || route.path.startsWith(to + "/");
}

function itemClass(to: string): string[] {
  return [
    "flex items-center justify-between px-2 py-2 rounded-[6px] font-body text-body-md",
    isActive(to)
      ? "bg-light-surface-container-high dark:bg-dark-surface-container-high text-light-on-surface dark:text-dark-on-surface font-medium"
      : "text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container",
  ];
}

function iconClass(to: string): string {
  return isActive(to) ? "text-light-primary dark:text-dark-primary" : "";
}

async function loadCounts(): Promise<void> {
  try {
    const [parsers, mailboxes, notifiers] = await Promise.all([
      api.parsers({ limit: 1 }),
      api.mailboxes(),
      api.notifiers(),
    ]);
    counts.value = {
      parsers: parsers.total,
      mailboxes: mailboxes.mailboxes.length,
      notifiers: notifiers.notifiers.length,
    };
  } catch {
    counts.value = { parsers: 0, mailboxes: 0, notifiers: 0 };
  }
}

function onKey(event: KeyboardEvent): void {
  if (event.key === "Escape") closeNav();
}

watch(
  () => route.path,
  () => {
    closeNav();
    loadCounts();
  },
);

onMounted(() => {
  loadVersion();
  loadCounts();
  window.addEventListener("keydown", onKey);
});

onBeforeUnmount(() => {
  window.removeEventListener("keydown", onKey);
});
</script>

<template>
  <div
    class="min-h-screen flex flex-col lg:flex-row bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-body antialiased"
  >
    <aside
      class="hidden lg:flex lg:w-[224px] lg:shrink-0 flex-col justify-between border-r border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low p-4"
    >
      <div class="flex flex-col gap-6">
        <div class="flex items-center gap-2 px-2 py-1">
          <span
            class="w-6 h-6 rounded-sm bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary inline-flex items-center justify-center"
          >
            <span class="material-symbols-outlined text-[15px]" aria-hidden="true">mail_lock</span>
          </span>
          <span class="font-headline text-title-md">Envelo</span>
        </div>
        <nav aria-label="Primary" class="flex flex-col gap-1">
          <router-link
            v-for="item in primaryNav"
            :key="item.to"
            :to="item.to"
            :class="itemClass(item.to)"
            :aria-current="isActive(item.to) ? 'page' : undefined"
          >
            <span class="flex items-center gap-2">
              <span
                class="material-symbols-outlined text-[18px]"
                :class="iconClass(item.to)"
                aria-hidden="true"
                >{{ item.icon }}</span
              >
              {{ item.label }}
            </span>
            <span v-if="item.countKey" class="font-mono text-mono-sm tabular-nums">{{
              counts[item.countKey]
            }}</span>
          </router-link>
          <div
            class="my-1 border-t border-light-outline-variant dark:border-dark-outline-variant"
          />
          <router-link
            v-for="item in systemNav"
            :key="item.to"
            :to="item.to"
            :class="itemClass(item.to)"
            :aria-current="isActive(item.to) ? 'page' : undefined"
          >
            <span class="flex items-center gap-2">
              <span
                class="material-symbols-outlined text-[18px]"
                :class="iconClass(item.to)"
                aria-hidden="true"
                >{{ item.icon }}</span
              >
              {{ item.label }}
            </span>
            <span v-if="item.countKey" class="font-mono text-mono-sm tabular-nums">{{
              counts[item.countKey]
            }}</span>
          </router-link>
        </nav>
      </div>
      <div
        class="pt-4 border-t border-light-outline-variant dark:border-dark-outline-variant flex flex-col gap-1"
      >
        <span
          class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
          >{{ username }}@envelo</span
        >
        <span class="font-mono text-mono-sm text-light-outline dark:text-dark-outline"
          >IMAP read-only · {{ version || "dev" }}</span
        >
      </div>
    </aside>

    <div class="flex-1 flex flex-col min-w-0">
      <slot />
    </div>

    <div
      v-if="navOpen"
      class="fixed inset-0 z-50 lg:hidden"
      role="dialog"
      aria-modal="true"
      aria-label="Navigation"
    >
      <div class="absolute inset-0 bg-black/60" @click="closeNav" />
      <div
        class="absolute inset-y-0 left-0 w-[272px] max-w-[85vw] overflow-y-auto bg-light-surface-container-low dark:bg-dark-surface-container-low border-r border-light-outline-variant dark:border-dark-outline-variant p-4 flex flex-col justify-between gap-6"
      >
        <div class="flex flex-col gap-6">
          <div class="flex items-center justify-between gap-2 px-2 py-1">
            <span class="flex items-center gap-2">
              <span
                class="w-6 h-6 rounded-sm bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary inline-flex items-center justify-center"
              >
                <span class="material-symbols-outlined text-[15px]" aria-hidden="true"
                  >mail_lock</span
                >
              </span>
              <span class="font-headline text-title-md">Envelo</span>
            </span>
            <button
              type="button"
              class="inline-flex items-center justify-center w-10 h-10 rounded-[6px] border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface"
              aria-label="Close navigation"
              @click="closeNav"
            >
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true">close</span>
            </button>
          </div>
          <nav aria-label="Primary" class="flex flex-col gap-1">
            <router-link
              v-for="item in primaryNav"
              :key="item.to"
              :to="item.to"
              :class="itemClass(item.to)"
              :aria-current="isActive(item.to) ? 'page' : undefined"
            >
              <span class="flex items-center gap-2">
                <span
                  class="material-symbols-outlined text-[18px]"
                  :class="iconClass(item.to)"
                  aria-hidden="true"
                  >{{ item.icon }}</span
                >
                {{ item.label }}
              </span>
              <span v-if="item.countKey" class="font-mono text-mono-sm tabular-nums">{{
                counts[item.countKey]
              }}</span>
            </router-link>
            <div
              class="my-1 border-t border-light-outline-variant dark:border-dark-outline-variant"
            />
            <router-link
              v-for="item in systemNav"
              :key="item.to"
              :to="item.to"
              :class="itemClass(item.to)"
              :aria-current="isActive(item.to) ? 'page' : undefined"
            >
              <span class="flex items-center gap-2">
                <span
                  class="material-symbols-outlined text-[18px]"
                  :class="iconClass(item.to)"
                  aria-hidden="true"
                  >{{ item.icon }}</span
                >
                {{ item.label }}
              </span>
              <span v-if="item.countKey" class="font-mono text-mono-sm tabular-nums">{{
                counts[item.countKey]
              }}</span>
            </router-link>
          </nav>
        </div>
        <div
          class="pt-4 border-t border-light-outline-variant dark:border-dark-outline-variant flex flex-col gap-1"
        >
          <span
            class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant"
            >{{ username }}@envelo</span
          >
          <span class="font-mono text-mono-sm text-light-outline dark:text-dark-outline"
            >IMAP read-only · {{ version || "dev" }}</span
          >
        </div>
      </div>
    </div>
  </div>
</template>
