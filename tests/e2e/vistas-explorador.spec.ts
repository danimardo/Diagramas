// 002 T044 · Vistas guardadas bajo cada modelo DBML del explorador, contra la server build
// con el Go real: se listan al expandir, se actualizan al crear una y se abren desde ahí.
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { expect, test, type Page } from "@playwright/test";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

const modelo = (page: Page, proyecto: string) => proyectoEnArbol(page, proyecto).getByRole("button", { name: /^ventas\.dbml/ });

async function guardarVista(page: Page, nombre: string) {
  await page.locator("[data-region='dbml-barra']").getByRole("button", { name: "Guardar como vista…" }).click();
  const dialogo = page.getByRole("dialog", { name: "Guardar como vista" });
  await dialogo.getByLabel("Nombre de la vista").fill(nombre);
  await dialogo.getByRole("button", { name: "Guardar vista" }).click();
  await expect(dialogo).toBeHidden();
}

test("UI-TEST-046: las vistas guardadas cuelgan de su modelo, se actualizan al crear una y se abren con el teclado", async ({ page }) => {
  const nombre = "VistasExplorador";
  const p = copiaProyecto(nombre);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });

  const arbol = page.getByRole("tree", { name: "Proyectos abiertos" });
  const fila = modelo(page, nombre);
  const item = proyectoEnArbol(page, nombre).getByRole("treeitem").first();
  await expect(item).toHaveAttribute("aria-expanded", "false");
  await expect(arbol.getByRole("group", { name: /Vistas de ventas\.dbml/ })).toHaveCount(0);

  // Sin vistas: el modelo expandido lo dice.
  await fila.focus();
  await page.keyboard.press("ArrowRight");
  await expect(item).toHaveAttribute("aria-expanded", "true");
  await expect(arbol.getByText("Sin vistas guardadas")).toBeVisible();

  // Crear una vista la añade sin volver a expandir.
  await guardarVista(page, "Solo pedidos");
  const vista = arbol.getByRole("button", { name: "Solo pedidos, vista estática" });
  await expect(vista).toBeVisible();
  await expect(arbol.getByText("Sin vistas guardadas")).toHaveCount(0);

  // Árbol por teclado: flecha abajo baja a la vista, izquierda sube al modelo y colapsa.
  await fila.focus();
  await page.keyboard.press("ArrowDown");
  await expect(vista).toBeFocused();
  await expect(vista).toHaveAttribute("tabindex", "0");
  await page.keyboard.press("ArrowLeft");
  await expect(fila).toBeFocused();
  await page.keyboard.press("ArrowLeft");
  await expect(item).toHaveAttribute("aria-expanded", "false");
  await expect(vista).toHaveCount(0);
  await page.keyboard.press("ArrowRight");
  await expect(vista).toBeVisible();

  // Abrir la vista desde el explorador la deja como vista de trabajo.
  await page.getByRole("combobox", { name: "Vista" }).selectOption("");
  await vista.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("combobox", { name: "Vista" })).toHaveValue(/.+/, { timeout: 15_000 });
});

test("UI-TEST-083: una vista se renombra y se borra desde el explorador solo con teclado", async ({ page }) => {
  const nombre = "VistasGestion";
  const p = copiaProyecto(nombre);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
  const fuente = readFileSync(join(p.carpeta, "modelos", "ventas.dbml"), "utf8");
  await guardarVista(page, "Alfa");
  await guardarVista(page, "Beta");

  const arbol = page.getByRole("tree", { name: "Proyectos abiertos" });
  const alfa = arbol.getByRole("button", { name: "Alfa, vista estática" });
  await modelo(page, nombre).focus();
  await page.keyboard.press("ArrowRight");
  await expect(alfa).toBeVisible();

  // Renombrar: F2, escribir y Entrar. El foco vuelve a la fila y el selector se actualiza.
  await alfa.focus();
  await page.keyboard.press("F2");
  const renombrar = page.getByRole("dialog", { name: "Renombrar vista" });
  const campo = renombrar.getByLabel("Nombre de la vista");
  await expect(campo).toBeFocused();
  await expect(campo).toHaveValue("Alfa");
  await page.keyboard.type("Gamma");
  await page.keyboard.press("Enter");
  await expect(renombrar).toBeHidden();
  const gamma = arbol.getByRole("button", { name: "Gamma, vista estática" });
  await expect(gamma).toBeFocused();
  const selector = page.getByRole("combobox", { name: "Vista" });
  await expect(selector.locator("option")).toHaveText(["Modelo completo", "Gamma", "Beta"]);

  // Borrar la vista abierta: cancelar no cambia nada.
  await page.keyboard.press("Enter");
  await expect(selector).toHaveValue(/.+/, { timeout: 15_000 });
  const tablas = await page.locator(".svelte-flow__node").count();
  await gamma.focus();
  await page.keyboard.press("Delete");
  const borrar = page.getByRole("dialog", { name: "Borrar vista" });
  await expect(borrar.getByRole("button", { name: "Cancelar" }).last()).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(borrar).toBeHidden();
  await expect(gamma).toBeFocused();

  // Confirmar: desaparece, el foco pasa a la otra vista y las tablas siguen en pantalla.
  await page.keyboard.press("Delete");
  // El diálogo pone el foco en «Cancelar» un instante después de abrirse: antes de eso, se lo quitaría a «Borrar».
  await expect(borrar.getByRole("button", { name: "Cancelar" }).last()).toBeFocused();
  await borrar.getByRole("button", { name: "Borrar la vista" }).focus();
  await page.keyboard.press("Enter");
  await expect(borrar).toBeHidden();
  await expect(gamma).toHaveCount(0);
  await expect(arbol.getByRole("button", { name: "Beta, vista estática" })).toBeFocused();
  await expect(selector.locator("option")).toHaveText(["Modelo completo", "Beta"]);
  await expect(selector).toHaveValue("");
  await expect(page.locator(".svelte-flow__node")).toHaveCount(tablas);

  const manifiesto = JSON.parse(readFileSync(join(p.carpeta, "manifest.json"), "utf8")) as { vistas: { ruta: string }[] };
  const nombres = manifiesto.vistas.filter((v) => existsSync(join(p.carpeta, v.ruta))).map((v) => (JSON.parse(readFileSync(join(p.carpeta, v.ruta), "utf8")) as { nombre: string }).nombre);
  expect(nombres).toContain("Beta");
  expect(nombres).not.toContain("Gamma");
  expect(readFileSync(join(p.carpeta, "modelos", "ventas.dbml"), "utf8")).toBe(fuente);
});

