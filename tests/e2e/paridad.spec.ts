// 017 T019 (RF-133) · Comprobaciones del inventario PAR de 001 que ninguna
// prueba anterior demostraba por completo. Van contra la server build con el Go
// real; no sustituyen a las pruebas en ventana nativa ni sobre el paquete.
import { expect, test, type Locator, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { copyFileSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { abrir, datos, fijarSistema } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol } from "./proyectos/ayuda";

test.setTimeout(90_000);

test.beforeEach(async ({ page }) => {
  fijarSistema({});
  await page.setViewportSize({ width: 1600, height: 900 });
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  fijarSistema({});
  for (let i = 0; i < 3 && (await page.getByRole("dialog").count()) > 0; i++) await page.keyboard.press("Escape");
  await cerrarTodo(page);
});

const corpus = (...r: string[]) => resolve(__dirname, "..", "corpus", ...r);
const nodos = (page: Page) => page.locator(".svelte-flow__node");
const nodo = (page: Page, texto: string) => nodos(page).filter({ hasText: texto }).first();
const aristas = (page: Page) => page.locator(".svelte-flow__edge");
const escala = (page: Page) => page.locator(".svelte-flow__viewport").evaluate((e) => new DOMMatrixReadOnly(getComputedStyle(e).transform).a);

async function abrirDbml(page: Page, nombre: string, ajustar?: (documento: string) => void) {
  const p = copiaProyecto(nombre);
  ajustar?.(p.documento);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(nodos(page).first()).toBeVisible({ timeout: 30_000 });
  return p;
}

interface Doc {
  archivo: string;
  tipo: "dbml" | "mermaid" | "plantuml" | "diagrams" | "bpmn";
  texto: string;
}

/** Proyecto con exactamente los documentos indicados. */
async function proyectoCon(page: Page, nombre: string, docs: Doc[]) {
  const p = copiaProyecto(nombre);
  const manifest = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(manifest, "utf8"));
  rmSync(p.documento);
  m.vistas = [];
  m.documentos = docs.map((d) => {
    writeFileSync(join(p.carpeta, "modelos", d.archivo), d.texto);
    return { id: randomUUID(), ruta: `modelos/${d.archivo}`, tipo: d.tipo, vinculado: false };
  });
  writeFileSync(manifest, JSON.stringify(m, null, 2));
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  return { carpeta: p.carpeta, ruta: (a: string) => join(p.carpeta, "modelos", a) };
}

const abrirDoc = (page: Page, proyecto: string, archivo: string) =>
  proyectoEnArbol(page, proyecto).getByRole("button", { name: new RegExp(`^${archivo.replace(".", "\\.")}`) }).click();

const cerrarDoc = async (page: Page, archivo: string) => {
  await page.getByRole("button", { name: new RegExp(`^Cerrar ${archivo.replace(".", "\\.")}`) }).click();
  await expect(page.getByRole("tab", { name: new RegExp(`^${archivo.replace(".", "\\.")}`) })).toHaveCount(0);
};

/** Pulsa un punto real del trazo de una relación, con el lienzo ya quieto. */
async function clicEnElTrazo(page: Page, trazo: Locator) {
  const punto = () =>
    trazo.evaluate(async (el) => {
      const p = el as SVGGeometryElement;
      await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
      const m = p.getScreenCTM()!;
      const q = p.getPointAtLength(p.getTotalLength() / 2);
      return { x: Math.round(m.a * q.x + m.c * q.y + m.e), y: Math.round(m.b * q.x + m.d * q.y + m.f) };
    });
  await page.waitForTimeout(600);
  const { x, y } = await punto();
  await page.mouse.click(x, y);
}

const trazoDe = (a: Locator) => a.locator("path.svelte-flow__edge-path");
const pintura = (l: Locator) => l.evaluate((e) => `${getComputedStyle(e).stroke} ${getComputedStyle(e).strokeWidth}`);

