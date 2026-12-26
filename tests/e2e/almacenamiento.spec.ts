// 002 T086 · Preferencias › Almacenamiento contra la server build con el Go real.
import { expect, test } from "@playwright/test";
import { cpSync, existsSync, mkdirSync } from "node:fs";
import { join } from "node:path";
import { abrir, abrirPreferencias, categoria, datos } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.setTimeout(60_000);
test.afterEach(async ({ page }) => cerrarTodo(page));

test("RF-088: consumo por proyecto, liberación con vista previa y límites", async ({ page }) => {
  const p = copiaProyecto("Almacen");
  await abrir(page);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "Almacen", { escritura: true });
  await abrirDocumento(page, "Almacen");
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type("\nTable almacen_e2e {\n  id int\n}\n");
  await page.keyboard.press("Control+s");

  await abrirPreferencias(page);
  await categoria(page, "Almacenamiento");
  await expect(page.getByText(/El historial local ocupa/)).toBeVisible();
  // El input nativo va repintado: se pulsa su texto, como haría la persona.
  await page.locator("label").filter({ hasText: /Almacen.* · / }).click();
  await expect(page.getByRole("checkbox", { name: /Almacen.* · / })).toBeChecked();
  await page.getByRole("button", { name: "Ver qué se liberaría" }).click();
  await expect(page.getByText(/Se quitarían \d+ puntos|No hay nada que liberar/)).toBeVisible();

  const dias = page.getByLabel("Días que se conservan los puntos automáticos");
  await dias.fill("0");
  await page.getByRole("button", { name: "Guardar límites" }).click();
  await expect(page.getByRole("alert").filter({ hasText: "entre 1 y 3650" })).toBeVisible();
  await dias.fill("90");
  await page.getByRole("button", { name: "Guardar límites" }).click();
  await expect(page.getByText("Límites guardados.")).toBeVisible();
});

test("RF-088: vaciar con el teclado las cachés de dibujo y los índices sin perder lo editado", async ({ page }) => {
  const p = copiaProyecto("Caches");
  await abrir(page);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "Caches", { escritura: true });
  await abrirDocumento(page, "Caches");
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible();
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type("\nTable sin_guardar_e2e {\n  id int\n}\n");

  await abrirPreferencias(page);
  await categoria(page, "Almacenamiento");
  await expect(page.getByText("No se guardan miniaturas ni cachés en disco.", { exact: false })).toBeVisible();
  await expect(page.getByText(/Dibujos en memoria: [1-9]/)).toBeVisible();
  const vaciar = page.getByRole("button", { name: "Vaciar cachés e índices" });
  await vaciar.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByText(/Se vaciaron \d+ dibujos y \d+ índices/)).toBeVisible();

  await page.keyboard.press("Escape");
  await abrirDocumento(page, "Caches");
  await expect(editor(page)).toContainText("sin_guardar_e2e");
});

test("RF-014: los cambios apartados se listan y se eliminan con el teclado tras confirmar", async ({ page }) => {
  const p = copiaProyecto("Apartado");
  const carpeta = join(datos(), "pendientes", "apartado-20261201-090000");
  mkdirSync(join(datos(), "pendientes"), { recursive: true });
  cpSync(p.carpeta, carpeta, { recursive: true });
  await abrir(page);
  await abrirPreferencias(page);
  await categoria(page, "Almacenamiento");
  // La server build no tiene gestor de archivos: se enseña la ruta.
  await expect(page.getByRole("button", { name: "Abrir la carpeta de Apartado" })).toBeDisabled();
  await expect(page.getByText(carpeta)).toBeVisible();

  const eliminar = page.getByRole("button", { name: "Eliminar los cambios apartados de Apartado" });
  await eliminar.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: "Cancelar" })).toBeFocused();
  await page.keyboard.press("Enter");
  expect(existsSync(carpeta)).toBe(true);
  await eliminar.focus();
  await page.keyboard.press("Enter");
  await page.getByRole("button", { name: "Eliminar definitivamente" }).focus();
  await page.keyboard.press("Enter");
  await expect(page.getByText("No hay cambios apartados.")).toBeVisible();
  expect(existsSync(carpeta)).toBe(false);
});
