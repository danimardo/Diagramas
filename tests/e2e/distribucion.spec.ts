// 016 T018 · UI-TEST-062 y UI-TEST-063 contra la server build, sin red. Es una
// prueba de navegador: UI-TEST-059, 061 y 064 son nativas o manuales (T034,
// T019) y UI-TEST-060 se cubre con puertos simulados en
// frontend/src/features/acerca/distribucion.test.ts (la server build no lleva
// actualizador).
import { expect, test, type Page } from "@playwright/test";
import { abrir } from "./ayuda";

async function abrirAcercaDe(page: Page) {
  await abrir(page);
  await page.getByRole("navigation", { name: "Barra de actividades" }).getByRole("button", { name: "Ayuda" }).click();
  const dialogo = page.getByRole("dialog", { name: "Acerca de Diagramas" });
  await expect(dialogo).toBeVisible();
  return dialogo;
}

test("UI-TEST-062: sin red, Acerca de muestra la versión y Novedades termina en la instalada", async ({ page, context }) => {
  const externas: string[] = [];
  context.on("request", (r) => {
    const u = new URL(r.url());
    if (u.hostname !== "127.0.0.1" && u.protocol !== "data:") externas.push(r.url());
  });
  const dialogo = await abrirAcercaDe(page);
  await expect(dialogo.getByText("Versión 0.1.0")).toBeVisible();
  await expect(dialogo.getByText("Licencia del producto: Apache-2.0")).toBeVisible();
  await dialogo.getByRole("tab", { name: "Novedades" }).click();
  const versiones = dialogo.getByRole("heading", { level: 3 });
  await expect(versiones.last()).toHaveText("Versión 0.1.0");
  await dialogo.getByRole("tab", { name: "Licencias de terceros" }).click();
  await expect(dialogo.getByText(/\d+ componentes de terceros/)).toBeVisible();
  await expect(dialogo.getByText(/^zod .* · MIT$/)).toBeVisible();
  await expect(dialogo.getByText(/^elkjs .* · EPL-2\.0 OR GPL-3\.0-or-later$/)).toBeVisible();
  expect(externas).toEqual([]);
});

test("UI-TEST-063: los registros se filtran por nivel con el teclado y no existe acción de envío", async ({ page }) => {
  const acerca = await abrirAcercaDe(page);
  await acerca.getByRole("button", { name: "Diagnóstico…" }).click();
  const diag = page.getByRole("dialog", { name: "Diagnóstico" });
  await expect(diag).toBeVisible();
  const tabla = diag.getByRole("table");
  await expect(tabla).toBeVisible();
  await expect(tabla.getByRole("columnheader")).toHaveText(["Fecha", "Nivel", "Código", "Campos"]);
  const info = diag.getByRole("checkbox", { name: "INFO" });
  await info.focus();
  await page.keyboard.press("Space");
  await expect(info).toBeChecked();
  await diag.getByRole("button", { name: "Filtrar" }).focus();
  await page.keyboard.press("Enter");
  const niveles = tabla.locator("tbody tr td:nth-child(2)");
  await expect(niveles.first()).toHaveText("INFO");
  expect(new Set(await niveles.allTextContents())).toEqual(new Set(["INFO"]));
  await diag.getByRole("button", { name: "Crear paquete de diagnóstico" }).click();
  await expect(diag.getByText("resumen.json")).toBeVisible();
  await expect(diag.getByRole("button", { name: "Guardar en…" })).toBeVisible();
  await expect(diag.getByRole("button", { name: /enviar/i })).toHaveCount(0);
});
