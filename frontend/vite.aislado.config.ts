import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import { EXCLUSIONES } from "./vigilancia.js";

// Servidor de la entrada aislada (aislado.html), solo para pruebas: sin el
// plugin de Wails ni bindings. No lo usa ninguna compilación del producto.
export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.DIAGRAMAS_PUERTO_AISLADO) || 34127,
    strictPort: true,
    watch: { ignored: EXCLUSIONES },
  },
  plugins: [tailwindcss(), svelte()],
});
