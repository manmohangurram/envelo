import { computed, ref } from "vue";
import { api } from "@/lib/api";
import type { User } from "@/lib/types";

const user = ref<User | null>(null);
const setupRequired = ref(false);
const ready = ref(false);

let pendingLoad: Promise<void> | null = null;

export function useSession() {
  function load(): Promise<void> {
    if (pendingLoad) return pendingLoad;
    pendingLoad = (async () => {
      try {
        const state = await api.me();
        setupRequired.value = state.setupRequired;
        user.value = state.user;
      } catch {
        user.value = null;
      } finally {
        ready.value = true;
        pendingLoad = null;
      }
    })();
    return pendingLoad;
  }

  async function login(username: string, password: string): Promise<void> {
    const state = await api.login(username, password);
    user.value = state.user;
    setupRequired.value = false;
  }

  async function setup(username: string, password: string): Promise<void> {
    const state = await api.setup(username, password);
    user.value = state.user;
    setupRequired.value = false;
  }

  async function logout(): Promise<void> {
    await api.logout();
    user.value = null;
  }

  return {
    user: computed(() => user.value),
    setupRequired: computed(() => setupRequired.value),
    ready: computed(() => ready.value),
    load,
    login,
    setup,
    logout,
  };
}