test("PAR-001: ambos extremos de una relación uno a muchos se leen igual tras reabrir", async ({ page }) => {
  await abrirDbml(page, "ParCard");
  const comprobar = async () => {
    await expect(aristas(page)).toHaveCount(1);
    await expect(aristas(page).first()).toHaveAttribute("aria-label", /N:1$/);
    await page.getByRole("button", { name: "Estructura del diagrama" }).click();
    const arbol = page.getByRole("tree", { name: "Estructura del diagrama" });
    await arbol.getByRole("treeitem", { level: 1, name: /pedidos/ }).focus();
    await page.keyboard.press("ArrowRight");
    await expect(arbol.getByRole("treeitem", { name: /cliente_id → .*id, muchos a uno$/ })).toBeVisible();
    await page.getByRole("button", { name: "Explorador" }).first().click();
  };
  await comprobar();
  await cerrarDoc(page, "ventas.dbml");
  await abrirDocumento(page, "ParCard");
  await expect(nodos(page).first()).toBeVisible();
  await comprobar();
});

const CUATRO = `Table clientes {
  id integer [pk]
}

Table pedidos {
  id integer [pk]
  cliente_id integer [ref: > clientes.id]
}

Table lineas {
  id integer [pk]
  pedido_id integer [ref: > pedidos.id]
}

Table productos {
  id integer [pk]
  cliente_id integer [ref: > clientes.id]
}
`;

test("PAR-002: reorganizar una selección no pierde relaciones ni mueve lo de fuera", async ({ page }) => {
  await abrirDbml(page, "ParReorg", (doc) => {
    writeFileSync(doc, CUATRO);
    writeFileSync(
      `${doc}.diagramas.json`,
      JSON.stringify({ formato: 1, posiciones: { "tabla:public.clientes": { x: 0, y: 0 }, "tabla:public.pedidos": { x: 320, y: 0 }, "tabla:public.lineas": { x: 16, y: 16 }, "tabla:public.productos": { x: 336, y: 16 } } }),
    );
  });
  const pos = (t: string) => nodo(page, t).evaluate((n) => (n as HTMLElement).style.transform);
  await expect.poll(() => pos("lineas")).toBe("translate(16px, 16px)");
  await expect(aristas(page)).toHaveCount(3);
  const ids = () => aristas(page).evaluateAll((es) => es.map((e) => e.getAttribute("data-id")).sort());
  const relaciones = await ids();
  for (const opcion of ["Automática · selección", "Inteligente · selección"]) {
    // Sin selección previa: un nodo seleccionado queda por encima y taparía al que se va a pulsar.
    await page.locator(".svelte-flow__pane").click({ position: { x: 6, y: 6 } });
    await expect(page.locator(".svelte-flow__node.selected")).toHaveCount(0);
    const fuera = [await pos("clientes"), await pos("pedidos")];
    const antes = [await pos("lineas"), await pos("productos")];
    await nodo(page, "lineas").click({ position: { x: 4, y: 4 } });
    await nodo(page, "productos").click({ position: { x: 4, y: 4 }, modifiers: ["Control"] });
    await expect(page.locator(".svelte-flow__node.selected")).toHaveCount(2);
    await page.getByRole("button", { name: "Reorganizar" }).click();
    await page.getByRole("menuitem", { name: opcion }).click();
    await expect(page.locator("[data-estado='UI-REG-013']")).toHaveText("Reorganizado · Ctrl+Z para deshacer");
    await expect.poll(async () => [await pos("lineas"), await pos("productos")], opcion).not.toEqual(antes);
    expect([await pos("clientes"), await pos("pedidos")], opcion).toEqual(fuera);
    expect(await ids()).toEqual(relaciones);
    await nodo(page, "clientes").click({ position: { x: 4, y: 4 } });
    await page.keyboard.press("Control+z");
    await expect.poll(async () => [await pos("lineas"), await pos("productos")]).toEqual(antes);
  }
});

const SECUENCIA = `sequenceDiagram
  participant Cliente
  participant Tienda
  participant Banco
  Cliente->>+Tienda: pedir
  Note over Cliente,Tienda: con tarjeta
  alt hay saldo
    Tienda->>Banco: cobrar
  else sin saldo
    Tienda-->>Cliente: rechazar
  end
  loop cada minuto
    Tienda->>Banco: consultar
  end
  opt con regalo
    Tienda->>Cliente: envolver
  end
  par aviso
    Tienda->>Cliente: correo
  and registro
    Tienda->>Banco: anotar
  end
  Tienda-->>-Cliente: listo
`;

