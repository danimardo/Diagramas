// 010 · RF-116 y CA-116: redimensionar en el lienzo con asas y con teclado.
// El tamaño se guarda en el complemento, como las posiciones; la fuente no cambia.
import { expect, test, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { cpSync, existsSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

async function abrirLienzo(page: Page, nombre: string, escritura = true) {
  const p = copiaProyecto(nombre);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, escritura ? { escritura: true } : { lectura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
  return p;
}

const nodo = (page: Page, texto: string) => page.locator(".svelte-flow__node").filter({ hasText: texto }).first();
const asas = (page: Page) => page.locator(".svelte-flow__resize-control.handle");
// Tamaño en unidades de la escena: no depende del zoom.
const tamano = (page: Page, tabla: string) => nodo(page, tabla).evaluate((n) => ({ ancho: parseFloat((n as HTMLElement).style.width), alto: parseFloat((n as HTMLElement).style.height) }));

type Complemento = { estilos?: Record<string, { ancho?: number; alto?: number }> };
function guardado(documento: string) {
  const ruta = `${documento}.diagramas.json`;
  if (!existsSync(ruta)) return undefined;
  return (JSON.parse(readFileSync(ruta, "utf8")) as Complemento).estilos?.["tabla:public.clientes"];
}

async function elegir(page: Page, tabla: string) {
  await nodo(page, tabla).click({ position: { x: 12, y: 12 } });
}

test("RF-116: arrastrar un asa redimensiona, se guarda como las posiciones, se deshace, se rehace y persiste", async ({ page }) => {
  const p = await abrirLienzo(page, "Asas");
  const fuente = readFileSync(p.documento);
  const antes = await tamano(page, "clientes");
  await expect(asas(page)).toHaveCount(0);
  await elegir(page, "clientes");
  await expect(asas(page)).toHaveCount(4);
  const asa = (await page.locator(".svelte-flow__resize-control.handle.bottom.right").boundingBox())!;
  await page.mouse.move(asa.x + asa.width / 2, asa.y + asa.height / 2);
  await page.mouse.down();
  await page.mouse.move(asa.x + 90, asa.y + 60, { steps: 6 });
  await page.mouse.up();
  await expect.poll(() => guardado(p.documento)?.ancho ?? 0).toBeGreaterThan(antes.ancho);
  const despues = await tamano(page, "clientes");
  expect(despues.alto).toBeGreaterThan(antes.alto);
  expect(guardado(p.documento)).toMatchObject(despues);

  await page.keyboard.press("Control+z");
  await expect.poll(() => tamano(page, "clientes")).toEqual(antes);
  await page.keyboard.press("Control+y");
  await expect.poll(() => tamano(page, "clientes")).toEqual(despues);

  await page.reload();
  await expect.poll(() => tamano(page, "clientes"), { timeout: 20_000 }).toEqual(despues);
  expect(readFileSync(p.documento).equals(fuente)).toBe(true);
});

test("RF-116: Alt+flechas redimensiona con el teclado y un elemento fijado no cambia", async ({ page }) => {
  const p = await abrirLienzo(page, "Teclado");
  const antes = await tamano(page, "clientes");
  await elegir(page, "clientes");
  await page.keyboard.press("Alt+Shift+ArrowRight");
  await page.keyboard.press("Alt+ArrowDown");
  const esperado = { ancho: antes.ancho + 80, alto: antes.alto + 8 };
  await expect.poll(() => tamano(page, "clientes")).toEqual(esperado);
  await expect.poll(() => guardado(p.documento)).toMatchObject(esperado);
  await page.keyboard.press("Alt+Shift+ArrowLeft");
  await expect.poll(() => tamano(page, "clientes")).toEqual({ ancho: antes.ancho, alto: esperado.alto });

  await page.getByRole("button", { name: "Fijar" }).click();
  await expect(nodo(page, "clientes").locator("[data-fijado]")).toHaveCount(1);
  await expect(asas(page)).toHaveCount(0);
  await elegir(page, "clientes");
  await page.keyboard.press("Alt+Shift+ArrowRight");
  // Una tabla libre sí cambia: cuando ha llegado, la fijada ya habría cambiado.
  await elegir(page, "pedidos");
  const libre = await tamano(page, "pedidos");
  await page.keyboard.press("Alt+ArrowRight");
  await expect.poll(async () => (await tamano(page, "pedidos")).ancho).toBe(libre.ancho + 8);
  expect((await tamano(page, "clientes")).ancho).toBe(antes.ancho);
});

test("RF-116: un proyecto de solo lectura no ofrece asas ni cambia con el teclado", async ({ page }) => {
  const p = await abrirLienzo(page, "SoloLecturaTam", false);
  const antes = await tamano(page, "clientes");
  await elegir(page, "clientes");
  await expect(nodo(page, "clientes")).toHaveClass(/selected/);
  await expect(asas(page)).toHaveCount(0);
  await page.keyboard.press("Alt+Shift+ArrowRight");
  await page.waitForTimeout(500);
  expect(await tamano(page, "clientes")).toEqual(antes);
  expect(guardado(p.documento)?.ancho).toBeUndefined();
});

test("RF-116: un evento de BPMN conserva la proporción con las asas y con el teclado", async ({ page }) => {
  const p = copiaProyecto("BpmnTam");
  const manifest = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(manifest, "utf8"));
  rmSync(p.documento);
  m.vistas = [];
  m.documentos = [{ id: randomUUID(), ruta: "modelos/pedido.bpmn", tipo: "bpmn", vinculado: false }];
  cpSync(join(__dirname, "..", "corpus", "bpmn", "pedido.bpmn"), join(p.carpeta, "modelos", "pedido.bpmn"));
  writeFileSync(manifest, JSON.stringify(m, null, 2));
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "BpmnTam", { escritura: true });
  await proyectoEnArbol(page, "BpmnTam").getByRole("button", { name: /^pedido\.bpmn/ }).click();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
  const evento = page.locator('.svelte-flow__node[data-id="nodo:Inicio"]');
  const medida = () => evento.evaluate((n) => ({ ancho: parseFloat((n as HTMLElement).style.width), alto: parseFloat((n as HTMLElement).style.height) }));
  await evento.click();
  await expect(evento).toHaveClass(/selected/);
  await page.keyboard.press("Alt+Shift+ArrowRight");
  await expect.poll(medida).toEqual({ ancho: 116, alto: 116 });
  await page.keyboard.press("Alt+ArrowUp");
  await expect.poll(medida).toEqual({ ancho: 108, alto: 108 });
  // El dibujo del símbolo no tapa ninguna asa, sea cual sea el zoom.
  const tapadas = () => asas(page).evaluateAll((l) => l.filter((a) => {
    const c = a.getBoundingClientRect();
    return document.elementFromPoint(c.x + c.width / 2, c.y + c.height / 2) !== a;
  }).length);
  await expect(asas(page)).toHaveCount(4);
  expect(await tapadas()).toBe(0);
  // Arrastrar solo el lado derecho también cambia el alto.
  const asa = (await page.locator(".svelte-flow__resize-control.handle.bottom.right").boundingBox())!;
  await page.mouse.move(asa.x + asa.width / 2, asa.y + asa.height / 2);
  await page.mouse.down();
  await page.mouse.move(asa.x + 70, asa.y + 10, { steps: 6 });
  await page.mouse.up();
  await expect.poll(async () => (await medida()).ancho).toBeGreaterThan(108);
  const fin = await medida();
  expect(Math.abs(fin.ancho - fin.alto)).toBeLessThan(1);
});

async function abrirSecuencia(page: Page, nombre: string, escritura: boolean) {
  const p = copiaProyecto(nombre);
  const manifest = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(manifest, "utf8"));
  rmSync(p.documento);
  m.vistas = [];
  m.documentos = [{ id: randomUUID(), ruta: "modelos/pedido.mmd", tipo: "mermaid", vinculado: false }];
  const documento = join(p.carpeta, "modelos", "pedido.mmd");
  writeFileSync(documento, "sequenceDiagram\n  participant A\n  participant B\n  A->>B: pedir\n");
  writeFileSync(manifest, JSON.stringify(m, null, 2));
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, escritura ? { escritura: true } : { lectura: true });
  await proyectoEnArbol(page, nombre).getByRole("button", { name: /^pedido\.mmd/ }).click();
  const lienzo = page.locator("[data-motor='konva'][data-listo='1']");
  await expect(lienzo).toBeVisible({ timeout: 20_000 });
  return { documento, lienzo };
}

