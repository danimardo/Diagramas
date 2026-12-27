// 008 · UI-TEST-045 a UI-TEST-047 contra la server build con el Go real (T012).
// El recorrido con Narrador (T013) es una reserva humana: estas pruebas en
// navegador comprueban nombres accesibles, formas y comportamiento, no la voz.
import { expect, test, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { copyFileSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { abrir } from "./ayuda";
import { abrirCarpeta, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

const corpus = (nombre: string) => resolve(__dirname, "..", "corpus", "bpmn", nombre);

/** Proyecto con un único documento BPMN copiado del corpus. */
async function abrirProceso(page: Page, proyecto: string, archivo: string) {
  const p = copiaProyecto(proyecto);
  const manifest = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(manifest, "utf8"));
  const ruta = `modelos/${archivo}`;
  m.documentos[0].ruta = ruta;
  m.documentos[0].tipo = "bpmn";
  m.vistas = [];
  writeFileSync(manifest, JSON.stringify(m, null, 2));
  rmSync(p.documento);
  const destino = join(p.carpeta, ruta);
  copyFileSync(corpus(archivo), destino);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, proyecto, { escritura: true });
  await proyectoEnArbol(page, proyecto).getByRole("button", { name: new RegExp(`^${archivo.replace(".", "\\.")}`) }).click();
  await expect(editor(page)).toBeVisible();
  await expect(page.locator("[data-motor='xyflow']")).toBeVisible({ timeout: 15_000 });
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible();
  return { ...p, destino };
}

const nodo = (page: Page, texto: string) => page.locator(".svelte-flow__node").filter({ has: page.locator(".nodo__titulo", { hasText: texto }) });
const inspector = (page: Page) => page.locator("[data-region='UI-REG-008']");

test("UI-TEST-045: dos carriles, eventos y compuertas se distinguen por forma y nombre, y mover un carril arrastra a su contenido", async ({ page }) => {
  const p = await abrirProceso(page, `Pedido${randomUUID().slice(0, 4)}`, "pedido.bpmn");
  const antes = readFileSync(p.destino);
  // Carriles: contenedores con cabecera de texto.
  await expect(nodo(page, "Ventas").locator(".nodo")).toHaveAttribute("aria-label", "Ventas");
  await expect(nodo(page, "Almacén").locator(".nodo")).toHaveAttribute("aria-label", "Almacén");
  // Formas por familia, además del nombre.
  await expect(nodo(page, "Pedido recibido").locator(".nodo")).toHaveAttribute("data-forma", "circulo");
  await expect(nodo(page, "¿Hay existencias?").locator(".nodo")).toHaveAttribute("data-forma", "rombo");
  await expect(nodo(page, "Enviado").locator(".nodo")).toHaveAttribute("data-forma", "circulo");
  await expect(nodo(page, "Pedido recibido")).toHaveAttribute("aria-label", "Pedido recibido, Evento de inicio");
  // RF-113b y RF-113c: el nombre del evento va fuera y el del carril, en su banda.
  await expect(nodo(page, "Pedido recibido").locator(".bpmn__rotulo")).toHaveText("Pedido recibido");
  await expect(nodo(page, "Ventas").locator(".bpmn__banda")).toHaveText("Ventas");
  // El inspector anuncia el tipo con texto.
  await nodo(page, "¿Hay existencias?").locator(".nodo__cab").click();
  await expect(inspector(page).getByTestId("tipo-bpmn")).toHaveText("Tipo: Compuerta exclusiva");
  // La vista estructurada (008) anida participantes › carriles › elementos › flujos y anuncia tipo y nombre.
  await page.getByRole("button", { name: "Estructura del diagrama" }).click();
  await expect(page.getByRole("tree", { name: "Estructura del diagrama" }).getByRole("treeitem", { level: 1 }).first()).toHaveAccessibleName(/^Participante Tienda, \d+ elementos/);
  await page.getByRole("button", { name: "Explorador" }).click();

  // Mover el carril con el teclado lleva a sus hijos el mismo desplazamiento.
  const pos = async (texto: string) => (await nodo(page, texto).first().boundingBox())!;
  const carrilAntes = await pos("Ventas");
  const hijoAntes = await pos("Pedido recibido");
  await nodo(page, "Ventas").locator(".nodo__cab").click();
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Shift+ArrowDown");
  await expect(async () => {
    const carril = await pos("Ventas");
    const hijo = await pos("Pedido recibido");
    const dc = carril.y - carrilAntes.y;
    expect(dc).toBeGreaterThan(5);
    expect(Math.abs(hijo.y - hijoAntes.y - dc)).toBeLessThan(1.5);
  }).toPass({ timeout: 10_000 });
  // Mover no cambia la fuente.
  expect(readFileSync(p.destino).equals(antes)).toBe(true);
});

test("UI-TEST-046: una rama sin destino se avisa en Problemas y lleva a su línea sin perder el proceso", async ({ page }) => {
  await abrirProceso(page, `Rama${randomUUID().slice(0, 4)}`, "rama-sin-destino.bpmn");
  const problema = page.locator("li[data-codigo='BPMN-RAMA-SIN-DESTINO']");
  await expect(problema).toBeVisible({ timeout: 15_000 });
  await expect(problema).toContainText("no tiene destino válido");
  await problema.getByRole("button", { name: /Ir al texto del problema BPMN-RAMA-SIN-DESTINO/ }).click();
  await expect(async () => {
    await editor(page).focus();
    const seleccion = await page.evaluate(() => window.getSelection()?.toString() ?? "");
    expect(seleccion).toContain('id="F3"');
  }).toPass({ timeout: 10_000 });
  // El proceso sigue dibujado.
  await expect(nodo(page, "¿Rama?")).toBeVisible();
  await expect(nodo(page, "Tarea")).toBeVisible();
});

test("UI-TEST-047: con un scriptTask y una importación remota el inspector dice «No se ejecuta» y no hay accesos a red", async ({ page }) => {
  const peticiones: string[] = [];
  page.on("request", (r) => peticiones.push(r.url()));
  const p = await abrirProceso(page, `Ejec${randomUUID().slice(0, 4)}`, "ejecutable.bpmn");
  const antes = readFileSync(p.destino);
  await nodo(page, "Calcular").locator(".nodo__cab").click();
  const aviso = inspector(page).locator("[data-estado='no-se-ejecuta']").first();
  await expect(aviso).toBeVisible();
  await expect(aviso).toContainText("No se ejecuta");
  await expect(aviso).toContainText("se conserva como texto y nunca se ejecuta ni se carga");
  await expect(inspector(page).getByTestId("tipo-bpmn")).toHaveText("Tipo: Tarea de script");
  // El resumen del documento incluye también la importación remota.
  const resumen = inspector(page).locator("[data-bloque='ejecutables']");
  await expect(resumen).toContainText("una importación");
  await expect(resumen).toContainText("un script");
  // Una tarea sin contenido ejecutable no lleva la etiqueta.
  await nodo(page, "Fin").first().locator(".nodo__cab").click();
  await expect(inspector(page).locator("[data-estado='no-se-ejecuta']")).toHaveCount(0);
  // Nada salió de la aplicación hacia la dirección remota ni se ejecutó el script.
  expect(peticiones.filter((u) => u.includes("127.0.0.1:9"))).toEqual([]);
  expect(await page.evaluate(() => (globalThis as { marcaEjecutada?: boolean }).marcaEjecutada)).toBeUndefined();
  expect(readFileSync(p.destino).equals(antes)).toBe(true);
});

test("UI-TEST-045 (estructura): el árbol anida participante › carriles › elementos › flujos, se recorre con teclado y se sincroniza con el lienzo", async ({ page }) => {
  await abrirProceso(page, `Arbol${randomUUID().slice(0, 4)}`, "pedido.bpmn");
  await page.getByRole("button", { name: "Estructura del diagrama" }).click();
  const arbol = page.getByRole("tree", { name: "Estructura del diagrama" });
  const raiz = arbol.getByRole("treeitem", { level: 1 });
  await expect(raiz).toHaveCount(1);
  await expect(raiz).toHaveAttribute("aria-expanded", "true");
  const carriles = arbol.getByRole("treeitem", { level: 2 });
  await expect(carriles).toHaveCount(2);
  await expect(carriles.first()).toHaveAccessibleName(/^Carril Ventas, \d+ elementos/);
  await expect(carriles.first()).toHaveAttribute("aria-posinset", "1");
  await expect(carriles.first()).toHaveAttribute("aria-setsize", "2");

  // Solo con teclado: abrir el carril, bajar al primer elemento y abrir sus flujos.
  await carriles.first().focus();
  await page.keyboard.press("ArrowRight");
  await expect(carriles.first()).toHaveAttribute("aria-expanded", "true");
  await page.keyboard.press("ArrowRight");
  const inicio = arbol.getByRole("treeitem", { name: /^Evento de inicio Pedido recibido/ });
  await expect(inicio).toBeFocused();
  await expect(inicio).toHaveAttribute("aria-level", "3");
  await page.keyboard.press("ArrowRight"); // abre los flujos del elemento
  await expect(inicio).toHaveAttribute("aria-expanded", "true");
  await page.keyboard.press("ArrowRight"); // baja al primero
  const flujo = arbol.getByRole("treeitem", { name: /^Flujo de secuencia: Pedido recibido → / });
  await expect(flujo).toBeFocused();
  await expect(flujo).toHaveAttribute("aria-level", "4");
  await page.keyboard.press("ArrowLeft");
  await expect(inicio).toBeFocused();
  await page.keyboard.press("Home");
  await expect(raiz).toBeFocused();
  await page.keyboard.press("End");
  await expect(arbol.getByRole("treeitem").last()).toBeFocused();

  // Árbol → lienzo: Intro selecciona el elemento y el lienzo lo marca.
  await inicio.focus();
  await page.keyboard.press("Enter");
  await expect(inicio).toHaveAttribute("aria-selected", "true");
  await expect(nodo(page, "Pedido recibido")).toHaveClass(/selected/);
  // Lienzo → árbol: seleccionar otro elemento abre su carril y lo marca en el árbol.
  await nodo(page, "Enviado").locator(".nodo__cab").click();
  const enviado = arbol.getByRole("treeitem", { name: /^Evento de fin Enviado/ });
  await expect(enviado).toHaveAttribute("aria-selected", "true");
  await expect(inicio).toHaveAttribute("aria-selected", "false");
});
