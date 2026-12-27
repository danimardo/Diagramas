// 002 y 007 (H-1) · El tipo de documento `diagrams` (archivos .seq) contra la
// server build con el Go real: abrir, dibujar, editar, buscar, exportar, crear
// y convertir en ambos sentidos. La CLI (`convert`) la cubren `tests/cli`.
import { expect, test, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { abrir, datos } from "./ayuda";
import { abrirCarpeta, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol } from "./proyectos/ayuda";

test.setTimeout(90_000);

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  for (let i = 0; i < 3 && (await page.getByRole("dialog").count()) > 0; i++) await page.keyboard.press("Escape");
  await cerrarTodo(page);
});

const FLUJO = `participant A
participant B
# comentario propio de la sintaxis
A->>B: pedir
B-->>A: responder
`;

const PLANTUML_CON_PERDIDAS = `@startuml
participant A
participant B
== Inicio ==
A -> B : pedir
@enduml
`;

interface DocPrueba {
  archivo: string;
  tipo: "diagrams" | "plantuml" | "mermaid";
  texto: string;
}

async function proyectoCon(page: Page, nombre: string, docs: DocPrueba[]) {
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
  return p;
}

const abrirDoc = (page: Page, proyecto: string, archivo: string) =>
  proyectoEnArbol(page, proyecto).getByRole("button", { name: new RegExp(`^${archivo.replace(".", "\\.")}`) }).click();

const dibujado = (page: Page) => page.locator("[data-motor='konva'][data-listo='1']");

async function convertirA(page: Page, destino: string) {
  await page.getByRole("button", { name: "Convertir a…" }).click();
  await page.getByRole("menuitem", { name: destino }).click();
}

test("un .seq se abre como documento «diagrams», se dibuja y se edita con el texto", async ({ page }) => {
  const p = await proyectoCon(page, "SeqAbrir", [{ archivo: "flujo.seq", tipo: "diagrams", texto: FLUJO }]);
  await abrirDoc(page, "SeqAbrir", "flujo.seq");
  await expect(editor(page)).toContainText("A->>B: pedir");
  await expect(dibujado(page)).toBeVisible({ timeout: 20_000 });
  // Edición y guardado: el texto llega a disco con la sintaxis propia.
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type("A->>B: confirmar\n");
  await expect(editor(page)).toContainText("A->>B: confirmar");
  await page.keyboard.press("Control+s");
  await expect.poll(() => readFileSync(join(p.carpeta, "modelos", "flujo.seq"), "utf8")).toContain("A->>B: confirmar");
  await expect(dibujado(page)).toBeVisible();
});

test("un .seq con error de sintaxis conserva el texto y muestra el problema", async ({ page }) => {
  await proyectoCon(page, "SeqError", [{ archivo: "roto.seq", tipo: "diagrams", texto: "participant A\nesto no es una secuencia @@@\n" }]);
  await abrirDoc(page, "SeqError", "roto.seq");
  await expect(editor(page)).toContainText("esto no es una secuencia");
  await expect(page.locator("[data-region='UI-REG-009']")).toContainText(/SEQ-/, { timeout: 15_000 });
});

// 007 H-1: la sintaxis la fija el tipo del documento, no el contenido.
test("un .puml sin @startuml se trata como PlantUML (diagnóstico) y un .seq con @startuml, como Diagrams", async ({ page }) => {
  await proyectoCon(page, "SeqTipo", [
    { archivo: "sin-inicio.puml", tipo: "plantuml", texto: "participant A\nparticipant B\nA -> B : pedir\n" },
    { archivo: "con-inicio.seq", tipo: "diagrams", texto: "@startuml\nparticipant A\nA -> A : x\n@enduml\n" },
  ]);
  const problemas = page.locator("[data-region='UI-REG-009']");
  // Con el tipo plantuml, la falta de @startuml es un problema del analizador de PlantUML y no se dibuja una escena inventada.
  await abrirDoc(page, "SeqTipo", "sin-inicio.puml");
  await expect(editor(page)).toContainText("A -> B : pedir");
  await expect(problemas).toContainText(/SEQ-/, { timeout: 15_000 });
  await expect(dibujado(page)).toHaveCount(0);
  // Con el tipo diagrams, un @startuml no se lee como PlantUML: no hay escena ni se ofrece su corrección de @enduml.
  await abrirDoc(page, "SeqTipo", "con-inicio.seq");
  await expect(editor(page)).toContainText("@startuml");
  await expect(problemas).toContainText(/SEQ-/, { timeout: 15_000 });
  await expect(dibujado(page)).toHaveCount(0);
});

