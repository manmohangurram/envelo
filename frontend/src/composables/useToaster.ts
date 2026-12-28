import { ref } from "vue";

export type ToastTone = "ok" | "warn" | "bad";

export interface Toast {
  id: number;
  message: string;
  tone: ToastTone;
}

const toasts = ref<Toast[]>([]);
let nextId = 1;

export function useToaster() {
  function push(message: string, tone: ToastTone = "ok"): void {
    const id = nextId++;
    toasts.value = [...toasts.value, { id, message, tone }];
    window.setTimeout(() => dismiss(id), 5000);
  }

  function dismiss(id: number): void {
    toasts.value = toasts.value.filter((toast) => toast.id !== id);
  }

  return { toasts, push, dismiss };
}
