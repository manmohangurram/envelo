import { ref } from "vue";

type Theme = "dark" | "light";

const KEY = "envelo-theme";

function stored(): Theme {
  return localStorage.getItem(KEY) === "light" ? "light" : "dark";
}

const theme = ref<Theme>(stored());
document.documentElement.dataset.theme = theme.value;

export function useTheme() {
  function toggle(): void {
    theme.value = theme.value === "dark" ? "light" : "dark";
    document.documentElement.dataset.theme = theme.value;
    localStorage.setItem(KEY, theme.value);
  }

  return { theme, toggle };
}
