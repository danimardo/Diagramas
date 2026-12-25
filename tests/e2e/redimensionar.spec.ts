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

test("CA-116: en Mermaid no hay asas y «Redimensionar» aparece deshabilitado con su motivo", async ({ page }) => {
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
});
