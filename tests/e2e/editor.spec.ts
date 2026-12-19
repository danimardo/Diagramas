// 004 · UI-TEST-014 a 018 contra la server build con el Go real (T016): edición
// enlazada a la fuente, deshacer de Go, buscador del documento, autocompletado,
// plegado de DBML y actividad Buscar. Los estados difíciles de provocar con la
// server build (revisión obsoleta, respuesta tardía, correcciones) están en
// tests/aislado/editor.spec.ts y en el componente (Editor.test.ts).
import { expect, test, type Page } from "@playwright/test";
import { readFileSync } from "node:fs";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

async function abrirEditable(page: Page, nombre: string) {
  const p = copiaProyecto(nombre);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  return p;
}

test("UI-TEST-014: el texto se resalta, se edita y llega a Go y a disco", async ({ page }) => {
  const { documento } = await abrirEditable(page, "Edicion");
  // Resaltado: «Table» no es texto plano sino un token con estilo propio.
  await expect(page.locator(".cm-line span").filter({ hasText: /^Table$/ }).first()).toBeVisible();
  await editor(page).click();
  await page.keyboard.press("Control+End");
  // Un comentario: sin sugerencias que se coman la tecla Entrar al teclear deprisa.
  await page.keyboard.type("\n// nota extra\n");
  await page.keyboard.press("Control+s");
  await expect.poll(() => readFileSync(documento, "utf8")).toContain("// nota extra");
  await expect(page.getByRole("tab", { name: /ventas\.dbml/ })).not.toHaveAttribute("data-estado-documento", "modificado");
});

test("UI-TEST-015: Ctrl+Z y Ctrl+Y usan el historial de Go", async ({ page }) => {
  await abrirEditable(page, "Historia");
  await editor(page).click();
  await page.keyboard.press("Control+Home");
  await page.keyboard.type("// nota\n");
  await expect(editor(page)).toContainText("// nota");
  // La pausa cierra el grupo de deshacer.
  await page.waitForTimeout(1300);
  await page.keyboard.press("Control+z");
  await expect(editor(page)).not.toContainText("// nota");
  await page.keyboard.press("Control+y");
  await expect(editor(page)).toContainText("// nota");
});

test("UI-TEST-016: Ctrl+F busca en el documento con recuento y Escape devuelve el foco al texto", async ({ page }) => {
  await abrirEditable(page, "Buscador");
  await editor(page).click();
  await page.keyboard.press("Control+f");
  const buscador = page.getByRole("search", { name: "Buscador del documento" });
  await expect(buscador).toBeVisible();
  const campo = buscador.getByRole("searchbox", { name: "Buscar en el documento" });
  await expect(campo).toBeFocused();
  await campo.fill("integer");
  await expect(buscador.getByRole("status")).toContainText(/\d+ de 3/);
  await campo.press("Enter");
  await expect(buscador.getByRole("status")).toContainText("1 de 3");
  await campo.press("Enter");
  await expect(buscador.getByRole("status")).toContainText("2 de 3");
  await campo.press("Shift+Enter");
  await expect(buscador.getByRole("status")).toContainText("1 de 3");
  await campo.press("Escape");
  await expect(buscador).toBeHidden();
  await expect(editor(page)).toBeFocused();
});

test("PAR-037: el autocompletado ofrece tablas y columnas del documento", async ({ page }) => {
  await abrirEditable(page, "Completar");
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type("\nRef: ped");
  const lista = page.getByRole("listbox");
  await expect(lista).toContainText("pedidos");
  // CodeMirror ignora Entrar en los primeros 75 ms de la lista para no aceptar sin querer.
  await page.waitForTimeout(200);
  await page.keyboard.press("Enter");
  await page.keyboard.type(".");
  await expect(page.getByRole("listbox")).toContainText("cliente_id");
  await page.keyboard.press("Escape");
});

test("PAR-038: los bloques de tabla se pliegan y se despliegan desde el margen", async ({ page }) => {
  await abrirEditable(page, "Plegar");
  const pliegues = page.locator(".cm-foldGutter span[title='Plegar línea']");
  await expect(pliegues.first()).toBeVisible();
  await pliegues.first().click();
  await expect(page.locator(".cm-foldPlaceholder")).toHaveCount(1);
  await expect(editor(page)).not.toContainText("nombre varchar");
  await page.locator(".cm-foldPlaceholder").click();
  await expect(editor(page)).toContainText("nombre varchar");
});

test("UI-TEST-017/018: la actividad Buscar agrupa resultados, avisa de una expresión no válida y navega", async ({ page }) => {
  await abrirEditable(page, "Proyecto");
  await editor(page).click();
  await page.keyboard.press("Control+Shift+f");
  const campo = page.getByRole("searchbox", { name: "Texto a buscar" });
  await expect(campo).toBeFocused();

  // Expresión no válida: mensaje bajo el campo y ninguna búsqueda.
  const regex = page.locator("label").filter({ hasText: "Expresión regular" });
  await regex.click();
  await campo.fill("([");
  await expect(page.getByRole("alert").filter({ hasText: "no es válida" })).toBeVisible();
  await expect(page.locator("[data-buscar]").getByRole("button", { name: "Buscar", exact: true })).toBeDisabled();
  await regex.click();

  await campo.fill("clientes");
  await campo.press("Enter");
  await expect(page.getByText(/coincidencias? en \d+ documentos?/)).toBeVisible({ timeout: 15_000 });
  const resultado = page.getByRole("button", { name: /Ir a ventas\.dbml/ }).last();
  await resultado.click();
  await expect(editor(page)).toBeFocused();
});

test("Escenario 6 (respuesta obsoleta): dos vistas del mismo documento convergen sin perder lo tecleado", async ({ page, context }) => {
  const { carpeta, documento } = await abrirEditable(page, "DosVistas");
  const otra = await context.newPage();
  await abrir(otra);
  await abrirCarpeta(otra, carpeta);
  await abrirDocumento(otra, "DosVistas");
  await expect(editor(otra)).toContainText("Table clientes");

  // Cada vista escribe en un punto distinto, casi a la vez.
  await editor(page).click();
  await page.keyboard.press("Control+Home");
  await page.keyboard.type("// desde A\n");
  await editor(otra).click();
  await otra.keyboard.press("Control+End");
  await otra.keyboard.type("// desde B\n");

  for (const p of [page, otra]) {
    await expect(editor(p)).toContainText("// desde A");
    await expect(editor(p)).toContainText("// desde B");
  }
  await page.keyboard.press("Control+s");
  await expect.poll(() => readFileSync(documento, "utf8")).toMatch(/^\/\/ desde A\n[\s\S]*\/\/ desde B\n$/);
  await otra.close();
});
