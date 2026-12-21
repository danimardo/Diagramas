// Utilidades comunes de las pruebas de extremo a extremo de 001.
import { expect, type Page } from "@playwright/test";
import { writeFileSync } from "node:fs";
import { join } from "node:path";

export const datos = () => process.env.DIAGRAMAS_DATOS!;

/** Simula la apariencia de Windows escribiendo <datos>/sistema.json. */
export function fijarSistema(s: { tema?: "claro" | "oscuro"; transparencia?: boolean; movimientoReducido?: boolean }): void {
  writeFileSync(join(datos(), "sistema.json"), JSON.stringify({ tema: "claro", transparencia: true, movimientoReducido: false, ...s }));
}

/** Abre la aplicación canjeando el secreto de la ejecución por la cookie. */
export async function abrir(page: Page): Promise<void> {
  await page.goto(`/?secreto=${process.env.DIAGRAMAS_SECRETO}`);
  await expect(page.locator("[data-region='UI-REG-002']")).toBeVisible();
}

export async function abrirPreferencias(page: Page): Promise<void> {
  // Tras recargar, el atajo se perdería si la ventana aún no está montada.
  await expect(page.locator("[data-region='UI-REG-002']")).toBeVisible();
  await page.keyboard.press("Control+Comma");
  await expect(page.getByRole("searchbox")).toBeFocused();
}

export async function categoria(page: Page, nombre: string): Promise<void> {
  await page.getByRole("navigation", { name: /Categorías|Categories/ }).getByRole("button", { name: nombre }).click();
}

/** Deja preferencias y sistema en sus valores iniciales. */
export async function restablecer(page: Page): Promise<void> {
  fijarSistema({});
  await abrir(page);
  await abrirPreferencias(page);
  const idioma = page.locator("#pref-idioma");
  if ((await idioma.inputValue()) !== "sistema") await idioma.selectOption("sistema");
  await categoria(page, "Apariencia");
  await elegir(page, "Sistema");
  await elegir(page, "Automático");
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("lang", "es");
}

/** Elige una opción de un grupo pulsando su etiqueta, como haría la persona. */
export async function elegir(page: Page, nombre: string): Promise<void> {
  const radio = page.getByRole("radio", { name: nombre, exact: true });
  if (!(await radio.isChecked())) await page.locator("label", { has: radio }).click();
  await expect(radio).toBeChecked();
}
