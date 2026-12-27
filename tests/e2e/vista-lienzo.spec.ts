// 005 · UI-TEST-096 a 098 (RF-135 a RF-137) contra la server build con el Go
// real: apertura entera y centrada, vista repuesta, mano y «Ajustar a la
// ventana» en los dos motores. La prueba nativa en ventana Wails no es esta.
import { expect, test, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { existsSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol } from "./proyectos/ayuda";

/** Última vista de lienzo que la aplicación ha terminado de guardar en la sesión. */
let guardada: { x: number; y: number; zoom: number } | undefined;

test.beforeEach(async ({ page }) => {
  guardada = undefined;
  page.on("requestfinished", (r) => {
    const pestanas = (r.postDataJSON() as { args?: { args?: { pestanas?: { activa?: boolean; vista: string }[] }[] } } | null)?.args?.args?.[0]?.pestanas;
    const activa = pestanas?.find((p) => p.activa);
    if (activa) guardada = (JSON.parse(activa.vista) as { lienzo?: typeof guardada }).lienzo;
  });
  await page.setViewportSize({ width: 1600, height: 900 });
  await abrir(page);
});
test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

/** Modelo sintético determinista: tablas con varias columnas encadenadas. */
function modelo(tablas: number): string {
  const n = (i: number) => `tabla_${String(i).padStart(4, "0")}`;
  const l: string[] = [];
  for (let i = 0; i < tablas; i++) {
    const columnas = Array.from({ length: 3 + (i % 9) }, (_, c) => `  dato_${c} text`).join("\n");
    l.push(`Table ${n(i)} {\n  id integer [pk]\n  previa integer\n${columnas}\n}`);
  }
  for (let i = 1; i < tablas; i++) l.push(`Ref: ${n(i)}.previa > ${n(i - 1)}.id`);
  return l.join("\n") + "\n";
}

async function abrirModelo(page: Page, nombre: string, fuente?: string) {
  const p = copiaProyecto(nombre);
  if (fuente) writeFileSync(p.documento, fuente);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(page.locator("[data-motor='xyflow']")).toBeVisible({ timeout: 60_000 });
  // Un modelo grande encuadrado entero no monta nodos: los dibuja la panorámica (017).
  await expect(page.locator(".svelte-flow__node, [data-panoramica]").first()).toBeAttached({ timeout: 60_000 });
  return p;
}

const lienzo = (page: Page) => page.locator(".svelte-flow");
const transformacion = (page: Page) => page.locator(".svelte-flow__viewport").evaluate((e) => (e as HTMLElement).style.transform);

/** Cuántos nodos se ven, cuántos caben enteros y cuánto se aparta el conjunto del centro. */
function medir(page: Page) {
  return page.evaluate(() => {
    // Sin lienzo todavía (montándose), nada se ve: quien sondea vuelve a mirar.
    const c = document.querySelector(".svelte-flow")?.getBoundingClientRect();
    if (!c) return { nodos: 0, visibles: 0, enteros: 0, desvio: Number.POSITIVE_INFINITY, margen: Number.NEGATIVE_INFINITY, alto: 0 };
    const ns = [...document.querySelectorAll(".svelte-flow__node")].map((n) => n.getBoundingClientRect());
    const dentro = (r: DOMRect) => r.left >= c.left - 1 && r.right <= c.right + 1 && r.top >= c.top - 1 && r.bottom <= c.bottom + 1;
    const x = (Math.min(...ns.map((r) => r.left)) + Math.max(...ns.map((r) => r.right))) / 2;
    const y = (Math.min(...ns.map((r) => r.top)) + Math.max(...ns.map((r) => r.bottom))) / 2;
    return {
      nodos: ns.length,
      visibles: ns.filter((r) => r.right > c.left && r.left < c.right && r.bottom > c.top && r.top < c.bottom).length,
      enteros: ns.filter(dentro).length,
      desvio: Math.max(Math.abs(x - (c.left + c.right) / 2), Math.abs(y - (c.top + c.bottom) / 2)),
      margen: Math.min(Math.min(...ns.map((r) => r.left)) - c.left, c.right - Math.max(...ns.map((r) => r.right)), Math.min(...ns.map((r) => r.top)) - c.top, c.bottom - Math.max(...ns.map((r) => r.bottom))),
      alto: c.height,
    };
  });
}

async function enteroYCentrado(page: Page, nodos: number) {
  await expect.poll(async () => (await medir(page)).enteros, { timeout: 15_000 }).toBe(nodos);
  // Se sondea: «Ajustar» tiene una animación breve.
  await expect.poll(async () => (await medir(page)).desvio).toBeLessThan(4);
}

/** Arrastra con un botón desde un punto relativo al lienzo. */
async function arrastrar(page: Page, desde: { x: number; y: number }, dx: number, dy: number, boton: "left" | "middle" | "right" = "left") {
  await page.mouse.move(desde.x, desde.y);
  await page.mouse.down({ button: boton });
  await page.mouse.move(desde.x + dx / 2, desde.y + dy / 2, { steps: 4 });
  await page.mouse.move(desde.x + dx, desde.y + dy, { steps: 4 });
  await page.mouse.up({ button: boton });
}

async function esquina(page: Page) {
  const c = (await lienzo(page).boundingBox())!;
  return { x: c.x + 6, y: c.y + 6, ancho: c.width, alto: c.height };
}

/** Saca el contenido de la vista con el botón central. */
async function alejar(page: Page) {
  for (let i = 0; i < 3; i++) {
    const c = await esquina(page);
    await arrastrar(page, c, c.ancho * 0.8, c.alto * 0.8, "middle");
  }
}

/** La sesión se guarda con retardo: hasta que no lo está la vista actual, recargar repondría una anterior. */
async function vistaGuardada(page: Page, actual: () => Promise<number[]>) {
  await expect
    .poll(async () => {
      const [x, y, zoom] = await actual();
      return guardada !== undefined && Math.abs(guardada.x - x!) < 0.5 && Math.abs(guardada.y - y!) < 0.5 && Math.abs(guardada.zoom - zoom!) <= zoom! * 0.001;
    }, { timeout: 15_000 })
    .toBe(true);
}

async function recargar(page: Page) {
  await vistaGuardada(page, async () => /translate\(([-\d.]+)px, ([-\d.]+)px\) scale\(([\d.]+)\)/.exec(await transformacion(page))!.slice(1).map(Number));
  await page.reload();
  await expect(page.locator(".svelte-flow__node").first()).toBeAttached({ timeout: 30_000 });
}

const fit = (page: Page) => page.getByRole("button", { name: "Ajustar a la ventana" });
const mano = (page: Page) => page.getByRole("button", { name: "Mano" });
const nodo = (page: Page, texto: string) => page.locator(".svelte-flow__node").filter({ hasText: texto }).first();
const posicion = (page: Page, texto: string) => nodo(page, texto).evaluate((n) => (n as HTMLElement).style.transform);

test("UI-TEST-096: un modelo de 54 tablas se abre entero y centrado, y una vista que no muestra nada se centra al reponerla", async ({ page }) => {
  const p = await abrirModelo(page, "Vista54", modelo(54));
  const fuente = readFileSync(p.documento);
  await enteroYCentrado(page, 54);
  await alejar(page);
  await expect.poll(async () => (await medir(page)).visibles).toBe(0);
  await recargar(page);
  await enteroYCentrado(page, 54);
  expect(readFileSync(p.documento).equals(fuente)).toBe(true);
  expect(existsSync(`${p.documento}.diagramas.json`)).toBe(false);
});

/** Saca tablas hasta dejar a la vista como mucho `tope`: el modelo se abre en filas de 9, así que primero sale por abajo y la última fila, por la derecha. */
async function dejarVisibles(page: Page, tope: number) {
  const c = await esquina(page);
  let visibles = (await medir(page)).visibles;
  for (let i = 0; i < 200 && visibles > tope; i++) {
    // Cada paso es menor que una fila o una columna: nunca salen dos a la vez.
    const [dx, dy] = visibles > 9 ? [0, c.alto * (visibles > 18 ? 0.08 : 0.04)] : [c.ancho * 0.04, 0];
    await arrastrar(page, c, dx, dy, "middle");
    visibles = (await medir(page)).visibles;
  }
  return visibles;
}

test("UI-TEST-096: una vista que deja ver el 10 % o más se conserva al reponerla", async ({ page }) => {
  test.slow(); // decenas de arrastres reales, uno a uno
  await abrirModelo(page, "VistaParcial", modelo(54));
  await enteroYCentrado(page, 54);
  // El 10 % de 54 tablas son 5,4: con 6 o más la vista no cambia.
  expect(await dejarVisibles(page, 9)).toBeGreaterThanOrEqual(6);
  const antes = await transformacion(page);
  await recargar(page);
  await page.waitForTimeout(800);
  expect(await transformacion(page)).toBe(antes);
});

test("UI-TEST-096: una vista que deja ver menos del 10 % se centra al reponerla", async ({ page }) => {
  test.slow(); // decenas de arrastres reales, uno a uno
  await abrirModelo(page, "VistaCasiNada", modelo(54));
  await enteroYCentrado(page, 54);
  const quedan = await dejarVisibles(page, 5);
  expect(quedan).toBeGreaterThan(0);
  await recargar(page);
  await enteroYCentrado(page, 54);
});

test("UI-TEST-096: el diagrama encuadrado sigue entero, centrado y con margen si cambia el tamaño del lienzo", async ({ page }) => {
  await abrirModelo(page, "Redimensionado", modelo(54));
  await enteroYCentrado(page, 54);
  const margen = async () => (await medir(page)).margen;
  // Lo mismo que puede hacer una fila o un panel que llegan tarde: el lienzo encoge o crece.
  for (const alto of [760, 1000]) {
    const antes = (await medir(page)).alto;
    await page.setViewportSize({ width: 1600, height: alto });
    await expect.poll(async () => (await medir(page)).alto).not.toBe(antes);
    await enteroYCentrado(page, 54);
    await expect.poll(margen).toBeGreaterThanOrEqual(4);
  }
  // «Ajustar» deja el mismo margen que la apertura.
  await alejar(page);
  await fit(page).click();
  await enteroYCentrado(page, 54);
  await expect.poll(margen).toBeGreaterThanOrEqual(4);
  // Movida a mano, la vista es de la persona: el cambio de tamaño no la toca.
  await arrastrar(page, await esquina(page), 120, 0, "middle");
  const movida = await transformacion(page);
  await page.setViewportSize({ width: 1600, height: 760 });
  await page.waitForTimeout(800); // no hay nada que esperar: se comprueba que no cambia
  expect(await transformacion(page)).toBe(movida);
});

test("UI-TEST-096: por encima del límite de carga por zonas también se abre entero", async ({ page }) => {
  test.setTimeout(120_000);
  await abrirModelo(page, "VistaGrande", modelo(1001));
  await expect(page.locator("[data-panoramica='1']")).toBeVisible({ timeout: 30_000 });
  const escala = async () => Number(/scale\(([\d.]+)\)/.exec(await transformacion(page))![1]);
  await expect.poll(escala).toBeLessThan(0.25);
  // La primera apertura es ya el encuadre completo: «Ajustar» no cambia nada.
  const abierta = await transformacion(page);
  await alejar(page);
  await expect.poll(() => transformacion(page)).not.toBe(abierta);
  await fit(page).click();
  await expect.poll(() => transformacion(page)).toBe(abierta);
  // Con el lienzo más bajo sigue entero: se vuelve a encuadrar solo y «Ajustar» no cambia nada.
  await page.setViewportSize({ width: 1600, height: 760 });
  await expect.poll(() => transformacion(page)).not.toBe(abierta);
  const reducida = await transformacion(page);
  await alejar(page);
  await expect.poll(() => transformacion(page)).not.toBe(reducida);
  await fit(page).click();
  await expect.poll(() => transformacion(page)).toBe(reducida);
});

/**
 * Pulsa «Ajustar» y actúa como la persona: en el primer cuadro de su animación
 * o, con «rueda antes», cuando el encuadre está pedido y todavía no aplicado.
 * Devuelve si llegó a actuar.
 */
function actuarDuranteElAjuste(page: Page, accion: "minimapa" | "rueda" | "rueda antes") {
  return fit(page).evaluate(
    (boton, accion) =>
      new Promise<boolean>((resolver) => {
        const vista = document.querySelector<HTMLElement>(".svelte-flow__viewport")!;
        const actuar = () => {
          if (accion === "minimapa") document.querySelector("[data-testid='minimapa']")!.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowRight", shiftKey: true, bubbles: true }));
          else document.querySelector(".svelte-flow__pane")!.dispatchEvent(new WheelEvent("wheel", { deltaY: -200, clientX: 500, clientY: 300, bubbles: true, cancelable: true }));
          resolver(true);
        };
        setTimeout(() => resolver(false), 5_000);
        if (accion === "rueda antes") {
          (boton as HTMLButtonElement).click();
          // Tras los efectos de Svelte (microtareas) y antes del cuadro siguiente.
          void Promise.resolve().then(() => {}).then(actuar);
          return;
        }
        const obs = new MutationObserver(() => {
          obs.disconnect();
          actuar();
        });
        obs.observe(vista, { attributes: true, attributeFilter: ["style"] });
        (boton as HTMLButtonElement).click();
      }),
    accion,
  );
}

test("UI-TEST-098: moverse mientras «Ajustar» se anima cancela el ajuste, que no vuelve a imponerse", async ({ page }) => {
  await abrirModelo(page, "AjusteInterrumpido", modelo(54));
  await enteroYCentrado(page, 54);
  const ajustada = await transformacion(page);
  const minimapa = page.getByRole("button", { name: "Minimapa" });
  if ((await minimapa.getAttribute("aria-pressed")) !== "true") await minimapa.click();
  await expect(page.getByTestId("minimapa")).toBeVisible();
  // El minimapa puede cambiar lo que se ve: se parte de una vista alejada.
  for (const accion of ["minimapa", "rueda", "rueda antes"] as const) {
    await alejar(page);
    await expect.poll(async () => (await medir(page)).visibles).toBe(0);
    expect(await actuarDuranteElAjuste(page, accion)).toBe(true);
    await page.waitForTimeout(800); // no hay nada que esperar: se comprueba que el ajuste no vuelve
    const despues = await transformacion(page);
    expect(despues, accion).not.toBe(ajustada);
    // La vista es ya de la persona: el cambio de tamaño del lienzo tampoco la encuadra.
    await page.setViewportSize({ width: 1600, height: 760 });
    await page.waitForTimeout(800);
    expect(await transformacion(page), accion).toBe(despues);
    await page.setViewportSize({ width: 1600, height: 900 });
  }
});

test("UI-TEST-097: la mano inteligente desplaza por el fondo y deja seleccionar y mover; apagada y con Espacio, lo de siempre", async ({ page }) => {
  const p = await abrirModelo(page, "Mano");
  const fuente = readFileSync(p.documento);
  // Activada de inicio, con marca además del color.
  await expect(mano(page)).toHaveAttribute("aria-pressed", "true");
  await expect(mano(page)).toContainText("✓");

  const centro = async () => {
    const b = (await nodo(page, "clientes").boundingBox())!;
    return { x: b.x + b.width / 2, y: b.y + b.height / 2 };
  };
  const seleccion = page.locator(".svelte-flow__node.selected");
  const recuadro = async (mayusculas: boolean) => {
    const b = (await nodo(page, "clientes").boundingBox())!;
    if (mayusculas) await page.keyboard.down("Shift");
    await page.mouse.move(b.x - 12, b.y - 12);
    await page.mouse.down();
    await page.mouse.move(b.x + b.width + 12, b.y + b.height + 12, { steps: 6 });
    await page.mouse.up();
    if (mayusculas) await page.keyboard.up("Shift");
  };

  // Un clic selecciona; arrastrar el fondo desplaza y no pierde la selección.
  await nodo(page, "clientes").click();
  await expect(seleccion).toHaveCount(1);
  let vista = await transformacion(page);
  let tabla = await posicion(page, "clientes");
  await arrastrar(page, await esquina(page), 60, 20);
  await expect.poll(() => transformacion(page)).not.toBe(vista);
  expect(await posicion(page, "clientes")).toBe(tabla);
  await expect(seleccion).toHaveCount(1);
  // Arrastrar la tabla la mueve.
  await arrastrar(page, await centro(), 40, 20);
  await expect.poll(() => posicion(page, "clientes")).not.toBe(tabla);
  // Mayús + arrastrar en el fondo selecciona con recuadro, sin desplazar.
  await page.mouse.click((await esquina(page)).x, (await esquina(page)).y);
  await expect(seleccion).toHaveCount(0);
  // Sin selección se cierra el inspector y cambia el tamaño: se encuadra con el lienzo ya quieto.
  const ajustar = async () => {
    await page.waitForTimeout(500);
    await fit(page).click();
    await page.waitForTimeout(800);
  };
  await ajustar();
  await recuadro(true);
  await expect(nodo(page, "clientes")).toHaveClass(/selected/);
  // Los botones central y derecho siguen desplazando.
  for (const boton of ["middle", "right"] as const) {
    vista = await transformacion(page);
    await arrastrar(page, await esquina(page), 30, 0, boton);
    await expect.poll(() => transformacion(page)).not.toBe(vista);
  }

  // Apagada: arrastrar el fondo selecciona con recuadro y no desplaza.
  await mano(page).focus();
  await page.keyboard.press("Enter");
  await expect(mano(page)).toHaveAttribute("aria-pressed", "false");
  await page.mouse.click((await esquina(page)).x, (await esquina(page)).y);
  await expect(seleccion).toHaveCount(0);
  await ajustar();
  await recuadro(false);
  await expect(nodo(page, "clientes")).toHaveClass(/selected/);
  await page.mouse.click((await esquina(page)).x, (await esquina(page)).y);
  await expect(seleccion).toHaveCount(0);

  // Escribir en el editor: el espacio se inserta y no activa la mano.
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type("//a");
  await page.keyboard.down("Space");
  await expect(page.locator("[data-mano='1']")).toHaveCount(0);
  await page.keyboard.up("Space");
  await page.keyboard.type("b");
  // Queda como comentario: el documento sigue siendo válido y el lienzo, editable.
  await expect(editor(page)).toContainText("//a b");

  // Con el foco que venía del editor, pulsar el lienzo y mantener Espacio desplaza.
  await editor(page).click();
  const c = await esquina(page);
  await page.mouse.click(c.x, c.y);
  const texto = await editor(page).textContent();
  await page.keyboard.down("Space");
  await expect(page.locator("[data-mano='1']")).toHaveCount(1);
  vista = await transformacion(page);
  const antes = await posicion(page, "clientes");
  await arrastrar(page, await centro(), 40, 30);
  await expect.poll(() => transformacion(page)).not.toBe(vista);
  expect(await posicion(page, "clientes")).toBe(antes);
  await expect(page.locator(".svelte-flow__node.selected")).toHaveCount(0);
  await page.keyboard.up("Space");
  await expect(page.locator("[data-mano='1']")).toHaveCount(0);
  expect(await editor(page).textContent()).toBe(texto);

  // Sin mano ni Espacio, arrastrar una tabla la mueve como antes.
  vista = await transformacion(page);
  await arrastrar(page, await centro(), 50, 20);
  await expect.poll(() => posicion(page, "clientes")).not.toBe(antes);
  // La vista no acompaña al gesto (cerca del borde, @xyflow puede ajustarla menos de un píxel).
  const desplazamiento = async () => /translate\(([-\d.]+)px/.exec(await transformacion(page))![1];
  expect(await desplazamiento()).toBe(/translate\(([-\d.]+)px/.exec(vista)![1]);
  expect(readFileSync(p.documento).equals(fuente)).toBe(true);
});

test("UI-TEST-097: Espacio no activa la mano sobre un botón enfocado con el teclado", async ({ page }) => {
  await abrirModelo(page, "ManoTeclado");
  const cuadricula = page.getByRole("button", { name: "Cuadrícula" });
  await cuadricula.focus();
  await page.keyboard.press("Space");
  await expect(cuadricula).toHaveAttribute("aria-pressed", "true");
  await expect(page.locator("[data-mano='1']")).toHaveCount(0);
});

test("UI-TEST-098: «Ajustar a la ventana» y Ctrl+0 muestran todo sin cambiar la fuente ni las posiciones", async ({ page }) => {
  const p = await abrirModelo(page, "Ajustar", modelo(54));
  const fuente = readFileSync(p.documento);
  await enteroYCentrado(page, 54);
  const posiciones = () => page.locator(".svelte-flow__node").evaluateAll((ns) => ns.map((n) => `${n.getAttribute("data-id")}=${(n as HTMLElement).style.transform}`).sort());
  const antes = await posiciones();
  await alejar(page);
  await expect.poll(async () => (await medir(page)).visibles).toBe(0);
  await fit(page).click();
  await enteroYCentrado(page, 54);
  await alejar(page);
  const c = await esquina(page);
  await page.mouse.click(c.x, c.y);
  await page.keyboard.press("Control+0");
  await enteroYCentrado(page, 54);
  expect(await posiciones()).toEqual(antes);
  expect(readFileSync(p.documento).equals(fuente)).toBe(true);
  expect(existsSync(`${p.documento}.diagramas.json`)).toBe(false);
});

/** Secuencia más alta que cualquier lienzo. */
const SECUENCIA = `sequenceDiagram\n  participant A\n  participant B\n${Array.from({ length: 80 }, (_, i) => `  A->>B: paso ${i}`).join("\n")}\n`;

async function abrirSecuencia(page: Page, nombre: string) {
  const p = copiaProyecto(nombre);
  const manifest = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(manifest, "utf8"));
  rmSync(p.documento);
  const documento = join(p.carpeta, "modelos", "larga.mmd");
  writeFileSync(documento, SECUENCIA);
  m.vistas = [];
  m.documentos = [{ id: randomUUID(), ruta: "modelos/larga.mmd", tipo: "mermaid", vinculado: false }];
  writeFileSync(manifest, JSON.stringify(m, null, 2));
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await proyectoEnArbol(page, nombre).getByRole("button", { name: /^larga\.mmd/ }).click();
  await expect(page.locator("[data-motor='konva'][data-listo='1']")).toBeVisible({ timeout: 30_000 });
  return { documento };
}

const konva = (page: Page) => page.locator("[data-motor='konva']");
/** Márgenes en píxeles entre el contenido y el lienzo, con la vista vigente. */
function margenes(page: Page) {
  return konva(page).evaluate((e: HTMLElement) => {
    const [x, y, z] = e.dataset.vista!.split(",").map(Number) as [number, number, number];
    const [cx, cy, w, h] = e.dataset.contenido!.split(",").map(Number) as [number, number, number, number];
    return { izq: x + cx * z, sup: y + cy * z, der: e.clientWidth - x - (cx + w) * z, inf: e.clientHeight - y - (cy + h) * z };
  });
}
async function secuenciaEntera(page: Page) {
  await expect.poll(async () => Math.min(...Object.values(await margenes(page))), { timeout: 10_000 }).toBeGreaterThanOrEqual(0);
  const m = await margenes(page);
  expect(Math.abs(m.izq - m.der)).toBeLessThan(2);
  expect(Math.abs(m.sup - m.inf)).toBeLessThan(2);
}
const vistaKonva = (page: Page) => konva(page).getAttribute("data-vista");

test("UI-TEST-096 a 098: una secuencia larga se abre entera, se desplaza con la mano y vuelve con Ajustar o al reponerla", async ({ page }) => {
  const p = await abrirSecuencia(page, "Secuencia");
  const fuente = readFileSync(p.documento);
  await secuenciaEntera(page);

  const c = (await konva(page).boundingBox())!;
  const centro = { x: c.x + c.width / 2, y: c.y + c.height / 2 };
  await expect(mano(page)).toHaveAttribute("aria-pressed", "true");
  let vista = await vistaKonva(page);
  await arrastrar(page, centro, c.width * 0.7, 0);
  await expect.poll(() => vistaKonva(page)).not.toBe(vista);
  await arrastrar(page, centro, c.width * 0.7, 0);
  // Todo el contenido queda más allá del borde derecho.
  await expect.poll(async () => (await margenes(page)).izq).toBeGreaterThan(c.width);

  await fit(page).click();
  await secuenciaEntera(page);
  // Encuadrada, sigue entera si cambia el tamaño del lienzo.
  await page.setViewportSize({ width: 1600, height: 760 });
  await secuenciaEntera(page);
  await page.setViewportSize({ width: 1600, height: 900 });
  await secuenciaEntera(page);

  await page.mouse.move(centro.x, centro.y);
  await page.keyboard.down("Space");
  await expect(page.locator("[data-mano='1']")).toHaveCount(1);
  vista = await vistaKonva(page);
  await arrastrar(page, centro, c.width * 0.7, 0);
  await arrastrar(page, centro, c.width * 0.7, 0);
  await page.keyboard.up("Space");
  await expect.poll(() => vistaKonva(page)).not.toBe(vista);
  await expect.poll(async () => (await margenes(page)).izq).toBeGreaterThan(c.width);

  await vistaGuardada(page, async () => (await vistaKonva(page))!.split(",").map(Number));
  await page.reload();
  await expect(page.locator("[data-motor='konva'][data-listo='1']")).toBeVisible({ timeout: 30_000 });
  await secuenciaEntera(page);
  expect(readFileSync(p.documento).equals(fuente)).toBe(true);
});

test("RF-105: tras ir a un elemento de una secuencia, editar el texto no deshace la vista que dejó la persona", async ({ page }) => {
  await abrirSecuencia(page, "SecuenciaRevelar");
  await secuenciaEntera(page);
  const encuadrada = await vistaKonva(page);
  await page.keyboard.press("Control+Shift+F");
  const campo = page.getByRole("searchbox", { name: "Texto a buscar" });
  await campo.fill("participant B");
  await campo.press("Enter");
  await page.getByRole("button", { name: /Ir a larga\.mmd — SecuenciaRevelar:/ }).click();
  await expect.poll(() => vistaKonva(page)).not.toBe(encuadrada);
  const revelada = await vistaKonva(page);

  const c = (await konva(page).boundingBox())!;
  await mano(page).click();
  await arrastrar(page, { x: c.x + c.width / 2, y: c.y + c.height / 2 }, 150, 100);
  await expect.poll(() => vistaKonva(page)).not.toBe(revelada);
  await mano(page).click();
  const elegida = await vistaKonva(page);

  const contenido = await konva(page).getAttribute("data-contenido");
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type("  A->>B: mensaje nuevo");
  await expect.poll(() => konva(page).getAttribute("data-contenido")).not.toBe(contenido);
  expect(await vistaKonva(page)).toBe(elegida);
});
