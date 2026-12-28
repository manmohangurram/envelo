import { ref } from "vue";

const navOpen = ref(false);

export function useNav() {
  function openNav(): void {
    navOpen.value = true;
  }

  function closeNav(): void {
    navOpen.value = false;
  }

  return { navOpen, openNav, closeNav };
}
