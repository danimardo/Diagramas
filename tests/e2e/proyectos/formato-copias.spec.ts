// 002 T064 a T066 (server build): convertir carpeta ↔ paquete desde
// Propiedades (CA-096) y copia cifrada con verificación y restauración
// (CA-083).
import { expect, test, type Page } from "@playwright/test";
import { existsSync, mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { abrir, datos } from "../ayuda";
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

test("RF-082: las definiciones SQL solo entran en las copias si se marca la casilla", async ({ page }) => {
  await abrir(page);
  const { carpeta } = copiaProyecto("Definiciones");
  const id = JSON.parse(readFileSync(join(carpeta, "manifest.json"), "utf8")).documentos[0].id as string;
  mkdirSync(join(carpeta, "ingenieria"));
  writeFileSync(
    join(carpeta, "ingenieria", `${id}.json`),
    JSON.stringify({
      formato: "diagramas.importacion",
      version: 1,
      documentoId: id,
      conexionId: "c1",
      importacion: { id: "i1", conexionId: "c1", definicionesConservadas: true, definiciones: { "vista:public.a": "SELECT 'MARCA-SQL'" } },
    }),
  );
  const destino = `${carpeta}-copias`;
  mkdirSync(destino);
  await abrirCarpeta(page, carpeta);
  await propiedades(page, "Definiciones");

  const copiarYRestaurar = async (sufijo: string, total: number) => {
    await page.getByRole("button", { name: "Crear copia…" }).click();
    let dialogo = page.getByRole("dialog", { name: "Crear copia" });
    await dialogo.getByLabel("Ruta absoluta").fill(destino);
    await dialogo.getByRole("button", { name: "Aceptar" }).click();
    await expect(page.getByRole("button", { name: "Restaurar…" })).toHaveCount(total);
    const restaurado = `${carpeta}-${sufijo}`;
    await page.getByRole("button", { name: "Restaurar…" }).first().click();
    dialogo = page.getByRole("dialog", { name: "Elegir destino" });
    await dialogo.getByLabel("Ruta absoluta").fill(restaurado);
    await dialogo.getByRole("button", { name: "Aceptar" }).click();
    await expect(page.getByText("Restaurada como proyecto nuevo.")).toBeVisible();
    return readFileSync(join(restaurado, "ingenieria", `${id}.json`), "utf8");
  };

  const casilla = page.getByRole("checkbox", { name: "Incluir definiciones completas en las copias" });
  await expect(casilla).toBeEnabled();
  await expect(casilla).not.toBeChecked();
  expect(await copiarYRestaurar("sin", 1)).not.toContain("MARCA-SQL");

  await casilla.focus();
  await page.keyboard.press("Space");
  await expect(casilla).toBeChecked();
  await expect(page.getByText("Ajustes de copia guardados.")).toBeVisible();
  expect(await copiarYRestaurar("con", 2)).toContain("MARCA-SQL");
  await cerrarTodo(page);
});

test("RF-081: una carpeta de copias en OneDrive se indica y se avisa una sola vez", async ({ page }) => {
  await abrir(page);
  const { carpeta } = copiaProyecto("Nube");
  // La config de Playwright declara esta carpeta como la de OneDrive.
  const nube = join(datos(), "OneDrive", `copias-${Date.now()}`);
  mkdirSync(nube, { recursive: true });
  await abrirCarpeta(page, carpeta);
  await propiedades(page, "Nube");
  await page.getByLabel("Carpeta de las copias").fill(nube);
  await page.getByRole("button", { name: "Guardar ajustes de copia" }).click();
  await expect(page.getByText(/La carpeta de las copias está dentro de OneDrive/)).toBeVisible();

  const aviso = page.getByText("Las copias de «Nube» van a OneDrive");
  await expect(aviso).toBeVisible({ timeout: 15_000 });
  await page.getByRole("tab", { name: "Inicio", exact: true }).click();
  await page.getByRole("button", { name: "Revisar copias" }).press("Enter");
  await expect(page.getByRole("heading", { name: "Propiedades de Nube" })).toBeVisible();
  await expect(aviso).toBeHidden();

  await page.reload();
  // Pasa de sobra el intervalo de repetición de Go (5 s).
  await page.waitForTimeout(7_000);
  await expect(aviso).toBeHidden();
  await cerrarTodo(page);
});

test("CA-082b: una referencia ilegible queda fuera de la copia y se avisa", async ({ page }) => {
  await abrir(page);
  const { carpeta } = copiaProyecto("Ilegible");
  mkdirSync(join(carpeta, "ingenieria"), { recursive: true });
  writeFileSync(join(carpeta, "ingenieria", "rota.json"), "{rota");
  const destino = `${carpeta}-copias`;
  mkdirSync(destino);
  await abrirCarpeta(page, carpeta);
  await propiedades(page, "Ilegible");
  await page.getByRole("button", { name: "Crear copia…" }).click();
  const dialogo = page.getByRole("dialog", { name: "Crear copia" });
  await dialogo.getByLabel("Ruta absoluta").fill(destino);
  await dialogo.getByRole("button", { name: "Aceptar" }).click();
  await expect(page.getByText("La copia de «Ilegible» está incompleta")).toBeVisible();
  await expect(page.getByText(/ingenieria\/rota\.json: no se puede interpretar/)).toBeVisible();
  expect(readdirSync(destino)).toHaveLength(1);
  await cerrarTodo(page);
});