test("PAR-003 a PAR-006 y PAR-032: la secuencia se dibuja igual tras cerrar y reabrir, sin tocar la fuente", async ({ page }) => {
  const p = await proyectoCon(page, "ParSec", [{ archivo: "flujo.mmd", tipo: "mermaid", texto: SECUENCIA }]);
  const fuente = readFileSync(p.ruta("flujo.mmd"));
  const konva = page.locator("[data-motor='konva'][data-listo='1']");
  const dibujo = async () => {
    await abrirDoc(page, "ParSec", "flujo.mmd");
    await expect(konva).toBeVisible({ timeout: 30_000 });
    await page.waitForTimeout(1500);
    return { contenido: await konva.getAttribute("data-contenido"), imagen: await konva.screenshot() };
  };
  const antes = await dibujo();
  await cerrarDoc(page, "flujo.mmd");
  const despues = await dibujo();
  expect(despues.contenido).toBe(antes.contenido);
  expect(despues.imagen.equals(antes.imagen)).toBe(true);
  expect(readFileSync(p.ruta("flujo.mmd")).equals(fuente)).toBe(true);
});

test("PAR-007 y PAR-008: la fuente BPMN textual recupera carriles, eventos, compuertas y destinos tras reabrir", async ({ page }) => {
  const p = await proyectoCon(page, "ParBpmn", [{ archivo: "pedido.bpmn", tipo: "bpmn", texto: readFileSync(corpus("bpmn", "texto", "pedido.bpmn"), "utf8") }]);
  const fuente = readFileSync(p.ruta("pedido.bpmn"));
  const comprobar = async () => {
    await abrirDoc(page, "ParBpmn", "pedido.bpmn");
    await expect(nodo(page, "Pedido recibido")).toBeVisible({ timeout: 30_000 });
    for (const carril of ["Cliente", "Ventas"]) await expect(nodos(page).locator(".nodo").and(page.locator(`[aria-label='${carril}']`))).toBeVisible();
    for (const [texto, forma] of [["Pedido recibido", "circulo"], ["¿Hay existencias?", "rombo"], ["Pedido enviado", "circulo"], ["Sin existencias", "circulo"]] as const) {
      await expect(nodo(page, texto).locator(".nodo[data-forma]")).toHaveAttribute("data-forma", forma);
    }
    await expect(aristas(page)).toHaveCount(6);
    await page.getByRole("button", { name: "Estructura del diagrama" }).click();
    const arbol = page.getByRole("tree", { name: "Estructura del diagrama" });
    // Se despliega todo con «*» y se leen los destinos de las ramas.
    await arbol.getByRole("treeitem").first().focus();
    for (let i = 0; i < 25; i++) {
      await page.keyboard.press("ArrowRight");
      await page.keyboard.press("ArrowDown");
    }
    await expect(arbol.getByRole("treeitem", { name: /¿Hay existencias\? → Enviar pedido/ })).toBeVisible();
    await expect(arbol.getByRole("treeitem", { name: /¿Hay existencias\? → Sin existencias/ })).toBeVisible();
    await page.getByRole("button", { name: "Explorador" }).first().click();
  };
  await comprobar();
  await cerrarDoc(page, "pedido.bpmn");
  await comprobar();
  expect(readFileSync(p.ruta("pedido.bpmn")).equals(fuente)).toBe(true);
});

test("PAR-009: palabras clave y comentarios se distinguen al cambiar de lenguaje", async ({ page }) => {
  const casos: (Doc & { clave: string; comentario: string })[] = [
    { archivo: "a.dbml", tipo: "dbml", texto: "// apunte\nTable t {\n  id integer\n}\n", clave: "Table", comentario: "// apunte" },
    { archivo: "b.mmd", tipo: "mermaid", texto: "sequenceDiagram\n  %% apunte\n  participant A\n  A->>A: x\n", clave: "sequenceDiagram", comentario: "%% apunte" },
    { archivo: "c.puml", tipo: "plantuml", texto: "@startuml\n' apunte\nparticipant A\nA -> A : x\n@enduml\n", clave: "participant", comentario: "' apunte" },
    { archivo: "d.seq", tipo: "diagrams", texto: "# apunte\nparticipant A\nA->>A: x\n", clave: "participant", comentario: "# apunte" },
  ];
  await distinguir(page, "ParResalte", casos);
});

