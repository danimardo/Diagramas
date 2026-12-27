// 005 · UI-TEST-150 a UI-TEST-153 (RF-150 a RF-153) contra la server build con
// el Go real: división inicial, menús dentro de la ventana, cinta del documento
// y globos de ayuda. La prueba nativa en ventana Wails no es esta.
import { expect, test, type Locator, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol } from "./proyectos/ayuda";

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
  return p;
}

const cinta = (page: Page) => page.getByRole("toolbar", { name: "Barra del documento" });
const grupo = (page: Page, nombre: string) => cinta(page).getByRole("group", { name: nombre });
const panel = (page: Page, vistas: string) => page.locator(`[data-panel][data-vistas='${vistas}']`);

test("UI-TEST-150: un documento se abre con código y diagrama al 50 %, la distribución elegida se recuerda y en una ventana estrecha van en pestañas", async ({ page }) => {
  await abrirModelo(page, "DivisionInicial");
  const codigo = (await panel(page, "codigo").boundingBox())!;
  const lienzo = (await panel(page, "lienzo").boundingBox())!;
  expect(lienzo.x).toBeGreaterThan(codigo.x + codigo.width - 1);
  expect(Math.abs(codigo.width - lienzo.width)).toBeLessThan(8);
  // La cinta va por encima de los dos, a todo el ancho del área.
  const barra = (await page.locator("[data-region='cinta']").boundingBox())!;
  expect(barra.y + barra.height).toBeLessThanOrEqual(codigo.y + 1);
  expect(barra.width).toBeGreaterThanOrEqual(codigo.width + lienzo.width);
  // Sin elección propia, por debajo de 1024 px van en pestañas y vuelven a dividirse al ensanchar.
  await page.setViewportSize({ width: 900, height: 640 });
  await expect(panel(page, "codigo,lienzo")).toBeVisible();
  await page.setViewportSize({ width: 1366, height: 800 });
  await expect(panel(page, "lienzo")).toBeVisible();
  // La elección dura entre recargas y «Restablecer» vuelve a la división.
  const menu = page.getByRole("button", { name: "Distribución" });
  await menu.click();
  await page.getByRole("menuitem", { name: "Unir código y lienzo en pestañas" }).click();
  await expect(panel(page, "codigo,lienzo")).toBeVisible();
  await page.reload();
  await expect(panel(page, "codigo,lienzo")).toBeVisible({ timeout: 30_000 });
  await menu.click();
  await page.getByRole("menuitem", { name: "Restablecer distribución inicial" }).click();
  await expect(panel(page, "lienzo")).toBeVisible();
});

async function dentro(page: Page, l: Locator) {
  const { width, height } = page.viewportSize()!;
  await expect
    .poll(async () => {
      const b = await l.boundingBox();
      return b !== null && b.x >= 0 && b.y >= 0 && b.x + b.width <= width + 0.5 && b.y + b.height <= height + 0.5;
    }, { message: "se sale de la ventana" })
    .toBe(true);
}

test("UI-TEST-151: los menús de la barra quedan enteros dentro de la ventana, también con la mínima y con zoom del 200 %", async ({ page }) => {
  await abrirModelo(page, "Menus");
  for (const [ancho, alto] of [[1366, 800], [1024, 640], [512, 320]] as const) {
    await page.setViewportSize({ width: ancho, height: alto });
    // Por debajo de 1024 px van en pestañas: los grupos del diagrama salen con él a la vista.
    if (ancho < 1024) await page.getByRole("tab", { name: "Lienzo" }).click();
    for (const nombre of ["Distribución", "Reorganizar", "Detalle"]) {
      const boton = page.getByRole("button", { name: nombre, exact: true });
      // Lo que no cabe en la cinta está en «Más».
      if (!(await boton.isVisible())) await page.getByRole("button", { name: "Más" }).click();
      await boton.click();
      const menu = page.getByRole("menu", { name: nombre });
      await expect(menu).toBeVisible();
      await dentro(page, menu);
      const ultima = menu.getByRole("menuitem").last();
      await ultima.scrollIntoViewIfNeeded();
      await dentro(page, ultima);
      await page.keyboard.press("Escape");
      await expect(menu).toBeHidden();
      const mas = page.getByRole("button", { name: "Más" });
      if ((await mas.isVisible()) && (await mas.getAttribute("aria-expanded")) === "true") await mas.click();
    }
  }
});

