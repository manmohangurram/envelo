import { createApp } from "vue";
import "@fontsource/wix-madefor-display/500.css";
import "@fontsource/wix-madefor-display/600.css";
import "@fontsource/wix-madefor-display/700.css";
import "@fontsource/instrument-sans/400.css";
import "@fontsource/instrument-sans/500.css";
import "@fontsource/instrument-sans/600.css";
import "@fontsource/instrument-sans/700.css";
import "@fontsource/red-hat-mono/400.css";
import "@fontsource/red-hat-mono/500.css";
import "@fontsource/red-hat-mono/600.css";
import "@/assets/main.css";
import App from "./App.vue";
import { router } from "./router";

const app = createApp(App).use(router);
router.isReady().then(() => app.mount("#app"));
