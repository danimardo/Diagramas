// 007 · UI-TEST-035 a UI-TEST-039 contra la server build con el Go real (T018).
// Lo que exige Narrador o una ventana nativa no se prueba aquí: se comprueban
// los nombres accesibles y el recorrido por teclado de la revisión (UI-SCR-019).
import { expect, test, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { abrir, abrirPreferencias, categoria } from "./ayuda";
import { abrirCarpeta, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol, textoSeleccionado } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

const CON_PERDIDAS = `@startuml
participant A
participant B
== Inicio ==
A -> B : pedir
...
B --> A : responder
@enduml
`;

const SIN_PERDIDAS = `sequenceDiagram
  participant A
  participant B
  A->>B: pedir
  B-->>A: responder
`;

const CON_INCLUDE = `@startuml
!include C:/Windows/win.ini
A -> B : hola
@enduml
`;

const CLASES = `@startuml
class Pedido {
  +id : int
}
Pedido --> Linea
@enduml
`;

interface DocPrueba {
  archivo: string;
  tipo: "plantuml" | "mermaid";
  texto: string;
}

/** Proyecto que contiene solo los documentos indicados; concede escritura. */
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

const pestanas = (page: Page) => page.getByRole("tab");

async function convertirA(page: Page, destino: string) {
  await page.getByRole("button", { name: "Convertir a…" }).click();
  await page.getByRole("menuitem", { name: destino }).click();
}

test("UI-TEST-035: convertir un PlantUML con pérdidas lista cada aviso con su línea y Cancelar no crea ni modifica nada", async ({ page }) => {
  const p = await proyectoCon(page, "ConversionPerdidas", [{ archivo: "pedido.puml", tipo: "plantuml", texto: CON_PERDIDAS }]);
  await abrirDoc(page, "ConversionPerdidas", "pedido.puml");
  await expect(editor(page)).toBeVisible();
  const antes = await pestanas(page).count();

  await convertirA(page, "Mermaid");
  const revision = page.getByRole("region", { name: /Conversión: pedido\.puml → Mermaid/ });
  await expect(revision).toBeVisible();
  await expect(revision.getByRole("heading", { name: /Perdidas \(\d+\)/ })).toBeVisible();
  await expect(revision.getByRole("button", { name: /Divisor|divisor/ }).first()).toContainText("línea 4");
  await expect(revision.getByText(/La fuente no se modifica/)).toBeVisible();
  await expect(revision.getByTestId("conversion-resultado")).toContainText("sequenceDiagram");

  await revision.getByRole("button", { name: "Cancelar" }).click();
  await expect(revision).toBeHidden();
  await expect(pestanas(page)).toHaveCount(antes);
  expect(readFileSync(join(p.carpeta, "modelos", "pedido.puml"), "utf8")).toBe(CON_PERDIDAS);
  await expect(editor(page)).toContainText("== Inicio ==");
});

test("UI-TEST-035 (crear): con avisos, Crear documento convertido abre un documento nuevo sin ruta y la fuente no cambia", async ({ page }) => {
  const p = await proyectoCon(page, "ConversionCrear", [{ archivo: "pedido.puml", tipo: "plantuml", texto: CON_PERDIDAS }]);
  await abrirDoc(page, "ConversionCrear", "pedido.puml");
  await expect(editor(page)).toBeVisible();
  const antes = await pestanas(page).count();
  await convertirA(page, "Mermaid");
  await page.getByRole("button", { name: "Crear documento convertido" }).click();
  await expect(page.getByRole("status").filter({ hasText: "Documento convertido creado" })).toBeVisible();
  await expect(pestanas(page)).toHaveCount(antes + 1);
  await expect(editor(page)).toContainText("sequenceDiagram");
  expect(readFileSync(join(p.carpeta, "modelos", "pedido.puml"), "utf8")).toBe(CON_PERDIDAS);
});

test("UI-TEST-036: un Mermaid sin pérdidas se convierte a PlantUML sin revisión y se abre el documento nuevo", async ({ page }) => {
  await proyectoCon(page, "ConversionLimpia", [{ archivo: "pedido.mmd", tipo: "mermaid", texto: SIN_PERDIDAS }]);
  await abrirDoc(page, "ConversionLimpia", "pedido.mmd");
  await expect(editor(page)).toBeVisible();
  const antes = await pestanas(page).count();
  await convertirA(page, "PlantUML");
  await expect(page.getByRole("region", { name: /Conversión:/ })).toBeHidden();
  await expect(pestanas(page)).toHaveCount(antes + 1);
  await expect(editor(page)).toContainText("@startuml");
  await expect(page.getByRole("status").filter({ hasText: "Documento convertido creado" })).toBeVisible();
});

test("UI-TEST-037: sin Java la sección PlantUML de Preferencias indica el motivo y la edición de PlantUML sigue funcionando", async ({ page }) => {
  await proyectoCon(page, "SinJava", [{ archivo: "pedido.puml", tipo: "plantuml", texto: CON_PERDIDAS }]);
  await abrirPreferencias(page);
  await categoria(page, "Editor");
  const seccion = page.getByRole("region", { name: "PlantUML" });
  await expect(seccion.getByRole("status").first()).toContainText("Motor oficial no configurado: el adaptador integrado sigue activo.");
  await seccion.getByRole("textbox", { name: "Ruta de java.exe" }).fill("C:\\no-existe\\java.exe");
  await seccion.getByRole("textbox", { name: "Ruta del archivo .jar de PlantUML" }).fill("C:\\no-existe\\plantuml.jar");
  await seccion.getByRole("button", { name: "Guardar" }).click();
  await expect(seccion.getByRole("alert")).not.toBeEmpty();
  // La edición de secuencias PlantUML no depende del motor oficial.
  await abrirDoc(page, "SinJava", "pedido.puml");
  await expect(editor(page)).toBeVisible();
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type("\n' nota\n");
  await expect(editor(page)).toContainText("' nota");
});

test("UI-TEST-038: un !include es un error en su línea y un diagrama de clases recibe el diagnóstico de tipo no admitido", async ({ page }) => {
  await proyectoCon(page, "Hostiles", [
    { archivo: "incluye.puml", tipo: "plantuml", texto: CON_INCLUDE },
    { archivo: "clases.puml", tipo: "plantuml", texto: CLASES },
  ]);
  const problemas = page.locator("[data-region='UI-REG-009']");
  await abrirDoc(page, "Hostiles", "incluye.puml");
  await expect(editor(page)).toBeVisible();
  await expect(problemas).toContainText(/directiva/, { timeout: 15_000 });
  // El problema señala su línea: «Ir al problema» selecciona la directiva en el editor.
  await problemas.getByRole("button", { name: /SEQ-DIRECTIVA-RECHAZADA/ }).click();
  expect(await textoSeleccionado(page)).toContain("!include");
  await abrirDoc(page, "Hostiles", "clases.puml");
  await expect(problemas).toContainText(/no se admite/, { timeout: 15_000 });
});

test("UI-TEST-039: la revisión se recorre con teclado y cada aviso anuncia grupo, construcción y línea", async ({ page }) => {
  await proyectoCon(page, "ConversionTeclado", [{ archivo: "pedido.puml", tipo: "plantuml", texto: CON_PERDIDAS }]);
  await abrirDoc(page, "ConversionTeclado", "pedido.puml");
  await expect(editor(page)).toBeVisible();
  const boton = page.getByRole("button", { name: "Convertir a…" });
  await boton.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("menuitem", { name: "Mermaid" })).toBeFocused();
  await page.keyboard.press("Enter");
  const revision = page.getByRole("region", { name: /Conversión:/ });
  const avisos = revision.getByRole("button", { name: /línea \d+/ });
  await expect(avisos.first()).toBeFocused();
  await expect(avisos.first()).toHaveAccessibleName(/^(Perdidas|Degradadas) \(\d+\): .+, línea \d+\. .+/);
  const total = await avisos.count();
  if (total > 1) {
    await page.keyboard.press("ArrowDown");
    await expect(avisos.nth(1)).toBeFocused();
  }
  await page.keyboard.press("Enter");
  await expect(revision.getByTestId("conversion-origen").locator("li[aria-current='true']")).toBeFocused();
});
