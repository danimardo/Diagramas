// 005 · UI-TEST-029 a 034 y escenario 5 contra la server build con el Go real
// (T014). El dibujo es @xyflow/svelte (R-010, provisional). Lo que exige una
// ventana nativa (escenario 7 con dos monitores y 8 con Narrador) no se puede
// probar en navegador: en UI-TEST-032 la segunda ventana es otra página con la
// misma dirección que abre el escritorio, y Go lleva el mismo estado.
import { expect, test, type Page } from "@playwright/test";
import { readFileSync, writeFileSync } from "node:fs";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

const REGLA = {
  formato: 1,
  estilos: {
    $visual: {
      reglas: [{ orden: 1, campo: "tipo", valor: "tabla", estilo: "azul" }],
      estilos: [{ id: "azul", nombre: "Azul", propiedades: { borde: "token:cat-0" } }],
    },
  },
};

async function abrirLienzo(page: Page, nombre: string, ajustar?: (documento: string) => void) {
  const p = copiaProyecto(nombre);
  ajustar?.(p.documento);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator("[data-motor='xyflow']")).toBeVisible({ timeout: 15_000 });
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible();
  return p;
}

const nodo = (page: Page, texto: string) => page.locator(".svelte-flow__node").filter({ hasText: texto }).first();
const transformaciones = (page: Page) => page.locator(".svelte-flow__node").evaluateAll((ns) => ns.map((n) => `${n.getAttribute("data-id")}=${(n as HTMLElement).style.transform}`).sort());

test("UI-TEST-029: el fondo es «ajuste manual», el borde «regla» y quitar el ajuste recupera el valor de la capa siguiente", async ({ page }) => {
  await abrirLienzo(page, "EstiloOrigen", (doc) => writeFileSync(`${doc}.diagramas.json`, JSON.stringify(REGLA)));
  await nodo(page, "clientes").click();
  const inspector = page.locator("[data-region='UI-REG-008']");
  await expect(inspector.getByTestId("origen-borde")).toContainText("regla");
  await inspector.getByRole("textbox", { name: "Valor libre para Fondo" }).fill("#3A6FB5");
  await inspector.getByRole("button", { name: "Aplicar" }).first().click();
  await expect(inspector.getByTestId("origen-relleno")).toContainText("ajuste manual");
  await expect(inspector.getByTestId("valor-relleno")).toHaveText("#3A6FB5");
  await expect(inspector.getByTestId("origen-borde")).toContainText("regla");
  await inspector.getByRole("button", { name: "Quitar ajuste" }).click();
  await expect(inspector.getByTestId("origen-relleno")).toContainText("tema");
  await expect(inspector.getByTestId("origen-relleno")).not.toContainText("ajuste manual");
});

test("UI-TEST-030: un color sin contraste se rechaza con explicación y la fuente no cambia byte a byte", async ({ page }) => {
  const p = await abrirLienzo(page, "EstiloContraste");
  const antes = readFileSync(p.documento);
  await nodo(page, "pedidos").click();
  const inspector = page.locator("[data-region='UI-REG-008']");
  await inspector.getByRole("textbox", { name: "Valor libre para Fondo" }).fill("#FEFEFE");
  await inspector.getByRole("button", { name: "Aplicar" }).first().click();
  await expect(inspector.getByRole("alert")).toContainText(/Color rechazado: contraste \d+\.\d+:1 en el tema \w+; se exige al menos 3:1\./);
  await expect(inspector.getByTestId("origen-relleno")).not.toContainText("ajuste manual");
  // Un color válido sí se aplica, y la fuente sigue intacta.
  await inspector.getByRole("textbox", { name: "Valor libre para Fondo" }).fill("#3A6FB5");
  await inspector.getByRole("button", { name: "Aplicar" }).first().click();
  await expect(inspector.getByTestId("origen-relleno")).toContainText("ajuste manual");
  expect(readFileSync(p.documento).equals(antes)).toBe(true);
});

