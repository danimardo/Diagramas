// 005 RF-043a/RF-044a, 011 RF-042a y 002 RF-045a contra la server build con el
// Go real.
import { expect, test } from "@playwright/test";
import { existsSync, mkdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { abrir, abrirPreferencias, categoria, elegir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

test("estilos del proyecto: crear, aplicar, renombrar, regla por nombre y borrar", async ({ page }) => {
  const p = copiaProyecto("EstilosNombre");
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "EstilosNombre", { escritura: true });
  await abrirDocumento(page, "EstilosNombre");
  await expect(editor(page)).toBeVisible();
  const nodo = (texto: string) => page.locator(".svelte-flow__node").filter({ hasText: texto }).first();
  await expect(nodo("pedidos")).toBeVisible({ timeout: 15_000 });
  const fuente = readFileSync(p.documento);
  const archivo = join(p.carpeta, "estilos", "estilos.json");
  const inspector = page.locator("[data-region='UI-REG-008']");
  const dialogo = page.getByRole("dialog", { name: "Estilos y reglas" });
  const gestionar = async () => {
    await inspector.getByRole("button", { name: "Estilos y reglas" }).click();
    await expect(dialogo).toBeVisible();
  };
  const guardar = async () => {
    await dialogo.getByRole("button", { name: "Guardar estilos" }).click();
    await expect(dialogo).toBeHidden();
  };

  await nodo("pedidos").click();
  await gestionar();
  await dialogo.getByRole("button", { name: "Nuevo estilo" }).click();
  await dialogo.getByLabel("Nombre del estilo 1").fill("Crítico");
  await dialogo.getByLabel("Fondo del estilo 1").fill("token:cat-1");
  await guardar();
  expect(readFileSync(archivo, "utf8")).toContain("Crítico");

  await inspector.getByLabel("Estilo reutilizable").selectOption({ label: "Crítico" });
  await expect(inspector.getByTestId("valor-relleno")).toHaveText("token:cat-1");

  await gestionar();
  await dialogo.getByLabel("Nombre del estilo 1").fill("Urgente");
  await dialogo.getByRole("button", { name: "Nueva regla" }).click();
  await dialogo.getByLabel("Condición de la regla 1").selectOption("nombre");
  await dialogo.getByLabel("Valor de la regla 1").fill("client");
  await guardar();
  await expect(inspector.getByTestId("origen-relleno")).toContainText("Urgente");

  await nodo("clientes").click();
  await expect(inspector.getByTestId("origen-relleno")).toContainText("regla");
  await expect(inspector.getByTestId("valor-relleno")).toHaveText("token:cat-1");

  await gestionar();
  await dialogo.getByRole("button", { name: "Borrar estilo Urgente" }).click();
  await guardar();
  await expect(inspector.getByTestId("origen-relleno")).not.toContainText("regla");
  expect(readFileSync(archivo, "utf8")).not.toContain("Urgente");
  expect(readFileSync(p.documento).equals(fuente)).toBe(true);
});

test("exportar DBML ofrece el nivel de detalle y «claves» genera el archivo", async ({ page }) => {
  const p = copiaProyecto("NivelExportado");
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "NivelExportado", { escritura: true });
  await abrirDocumento(page, "NivelExportado");
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
  await page.keyboard.press("Control+KeyE");
  const d = page.getByRole("dialog", { name: "Exportar" });
  await d.getByRole("radio", { name: "SVG" }).check({ force: true });
  const nivel = d.getByLabel("Nivel de detalle");
  await expect(nivel).toHaveValue("como"); // 011 RF-042c
  await nivel.selectOption("claves");
  const salida = join(p.carpeta, "salida");
  mkdirSync(salida);
  await d.getByLabel("Carpeta de destino").fill(salida);
  await d.getByRole("button", { name: "Exportar", exact: true }).click();
  await expect.poll(() => existsSync(join(salida, "modelos", "ventas.svg")), { timeout: 15_000 }).toBe(true);
  const svg = readFileSync(join(salida, "modelos", "ventas.svg"), "utf8");
  expect(svg).toContain(">cliente_id<");
  expect(svg).not.toContain(">nombre<"); // única columna que no es clave
  await d.getByRole("button", { name: "Cancelar" }).click();
  await expect(d).toBeHidden();
});

test("preferencia de complemento visual: se conserva al volver a abrir", async ({ page }) => {
  await abrirPreferencias(page);
  await categoria(page, "Guardado y recuperación");
  await expect(page.getByRole("radio", { name: "Solo en este equipo", exact: true })).toBeChecked();
  await elegir(page, "Archivo junto al documento (.diagramas.json)");
  await page.reload();
  await abrirPreferencias(page);
  await categoria(page, "Guardado y recuperación");
  await expect(page.getByRole("radio", { name: "Archivo junto al documento (.diagramas.json)", exact: true })).toBeChecked();
  await elegir(page, "Solo en este equipo");
});
