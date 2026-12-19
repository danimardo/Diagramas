// Playwright de la interfaz aislada (TESTING.md, nivel «5 · Interfaz aislada»).
// Sirve frontend/aislado.html con Vite y puertos falsos programables. NO es
// extremo a extremo: no usa la server build ni servicios Go. Se ejecuta desde
// frontend/ con `wails3 task test:aislado`.
import { defineConfig } from "@playwright/test";
import { join, resolve } from "node:path";

const puerto = process.env.DIAGRAMAS_PUERTO_AISLADO ?? "34127";
const frontend = resolve(__dirname, "..", "..", "frontend");

export default defineConfig({
  testDir: ".",
  outputDir: join(resolve(__dirname, "..", ".."), "test-results", "aislado"),
  reporter: [["list"]],
  fullyParallel: false,
  workers: 1,
  timeout: 30_000,
  use: {
    baseURL: `http://127.0.0.1:${puerto}`,
    channel: "msedge",
    viewport: { width: 1366, height: 800 },
    locale: "es-ES",
    trace: "retain-on-failure",
  },
  webServer: {
    command: "npx vite --config vite.aislado.config.ts",
    cwd: frontend,
    url: `http://127.0.0.1:${puerto}/aislado.html?escenario=escena`,
    reuseExistingServer: false,
    timeout: 60_000,
    env: { DIAGRAMAS_PUERTO_AISLADO: puerto },
  },
});