test("PAR-009: la sintaxis textual de BPMN distingue palabras clave y comentarios", async ({ page }) => {
  await distinguir(page, "ParResalteBpmn", [{ archivo: "e.bpmn", tipo: "bpmn", texto: '# apunte\nlane "L"\n  task a "A"\n', clave: "lane", comentario: "# apunte" }]);
});

async function distinguir(page: Page, proyecto: string, casos: (Doc & { clave: string; comentario: string })[]) {
  await proyectoCon(page, proyecto, casos);
  for (const c of casos) {
    await abrirDoc(page, proyecto, c.archivo);
    const texto = editor(page);
    await expect(texto).toContainText(c.comentario);
    const color = (t: string) => texto.locator(".cm-line span").filter({ hasText: t }).last().evaluate((e) => getComputedStyle(e).color);
    const base = await texto.evaluate((e) => getComputedStyle(e).color);
    await expect.poll(() => texto.locator(".cm-line span").filter({ hasText: c.clave }).count(), c.archivo).toBeGreaterThan(0);
    const [clave, comentario] = [await color(c.clave), await color(c.comentario)];
    expect(clave, `${c.archivo}: palabra clave`).not.toBe(base);
    expect(comentario, `${c.archivo}: comentario`).not.toBe(base);
    expect(comentario, `${c.archivo}: comentario frente a palabra clave`).not.toBe(clave);
  }
}

test("PAR-013: variar la escala no modifica la fuente", async ({ page }) => {
  const p = await abrirDbml(page, "ParZoom");
  const fuente = readFileSync(p.documento);
  await page.waitForTimeout(800);
  const inicial = await escala(page);
  const caja = (await page.locator(".svelte-flow").boundingBox())!;
  await page.mouse.move(caja.x + caja.width / 2, caja.y + caja.height / 2);
  await page.mouse.wheel(0, 600);
  await expect.poll(() => escala(page)).toBeLessThan(inicial);
  const lejos = await escala(page);
  await page.mouse.wheel(0, -1200);
  await expect.poll(() => escala(page)).toBeGreaterThan(lejos);
  await page.waitForTimeout(1500);
  expect(readFileSync(p.documento).equals(fuente)).toBe(true);
  expect(existsSync(`${p.documento}.diagramas.json`)).toBe(false);
  await expect(page.getByRole("tab", { name: /ventas\.dbml/ })).not.toHaveAttribute("data-estado-documento", "modificado");
});

test("PAR-016: pasar el puntero destaca las relaciones y sus extremos, sin cambiar la selección", async ({ page }) => {
  await abrirDbml(page, "ParPuntero", (doc) => writeFileSync(doc, CUATRO));
  await expect(aristas(page)).toHaveCount(3);
  const trazos = () => aristas(page).locator("path.svelte-flow__edge-path").evaluateAll((es) => es.map((e) => `${getComputedStyle(e).stroke} ${getComputedStyle(e).strokeWidth}`));
  const grosores = () => aristas(page).locator("path.svelte-flow__edge-path").evaluateAll((es) => es.map((e) => parseFloat(getComputedStyle(e).strokeWidth)));
  const contornos = () => nodos(page).evaluateAll((es) => es.filter((e) => getComputedStyle(e).outlineStyle === "dashed").map((e) => e.querySelector(".nodo__titulo")!.textContent).sort());
  const reposo = await trazos();
  const antes = await grosores();
  await nodo(page, "clientes").hover();
  await expect.poll(trazos, { timeout: 3_000 }).not.toEqual(reposo);
  // No depende solo del color: la relación gana grosor y los extremos, contorno.
  const unidas = (await contornos()).length;
  expect(unidas).toBeGreaterThanOrEqual(2);
  expect((await grosores()).filter((g, i) => g > antes[i]!)).toHaveLength(unidas - 1);
  await expect(page.locator(".svelte-flow__node.selected, .svelte-flow__edge.selected")).toHaveCount(0);
  await page.mouse.move(2, 2);
  await expect.poll(trazos).toEqual(reposo);
  expect(await contornos()).toEqual([]);

  // Arrastrando no se destaca nada.
  const c = (await nodo(page, "clientes").boundingBox())!;
  await page.mouse.move(c.x + c.width / 2, c.y + 10);
  await page.mouse.down();
  await page.mouse.move(c.x + c.width / 2 + 40, c.y + 50, { steps: 4 });
  expect(await contornos()).toEqual([]);
  await page.mouse.up();

  // Con la mano pura (Espacio mantenido), tampoco. La mano inteligente, que está
  // activada en todo lo anterior, sí destaca (RF-138).
  await page.mouse.move(2, 2);
  await nodo(page, "clientes").hover();
  await expect.poll(contornos).not.toEqual([]);
  await page.keyboard.down("Space");
  await nodo(page, "clientes").hover({ force: true, position: { x: 5, y: 5 } });
  await expect.poll(contornos).toEqual([]);
  await page.keyboard.up("Space");
});