test("UI-TEST-031 y escenario 5: con una tabla fijada, Reorganizar · Inteligente no la mueve y un Ctrl+Z lo devuelve todo", async ({ page }) => {
  await abrirLienzo(page, "Reorganizar");
  // Se aparta «pedidos» con Mayús+flechas para que la reorganización tenga que moverlo.
  await nodo(page, "pedidos").click();
  for (let i = 0; i < 3; i++) await page.keyboard.press("Shift+ArrowDown");
  await expect.poll(() => transformaciones(page)).not.toEqual([]);
  await nodo(page, "clientes").click();
  await page.getByRole("button", { name: "Fijar" }).click();
  await expect(nodo(page, "clientes").locator("[data-fijado]")).toHaveCount(1);
  const antes = await transformaciones(page);
  const clientes = antes.find((t) => t.startsWith("tabla:clientes") || t.includes("clientes"));

  const reorganizar = async (opcion: string) => {
    await page.getByRole("button", { name: "Reorganizar" }).click();
    await page.getByRole("menuitem", { name: opcion }).click();
    await expect(page.locator("[data-estado='UI-REG-013']")).toHaveText("Reorganizado · Ctrl+Z para deshacer");
  };

  // Automática: recoloca lo que no está fijado; un Ctrl+Z lo devuelve todo (escenario 5).
  await reorganizar("Automática · todo el diagrama");
  const auto = await transformaciones(page);
  expect(auto.find((t) => t.includes("clientes"))).toBe(clientes);
  expect(auto).not.toEqual(antes);
  await nodo(page, "clientes").click();
  await page.keyboard.press("Control+z");
  await expect.poll(() => transformaciones(page)).toEqual(antes);

  // Inteligente: las fijadas no se mueven y lo demás se queda donde molesta menos.
  await reorganizar("Inteligente · todo el diagrama");
  expect((await transformaciones(page)).find((t) => t.includes("clientes"))).toBe(clientes);
  await nodo(page, "clientes").click();
  await page.keyboard.press("Control+z");
  await expect.poll(() => transformaciones(page)).toEqual(antes);
});

