// 006 · UI-TEST-024 a UI-TEST-028 contra la server build con el Go real
// (T014). El dibujo es @xyflow/svelte (R-010, provisional). Lo que exige una
// ventana nativa (recorrido con Narrador) no se puede probar en navegador.
import { expect, test, type Locator, type Page } from "@playwright/test";
import { readFileSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

const CICLO = `Table pedidos {
  id integer [pk]
  producto_id integer [ref: > productos.id]
}

Table lineas {
  id integer [pk]
  pedido_id integer [ref: > pedidos.id]
}

Table productos {
  id integer [pk]
  linea_id integer [ref: > lineas.id]
}
`;

async function abrirModelo(page: Page, nombre: string, fuente?: string) {
  const p = copiaProyecto(nombre);
  if (fuente) writeFileSync(p.documento, fuente);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator("[data-motor='xyflow']")).toBeVisible({ timeout: 15_000 });
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible();
  return p;
}

const nodo = (page: Page, texto: string) => page.locator(".svelte-flow__node").filter({ has: page.locator(".nodo__titulo", { hasText: new RegExp(`^${texto}$`) }) });
const inspector = (page: Page) => page.locator("[data-region='UI-REG-008']");
const tablas = (page: Page) => page.locator(".svelte-flow__node");
const transformaciones = (page: Page) => page.locator(".svelte-flow__node").evaluateAll((ns) => ns.map((n) => `${n.getAttribute("data-id")}=${(n as HTMLElement).style.transform}`).sort());

async function seleccionarTabla(page: Page, nombre: string) {
  await nodo(page, nombre).locator(".nodo__cab").click();
  await expect(inspector(page).getByRole("heading", { name: new RegExp(`Detalle de la tabla: ${nombre}`) })).toBeVisible();
}

test("UI-TEST-024: una tabla fijada en completo no cambia con el zoom, las demás sí, y el candado es visible y anunciado", async ({ page }) => {
  await abrirModelo(page, "NivelFijado");
  await seleccionarTabla(page, "clientes");
  await inspector(page).getByLabel("Nivel de detalle de esta tabla").selectOption("completo");
  await inspector(page).getByRole("checkbox", { name: "Fijar nivel para esta tabla" }).check();
  await expect(nodo(page, "clientes").locator("[data-candado='nivel']")).toHaveText(/Nivel fijado/);
  await expect(nodo(page, "clientes").locator(".nodo")).toHaveAttribute("data-nivel", "completo");
  // Alejar con la rueda hasta que las demás tablas dejen el nivel completo.
  const caja = (await page.locator("[data-motor='xyflow']").boundingBox())!;
  await page.mouse.move(caja.x + caja.width / 2, caja.y + caja.height - 40);
  await expect(async () => {
    await page.mouse.wheel(0, 400);
    await expect(nodo(page, "pedidos").locator(".nodo")).not.toHaveAttribute("data-nivel", "completo", { timeout: 300 });
  }).toPass({ timeout: 15_000 });
  await expect(nodo(page, "clientes").locator(".nodo")).toHaveAttribute("data-nivel", "completo");
  await expect(nodo(page, "clientes")).toHaveAttribute("aria-label", /clientes/);
  // Soltar el nivel devuelve la tabla al zoom.
  await inspector(page).getByRole("checkbox", { name: "Fijar nivel para esta tabla" }).uncheck();
  await expect(nodo(page, "clientes").locator("[data-candado='nivel']")).toHaveCount(0);
  await expect(nodo(page, "clientes").locator(".nodo")).not.toHaveAttribute("data-nivel", "completo");
});

/**
 * Pulsa un punto real del trazo, no el centro de su caja (que en un trazo curvo o inclinado puede
 * caer en una tabla o en el vacío), y solo cuando el lienzo ya no se mueve: se espera a que dos
 * lecturas seguidas de ese punto, separadas por dos fotogramas, coincidan.
 */
async function clicEnElTrazo(page: Page, trazo: Locator) {
  const punto = () =>
    trazo.evaluate(async (el) => {
      const p = el as SVGGeometryElement;
      await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
      const m = p.getScreenCTM();
      const q = p.getPointAtLength(p.getTotalLength() / 2);
      return m ? { x: Math.round(m.a * q.x + m.c * q.y + m.e), y: Math.round(m.b * q.x + m.d * q.y + m.f) } : null;
    });
  let ultimo = await punto();
  await expect
    .poll(async () => {
      const actual = await punto();
      const quieto = actual !== null && ultimo !== null && actual.x === ultimo.x && actual.y === ultimo.y;
      ultimo = actual;
      return quieto;
    })
    .toBe(true);
  expect(ultimo).not.toBeNull();
  await page.mouse.click(ultimo!.x, ultimo!.y);
}

