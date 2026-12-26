// 002 · RF-020a a RF-020c (T087 a T090): crear un proyecto, convertir una
// carpeta sin manifiesto y añadir un documento suelto, contra la server build.
// La entrada del menú nativo no existe en la server build.
import { expect, test } from "@playwright/test";
import { existsSync, mkdirSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { abrir, datos } from "../ayuda";
import { abrirCarpeta, cerrarTodo, conceder, editor, proyectoEnArbol } from "./ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

const unica = (nombre: string) => join(datos(), `${nombre}-${Date.now()}`);

test("RF-020a: «Nuevo proyecto…» se completa con teclado y rechaza una carpeta con contenido", async ({ page }) => {
  const llena = unica("llena");
  mkdirSync(llena);
  writeFileSync(join(llena, "nota.txt"), "x");
  const carpeta = unica("vacia");

  await page.getByRole("tab", { name: "Bienvenida" }).click();
  const entrada = page.locator("#documento").getByRole("button", { name: "Nuevo proyecto…" });
  await entrada.focus();
  await page.keyboard.press("Enter");
  const dialogo = page.getByRole("dialog", { name: "Nuevo proyecto" });
  await expect(dialogo.getByLabel("Nombre del proyecto")).toBeFocused();
  await page.keyboard.type("Nuevo e2e");
  await dialogo.getByLabel("Carpeta vacía").fill(llena);
  await page.keyboard.press("Enter");
  await expect(dialogo.getByRole("alert")).toContainText("La carpeta no está vacía");
  expect(readdirSync(llena)).toEqual(["nota.txt"]);

  await dialogo.getByLabel("Carpeta vacía").fill(carpeta);
  await page.keyboard.press("Enter");
  await expect(dialogo).toBeHidden();
  await expect(proyectoEnArbol(page, "Nuevo e2e")).toBeVisible();
  expect(readdirSync(carpeta)).toEqual(["manifest.json"]);
});

test("RF-020b: convertir muestra los archivos, cancelar no escribe y convertir no los modifica", async ({ page }) => {
  const carpeta = unica("diagramas");
  mkdirSync(join(carpeta, "modelos"), { recursive: true });
  const dbml = join(carpeta, "modelos", "a.dbml");
  writeFileSync(dbml, "Table a {\r\n  id int\r\n}\r\n");
  writeFileSync(join(carpeta, "flujo.mmd"), "graph TD\n");

  await abrirCarpeta(page, carpeta);
  const dialogo = page.getByRole("dialog", { name: "Convertir la carpeta en proyecto" });
  await expect(dialogo.getByRole("list", { name: "Archivos que se incluirán (2)" })).toContainText("modelos/a.dbml");
  await page.keyboard.press("Escape");
  await expect(dialogo).toBeHidden();
  expect(existsSync(join(carpeta, "manifest.json"))).toBe(false);

  await abrirCarpeta(page, carpeta);
  // Las casillas de concesión empiezan desmarcadas y se alcanzan con el teclado.
  await expect(dialogo.getByRole("checkbox", { name: "Conceder lectura" })).not.toBeChecked();
  await expect(dialogo.getByRole("checkbox", { name: "Conceder escritura" })).not.toBeChecked();
  await dialogo.getByLabel("Nombre del proyecto").fill("Convertido e2e");
  await page.keyboard.press("Enter");
  await expect(dialogo).toBeHidden();
  expect(readFileSync(dbml, "utf8")).toBe("Table a {\r\n  id int\r\n}\r\n");
  expect(readdirSync(carpeta).sort()).toEqual(["flujo.mmd", "manifest.json", "modelos"]);
  await proyectoEnArbol(page, "Convertido e2e").getByRole("button", { name: "a.dbml", exact: true }).click();
  await expect(editor(page)).toContainText("Table a");
  // RF-022: convertir no concede permisos; la persona los da con «Revisar acceso…».
  await expect(page.locator("[data-indicador='solo-lectura']")).toBeVisible();
  await conceder(page, "Convertido e2e", { lectura: true, escritura: true });
  await expect(page.locator("[data-indicador='solo-lectura']")).toBeHidden();
});

test("RF-020b: marcar «Conceder escritura» con el teclado abre el proyecto sin restricción", async ({ page }) => {
  const carpeta = unica("concedida");
  mkdirSync(carpeta);
  writeFileSync(join(carpeta, "flujo.mmd"), "graph TD\n");
  await abrirCarpeta(page, carpeta);
  const dialogo = page.getByRole("dialog", { name: "Convertir la carpeta en proyecto" });
  await dialogo.getByLabel("Nombre del proyecto").fill("Concedido e2e");
  await dialogo.getByRole("checkbox", { name: "Conceder escritura" }).focus();
  await page.keyboard.press("Space");
  await expect(dialogo.getByRole("checkbox", { name: "Conceder lectura" })).toBeChecked();
  await dialogo.getByRole("button", { name: "Convertir en proyecto" }).press("Enter");
  await expect(dialogo).toBeHidden();
  await proyectoEnArbol(page, "Concedido e2e").getByRole("button", { name: "flujo.mmd", exact: true }).click();
  await expect(editor(page)).toContainText("graph TD");
  await expect(page.locator("[data-indicador='solo-lectura']")).toBeHidden();
});

test("RF-020c: un documento nuevo se añade al proyecto y no sobrescribe sin confirmar", async ({ page }) => {
  const carpeta = unica("destino");
  await page.getByRole("tab", { name: "Bienvenida" }).click();
  await page.locator("#documento").getByRole("button", { name: "Nuevo proyecto…" }).click();
  const nuevo = page.getByRole("dialog", { name: "Nuevo proyecto" });
  await nuevo.getByLabel("Nombre del proyecto").fill("Destino e2e");
  await nuevo.getByLabel("Carpeta vacía").fill(carpeta);
  await nuevo.getByRole("button", { name: "Crear proyecto" }).click();
  await expect(nuevo).toBeHidden();
  writeFileSync(join(carpeta, "ya.dbml"), "previo");

  await page.getByRole("tab", { name: "Bienvenida" }).click();
  await page.getByRole("button", { name: "Nuevo documento…" }).click();
  await page.getByRole("dialog", { name: "Nuevo documento" }).getByRole("button", { name: "Crear" }).click();
  await editor(page).fill("Table suelta {}\n");

  await page.getByRole("button", { name: "Añadir al proyecto…" }).click();
  const dialogo = page.getByRole("dialog", { name: "Añadir al proyecto" });
  await dialogo.getByLabel("Proyecto de destino").selectOption({ label: "Destino e2e" });
  await dialogo.getByLabel(/^Ruta en el proyecto de /).fill("ya.dbml");
  await dialogo.getByRole("button", { name: "Añadir", exact: true }).click();
  await expect(dialogo.getByRole("alert")).toContainText("ya.dbml");
  expect(readFileSync(join(carpeta, "ya.dbml"), "utf8")).toBe("previo");

  await dialogo.getByRole("button", { name: "Sobrescribir y añadir" }).click();
  await expect(dialogo).toBeHidden();
  expect(readFileSync(join(carpeta, "ya.dbml"), "utf8")).toBe("Table suelta {}\n");
  await expect(proyectoEnArbol(page, "Destino e2e").getByRole("button", { name: "ya.dbml", exact: true })).toBeVisible();
  await expect(page.getByRole("tab", { name: "ya.dbml" })).toHaveAttribute("aria-selected", "true");
  await expect(editor(page)).toContainText("Table suelta");
});