test("RF-061c: la ventana separada del lienzo refresca su selector al renombrar y borrar una vista", async ({ page, context }) => {
  const nombre = "VistasVentana";
  const p = copiaProyecto(nombre);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
  await guardarVista(page, "Alfa");
  await guardarVista(page, "Beta");

  await page.getByRole("toolbar", { name: "Distribución" }).getByRole("button", { name: "Distribución" }).click();
  await page.getByRole("menuitem", { name: "Mover el lienzo a una ventana nueva" }).click();
  await expect(page.getByText("El lienzo está en otra ventana.")).toBeVisible();
  const otra = await context.newPage();
  await otra.goto("/?ventana=lienzo");
  const selector = otra.getByRole("combobox", { name: "Vista" });
  await expect(selector.locator("option")).toHaveText(["Modelo completo", "Alfa", "Beta"], { timeout: 15_000 });
  await selector.selectOption({ label: "Alfa" });
  await expect(selector).toHaveValue(/.+/);
  const abierta = await selector.inputValue();

  const arbol = page.getByRole("tree", { name: "Proyectos abiertos" });
  await modelo(page, nombre).focus();
  await page.keyboard.press("ArrowRight");
  await arbol.getByRole("button", { name: "Alfa, vista estática" }).focus();
  await page.keyboard.press("F2");
  const renombrar = page.getByRole("dialog", { name: "Renombrar vista" });
  await expect(renombrar.getByLabel("Nombre de la vista")).toBeFocused();
  await page.keyboard.type("Gamma");
  await page.keyboard.press("Enter");
  await expect(renombrar).toBeHidden();
  await expect(selector.locator("option")).toHaveText(["Modelo completo", "Gamma", "Beta"]);
  await expect(selector).toHaveValue(abierta);

  const tablas = await otra.locator(".svelte-flow__node").count();
  await arbol.getByRole("button", { name: "Gamma, vista estática" }).focus();
  await page.keyboard.press("Delete");
  await page.getByRole("dialog", { name: "Borrar vista" }).getByRole("button", { name: "Borrar la vista" }).click();
  await expect(selector.locator("option")).toHaveText(["Modelo completo", "Beta"]);
  await expect(selector).toHaveValue("");
  await expect(otra.locator(".svelte-flow__node")).toHaveCount(tablas);
  // Go sigue dando la ventana por abierta si solo se cierra la página.
  await otra.getByRole("button", { name: "Volver a la ventana principal" }).click();
  await otra.close();
});

test("RF-061c: una vista guardada desde la ventana separada del lienzo aparece en el explorador de la principal", async ({ page, context }) => {
  const nombre = "VistasDesdeLienzo";
  const p = copiaProyecto(nombre);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });

  const arbol = page.getByRole("tree", { name: "Proyectos abiertos" });
  await modelo(page, nombre).focus();
  await page.keyboard.press("ArrowRight");
  await expect(arbol.getByText("Sin vistas guardadas")).toBeVisible();

  await page.getByRole("toolbar", { name: "Distribución" }).getByRole("button", { name: "Distribución" }).click();
  await page.getByRole("menuitem", { name: "Mover el lienzo a una ventana nueva" }).click();
  await expect(page.getByText("El lienzo está en otra ventana.")).toBeVisible();
  const otra = await context.newPage();
  await otra.goto("/?ventana=lienzo");
  await expect(otra.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });

  await guardarVista(otra, "Desde fuera");
  await expect(otra.getByRole("combobox", { name: "Vista" }).locator("option")).toHaveText(["Modelo completo", "Desde fuera"]);
  await expect(arbol.getByRole("button", { name: "Desde fuera, vista estática" })).toBeVisible();
  await expect(arbol.getByText("Sin vistas guardadas")).toHaveCount(0);

  // Con el modelo plegado la lista leída se invalida: al volver a expandir está la nueva.
  await modelo(page, nombre).focus();
  await page.keyboard.press("ArrowLeft");
  await guardarVista(otra, "Plegado");
  await modelo(page, nombre).focus();
  await page.keyboard.press("ArrowRight");
  await expect(arbol.getByRole("button", { name: "Plegado, vista estática" })).toBeVisible();

  // Al volver el lienzo, el selector de la principal también las ofrece.
  await otra.getByRole("button", { name: "Volver a la ventana principal" }).click();
  await otra.close();
  await expect(page.getByRole("combobox", { name: "Vista" }).locator("option")).toHaveText(["Modelo completo", "Desde fuera", "Plegado"]);
});
