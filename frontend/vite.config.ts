import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import wails from "@wailsio/runtime/plugins/vite";
import { EXCLUSIONES } from "./vigilancia.js";

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
    watch: { ignored: EXCLUSIONES },
  },
  build: {
    minify: process.env.DIAGRAMAS_SIN_MINIFICAR ? false : "oxc",
    target: "es2022",
    sourcemap: false,
  },
  plugins: [tailwindcss(), svelte(), wails("./bindings")],
});
