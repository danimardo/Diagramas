import { configDefaults, defineConfig } from "vitest/config";
import { EXCLUSIONES } from "./vigilancia.js";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import { svelteTesting } from "@testing-library/svelte/vite";
import { realpathSync } from "node:fs";

// Pruebas unitarias y de componentes (TESTING.md). Sin el plugin de Wails:
// los componentes nunca importan los bindings; solo lo hacen los adaptadores,
// que se prueban con dobles.
export default defineConfig({
  plugins: [svelte(), svelteTesting()],
  // La prueba de watchers vive en ../tests/watchers (T027). La ruta real de
  // node_modules permite ejecutar desde la copia aislada de Stryker (T029).
  server: { fs: { allow: ["..", realpathSync("node_modules")] } },
  test: {
    environment: "jsdom",
    include: ["src/**/*.test.ts", "../tests/watchers/**/*.test.ts"],
    exclude: [...configDefaults.exclude, ...EXCLUSIONES],
    setupFiles: ["./vitest.setup.ts"],
    restoreMocks: true,
  },
});
