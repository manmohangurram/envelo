import { createRouter, createWebHistory } from "vue-router";
import { useSession } from "@/composables/useSession";

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/setup",
      name: "setup",
      component: () => import("@/views/SetupView.vue"),
      meta: { bare: true },
    },
    {
      path: "/login",
      name: "login",
      component: () => import("@/views/LoginView.vue"),
      meta: { bare: true },
    },
    { path: "/", name: "overview", component: () => import("@/views/OverviewView.vue") },
    { path: "/parsers", name: "parsers", component: () => import("@/views/ParsersView.vue") },
    {
      path: "/parsers/new",
      redirect: "/parsers",
    },
    { path: "/parsers/:id", name: "parser", component: () => import("@/views/ParserEditView.vue") },
    { path: "/matches", name: "matches", component: () => import("@/views/MatchesView.vue") },
    { path: "/matches/:id", name: "match", component: () => import("@/views/MatchDetailView.vue") },
    { path: "/mail", name: "mail", component: () => import("@/views/MailView.vue") },
    { path: "/mail/:id", name: "message", component: () => import("@/views/MessageView.vue") },
    { path: "/mailboxes", name: "mailboxes", component: () => import("@/views/MailboxesView.vue") },
    { path: "/notifiers", name: "notifiers", component: () => import("@/views/NotifiersView.vue") },
    { path: "/settings", name: "settings", component: () => import("@/views/SettingsView.vue") },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
});

router.beforeEach(async (to) => {
  const session = useSession();
  if (!session.ready.value) await session.load();

  if (session.setupRequired.value) {
    return to.name === "setup" ? true : { name: "setup" };
  }
  if (to.meta.bare) {
    if (to.name === "setup") return { name: "overview" };
    if (session.user.value && to.name === "login") return { name: "overview" };
    return true;
  }
  if (!session.user.value) {
    return { name: "login", query: { next: to.fullPath } };
  }
  return true;
});