test("UI-TEST-025: los tres trazos se distinguen y aceptar una sugerencia la deja discontinua sin tocar la fuente", async ({ page }) => {
  const p = await abrirModelo(page, "Trazos", readFileSync(resolve(__dirname, "..", "corpus", "dbml", "sugerencias.dbml"), "utf8"));
  const antes = readFileSync(p.documento);
  // La leyenda se abre desde su botón de la cinta (RF-152).
  await page.getByRole("button", { name: "Leyenda", exact: true }).click();
  const leyenda = page.getByRole("list", { name: "Leyenda de relaciones" });
  await expect(leyenda).toContainText("Física · trazo continuo");
  await expect(leyenda).toContainText("Lógica · trazo discontinuo");
  await expect(leyenda).toContainText("Sugerida · trazo punteado");
  const aristas = page.locator(".svelte-flow__edge");
  await expect(aristas.first()).toBeAttached();
  const sugerida = page.locator(".svelte-flow__edge[data-id^='sugerencia:'] path").first();
  await expect(sugerida).toHaveAttribute("style", /stroke-dasharray: 2,? 5/);
  await clicEnElTrazo(page, sugerida);
  await expect(inspector(page).getByTestId("motivo-sugerencia")).toContainText("convención");
  await inspector(page).getByRole("button", { name: "Aceptar como lógica" }).click();
  const logica = page.locator(".svelte-flow__edge[data-id^='logica:'] path").first();
  await expect(logica).toHaveAttribute("style", /stroke-dasharray: 10,? 6/);
  expect(readFileSync(p.documento).equals(antes)).toBe(true);
  // Sigue siendo lógica tras recargar la ventana: vive en el proyecto, no en la memoria.
  await page.reload();
  await expect(page.locator("[data-motor='xyflow']")).toBeVisible({ timeout: 15_000 });
  await expect(page.locator(".svelte-flow__edge[data-id^='logica:']")).toHaveCount(1);
  expect(readFileSync(p.documento).equals(antes)).toBe(true);
});

test("UI-TEST-026: previsualizar una relacionada de otra vista y cerrar no cambia la vista; incorporarla no duplica la tabla", async ({ page }) => {
  await abrirModelo(page, "Relacionadas");
  // Una vista con solo pedidos: explorar sin tipos físicos no trae nada y se guarda tal cual.
  await seleccionarTabla(page, "pedidos");
  await inspector(page).getByRole("button", { name: "Explorar relaciones" }).click();
  await inspector(page).getByRole("checkbox", { name: "Física" }).uncheck();
  await expect(inspector(page).getByText("No hay tablas relacionadas con estos filtros")).toBeVisible();
  await inspector(page).getByRole("button", { name: "Guardar como vista…" }).click();
  const dialogo = page.getByRole("dialog", { name: "Guardar como vista" });
  await dialogo.getByLabel("Nombre de la vista").fill("Solo pedidos");
  await dialogo.getByRole("button", { name: "Guardar vista" }).click();
  await expect(dialogo).toBeHidden();
  await expect(tablas(page)).toHaveCount(1);
  await expect(nodo(page, "pedidos").locator("[data-indicador='relacionadas']")).toHaveAttribute("aria-label", "Tablas relacionadas fuera de la vista: 1");

  // Solo con teclado: previsualizar Clientes y cerrar con Escape.
  await seleccionarTabla(page, "pedidos");
  const previsualizar = inspector(page).getByRole("button", { name: "Previsualizar clientes" });
  await previsualizar.focus();
  await page.keyboard.press("Enter");
  await expect(tablas(page)).toHaveCount(2);
  await expect(nodo(page, "clientes")).toHaveAttribute("aria-label", "clientes, previsualización, no incorporada");
  await expect(nodo(page, "clientes").locator("[data-etiqueta='previsualizacion']")).toHaveText("Previsualización");
  await page.keyboard.press("Escape");
  await expect(tablas(page)).toHaveCount(1);

  // Incorporarla muestra la relación sin duplicar la tabla.
  await inspector(page).getByRole("button", { name: "Incorporar clientes a esta vista" }).focus();
  await page.keyboard.press("Enter");
  await expect(tablas(page)).toHaveCount(2);
  await expect(nodo(page, "clientes")).toHaveCount(1);
  await expect(page.locator(".svelte-flow__edge")).toHaveCount(1);
  await expect(nodo(page, "clientes").locator("[data-previsualizacion]")).toHaveCount(0);
});