test("PAR-016: en una secuencia, pasar el puntero por un participante destaca sus mensajes", async ({ page }) => {
  await proyectoCon(page, "ParPunteroSeq", [{ archivo: "s.seq", tipo: "diagrams", texto: "participant A\nparticipant B\nparticipant C\nA->>B: uno\nB->>C: dos\n" }]);
  await abrirDoc(page, "ParPunteroSeq", "s.seq");
  const lienzo = page.locator("[data-motor='konva'][data-listo='1']");
  await expect(lienzo).toBeVisible({ timeout: 30_000 });
  // El motor publica lo destacado (es un canvas) y la vista para situar el puntero.
  await expect(lienzo).toHaveAttribute("data-contenido", /./);
  const punto = () =>
    lienzo.evaluate((e) => {
      const [x, y] = (e as HTMLElement).dataset["contenido"]!.split(",").map(Number) as [number, number];
      const [vx, vy, z] = (e as HTMLElement).dataset["vista"]!.split(",").map(Number) as [number, number, number];
      const c = e.getBoundingClientRect();
      return { x: c.left + vx + (x + 20) * z, y: c.top + vy + (y + 10) * z };
    });
  const p = await punto();
  await page.mouse.move(p.x, p.y);
  await expect.poll(() => lienzo.getAttribute("data-destacados")).toContain("participante:A");
  const destacados = (await lienzo.getAttribute("data-destacados"))!.split(" ");
  expect(destacados).toContain("participante:B");
  expect(destacados).not.toContain("participante:C");
  expect(destacados).toHaveLength(3);
  await page.mouse.move(2, 2);
  await expect(lienzo).not.toHaveAttribute("data-destacados", /./);
});

test("PAR-017: un clic selecciona la relación y se distingue de las demás", async ({ page }) => {
  await abrirDbml(page, "ParSel", (doc) => writeFileSync(doc, CUATRO));
  await expect(aristas(page)).toHaveCount(3);
  const primera = aristas(page).first();
  const reposo = await pintura(trazoDe(primera));
  await clicEnElTrazo(page, trazoDe(primera));
  await expect(page.locator(".svelte-flow__edge.selected")).toHaveCount(1);
  const elegida = await pintura(trazoDe(page.locator(".svelte-flow__edge.selected")));
  expect(elegida).not.toBe(reposo);
  expect(await pintura(trazoDe(page.locator(".svelte-flow__edge:not(.selected)").first()))).toBe(reposo);
});

test("PAR-018: con movimiento reducido la relación seleccionada se señala sin animación", async ({ page }) => {
  fijarSistema({ movimientoReducido: true });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await abrir(page);
  await abrirDbml(page, "ParQuieto", (doc) => writeFileSync(doc, CUATRO));
  await expect(page.locator("[data-movimiento-reducido='1']")).toBeVisible();
  const primera = aristas(page).first();
  const reposo = await pintura(trazoDe(primera));
  await clicEnElTrazo(page, trazoDe(primera));
  const elegida = page.locator(".svelte-flow__edge.selected");
  await expect(elegida).toHaveCount(1);
  await expect(elegida).not.toHaveClass(/animated/);
  expect(await trazoDe(elegida).evaluate((e) => getComputedStyle(e).animationName)).toBe("none");
  expect(await pintura(trazoDe(elegida))).not.toBe(reposo);
});

const carpetaSalida = () => {
  const c = join(datos(), "salidas", `par-${randomUUID().slice(0, 8)}`);
  mkdirSync(c, { recursive: true });
  return c.replace(/\\/g, "/");
};

