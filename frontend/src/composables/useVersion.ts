import { ref } from "vue";
import { api } from "@/lib/api";

const version = ref("");
let pending: Promise<void> | null = null;

export function useVersion() {
  function load(): Promise<void> {
    pending ??= api
      .health()
      .then((health) => {
        version.value = health.version;
      })
      .catch(() => {
        version.value = "dev";
      });
    return pending;
  }

  return { version, load };
}
