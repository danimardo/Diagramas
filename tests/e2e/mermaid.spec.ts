// 009 · UI-TEST-048 a UI-TEST-050 contra la server build con el Go y el
// anfitrión JS reales (T012). Sin red: ninguna petición sale de la aplicación.
// El corpus es `tests/corpus/mermaid` (33 familias, zenuml y 4 inseguros).
import { expect, test, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { copyFileSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { abrir } from "./ayuda";
import { abrirCarpeta, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

const corpus = (...partes: string[]) => resolve(__dirname, "..", "corpus", "mermaid", ...partes);

/** Proyecto que contiene los documentos .mmd indicados (ruta del corpus → nombre en el proyecto). */
async function proyectoCon(page: Page, nombre: string, docs: Array<{ origen: string; archivo: string }>) {
  const p = copiaProyecto(nombre);
  const manifest = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(manifest, "utf8"));
  rmSync(p.documento);
  m.vistas = [];
  m.documentos = docs.map((d) => {
    copyFileSync(d.origen, join(p.carpeta, "modelos", d.archivo));
    return { id: randomUUID(), ruta: `modelos/${d.archivo}`, tipo: "mermaid", vinculado: false };
  });
  writeFileSync(manifest, JSON.stringify(m, null, 2));
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  return p;
}

const abrirDoc = (page: Page, proyecto: string, archivo: string) =>
  proyectoEnArbol(page, proyecto).getByRole("button", { name: new RegExp(`^${archivo.replace(".", "\\.")}`) }).click();

const etiqueta = (page: Page) => page.getByTestId("familia-mermaid");

/** Nombres de cada familia tal como los muestra la etiqueta en español. */
const NOMBRES: Record<string, string> = {
  flowchart: "Diagrama de flujo", sequence: "Diagrama de secuencia", class: "Diagrama de clases", state: "Diagrama de estados", er: "Entidad-relación",
  gantt: "Gantt", journey: "Recorrido de usuario", gitGraph: "Grafo de Git", pie: "Gráfico circular", mindmap: "Mapa mental", timeline: "Línea de tiempo",
  sankey: "Sankey", quadrantChart: "Gráfico de cuadrantes", xychart: "Gráfico XY", radar: "Radar", treemap: "Mapa de árbol", requirement: "Requisitos",
  c4: "C4", block: "Bloques", packet: "Paquetes", kanban: "Kanban", architecture: "Arquitectura", venn: "Venn", ishikawa: "Ishikawa",
  wardley: "Mapa de Wardley", cynefin: "Cynefin", treeView: "Vista de árbol", eventmodeling: "Modelado de eventos", usecase: "Casos de uso",
  railroad: "Diagrama de sintaxis", agentflow: "Flujo de agentes", json: "JSON y YAML", info: "Información",
};
const SOLO_VISUALIZACION = new Set(["xychart", "ishikawa", "info"]);

test("UI-TEST-048: cada familia admitida se abre sin red con su etiqueta correcta y la escena se dibuja", async ({ page }) => {
  test.setTimeout(600_000);
  const externas: string[] = [];
  page.on("request", (r) => {
    const u = new URL(r.url());
    if (u.protocol.startsWith("http") && u.hostname !== "127.0.0.1" && u.hostname !== "localhost") externas.push(r.url());
  });
  const familias = readdirSync(corpus("familias")).map((f) => f.replace(/\.mmd$/, "")).sort();
  expect(familias).toHaveLength(33);
  const proyecto = `Familias${randomUUID().slice(0, 4)}`;
  await proyectoCon(page, proyecto, familias.map((f) => ({ origen: corpus("familias", `${f}.mmd`), archivo: `${f}.mmd` })));
  for (const f of familias) {
    await abrirDoc(page, proyecto, `${f}.mmd`);
    await expect(editor(page)).toBeVisible();
    await expect(etiqueta(page), f).toHaveText(`Mermaid · ${NOMBRES[f]}`, { timeout: 20_000 });
    await expect(etiqueta(page)).toHaveAttribute("data-familia", f);
    if (f === "sequence") {
      // La familia delegada en 007 se dibuja con el motor de secuencias o, si la escena no es de secuencias, con el de grafos.
      await expect(page.locator("[data-motor='konva'], .svelte-flow__node").first(), f).toBeVisible({ timeout: 20_000 });
    } else if (SOLO_VISUALIZACION.has(f)) {
      // Solo visualización (R-006): el dibujo no tiene elementos ligados al texto y se dice en la información emergente.
      await expect(etiqueta(page)).toHaveAttribute("title", /solo se visualiza/);
    } else {
      await expect(page.locator(".svelte-flow__node").first(), f).toBeVisible({ timeout: 20_000 });
    }
  }
  expect(externas).toEqual([]);
});

test("UI-TEST-049: una familia excluida muestra el motivo, el diagnóstico en Problemas y la fuente no cambia", async ({ page }) => {
  const proyecto = `Excluida${randomUUID().slice(0, 4)}`;
  const p = await proyectoCon(page, proyecto, [{ origen: corpus("excluidas", "zenuml.mmd"), archivo: "zenuml.mmd" }]);
  const antes = readFileSync(join(p.carpeta, "modelos", "zenuml.mmd"));
  await abrirDoc(page, proyecto, "zenuml.mmd");
  await expect(editor(page)).toBeVisible();
  await expect(etiqueta(page)).toHaveText("Mermaid · ZenUML (no admitida)", { timeout: 20_000 });
  const problema = page.locator("li[data-codigo='MMD-FAMILIA-NO-ADMITIDA']");
  await expect(problema).toBeVisible();
  await expect(problema).toContainText("Esta familia no está admitida");
  await expect(problema).toContainText("zenuml");
  // La fuente sigue editable y sin cambios.
  await expect(editor(page)).toBeEditable();
  expect(readFileSync(join(p.carpeta, "modelos", "zenuml.mmd")).equals(antes)).toBe(true);
});

test("UI-TEST-050: cuatro construcciones inseguras dan cada una su diagnóstico en su línea y ningún acceso a red", async ({ page }) => {
  test.setTimeout(240_000);
  const externas: string[] = [];
  page.on("request", (r) => {
    const u = new URL(r.url());
    if (u.protocol.startsWith("http") && u.hostname !== "127.0.0.1" && u.hostname !== "localhost") externas.push(r.url());
  });
  const casos = [
    { archivo: "directiva.mmd", codigo: "MMD-CONFIGURACION-INSEGURA", fragmento: "securityLevel" },
    { archivo: "click.mmd", codigo: "MMD-CLICK-IGNORADO", fragmento: "click A call" },
    { archivo: "script.mmd", codigo: "MMD-HTML-IGNORADO", fragmento: "<script>" },
    { archivo: "imagen.mmd", codigo: "MMD-RECURSO-REMOTO", fragmento: "ejemplo.invalid" },
  ];
  const proyecto = `Inseguros${randomUUID().slice(0, 4)}`;
  const p = await proyectoCon(page, proyecto, casos.map((c) => ({ origen: corpus("inseguros", c.archivo), archivo: c.archivo })));
  const antes = new Map(casos.map((c) => [c.archivo, readFileSync(join(p.carpeta, "modelos", c.archivo))]));
  for (const c of casos) {
    await abrirDoc(page, proyecto, c.archivo);
    await expect(editor(page)).toBeVisible();
    const problema = page.locator(`li[data-codigo='${c.codigo}']`);
    await expect(problema, c.archivo).toBeVisible({ timeout: 20_000 });
    await problema.getByRole("button", { name: new RegExp(`Ir al texto del problema ${c.codigo}`) }).click();
    await expect(async () => {
      await editor(page).focus();
      const seleccion = await page.evaluate(() => window.getSelection()?.toString() ?? "");
      expect(seleccion).toContain(c.fragmento);
    }).toPass({ timeout: 10_000 });
  }
  expect(externas).toEqual([]);
  for (const c of casos) expect(readFileSync(join(p.carpeta, "modelos", c.archivo)).equals(antes.get(c.archivo)!)).toBe(true);
});