test("PAR-019: importar DDL obtiene las tablas y no ejecuta las sentencias", async ({ page }) => {
  const sql = join(carpetaSalida(), "esquema.sql");
  const ddl = `CREATE TABLE clientes (id serial PRIMARY KEY, nombre varchar(40));
CREATE TABLE pedidos (id serial PRIMARY KEY, cliente_id int REFERENCES clientes(id));
DROP TABLE clientes;
`;
  writeFileSync(sql, ddl);
  const antes = await page.getByRole("tab").count();
  await page.getByRole("navigation", { name: "Barra de actividades" }).getByRole("button", { name: "Importar" }).click();
  const d = page.getByRole("dialog", { name: "Importar" });
  await d.getByLabel("Archivo .drawio, .xml o .sql").fill(sql);
  await d.getByRole("button", { name: "Revisar", exact: true }).click();
  const dialecto = d.getByLabel("Dialecto del SQL");
  await expect(dialecto.or(d.getByRole("checkbox", { name: /clientes/ }).first())).toBeVisible({ timeout: 60_000 });
  if (await dialecto.isVisible()) {
    await dialecto.selectOption("postgres");
    await d.getByRole("button", { name: "Revisar con este dialecto" }).click();
  }
  await expect(d.getByRole("checkbox", { name: /clientes/ }).first()).toBeChecked({ timeout: 60_000 });
  await expect(d.getByRole("checkbox", { name: /pedidos/ }).first()).toBeChecked();
  await expect(d.getByRole("region", { name: /./ }).filter({ hasText: "DROP TABLE" })).toBeVisible();
  await d.getByRole("button", { name: "Crear documento" }).click();
  await expect(d).toBeHidden({ timeout: 30_000 });
  await expect(page.getByRole("tab")).toHaveCount(antes + 1);
  await expect(editor(page)).toContainText("clientes");
  await expect(editor(page)).toContainText("pedidos");
  expect(readFileSync(sql, "utf8")).toBe(ddl);
});

async function exportar(page: Page, formato: string, salida: string, antes?: (d: Locator) => Promise<void>) {
  await page.keyboard.press("Control+e");
  const d = page.getByRole("dialog", { name: "Exportar" });
  await d.getByRole("radio", { name: formato }).check({ force: true });
  await antes?.(d);
  await d.getByLabel("Carpeta de destino").fill(salida);
  await d.getByRole("button", { name: "Exportar", exact: true }).click();
  await expect(d.getByText(/^Exportado en /)).toBeVisible({ timeout: 60_000 });
  await page.keyboard.press("Escape");
  await expect(d).toBeHidden();
}

