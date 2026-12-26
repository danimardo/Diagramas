// Playwright contra la server build (TST-001, T028, T049). Se ejecuta desde
// frontend/ con `npm run test:e2e`, después de `task build:server`.
// Usa Microsoft Edge instalado (motor de WebView2), sin descargar navegadores.
import { defineConfig } from "@playwright/test";
import { randomBytes } from "node:crypto";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

// El proceso principal fija secreto y datos una vez; los workers los heredan.
process.env.DIAGRAMAS_SECRETO ??= randomBytes(32).toString("hex");
process.env.DIAGRAMAS_DATOS ??= mkdtempSync(join(tmpdir(), "diagramas-e2e-"));
process.env.DIAGRAMAS_PUERTO ??= "34117";

const puerto = process.env.DIAGRAMAS_PUERTO;
const raiz = resolve(__dirname, "..", "..");
const binario = join(raiz, ".task", process.platform === "win32" ? "diagramas-server.exe" : "diagramas-server");

export default defineConfig({
  testDir: ".",
  outputDir: join(raiz, "test-results"),
  reporter: [["list"], ["html", { outputFolder: join(raiz, "playwright-report"), open: "never" }]],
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
    command: `"${binario}"`,
    url: `http://127.0.0.1:${puerto}/health`,
    reuseExistingServer: false,
    timeout: 30_000,
    env: {
      DIAGRAMAS_SECRETO: process.env.DIAGRAMAS_SECRETO,
      DIAGRAMAS_DATOS: process.env.DIAGRAMAS_DATOS,
      DIAGRAMAS_PUERTO: puerto,
      DIAGRAMAS_IDIOMA_SISTEMA: "es-ES",
      // OneDrive de mentira dentro de los datos: aísla del equipo y permite
      // probar el aviso de 002 (RF-081).
      OneDrive: join(process.env.DIAGRAMAS_DATOS, "OneDrive"),
    },
  },
});
