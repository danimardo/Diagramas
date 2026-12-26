// 002 T064 a T066 (server build): convertir carpeta ↔ paquete desde
// Propiedades (CA-096) y copia cifrada con verificación y restauración
// (CA-083).
import { expect, test, type Page } from "@playwright/test";
import { existsSync, mkdirSync, readFileSync, readdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { abrir } from "../ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol } from "./ayuda";

async function propiedades(page: Page, proyecto: string): Promise<void> {
  await proyectoEnArbol(page, proyecto).getByRole("button", { name: "Propiedades", exact: true }).click();
  await expect(page.getByRole("heading", { name: `Propiedades de ${proyecto}` })).toBeVisible();
}

async function elegir(page: Page, boton: string, destino: string): Promise<void> {
  await page.getByRole("button", { name: boton }).click();
  const dialogo = page.getByRole("dialog", { name: "Elegir destino" });
  await dialogo.getByLabel("Ruta absoluta").fill(destino);
  await dialogo.getByRole("button", { name: "Aceptar" }).click();
  await expect(page.getByText("Proyecto convertido. El original sigue donde estaba.")).toBeVisible();
}

test("CA-096: convertir una carpeta en paquete y de nuevo en carpeta conserva la fuente", async ({ page }) => {
  await abrir(page);
  const { carpeta, documento } = copiaProyecto("Formato");
  const fuente = readFileSync(documento, "utf8");
  await abrirCarpeta(page, carpeta);
  await conceder(page, "Formato", { lectura: true, escritura: true });
  await abrirDocumento(page, "Formato");
  await expect(editor(page)).toBeVisible();

  await propiedades(page, "Formato");
  const paquete = `${carpeta}.diagramas`;
  await elegir(page, "Convertir en paquete .diagramas…", paquete);
  expect(existsSync(paquete)).toBe(true);
  await expect(page.getByText("Este proyecto es un paquete .diagramas.")).toBeVisible();

  const vuelta = join(dirname(carpeta), `vuelta-${Date.now()}`);
  await elegir(page, "Convertir en carpeta…", vuelta);
  expect(readFileSync(join(vuelta, "modelos", "ventas.dbml"), "utf8")).toBe(fuente);
  await expect(page.getByText("Este proyecto es una carpeta.")).toBeVisible();
  await cerrarTodo(page);
});

test("CA-083: cifrar una copia, verificarla y restaurarla con su contraseña", async ({ page }) => {
  await abrir(page);
  const { carpeta } = copiaProyecto("Cifrado");
  const destino = `${carpeta}-copias`;
  mkdirSync(destino);
  await abrirCarpeta(page, carpeta);
  await propiedades(page, "Cifrado");

  await page.getByRole("button", { name: "Crear copia…" }).click();
  let dialogo = page.getByRole("dialog", { name: "Crear copia" });
  await dialogo.getByLabel("Ruta absoluta").fill(destino);
  await dialogo.locator("label").filter({ hasText: "Cifrar con contraseña" }).click();
  await dialogo.getByLabel("Contraseña", { exact: true }).fill("una-clave-portable");
  await dialogo.getByLabel("Repite la contraseña").fill("una-clave-portable");
  await dialogo.getByRole("button", { name: "Aceptar" }).click();
  await expect(page.getByText("Cifrada", { exact: true })).toBeVisible();
  const archivos = readdirSync(destino);
  expect(archivos).toHaveLength(1);
  // Ni la fuente ni el manifiesto quedan legibles.
  expect(readFileSync(join(destino, archivos[0]!)).includes("manifest.json")).toBe(false);

  await page.getByRole("button", { name: "Verificar" }).click();
  dialogo = page.getByRole("dialog", { name: "Verificar copia cifrada" });
  await dialogo.getByLabel("Contraseña").fill("otra-clave-distinta");
  await dialogo.getByRole("button", { name: "Aceptar" }).click();
  await expect(page.getByText(/No se pudo completar la operación/)).toBeVisible();

  const restaurado = `${carpeta}-restaurado`;
  await page.getByRole("button", { name: "Restaurar…" }).click();
  dialogo = page.getByRole("dialog", { name: "Restaurar copia cifrada" });
  await dialogo.getByLabel("Ruta absoluta").fill(restaurado);
  await dialogo.getByLabel("Contraseña").fill("una-clave-portable");
  await dialogo.getByRole("button", { name: "Aceptar" }).click();
  await expect(page.getByText("Restaurada como proyecto nuevo.")).toBeVisible();
  expect(existsSync(join(restaurado, "modelos", "ventas.dbml"))).toBe(true);
  await cerrarTodo(page);
});
