// 002 · T041, PAR-026 (RF-002, RF-004): el guardado automático está desactivado
// por omisión y, activado, guarda tras el intervalo elegido en Preferencias.
import { expect, test, type Page } from "@playwright/test";
import { readFileSync } from "node:fs";
import { abrir, abrirPreferencias, categoria } from "../ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await ajustarGuardado(page, { activado: false, intervalo: "30" });
  await cerrarTodo(page);
});

/** Abre Preferencias con Ctrl+, o, si su pestaña ya existe, la activa. */
async function mostrarPreferencias(page: Page): Promise<void> {
  const pestana = page.getByRole("tab", { name: "Preferencias" });
  if ((await pestana.count()) === 0) await abrirPreferencias(page);
  else await pestana.click();
  await expect(page.getByRole("searchbox")).toBeVisible();
}

/** Deja el interruptor y el intervalo como se piden desde la sección «Guardado y recuperación». */
async function ajustarGuardado(page: Page, { activado, intervalo }: { activado?: boolean; intervalo?: string }): Promise<void> {
  await mostrarPreferencias(page);
  await categoria(page, "Guardado y recuperación");
  if (intervalo !== undefined) await page.locator("#pref-intervaloGuardado").selectOption(intervalo);
  const interruptor = page.getByRole("switch", { name: "Guardado automático" });
  if (activado !== undefined && (await interruptor.isChecked()) !== activado) await interruptor.locator("xpath=..").click();
  if (activado !== undefined) await expect(interruptor).toBeChecked({ checked: activado });
}

test("PAR-026: desactivado no guarda solo; al activarlo guarda tras el intervalo elegido", async ({ page }) => {
  const { carpeta, documento } = copiaProyecto("Autoguardado");
  await abrirCarpeta(page, carpeta);
  await conceder(page, "Autoguardado", { escritura: true });
  await abrirDocumento(page, "Autoguardado");
  await expect(editor(page)).toBeVisible();
  const original = readFileSync(documento, "utf8");

  await mostrarPreferencias(page);
  await categoria(page, "Guardado y recuperación");
  // RF-002: desactivado por omisión; RF-004: 30 s por omisión.
  await expect(page.getByRole("switch", { name: "Guardado automático" })).not.toBeChecked();
  await expect(page.locator("#pref-intervaloGuardado")).toHaveValue("30");
  await ajustarGuardado(page, { intervalo: "5" });

  await page.getByRole("tab", { name: /^ventas\.dbml/ }).click();
  await editor(page).fill("Table automatica {}\n");
  await page.waitForTimeout(8000);
  expect(readFileSync(documento, "utf8")).toBe(original);

  await ajustarGuardado(page, { activado: true });
  await expect.poll(() => readFileSync(documento, "utf8"), { timeout: 15_000 }).toBe("Table automatica {}\n");
});

test("el intervalo se elige entre 5, 10, 30, 60 y 120 s y se conserva al recargar", async ({ page }) => {
  await ajustarGuardado(page, { intervalo: "120" });
  await page.reload();
  await mostrarPreferencias(page);
  await categoria(page, "Guardado y recuperación");
  await expect(page.locator("#pref-intervaloGuardado")).toHaveValue("120");
  await expect(page.locator("#pref-intervaloGuardado option")).toHaveText(["5 s", "10 s", "30 s", "60 s", "120 s"]);
});

test("UI-TEST-005: buscar «intervalo» muestra el ajuste con su categoría", async ({ page }) => {
  await mostrarPreferencias(page);
  await page.getByRole("searchbox").fill("intervalo");
  const ajuste = page.locator("[data-ajuste='intervaloGuardado']");
  await expect(ajuste).toBeVisible();
  await expect(ajuste).toContainText("Guardado y recuperación");
});