test("UI-TEST-032: solo con teclado se divide el área, se restablece la distribución y el lienzo pasa a otra ventana y vuelve", async ({ page, context }) => {
  await abrirLienzo(page, "Paneles");
  const codigo = page.locator("[data-panel][data-vistas='codigo']");
  const lienzo = page.locator("[data-panel][data-vistas='lienzo']");
  // Inicial: el lienzo debajo del código.
  const c0 = (await codigo.boundingBox())!;
  const l0 = (await lienzo.boundingBox())!;
  expect(l0.y).toBeGreaterThan(c0.y + c0.height - 2);

  const menu = page.getByRole("toolbar", { name: "Distribución" }).getByRole("button", { name: "Distribución" });
  await menu.focus();
  await page.keyboard.press("Enter");
  await page.getByRole("menuitem", { name: "Dividir a la derecha" }).focus();
  await page.keyboard.press("Enter");
  const c1 = (await codigo.boundingBox())!;
  const l1 = (await lienzo.boundingBox())!;
  expect(l1.x).toBeGreaterThan(c1.x + c1.width - 2);

  await menu.focus();
  await page.keyboard.press("Enter");
  const ventana = page.getByRole("menuitem", { name: "Mover el lienzo a una ventana nueva" });
  await ventana.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByText("El lienzo está en otra ventana.")).toBeVisible();
  await expect(lienzo).toHaveCount(0);

  const otra = await context.newPage();
  await otra.goto("/?ventana=lienzo");
  await expect(otra.locator("[data-ventana='lienzo'] .svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
  // La selección viaja en los dos sentidos: lienzo → inspector y estructura → lienzo.
  await nodo(otra, "clientes").click();
  await expect(page.locator("[data-region='UI-REG-008']").getByTestId("origen-relleno")).toBeVisible();
  // Un cambio de estilo hecho aquí se ve en la otra ventana.
  const inspector = page.locator("[data-region='UI-REG-008']");
  await inspector.getByRole("textbox", { name: "Valor libre para Fondo" }).fill("#3A6FB5");
  await inspector.getByRole("button", { name: "Aplicar" }).first().click();
  await expect(inspector.getByTestId("valor-relleno")).toHaveText("#3A6FB5");
  await expect.poll(() => nodo(otra, "clientes").evaluate((n) => n.innerHTML + n.outerHTML)).toMatch(/3a6fb5|58, 111, 181/i);
  // Editar el texto redibuja el lienzo de la otra ventana.
  const antes = await otra.locator(".svelte-flow__node").count();
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.insertText("\nTable nueva_aqui {\n  id integer [pk]\n}\n");
  await expect(otra.locator(".svelte-flow__node")).toHaveCount(antes + 1);

  await otra.getByRole("button", { name: "Volver a la ventana principal" }).click();
  await expect(lienzo).toBeVisible();
  await expect(page.getByText("El lienzo está en otra ventana.")).toHaveCount(0);
  await otra.close();

  await menu.focus();
  await page.keyboard.press("Enter");
  await page.getByRole("menuitem", { name: "Restablecer distribución inicial" }).focus();
  await page.keyboard.press("Enter");
  const c2 = (await codigo.boundingBox())!;
  const l2 = (await lienzo.boundingBox())!;
  expect(l2.y).toBeGreaterThan(c2.y + c2.height - 2);
});

function dbml50(): string {
  let s = "";
  for (let i = 0; i < 50; i++) s += `Table t${String(i).padStart(2, "0")} {\n  id integer [pk]\n${i > 0 ? `  padre_id integer [ref: > t${String(i - 1).padStart(2, "0")}.id]\n` : ""}}\n\n`;
  return s;
}

test("RF-017: el código y el lienzo se unen en pestañas y arrastrar una a un borde divide el área", async ({ page }) => {
  await abrirLienzo(page, "Arrastre");
  const menu = page.getByRole("toolbar", { name: "Distribución" }).getByRole("button", { name: "Distribución" });
  await menu.click();
  await page.getByRole("menuitem", { name: "Unir código y lienzo en pestañas" }).click();
  const junto = page.locator("[data-panel][data-vistas='codigo,lienzo']");
  await expect(junto).toBeVisible();
  const pestana = junto.getByRole("tab", { name: "Lienzo" });
  const caja = (await junto.boundingBox())!;

  // Escape cancela el arrastre.
  await pestana.hover();
  await page.mouse.down();
  await page.mouse.move(caja.x + caja.width - 40, caja.y + caja.height / 2, { steps: 5 });
  await expect(page.locator("[data-zona='derecha']")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.locator("[data-zona]")).toHaveCount(0);
  await page.mouse.up();
  await expect(junto).toBeVisible();

  await pestana.hover();
  await page.mouse.down();
  await page.mouse.move(caja.x + 40, caja.y + caja.height / 2, { steps: 5 });
  await expect(page.locator("[data-zona='izquierda']")).toBeVisible();
  await page.mouse.up();
  const l = (await page.locator("[data-panel][data-vistas='lienzo']").boundingBox())!;
  const c = (await page.locator("[data-panel][data-vistas='codigo']").boundingBox())!;
  expect(c.x).toBeGreaterThan(l.x + l.width - 2);
});

test("UI-TEST-033: en Estructura, solo con teclado, se llega a una relación, se leen extremos y cardinalidad y el lienzo la destaca", async ({ page }) => {
  await abrirLienzo(page, "Estructura", (doc) => writeFileSync(doc, dbml50()));
  await expect(page.locator(".svelte-flow__node")).toHaveCount(50, { timeout: 20_000 });
  await page.getByRole("button", { name: "Estructura del diagrama" }).click();
  const arbol = page.getByRole("tree", { name: "Estructura del diagrama" });
  await expect(arbol.getByRole("treeitem", { level: 1 })).toHaveCount(50);
  await arbol.getByRole("treeitem", { level: 1 }).first().focus();
  // t00 no tiene relaciones salientes: se recorre hasta t01.
  await page.keyboard.press("ArrowDown");
  const t01 = arbol.getByRole("treeitem", { name: /t01/ });
  await expect(t01).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("ArrowRight");
  // La relación va antes que las columnas de la tabla (006 RF-055h).
  const relacion = arbol.getByRole("treeitem", { level: 2, name: /→/ });
  await expect(relacion).toBeFocused();
  await expect(relacion).toHaveAccessibleName(/→.*, muchos a uno$/);
  await page.keyboard.press("Enter");
  await expect(relacion).toHaveAttribute("aria-selected", "true");
  await expect(page.locator(".svelte-flow__edge.selected")).toHaveCount(1);
});

test("UI-TEST-034: el minimapa muestra el área visible y la desplaza con las flechas", async ({ page }) => {
  await abrirLienzo(page, "Minimapa");
  await page.getByRole("button", { name: "Minimapa" }).click();
  const minimapa = page.getByTestId("minimapa");
  await expect(minimapa).toBeVisible();
  await expect(minimapa.locator(".svelte-flow__minimap-mask")).toBeVisible();
  const viewport = page.locator(".svelte-flow__viewport");
  const antes = await viewport.getAttribute("style");
  await minimapa.focus();
  await page.keyboard.press("ArrowRight");
  await expect.poll(() => viewport.getAttribute("style")).not.toBe(antes);
});