test("UI-TEST-027: con un ciclo de tres tablas, a uno, dos y tres niveles no se duplica el origen y Escape restaura la vista exacta", async ({ page }) => {
  await abrirModelo(page, "Ciclo", CICLO);
  await expect(tablas(page)).toHaveCount(3);
  const antes = await transformaciones(page);
  await seleccionarTabla(page, "pedidos");
  await inspector(page).getByRole("button", { name: "Explorar relaciones" }).click();
  const resultado = inspector(page).locator("[data-estado='resultado-exploracion']");
  // Ascendente sigue cada referencia: pedidos → productos → lineas → pedidos.
  await inspector(page).getByRole("radio", { name: "Ascendente" }).check();
  for (const [profundidad, nuevas] of [["1", 1], ["2", 2], ["3", 2]] as const) {
    await inspector(page).getByLabel("Profundidad").selectOption(profundidad);
    await expect(resultado).toContainText(`Tablas nuevas: ${nuevas}`);
    await expect(tablas(page)).toHaveCount(1 + nuevas);
    await expect(nodo(page, "pedidos")).toHaveCount(1);
    await expect(inspector(page).getByRole("list", { name: "Tablas candidatas" }).getByRole("listitem")).toHaveCount(nuevas);
  }
  await expect(resultado).toContainText("Ciclo: vuelve a pedidos");
  // Tab recorre las candidatas y cada una se anuncia como previsualización.
  await expect(inspector(page).getByRole("listitem", { name: /previsualización, no incorporada/ })).toHaveCount(2);
  await page.keyboard.press("Escape");
  await expect(tablas(page)).toHaveCount(3);
  await expect(page.locator("[data-previsualizacion]")).toHaveCount(0);
  expect(await transformaciones(page)).toEqual(antes);
});

test("UI-TEST-028: una vista dinámica con el modelo cambiado muestra la marca y las diferencias antes de incorporar", async ({ page }) => {
  await abrirModelo(page, "Dinamica");
  await seleccionarTabla(page, "pedidos");
  await inspector(page).getByRole("button", { name: "Explorar relaciones" }).click();
  await inspector(page).getByRole("button", { name: "Incorporar", exact: true }).click();
  await expect(tablas(page)).toHaveCount(2);
  await page.locator("[data-region='cinta']").getByRole("button", { name: "Guardar como vista…" }).click();
  const dialogo = page.getByRole("dialog", { name: "Guardar como vista" });
  await dialogo.getByLabel("Nombre de la vista").fill("Pedidos dinámica");
  await dialogo.getByText(/Dinámica/).click();
  await dialogo.getByRole("button", { name: "Guardar vista" }).click();
  await expect(dialogo).toBeHidden();
  const vista = page.getByRole("combobox", { name: "Vista" });
  await expect(vista.locator("option", { hasText: "Pedidos dinámica" })).toHaveCount(1);

  // El modelo cambia: una tabla nueva que referencia a pedidos.
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.insertText("\nTable pagos {\n  id integer [pk]\n  pedido_id integer [ref: > pedidos.id]\n}\n");
  await expect(vista.locator("option", { hasText: "Pedidos dinámica · desactualizada" })).toHaveCount(1, { timeout: 15_000 });

  // Abrirla muestra la marca y la previsualización de diferencias, sin cambiar la composición aún.
  await page.getByRole("button", { name: "Volver al modelo completo" }).click();
  await vista.selectOption({ label: "Pedidos dinámica · desactualizada" });
  const diferencias = page.locator("[data-estado='vista-desactualizada']");
  await expect(diferencias).toContainText("está desactualizada");
  await expect(diferencias.locator("[data-dif='altas']")).toContainText("pagos");
  await expect(nodo(page, "pagos")).toHaveCount(0);
  await diferencias.getByRole("button", { name: "Incorporar cambios" }).click();
  await expect(diferencias).toHaveCount(0);
  await expect(nodo(page, "pagos")).toHaveCount(1);
  await expect(tablas(page)).toHaveCount(3);
});
