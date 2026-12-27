// 005 · UI-TEST-155 (RF-155): interrogaciones explicativas en la cinta, los
// paneles y los diálogos, contra la server build con el Go real.
import { expect, test, type Page } from "@playwright/test";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});
test.afterEach(async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 800 });
  await cerrarTodo(page);
});

async function abrirModelo(page: Page, nombre: string) {
  const p = copiaProyecto(nombre);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
}

const cinta = (page: Page) => page.getByRole("toolbar", { name: "Barra del documento" });
const ayuda = (page: Page, tema: string) => page.getByRole("button", { name: `Ayuda sobre ${tema}`, exact: true });

/** Abre la interrogación con el teclado, comprueba el texto y la cierra con Escape sin perder el foco. */
async function explica(page: Page, tema: string, texto: RegExp) {
  const boton = ayuda(page, tema);
  await boton.focus();
  await page.keyboard.press("Enter");
  const panel = page.locator(".ds-toggletip__panel");
  await expect(panel).toContainText(texto);
  const caja = (await panel.boundingBox())!;
  const { width, height } = page.viewportSize()!;
  expect(caja.x).toBeGreaterThanOrEqual(0);
  expect(caja.y).toBeGreaterThanOrEqual(0);
  expect(caja.x + caja.width).toBeLessThanOrEqual(width + 0.5);
  expect(caja.y + caja.height).toBeLessThanOrEqual(height + 0.5);
  await page.keyboard.press("Escape");
  await expect(panel).toHaveCount(0);
  await expect(boton).toBeFocused();
}

test("UI-TEST-155: la cinta explica por grupo, con una sola parada de tabulación, y plegada con una sola interrogación", async ({ page }) => {
  await abrirModelo(page, "AyudaCinta");
  await explica(page, "Vista guardada", /no borra ninguna tabla/);
  await explica(page, "Mostrar", /relación lógica/);
  await explica(page, "Organizar", /«Inteligente» reduce cruces/);
  await expect(cinta(page).locator("button[tabindex='0'], select[tabindex='0']")).toHaveCount(1);
  // Se llega con las flechas, como al resto de la cinta.
  await cinta(page).getByRole("button", { name: "Mano" }).focus();
  for (let i = 0; i < 40 && !(await ayuda(page, "Organizar").evaluate((e) => e === document.activeElement)); i++) await page.keyboard.press("ArrowRight");
  await expect(ayuda(page, "Organizar")).toBeFocused();

  await page.getByRole("button", { name: "Plegar la cinta" }).click();
  await expect(cinta(page).locator(".ds-toggletip__boton")).toHaveCount(1);
  await explica(page, "la cinta", /«Inteligente» reduce cruces/);
  await page.getByRole("button", { name: "Desplegar la cinta" }).click();

  // Ventana mínima: nada desborda y las explicaciones siguen al alcance.
  await page.setViewportSize({ width: 1024, height: 640 });
  await expect.poll(() => cinta(page).evaluate((e) => e.scrollWidth <= e.clientWidth + 1)).toBe(true);
});

test("UI-TEST-155: los paneles laterales explican lo suyo con teclado", async ({ page }) => {
  await abrirModelo(page, "AyudaPaneles");
  await explica(page, "Problemas", /Nada se corrige solo/);
  // El inspector se abre al seleccionar una tabla.
  await page.locator(".svelte-flow__node").filter({ hasText: "pedidos" }).first().click();
  await explica(page, "Estilo", /nunca se escriben en tu código/);
  await page.getByRole("button", { name: "Historial", exact: true }).click();
  await explica(page, "Historial", /Restaurar/);
  await page.getByRole("button", { name: "Estructura del diagrama", exact: true }).click();
  await ayuda(page, "Estructura").click();
  const leyenda = page.locator(".ds-toggletip__panel");
  await expect(leyenda).toContainText("clave foránea");
  await expect(leyenda).toContainText("fecha y hora");
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "Buscar", exact: true }).click();
  await explica(page, "Búsqueda", /no sustituye/);
});

test("UI-TEST-155: en exportar, preferencias y conexiones; Escape cierra la explicación y no el diálogo", async ({ page }) => {
  await abrirModelo(page, "AyudaDialogos");
  await page.keyboard.press("Control+E");
  const exportar = page.getByRole("dialog", { name: "Exportar" });
  await expect(exportar).toBeVisible();
  await explica(page, "Formatos", /Exportar no cambia tu documento/);
  await explica(page, "Tema", /No cambia el aspecto/);
  await expect(exportar).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(exportar).toBeHidden();

  await page.keyboard.press("Control+Comma");
  const categorias = page.getByRole("navigation", { name: "Categorías" });
  await categorias.getByRole("button", { name: "Guardado" }).click();
  await explica(page, "Guardado", /borrador/);
  await categorias.getByRole("button", { name: "Almacenamiento" }).click();
  await explica(page, "Cachés", /No borra documentos/);
  await explica(page, "Cambios apartados", /no se puede deshacer/);
  await explica(page, "Límites del historial", /puntos manuales/);

  await page.getByRole("button", { name: "Conexiones", exact: true }).click();
  await page.getByRole("button", { name: "Categorías de entorno" }).click();
  const dialogo = page.getByRole("dialog", { name: "Categorías de entorno" });
  await explica(page, "Entornos y producción", /solo lee/);
  await expect(dialogo).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(dialogo).toBeHidden();
});

test("el dibujo llena su panel sin marco y la cinta no se desplaza al abrir una ayuda", async ({ page }) => {
  await abrirModelo(page, "LienzoSinMarco");
  const panel = (await page.locator(".lienzo").boundingBox())!;
  const dibujo = (await page.locator(".svelte-flow").boundingBox())!;
  const margen = (["x", "y", "width", "height"] as const).map((k) => Math.abs(Math.round(dibujo[k] - panel[k])));
  expect(margen).toEqual([0, 0, 0, 0]);
  await ayuda(page, "Mostrar").focus();
  await page.keyboard.press("Enter");
  await expect(page.locator(".ds-toggletip__panel")).toBeVisible();
  expect(await page.locator(".cinta__fila").evaluate((e) => [e.scrollTop, e.scrollLeft])).toEqual([0, 0]);
  await page.screenshot({ path: process.env.CAPTURA ?? "test-results/ayuda.png" });
});
