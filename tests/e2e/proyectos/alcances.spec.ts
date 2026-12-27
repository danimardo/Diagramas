// 002 · T045 a T047 (RF-010, RF-013, RF-019, RF-020): alcances de guardado,
// primer guardado de un documento sin ruta y puntos del historial. «Guardar
// ventana» y «Guardar como» viven en el menú nativo, que la server build no
// tiene: sus acciones se prueban en Go y Vitest.
import { expect, test } from "@playwright/test";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { abrir, datos } from "../ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol } from "./ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

async function abrirDos(page: Parameters<typeof abrir>[0]) {
  const a = copiaProyecto("AlcanceA");
  const b = copiaProyecto("AlcanceB");
  for (const [nombre, p] of [["AlcanceA", a], ["AlcanceB", b]] as const) {
    await abrirCarpeta(page, p.carpeta);
    await conceder(page, nombre, { escritura: true });
    await abrirDocumento(page, nombre);
    await editor(page).fill(`Table ${nombre} {}\n`);
  }
  return { a: a.documento, b: b.documento };
}

test("RF-019: «Guardar proyecto» del explorador escribe solo ese proyecto", async ({ page }) => {
  const { a, b } = await abrirDos(page);
  const originalB = readFileSync(b, "utf8");
  await proyectoEnArbol(page, "AlcanceA").getByRole("button", { name: "Guardar proyecto" }).click();
  await expect.poll(() => readFileSync(a, "utf8")).toBe("Table AlcanceA {}\n");
  expect(readFileSync(b, "utf8")).toBe(originalB);
});

test("RF-013: Ctrl+Mayús+S guarda todo sin pedir destino", async ({ page }) => {
  const { a, b } = await abrirDos(page);
  await page.keyboard.press("Control+Shift+S");
  await expect.poll(() => readFileSync(a, "utf8")).toBe("Table AlcanceA {}\n");
  await expect.poll(() => readFileSync(b, "utf8")).toBe("Table AlcanceB {}\n");
  await expect(page.getByRole("dialog", { name: "Elegir destino" })).toBeHidden();
});

test("RF-020 y RF-010: el primer guardado pide ubicación y queda como versión; también se crea un punto manual", async ({ page }) => {
  await page.getByRole("button", { name: "Nuevo documento…" }).click();
  await page.getByRole("dialog", { name: "Nuevo documento" }).getByRole("button", { name: "Crear" }).click();
  await expect(editor(page)).toBeVisible();
  await editor(page).fill("Table nueva {}\n");
  await page.keyboard.press("Control+s");
  const destino = join(datos(), `alcance-${Date.now()}.dbml`);
  const dialogo = page.getByRole("dialog", { name: "Elegir destino" });
  await dialogo.getByLabel("Ruta absoluta").fill(destino);
  await dialogo.getByRole("button", { name: "Aceptar" }).click();
  await expect(dialogo).toBeHidden();
  // El archivo aún no existe: una lectura que lanza cortaría el sondeo.
  await expect.poll(() => (existsSync(destino) ? readFileSync(destino, "utf8") : null)).toBe("Table nueva {}\n");
  await expect(page.getByText(/No se pudo guardar/)).toBeHidden();

  await page.getByRole("button", { name: "Historial", exact: true }).click();
  const historial = page.getByRole("region", { name: "Historial del documento" });
  const puntos = historial.getByTestId("historial-recuperables");
  await expect(puntos).toContainText("Versión guardada");
  await historial.getByRole("button", { name: "Crear punto manual" }).click();
  await expect(puntos).toContainText("Punto manual");
});