for (const dialecto of ["sqlite", "postgres", "mssql", "mysql", "mariadb"]) {
  test(`PAR-020: el SQL ${dialecto} generado desde DBML lleva las claves del esquema`, async ({ page }) => {
    await abrirDbml(page, "ParSql");
    const salida = carpetaSalida();
    await exportar(page, "SQL", salida, async (d) => {
      await d.getByLabel("Dialecto SQL").selectOption(dialecto);
    });
    const sql = readFileSync(join(salida, "ventas.sql"), "utf8").replace(/["`[\]]/g, "").replace(/public\./g, "");
    expect(sql.match(/PRIMARY KEY/gi)).toHaveLength(2);
    expect(sql.match(/FOREIGN KEY/gi)).toHaveLength(1);
    expect(sql).toMatch(/FOREIGN KEY\s*\(cliente_id\)\s*REFERENCES\s+clientes\s*\(id\)/i);
  });
}

test("PAR-021: el SVG exportado se abre y lleva las etiquetas del lienzo", async ({ page, context }) => {
  await abrirDbml(page, "ParSvg");
  const salida = carpetaSalida();
  await exportar(page, "SVG", salida);
  const svg = readFileSync(join(salida, "modelos", "ventas.svg"), "utf8");
  const visor = await context.newPage();
  await visor.setContent(svg.replace(/^<\?xml[^>]*\?>/, ""));
  const textos = (await visor.locator("svg text").allTextContents()).join(" | ");
  await visor.close();
  for (const etiqueta of ["clientes", "pedidos", "id", "nombre", "cliente_id"]) expect(textos).toContain(etiqueta);
});

/** Medidas y color de la esquina de un PNG, decodificado por el navegador. */
function leerPng(page: Page, ruta: string) {
  return page.evaluate(async (b64) => {
    const bytes = Uint8Array.from(atob(b64), (x) => x.charCodeAt(0));
    const img = await createImageBitmap(new Blob([bytes], { type: "image/png" }));
    const c = new OffscreenCanvas(img.width, img.height).getContext("2d")!;
    c.drawImage(img, 0, 0);
    const [r, g, b, a] = c.getImageData(0, 0, 1, 1).data;
    return { ancho: img.width, alto: img.height, fondo: `#${[r, g, b].map((v) => v!.toString(16).padStart(2, "0")).join("")}`, alfa: a };
  }, readFileSync(ruta).toString("base64"));
}

test("PAR-022: el PNG sale con las dimensiones anunciadas y el fondo configurado", async ({ page }) => {
  await abrirDbml(page, "ParPng");
  // RF-041: transparente si no se elige otra cosa; con fondo blanco, opaco y blanco.
  for (const [fondo, color, alfa] of [["", "#000000", 0], ["#ffffff", "#ffffff", 255]] as const) {
    const salida = carpetaSalida();
    let anunciadas = "";
    await exportar(page, "PNG", salida, async (d) => {
      await d.getByLabel("Fondo").selectOption(fondo);
      await d.getByLabel("Anchura (px)").fill("500");
      const medida = d.getByText(/^Dimensiones: 500 × \d+ píxeles$/);
      await expect(medida).toBeVisible({ timeout: 40_000 });
      anunciadas = (await medida.textContent())!;
    });
    const png = await leerPng(page, join(salida, "modelos", "ventas.png"));
    expect(anunciadas).toContain(`${png.ancho} × ${png.alto}`);
    expect([png.fondo, png.alfa]).toEqual([color, alfa]);
  }
});

test("PAR-029: alternar claro y oscuro en cada familia redibuja sin modificar la fuente", async ({ page }) => {
  const docs: Doc[] = [
    { archivo: "a.dbml", tipo: "dbml", texto: CUATRO },
    { archivo: "b.mmd", tipo: "mermaid", texto: SECUENCIA },
    { archivo: "c.bpmn", tipo: "bpmn", texto: readFileSync(corpus("bpmn", "texto", "pedido.bpmn"), "utf8") },
    { archivo: "d.mmd", tipo: "mermaid", texto: "flowchart LR\n  A[Inicio] --> B[Fin]\n" },
  ];
  const p = await proyectoCon(page, "ParTemas", docs);
  // Lo que se captura es el propio dibujo, no el panel con sus botones.
  const lienzo = page.locator(".svelte-flow, [data-motor='konva'], [data-motor='mermaid']").filter({ visible: true }).first();
  for (const d of docs) {
    fijarSistema({ tema: "claro" });
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
    await abrirDoc(page, "ParTemas", d.archivo);
    await expect(page.locator(".svelte-flow__node, [data-motor='konva'][data-listo='1'], [data-motor='mermaid'] svg").filter({ visible: true }).first()).toBeVisible({ timeout: 30_000 });
    await page.waitForTimeout(1500);
    const claro = await lienzo.screenshot();
    fijarSistema({ tema: "oscuro" });
    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    await page.waitForTimeout(1500);
    expect((await lienzo.screenshot()).equals(claro), d.archivo).toBe(false);
    for (const [tema, imagen] of [["claro", claro], ["oscuro", await lienzo.screenshot()]] as const) writeFileSync(test.info().outputPath(`${d.archivo}-${tema}.png`), imagen);
    expect(readFileSync(p.ruta(d.archivo), "utf8"), d.archivo).toBe(d.texto);
  }
});

/** Contraste WCAG de cada texto de la secuencia contra lo que tiene debajo: su propio relleno o el fondo del lienzo. */
function contrastesDeSecuencia(page: Page) {
  return page.locator("[data-motor='konva']").filter({ visible: true }).evaluate((contenedor) => {
    const c = new OffscreenCanvas(1, 1).getContext("2d", { willReadFrequently: true })!;
    const luminancia = (color: string) => {
      c.fillStyle = color;
      c.fillRect(0, 0, 1, 1);
      const [r, g, b] = [...c.getImageData(0, 0, 1, 1).data].slice(0, 3).map((v) => {
        const s = v / 255;
        return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
      });
      return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!;
    };
    type Nodo = { text?: () => string; fill: () => string | undefined; getParent: () => { findOne: (s: string) => Nodo | undefined } };
    const konva = (window as unknown as { Konva: { stages: { container: () => Element; find: (s: string) => Nodo[] }[] } }).Konva;
    const fondo = getComputedStyle(contenedor).backgroundColor;
    const escenario = konva.stages.find((s) => s.container() === contenedor)!;
    return escenario.find("Text").map((t) => {
      const [a, b] = [luminancia(t.fill()!), luminancia(t.getParent().findOne("Rect")?.fill() ?? fondo)];
      return { texto: t.text!(), contraste: (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05) };
    });
  });
}

test("PAR-029: los rótulos de la secuencia se leen con contraste AA al cambiar de tema", async ({ page }) => {
  await proyectoCon(page, "ParContraste", [{ archivo: "flujo.mmd", tipo: "mermaid", texto: SECUENCIA }]);
  await abrirDoc(page, "ParContraste", "flujo.mmd");
  await expect(page.locator("[data-motor='konva'][data-listo='1']")).toBeVisible({ timeout: 30_000 });
  for (const [tema, atributo] of [["claro", "light"], ["oscuro", "dark"], ["claro", "light"]] as const) {
    fijarSistema({ tema });
    await expect(page.locator("html")).toHaveAttribute("data-theme", atributo);
    await expect.poll(async () => (await contrastesDeSecuencia(page)).filter((r) => r.contraste < 4.5), { message: tema }).toEqual([]);
    const rotulos = (await contrastesDeSecuencia(page)).map((r) => r.texto.split(" ")[0]);
    for (const operador of ["alt", "loop", "opt", "par"]) expect(rotulos).toContain(operador);
  }
});

test("PAR-033 a PAR-035: grupos, enumeraciones y notas se dibujan y se conservan al reabrir", async ({ page }) => {
  const p = await proyectoCon(page, "ParDbml", [{ archivo: "paridad.dbml", tipo: "dbml", texto: readFileSync(corpus("dbml", "paridad.dbml"), "utf8") }]);
  const fuente = readFileSync(p.ruta("paridad.dbml"));
  const comprobar = async () => {
    await abrirDoc(page, "ParDbml", "paridad.dbml");
    await expect(nodo(page, "movimientos")).toBeVisible({ timeout: 30_000 });
    // A media anchura (RF-150) el detalle automático no escribe los tipos: se pide completo.
    await page.getByRole("button", { name: "Detalle", exact: true }).click();
    await page.getByRole("menuitem", { name: /^Completo/ }).click();
    await expect(nodo(page, "contabilidad")).toBeVisible();
    const enumeracion = nodos(page).filter({ has: page.locator(".nodo__titulo", { hasText: /^estado_cuenta$/ }) });
    await expect(enumeracion).toContainText("activa");
    await expect(enumeracion).toContainText("bloqueada");
    await expect(nodos(page).filter({ has: page.locator(".nodo__titulo", { hasText: /^cuentas$/ }) })).toContainText("estado_cuenta");
    await expect(nodo(page, "Revisar los importes negativos antes del cierre.")).toBeVisible();
    // El grupo envuelve a sus tablas y no a la ajena.
    const caja = async (t: string) => (await nodos(page).filter({ has: page.locator(".nodo__titulo", { hasText: new RegExp(`^${t}$`) }) }).boundingBox())!;
    const g = await caja("contabilidad");
    const dentro = (r: { x: number; y: number; width: number; height: number }) => r.x >= g.x && r.y >= g.y && r.x + r.width <= g.x + g.width && r.y + r.height <= g.y + g.height;
    expect(dentro(await caja("cuentas"))).toBe(true);
    expect(dentro(await caja("movimientos"))).toBe(true);
    expect(dentro(await caja("auditoria"))).toBe(false);
    return (await nodos(page).allTextContents()).sort();
  };
  const antes = await comprobar();
  await cerrarDoc(page, "paridad.dbml");
  expect(await comprobar()).toEqual(antes);
  expect(readFileSync(p.ruta("paridad.dbml")).equals(fuente)).toBe(true);
});
