// 002 T104 y T105 · UI-TEST-156 a 158: Inicio, cerrar y documento con ejemplo.
import { expect, test, type Page } from "@playwright/test";
import { readFileSync } from "node:fs";
import { abrir } from "../ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol } from "./ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

const inicio = (page: Page) => page.getByRole("tab", { name: "Inicio", exact: true });
const pregunta = (page: Page) => page.getByRole("heading", { name: "¿Qué quieres hacer?" });

async function orden(page: Page, nombre: string) {
  await page.keyboard.press("Control+Shift+P");
  await page.getByRole("combobox").fill(nombre);
  await page.getByRole("option", { name: new RegExp(`^${nombre}`) }).first().click();
}

test("UI-TEST-156: las acciones y cuatro recientes caben a 1366 × 768 y quitar está junto al nombre", async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 });
  for (const n of ["Uno", "Dos", "Tres", "Cuatro"]) await abrirCarpeta(page, copiaProyecto(n).carpeta);
  await page.reload();
  await inicio(page).click();
  const filas = page.locator("[data-reciente]");
  await expect(filas.nth(3)).toBeVisible();
  for (const n of ["Nuevo documento", "Nuevo proyecto", "Abrir archivo o paquete", "Abrir carpeta de proyecto"]) {
    const ficha = page.locator(".ficha").filter({ has: page.getByRole("button", { name: n, exact: true }) });
    await expect(ficha).toBeInViewport({ ratio: 0.99 });
  }
  for (let i = 0; i < 4; i++) await expect(filas.nth(i)).toBeInViewport({ ratio: 0.99 });

  await page.setViewportSize({ width: 2558, height: 1300 });
  const nombre = (await filas.first().locator(".reciente__nombre").boundingBox())!;
  const quitar = (await filas.first().getByRole("button", { name: /^Quitar / }).boundingBox())!;
  expect(quitar.x - nombre.x).toBeLessThan(480);

  // Con poco sitio, una sola columna y sin desplazamiento horizontal.
  await page.setViewportSize({ width: 900, height: 700 });
  await expect.poll(() => page.locator("#documento").evaluate((e) => e.scrollWidth - e.clientWidth)).toBeLessThanOrEqual(0);
});

test("UI-TEST-157: el ejemplo de Mermaid se dibuja, se cierra sin preguntar y vuelve a Inicio", async ({ page }) => {
  await page.getByRole("group", { name: "Tipos de documento" }).getByRole("button", { name: /^Mermaid/ }).click();
  const dialogo = page.getByRole("dialog", { name: "Nuevo documento" });
  await expect(dialogo.getByRole("radio", { name: "Mermaid" })).toBeFocused();
  await expect(dialogo.getByRole("radio", { name: "Con un ejemplo" })).toBeChecked();
  await page.keyboard.press("Enter");
  await expect(editor(page)).not.toHaveText("");
  await expect(page.locator("[data-motor='konva'][data-listo='1'], [data-motor='mermaid'] svg, .svelte-flow__node").filter({ visible: true }).first()).toBeVisible({ timeout: 20_000 });
  await expect(page.locator(".cm-lint-marker-error, .cm-lintRange-error")).toHaveCount(0);

  // La sesión lo recuerda aunque no se haya tocado.
  await page.waitForTimeout(800);
  await page.reload();
  await expect(page.getByRole("tab", { name: /^Sin título/ })).toHaveAttribute("aria-selected", "true");
  await expect(editor(page)).not.toHaveText("");

  await orden(page, "Cerrar");
  await expect(page.getByRole("dialog", { name: "Hay cambios sin guardar" })).toBeHidden();
  await expect(page.getByRole("tab", { name: /^Sin título/ })).toHaveCount(0);
  await expect(inicio(page)).toHaveAttribute("aria-selected", "true");
  await expect(pregunta(page)).toBeVisible();
});

test("UI-TEST-158: «Cerrar todo» pregunta; cancelar conserva todo y descartar vacía el explorador", async ({ page }) => {
  const { carpeta, documento } = copiaProyecto("Todo");
  const original = readFileSync(documento, "utf8");
  await abrirCarpeta(page, carpeta);
  await conceder(page, "Todo", { escritura: true });
  await abrirDocumento(page, "Todo");
  await editor(page).fill("Table pendiente {}\n");

  await orden(page, "Cerrar todo");
  const dialogo = page.getByRole("dialog", { name: "Hay cambios sin guardar" });
  await dialogo.getByRole("button", { name: "Cancelar" }).last().click();
  await expect(dialogo).toBeHidden();
  await expect(editor(page)).toContainText("Table pendiente");
  await expect(proyectoEnArbol(page, "Todo")).toBeVisible();

  await orden(page, "Cerrar todo");
  await dialogo.getByRole("button", { name: "Descartar…" }).click();
  await dialogo.getByRole("button", { name: "Descartar cambios" }).click();
  await expect(pregunta(page)).toBeVisible();
  await expect(page.getByRole("treeitem")).toHaveCount(0);
  expect(readFileSync(documento, "utf8")).toBe(original);

  // Sigue en recientes y se vuelve a abrir con un clic.
  await page.locator("[data-reciente]").filter({ hasText: "Todo" }).first().getByRole("button").first().click();
  await expect(proyectoEnArbol(page, "Todo")).toBeVisible();
  await orden(page, "Ir al inicio");
  await expect(pregunta(page)).toBeVisible();
});
