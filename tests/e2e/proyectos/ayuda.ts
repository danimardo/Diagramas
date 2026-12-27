// Utilidades de las e2e de 002: copias del proyecto de ejemplo con
// identificador propio y apertura desde Inicio.
import { expect, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { cpSync, readFileSync, renameSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { datos } from "../ayuda";

const fixture = resolve(__dirname, "..", "..", "fixtures", "proyectos", "ventas");

/** Copia el proyecto Ventas con un id nuevo y el nombre indicado. */
export function copiaProyecto(nombre: string): { carpeta: string; documento: string } {
  const carpeta = join(datos(), "proyectos", `${nombre}-${randomUUID().slice(0, 8)}`);
  cpSync(fixture, carpeta, { recursive: true });
  const ruta = join(carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(ruta, "utf8"));
  m.proyecto = { id: randomUUID(), nombre };
  // Proyectos distintos: documentos con identificador propio.
  const doc = randomUUID();
  m.documentos[0].id = doc;
  for (const v of m.vistas) v.documento = doc;
  writeFileSync(ruta, JSON.stringify(m, null, 2));
  return { carpeta, documento: join(carpeta, "modelos", "ventas.dbml") };
}

export async function abrirCarpeta(page: Page, carpeta: string): Promise<void> {
  await page.getByRole("tab", { name: "Inicio", exact: true }).click();
  await page.getByRole("button", { name: "Abrir carpeta de proyecto" }).click();
  const dialogo = page.getByRole("dialog", { name: "Abrir carpeta de proyecto" });
  await dialogo.getByLabel("Ruta absoluta").fill(carpeta);
  await dialogo.getByRole("button", { name: "Aceptar" }).click();
  await expect(dialogo).toBeHidden();
}

/** Crea un «Sin título» vacío desde Inicio: el ejemplo viene marcado (RF-020d). */
export async function crearEnBlanco(page: Page): Promise<void> {
  await page.getByRole("button", { name: "Nuevo documento", exact: true }).click();
  const dialogo = page.getByRole("dialog", { name: "Nuevo documento" });
  await dialogo.locator("label").filter({ hasText: "En blanco" }).click();
  await dialogo.getByRole("button", { name: "Crear documento" }).click();
  await expect(dialogo).toBeHidden();
}

export function proyectoEnArbol(page: Page, nombre: string) {
  return page.getByRole("treeitem").filter({ has: page.getByText(nombre, { exact: true }) });
}

export async function abrirDocumento(page: Page, proyecto: string): Promise<void> {
  await proyectoEnArbol(page, proyecto).getByRole("button", { name: /^ventas\.dbml/ }).click();
}

export async function conceder(page: Page, proyecto: string, permisos: { lectura?: boolean; escritura?: boolean }): Promise<void> {
  await proyectoEnArbol(page, proyecto).getByRole("button", { name: "Revisar acceso…" }).click();
  const dialogo = page.getByRole("dialog", { name: `Acceso de ${proyecto}` });
  // El diálogo no deja marcar ni aplicar hasta leer los permisos actuales.
  await expect(dialogo.getByRole("button", { name: "Aplicar" })).toBeEnabled();
  for (const [nombre, valor] of [["Lectura", permisos.lectura], ["Escritura", permisos.escritura]] as const) {
    if (valor === undefined) continue;
    const casilla = dialogo.getByRole("checkbox", { name: nombre });
    if ((await casilla.isChecked()) !== valor) await dialogo.locator("label").filter({ hasText: nombre }).click();
  }
  await dialogo.getByRole("button", { name: "Aplicar" }).click();
  await expect(dialogo).toBeHidden();
}

export function editor(page: Page) {
  return page.getByRole("textbox", { name: /^Texto de / });
}

/** Selecciona con el teclado desde el inicio del documento: `desde` caracteres y `largo` más (editor de 004). */
export async function seleccionar(page: Page, desde: number, largo: number): Promise<void> {
  await editor(page).click();
  await page.keyboard.press("Control+Home");
  for (let i = 0; i < desde; i++) await page.keyboard.press("ArrowRight");
  for (let i = 0; i < largo; i++) await page.keyboard.press("Shift+ArrowRight");
}

/** Texto seleccionado en el editor, con el foco puesto en él (se reintenta: el editor se recrea al cambiar de pestaña). */
export async function textoSeleccionado(page: Page): Promise<string> {
  await expect(async () => {
    await editor(page).focus();
    await expect(editor(page)).toBeFocused({ timeout: 500 });
  }).toPass({ timeout: 10_000 });
  return page.evaluate(() => window.getSelection()?.toString() ?? "");
}

/** Renombra con reintentos: en Windows el antivirus puede retener un momento la carpeta recién copiada. */
export async function renombrar(origen: string, destino: string): Promise<void> {
  for (let i = 0; ; i++) {
    try {
      renameSync(origen, destino);
      return;
    } catch (e) {
      if (i >= 20) throw e;
      await new Promise((r) => setTimeout(r, 250));
    }
  }
}

/**
 * Cierra todas las pestañas de documento, descartando los cambios, y espera a
 * que la sesión vacía se guarde: las e2e comparten servidor y, sin esto, la
 * sesión de una prueba se restauraría en la siguiente (PAR-028).
 */
export async function cerrarTodo(page: Page): Promise<void> {
  const cerrar = page.locator(".ds-doctab__cerrar");
  for (let n = await cerrar.count(); n > 0; n = await cerrar.count()) {
    const nombre = (await cerrar.first().getAttribute("aria-label"))!;
    // Puede haber dos documentos con el mismo nombre: solo se cierra uno.
    const iguales = cerrar.and(page.getByRole("button", { name: nombre, exact: true }));
    const antes = await iguales.count();
    await cerrar.first().click();
    const dialogo = page.getByRole("dialog", { name: "Hay cambios sin guardar" });
    if (await dialogo.isVisible().catch(() => false)) {
      await dialogo.getByRole("button", { name: "Descartar…" }).click();
      await dialogo.getByRole("button", { name: "Descartar cambios" }).click();
      await expect(dialogo).toBeHidden();
    }
    // Al cerrar el último documento vuelve Inicio: el número de pestañas puede no bajar.
    await expect(iguales).toHaveCount(antes - 1);
  }
  await page.waitForTimeout(700);
}