type Ajustes = { posiciones?: Record<string, { x: number }>; estilos?: Record<string, { ancho?: number }> };
function ajustes(documento: string): { a: { x?: number; ancho?: number }; b: { x?: number; ancho?: number } } {
  const ruta = `${documento}.diagramas.json`;
  const c: Ajustes = existsSync(ruta) ? (JSON.parse(readFileSync(ruta, "utf8")) as Ajustes) : {};
  const de = (id: string) => ({ x: c.posiciones?.[id]?.x, ancho: c.estilos?.[id]?.ancho });
  return { a: de("participante:A"), b: de("participante:B") };
}

// La secuencia se abre entera y centrada (005 RF-135): con esta, a zoom 1; el origen lo publica el motor.
async function punto(lienzo: ReturnType<Page["locator"]>, x: number, y: number) {
  const caja = (await lienzo.boundingBox())!;
  const [vx, vy, zoom] = (await lienzo.getAttribute("data-vista"))!.split(",").map(Number) as [number, number, number];
  return { x: caja.x + vx + x * zoom, y: caja.y + vy + y * zoom };
}

async function arrastrar(page: Page, desde: { x: number; y: number }, dx: number) {
  await page.mouse.move(desde.x, desde.y);
  await page.mouse.down();
  await page.mouse.move(desde.x + dx, desde.y + 30, { steps: 8 });
  await page.mouse.up();
}