test("UI-TEST-152: la cinta agrupa las acciones, se recorre con flechas, se pliega y lo recuerda, y no desborda", async ({ page }) => {
  await page.setViewportSize({ width: 1600, height: 900 });
  await abrirModelo(page, "Cinta");
  for (const g of ["Navegar", "Vista guardada", "Mostrar", "Organizar", "Ventana"]) await expect(grupo(page, g)).toBeVisible();
  await expect(cinta(page)).toHaveAttribute("data-plegada", "0");

  // Una sola parada de tabulación; las flechas recorren los controles.
  const paradas = () => cinta(page).evaluate((e) => [...e.querySelectorAll<HTMLElement>("button, select")].filter((b) => !(b as HTMLButtonElement).disabled && b.tabIndex === 0).length);
  await expect.poll(paradas).toBe(1);
  const mano = grupo(page, "Navegar").getByRole("button", { name: "Mano" });
  await mano.focus();
  await page.keyboard.press("ArrowRight");
  await expect(page.getByRole("button", { name: "Ajustar a la ventana" })).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await expect(cinta(page).getByRole("combobox", { name: "Vista" })).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await expect(page.getByRole("button", { name: "Guardar como vista…" })).toBeFocused();
  await page.keyboard.press("Home");
  await expect(mano).toBeFocused();
  await page.keyboard.press("End");
  await expect(page.getByRole("button", { name: "Plegar la cinta" })).toBeFocused();
  await expect.poll(paradas).toBe(1);

  const alto = async () => (await page.locator("[data-region='cinta']").boundingBox())!.height;
  const desplegada = await alto();
  await page.keyboard.press("Enter");
  await expect(cinta(page)).toHaveAttribute("data-plegada", "1");
  await expect.poll(alto).toBeLessThan(desplegada);
  await page.reload();
  await expect(cinta(page)).toHaveAttribute("data-plegada", "1", { timeout: 30_000 });
  await page.getByRole("button", { name: "Desplegar la cinta" }).click();
  await expect(cinta(page)).toHaveAttribute("data-plegada", "0");

  // Sin ancho se pliega sola y lo que no cabe pasa a «Más», sin desplazamiento horizontal.
  const desborda = () => cinta(page).evaluate((e) => e.scrollWidth - e.clientWidth);
  await page.setViewportSize({ width: 1024, height: 640 });
  await expect.poll(desborda).toBeLessThanOrEqual(0);
  await page.setViewportSize({ width: 600, height: 640 });
  await page.getByRole("tab", { name: "Lienzo" }).click();
  await expect(cinta(page)).toHaveAttribute("data-plegada", "1");
  await expect.poll(desborda).toBeLessThanOrEqual(0);
  await page.getByRole("button", { name: "Más" }).click();
  await expect(page.getByRole("button", { name: "Distribución" })).toBeVisible();
  await dentro(page, page.getByRole("group", { name: "Más" }));
  await page.keyboard.press("Escape");
  await expect(page.getByRole("group", { name: "Más" })).toBeHidden();
});

test("UI-TEST-152: una secuencia Mermaid muestra solo los grupos con acciones propias", async ({ page }) => {
  const p = copiaProyecto("CintaSecuencia");
  const manifest = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(manifest, "utf8"));
  rmSync(p.documento);
  writeFileSync(join(p.carpeta, "modelos", "corta.mmd"), "sequenceDiagram\n  participant A\n  participant B\n  A->>B: hola\n");
  m.vistas = [];
  m.documentos = [{ id: randomUUID(), ruta: "modelos/corta.mmd", tipo: "mermaid", vinculado: false }];
  writeFileSync(manifest, JSON.stringify(m, null, 2));
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "CintaSecuencia", { escritura: true });
  await proyectoEnArbol(page, "CintaSecuencia").getByRole("button", { name: /^corta\.mmd/ }).click();
  await expect(page.locator("[data-motor='konva'][data-listo='1']")).toBeVisible({ timeout: 30_000 });
  for (const g of ["Navegar", "Mostrar", "Organizar", "Ventana"]) await expect(grupo(page, g)).toBeVisible();
  await expect(grupo(page, "Vista guardada")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Detalle", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Leyenda" })).toHaveCount(0);
});

test("UI-TEST-153: el globo dice nombre, atajo, para qué sirve y, apagado, el motivo; se alcanza con el puntero y se cierra con Escape", async ({ page }) => {
  await abrirModelo(page, "Globos");
  const globo = page.getByRole("tooltip");
  const mano = page.getByRole("button", { name: "Mano" });
  await expect(mano).not.toHaveAttribute("title", /./);
  await mano.hover();
  await expect(globo).toBeVisible();
  await expect(globo).toContainText("Mano");
  await expect(globo).toContainText("Espacio");
  // El puntero puede entrar en el globo sin que se cierre (WCAG 1.4.13).
  const b = (await globo.boundingBox())!;
  await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2, { steps: 8 });
  await page.waitForTimeout(400); // se comprueba que sigue abierto
  await expect(globo).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(globo).toBeHidden();

  // Con el teclado, en un botón apagado: nombre, frase y motivo, y no actúa.
  await mano.focus();
  const fijar = page.getByRole("button", { name: "Fijar" });
  for (let i = 0; i < 20 && !(await fijar.evaluate((e) => e === document.activeElement)); i++) await page.keyboard.press("ArrowRight");
  await expect(fijar).toBeFocused();
  await expect(fijar).toHaveAttribute("aria-disabled", "true");
  await expect(globo).toBeVisible();
  await expect(fijar).toHaveAccessibleDescription(/Selecciona al menos un elemento/);
  await dentro(page, globo);
  await page.keyboard.press("Enter");
  await expect(fijar).toHaveAttribute("aria-pressed", "false");
  await page.keyboard.press("Escape");
  await expect(globo).toBeHidden();

  // Los botones de icono de la barra de actividades usan el mismo globo, sin `title`.
  const explorador = page.getByRole("button", { name: "Explorador", exact: true });
  await expect(explorador).not.toHaveAttribute("title", /./);
  await explorador.hover();
  await expect(globo).toContainText("Explorador");
  await dentro(page, globo);
});