test("la búsqueda en el proyecto encuentra texto de un .seq", async ({ page }) => {
  await proyectoCon(page, "SeqBuscar", [{ archivo: "flujo.seq", tipo: "diagrams", texto: FLUJO }]);
  await abrirDoc(page, "SeqBuscar", "flujo.seq");
  await editor(page).click();
  await page.keyboard.press("Control+Shift+f");
  const campo = page.getByRole("searchbox", { name: "Texto a buscar" });
  await campo.fill("responder");
  await campo.press("Enter");
  await expect(page.getByText(/coincidencias? en \d+ documentos?/)).toBeVisible({ timeout: 15_000 });
  await page.getByRole("button", { name: /Ir a flujo\.seq — SeqBuscar:/ }).last().click();
  await expect(editor(page)).toBeFocused();
});

test("el .seq se exporta a PNG como el resto de secuencias", async ({ page }) => {
  await proyectoCon(page, "SeqExportar", [{ archivo: "flujo.seq", tipo: "diagrams", texto: FLUJO }]);
  await abrirDoc(page, "SeqExportar", "flujo.seq");
  await expect(dibujado(page)).toBeVisible({ timeout: 20_000 });
  const salida = join(datos(), "salidas", `seq-${Date.now()}`).replace(/\\/g, "/");
  mkdirSync(salida, { recursive: true });
  await page.keyboard.press("Control+e");
  const d = page.getByRole("dialog", { name: "Exportar" });
  await expect(d).toBeVisible();
  await d.getByLabel("Carpeta de destino").fill(salida);
  await d.getByRole("button", { name: "Exportar", exact: true }).click();
  await expect(d.getByText(/^Exportado en /)).toBeVisible({ timeout: 40_000 });
  const png = join(salida, "modelos", "flujo.png");
  expect(existsSync(png)).toBe(true);
  expect(readFileSync(png).subarray(0, 4).toString("latin1")).toBe("\x89PNG");
});

test("Nuevo documento ofrece «Diagrams (.seq)» y lo crea dibujable", async ({ page }) => {
  await page.getByRole("button", { name: "Nuevo documento", exact: true }).click();
  const dialogo = page.getByRole("dialog", { name: "Nuevo documento" });
  const radio = dialogo.getByRole("radio", { name: "Diagrams (.seq)" });
  await dialogo.locator("label", { has: page.getByRole("radio", { name: "Diagrams (.seq)" }) }).click();
  await expect(radio).toBeChecked();
  await dialogo.locator("label").filter({ hasText: "En blanco" }).click();
  await dialogo.getByRole("button", { name: "Crear documento" }).click();
  await expect(dialogo).toBeHidden();
  await expect(editor(page)).toBeVisible();
  await editor(page).click();
  await page.keyboard.type("participant A\nparticipant B\nA->>B: hola\n");
  await expect(dibujado(page)).toBeVisible({ timeout: 20_000 });
});

test("convertir en ambos sentidos: .seq → Mermaid y Mermaid → Diagrams crean documentos nuevos", async ({ page }) => {
  const p = await proyectoCon(page, "SeqConvertir", [
    { archivo: "flujo.seq", tipo: "diagrams", texto: FLUJO },
    { archivo: "pedido.mmd", tipo: "mermaid", texto: "sequenceDiagram\n  participant A\n  participant B\n  A->>B: pedir\n" },
  ]);
  await abrirDoc(page, "SeqConvertir", "flujo.seq");
  await expect(editor(page)).toBeVisible();
  const antes = await page.getByRole("tab").count();
  await convertirA(page, "Mermaid");
  await expect(page.getByRole("status").filter({ hasText: "Documento convertido creado" })).toBeVisible();
  await expect(page.getByRole("tab")).toHaveCount(antes + 1);
  await expect(editor(page)).toContainText("sequenceDiagram");

  await abrirDoc(page, "SeqConvertir", "pedido.mmd");
  await expect(editor(page)).toContainText("A->>B: pedir");
  await convertirA(page, "Diagrams");
  await expect(page.getByRole("status").filter({ hasText: "Documento convertido creado" })).toBeVisible();
  await expect(page.getByRole("tab")).toHaveCount(antes + 3);
  // La fuente de origen no cambia (CA-108).
  expect(readFileSync(join(p.carpeta, "modelos", "flujo.seq"), "utf8")).toBe(FLUJO);
});

test("PlantUML con pérdidas → Diagrams pide revisión y Crear produce un documento Diagrams", async ({ page }) => {
  await proyectoCon(page, "SeqRevision", [{ archivo: "pedido.puml", tipo: "plantuml", texto: PLANTUML_CON_PERDIDAS }]);
  await abrirDoc(page, "SeqRevision", "pedido.puml");
  await expect(editor(page)).toBeVisible();
  const antes = await page.getByRole("tab").count();
  await convertirA(page, "Diagrams");
  const revision = page.getByRole("region", { name: /Conversión: pedido\.puml → Diagrams/ });
  await expect(revision).toBeVisible();
  await revision.getByRole("button", { name: "Crear documento convertido" }).click();
  await expect(page.getByRole("tab")).toHaveCount(antes + 1);
  await expect(editor(page)).toContainText("A->>B: pedir");
});