test("T022: en una secuencia se separan y ensanchan participantes con arrastre y teclado, sin tocar la fuente", async ({ page }) => {
  const { documento, lienzo } = await abrirSecuencia(page, "SecTam", true);
  const fuente = readFileSync(documento);
  // Centros de Go: A en 115 y B en 285; cabeceras de 130 de ancho desde y = 16.
  const enB = await punto(lienzo, 285, 34);
  await arrastrar(page, enB, 100);
  await expect.poll(() => ajustes(documento).b.x).toBe(320);
  expect(ajustes(documento).a.x).toBeUndefined();

  await page.keyboard.press("Control+z");
  await expect.poll(() => ajustes(documento).b.x).toBeUndefined();

  await page.mouse.click(enB.x, enB.y);
  await expect(lienzo).toBeFocused();
  await page.keyboard.press("Shift+ArrowRight");
  await expect.poll(() => ajustes(documento).b.x).toBe(300);
  await page.keyboard.press("Alt+Shift+ArrowRight");
  await expect.poll(() => ajustes(documento).b).toEqual({ x: 260, ancho: 210 });
  // El asa del borde derecho (260 + 210) ensancha sin mover el centro (365).
  // Con el lienzo a media anchura (RF-150), se encuadra para tener el asa a la vista.
  await page.getByRole("button", { name: "Ajustar a la ventana" }).click();
  const asa = await punto(lienzo, 470, 34);
  await arrastrar(page, asa, (await punto(lienzo, 490, 34)).x - asa.x);
  // Con zoom no entero, el arrastre en píxeles deja décimas.
  await expect.poll(() => { const b = ajustes(documento).b; return { x: Math.round(b.x!), ancho: Math.round(b.ancho!) }; }).toEqual({ x: 240, ancho: 250 });
  expect(readFileSync(documento).equals(fuente)).toBe(true);
});

test("T022: en solo lectura no se separan ni ensanchan participantes", async ({ page }) => {
  const { documento, lienzo } = await abrirSecuencia(page, "SecSoloLectura", false);
  const enB = await punto(lienzo, 285, 34);
  await arrastrar(page, enB, 100);
  await page.mouse.click(enB.x, enB.y);
  await page.keyboard.press("Shift+ArrowRight");
  await page.keyboard.press("Alt+Shift+ArrowRight");
  await page.waitForTimeout(500);
  expect(existsSync(`${documento}.diagramas.json`)).toBe(false);
});

