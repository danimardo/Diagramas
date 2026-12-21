// 002 T044 · Vistas guardadas bajo cada modelo DBML del explorador, contra la server build
// con el Go real: se listan al expandir, se actualizan al crear una y se abren desde ahí.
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