test("T023: con BPMN DI, mover y redimensionar escriben en el archivo tras confirmar, sin dañar lo demás, y se deshacen", async ({ page }) => {
  const p = copiaProyecto("BpmnDI");
  const manifest = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(manifest, "utf8"));
  rmSync(p.documento);
  m.vistas = [];
  m.documentos = [{ id: randomUUID(), ruta: "modelos/di.bpmn", tipo: "bpmn", vinculado: false }];
  const documento = join(p.carpeta, "modelos", "di.bpmn");
  cpSync(join(__dirname, "..", "corpus", "bpmn", "di.bpmn"), documento);
  writeFileSync(manifest, JSON.stringify(m, null, 2));
  const original = readFileSync(documento, "utf8");
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "BpmnDI", { escritura: true });
  await proyectoEnArbol(page, "BpmnDI").getByRole("button", { name: /^di\.bpmn/ }).click();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
  const tarea = page.locator('.svelte-flow__node[data-id="nodo:Tarea"]');
  const posicion = () => tarea.evaluate((n) => (n as HTMLElement).style.transform);
  const antes = await posicion();
  const dialogo = page.getByRole("dialog", { name: "Escribir la geometría en el archivo" });
  const guardar = async () => {
    await page.keyboard.press("Control+s");
  };

  // Cancelar: nada cambia y el nodo vuelve a su sitio.
  await tarea.click();
  await page.keyboard.press("Shift+ArrowDown");
  await expect(dialogo).toBeVisible();
  await expect(dialogo).toContainText('y="80"');
  await expect(dialogo).toContainText('y="160"');
  await dialogo.getByRole("button", { name: "Cancelar" }).click();
  await expect(dialogo).toBeHidden();
  await expect.poll(posicion).toBe(antes);

  await tarea.click();
  await page.keyboard.press("Shift+ArrowDown");
  await dialogo.getByRole("button", { name: /^Aplicar/ }).click();
  await expect(dialogo).toBeHidden();
  await expect.poll(posicion).not.toBe(antes);
  await guardar();
  const movido = original.replace('x="240" y="80" width="100"', 'x="240" y="160" width="100"').replace('<di:waypoint x="240" y="120" />', '<di:waypoint x="240" y="200" />').replace('<di:waypoint x="340" y="120" />', '<di:waypoint x="340" y="200" />');
  await expect.poll(() => readFileSync(documento, "utf8")).toBe(movido);

  // La segunda vez no pregunta.
  await tarea.click();
  await page.keyboard.press("Alt+Shift+ArrowRight");
  await expect.poll(() => tarea.evaluate((n) => parseFloat((n as HTMLElement).style.width))).toBe(180);
  await expect(dialogo).toBeHidden();
  await guardar();
  await expect.poll(() => readFileSync(documento, "utf8")).toContain('x="240" y="160" width="180"');
  expect(existsSync(`${documento}.diagramas.json`)).toBe(false);

  await tarea.click();
  await page.keyboard.press("Control+z");
  await expect.poll(() => tarea.evaluate((n) => parseFloat((n as HTMLElement).style.width))).toBe(100);
  await page.keyboard.press("Control+z");
  await expect.poll(posicion).toBe(antes);
  await guardar();
  await expect.poll(() => readFileSync(documento, "utf8")).toBe(original);
});

test("RF-116 y CA-116: en Mermaid se mueve con arrastre y flechas, sin tocar la fuente, y no se redimensiona", async ({ page }) => {
  const p = copiaProyecto("MermaidTam");
  const manifest = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(manifest, "utf8"));
  rmSync(p.documento);
  m.vistas = [];
  m.documentos = [{ id: randomUUID(), ruta: "modelos/flujo.mmd", tipo: "mermaid", vinculado: false }];
  writeFileSync(join(p.carpeta, "modelos", "flujo.mmd"), "flowchart TD\n  A[Uno] --> B[Dos]\n");
  writeFileSync(manifest, JSON.stringify(m, null, 2));
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "MermaidTam", { escritura: true });
  await proyectoEnArbol(page, "MermaidTam").getByRole("button", { name: /^flujo\.mmd/ }).click();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
  await nodo(page, "Uno").click();
  await expect(nodo(page, "Uno")).toHaveClass(/selected/);
  await expect(asas(page)).toHaveCount(0);
  const fila = page.locator("[data-seccion='edicion'] [data-operacion='redimensionar']");
  await expect(fila.getByRole("button")).toBeDisabled();
  await expect(fila).toContainText(/Mermaid calcula la distribución/);
  // Mover sí: la posición va al complemento y la fuente no cambia.
  await expect(page.locator("[data-seccion='edicion'] [data-operacion='mover'] button")).toBeEnabled();
  const documento = join(p.carpeta, "modelos", "flujo.mmd");
  const fuente = readFileSync(documento);
  const posiciones = () => {
    const ruta = `${documento}.diagramas.json`;
    if (!existsSync(ruta)) return "";
    return JSON.stringify((JSON.parse(readFileSync(ruta, "utf8")) as { posiciones?: object }).posiciones ?? "");
  };
  const uno = nodo(page, "Uno");
  const posicion = () => uno.evaluate((n) => (n as HTMLElement).style.transform);
  const inicial = await posicion();
  const caja = (await uno.boundingBox())!;
  await page.mouse.move(caja.x + caja.width / 2, caja.y + caja.height / 2);
  await page.mouse.down();
  await page.mouse.move(caja.x + caja.width / 2 + 90, caja.y + caja.height / 2 + 40, { steps: 6 });
  await page.mouse.up();
  await expect.poll(posiciones).not.toBe("");
  await expect.poll(posicion).not.toBe(inicial);
  const arrastrado = await posicion();
  const escrito = posiciones();
  await page.keyboard.press("Shift+ArrowRight");
  await expect.poll(posicion).not.toBe(arrastrado);
  await expect.poll(posiciones).not.toBe(escrito);
  expect(readFileSync(documento).equals(fuente)).toBe(true);
});
