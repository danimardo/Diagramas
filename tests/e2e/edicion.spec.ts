// 010 · UI-TEST-040 a UI-TEST-044 contra la server build con el Go real (T015).
// Lo que exige una ventana nativa o Narrador (recorrido de T016) no se puede
// probar en navegador: aquí se comprueban los nombres accesibles, las
// descripciones asociadas y el recorrido por teclado.
import { expect, test, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

const VENTAS = `// Clientes de la tienda: clientes
Table clientes {
  id integer [pk]
  nombre varchar
}

Table pedidos {
  id integer [pk]
  cliente_id integer [ref: > clientes.id]
}
`;

// Cada documento DBML se analiza solo: facturas define su propia tabla clientes,
// que es el mismo símbolo para el renombrado del proyecto (RF-049).
const FACTURAS = `Table clientes {
  id integer [pk]
}

Table facturas {
  id integer [pk]
  cliente integer
}

Ref: facturas.cliente > clientes.id // clientes
`;

const NOTAS = `@startuml
participant clientes
clientes -> clientes : hola
@enduml
`;

/** Proyecto con varios documentos; el primero es ventas.dbml. */
function proyecto(nombre: string, extra: { ruta: string; tipo: string; texto: string }[] = []) {
  const p = copiaProyecto(nombre);
  writeFileSync(p.documento, VENTAS);
  const ruta = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(ruta, "utf8"));
  for (const d of extra) {
    writeFileSync(join(p.carpeta, "modelos", d.ruta), d.texto);
    m.documentos.push({ id: randomUUID(), ruta: `modelos/${d.ruta}`, tipo: d.tipo, vinculado: false });
  }
  writeFileSync(ruta, JSON.stringify(m, null, 2));
  return p;
}

async function abrirVentas(page: Page, nombre: string, extra: { ruta: string; tipo: string; texto: string }[] = []) {
  const p = proyecto(nombre, extra);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator(".svelte-flow__node").filter({ hasText: "clientes" }).first()).toBeVisible({ timeout: 15_000 });
  return p;
}

const nodo = (page: Page, texto: string) => page.locator(".svelte-flow__node").filter({ hasText: texto }).first();
const inspector = (page: Page) => page.locator("[data-region='UI-REG-008']");
const panelInferior = (page: Page) => page.locator("[data-region='UI-REG-009']");

async function abrirDeProyecto(page: Page, nombre: string, doc: string) {
  await page.getByRole("treeitem").filter({ has: page.getByText(nombre, { exact: true }) }).getByRole("button", { name: new RegExp(`^${doc}`) }).click();
  // La apertura es asíncrona y el editor anterior sigue en pantalla hasta que
  // Go responde: sin esta espera, lo que se escriba cae en el otro documento.
  await expect(page.getByRole("textbox", { name: `Texto de ${doc}` })).toBeVisible();
}

test("UI-TEST-040 y escenario 1: editar en código y en lienzo, previsualizar, Escape y restaurar deja el estado abandonado como versión recuperable", async ({ page }) => {
  await abrirVentas(page, "HistorialEdicion");
  // Un cambio en el código.
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type("\nTable extra {\n  id integer\n}\n");
  await expect(nodo(page, "extra")).toBeVisible({ timeout: 15_000 });
  // Un cambio en el lienzo: renombrar la tabla con F2.
  await nodo(page, "pedidos").click();
  await page.keyboard.press("F2");
  const campo = inspector(page).getByRole("textbox", { name: "Nuevo nombre de pedidos" });
  await expect(campo).toBeFocused();
  await campo.fill("compras");
  await campo.press("Enter");
  await expect(inspector(page).getByTestId("edicion-informe")).toContainText("Cambios aplicados en 1 documentos.");
  await expect(editor(page)).toContainText("Table compras {");

  // Historial del documento activo, en el panel inferior.
  await page.getByRole("button", { name: "Historial", exact: true }).click();
  const historial = panelInferior(page).getByRole("region", { name: "Historial del documento" });
  await expect(historial).toBeVisible();
  const lista = historial.getByRole("list", { name: /Pasos del historial/ });
  await expect(lista.getByRole("listitem").first()).toContainText("Estado actual");
  await expect(lista.getByText("Refactorización").first()).toBeVisible();
  await expect(lista.getByText("Renombrar").first()).toBeVisible();
  await expect(lista.getByText("Código").first()).toBeVisible();

  // Previsualizar el paso anterior al renombrado: el documento no cambia.
  const previsualizar = lista.getByRole("button", { name: /Previsualizar el estado de las/ });
  await previsualizar.nth(1).click();
  const previa = historial.getByRole("region", { name: "Previsualización del historial" });
  await expect(previa).toBeVisible();
  await expect(previa.getByRole("textbox", { name: "Texto del estado previsualizado" })).toHaveValue(/Table pedidos \{/);
  await expect(editor(page)).toContainText("Table compras {");
  await previa.getByRole("textbox", { name: "Texto del estado previsualizado" }).press("Escape");
  await expect(previa).toBeHidden();
  await expect(editor(page)).toContainText("Table compras {");

  // Restaurar lo aplica y conserva el estado abandonado.
  await previsualizar.nth(1).click();
  await previa.getByRole("button", { name: "Restaurar" }).click();
  await expect(editor(page)).toContainText("Table pedidos {");
  await expect(editor(page)).not.toContainText("Table compras {");
  await expect(historial.getByRole("status")).toContainText("El estado abandonado se conservó como versión recuperable");
  const recuperables = historial.getByTestId("historial-recuperables");
  await expect(recuperables).toContainText("Estado previo a una operación o restauración");
  await recuperables.getByRole("button", { name: /Previsualizar el estado de las/ }).first().click();
  await expect(historial.getByRole("textbox", { name: "Texto del estado previsualizado" })).toHaveValue(/Table compras \{/);
});

const DOCS_RENOMBRADO = [
  { ruta: "facturas.dbml", tipo: "dbml", texto: FACTURAS },
  { ruta: "notas.puml", tipo: "plantuml", texto: NOTAS },
];

test("UI-TEST-041 y escenario 3: renombrar una tabla referenciada en tres documentos, con ocurrencias deshabilitadas con motivo, crea un punto recuperable y se deshace en conjunto", async ({ page }) => {
  await abrirVentas(page, "Renombrado", DOCS_RENOMBRADO);
  await nodo(page, "clientes").click();
  await page.keyboard.press("F2");
  const campo = inspector(page).getByRole("textbox", { name: "Nuevo nombre de clientes" });
  await expect(campo).toBeFocused();
  await campo.fill("cuentas");
  await campo.press("Enter");

  const dialogo = page.getByRole("dialog", { name: "Renombrar clientes → cuentas" });
  await expect(dialogo).toBeVisible();
  await expect(dialogo).toContainText(/ocurrencias en 3 documentos\. Revisa antes de aplicar\./);
  await expect(dialogo).toContainText("Se creará un punto recuperable.");
  // El foco inicial está en la primera casilla marcada.
  await expect(dialogo.getByRole("checkbox").first()).toBeFocused();
  // Las ambiguas y el texto libre no se pueden marcar y dicen por qué (Narrador lee la descripción).
  const ambigua = dialogo.getByRole("checkbox", { name: /participant clientes/ });
  await expect(ambigua).toBeDisabled();
  await expect(ambigua).not.toBeChecked();
  await expect(ambigua).toHaveAccessibleDescription(/Ambigua\./);
  const comentario = dialogo.getByRole("checkbox", { name: /Clientes de la tienda: clientes/ });
  await expect(comentario).toBeDisabled();
  await expect(comentario).toHaveAccessibleDescription(/No se cambia: es texto libre/);
  await dialogo.getByRole("button", { name: /^Aplicar \d+ cambios?$/ }).click();
  await expect(dialogo).toBeHidden();

  await expect(inspector(page).getByTestId("edicion-informe")).toContainText("Cambios aplicados en 2 documentos.");
  await expect(editor(page)).toContainText("Table cuentas {");
  await expect(editor(page)).toContainText("ref: > cuentas.id");
  await expect(editor(page)).toContainText("// Clientes de la tienda: clientes");
  // Un punto recuperable previo a la operación en el historial.
  await page.getByRole("button", { name: "Historial", exact: true }).click();
  await expect(panelInferior(page).getByTestId("historial-recuperables")).toContainText("Estado previo a una operación o restauración");
  // El otro documento cambió solo en lo inequívoco; el comentario no.
  await abrirDeProyecto(page, "Renombrado", "facturas.dbml");
  await expect(editor(page)).toContainText("Ref: facturas.cliente > cuentas.id // clientes");
  await page.getByRole("tab", { name: /^ventas\.dbml/ }).click();

  // Un solo deshacer revierte los dos documentos.
  await inspector(page).getByRole("button", { name: "Deshacer" }).click();
  await expect(inspector(page).getByTestId("edicion-informe")).toContainText("Operación deshecha en todos sus documentos.");
  await expect(editor(page)).toContainText("Table clientes {");
  await page.getByRole("tab", { name: /^facturas\.dbml/ }).click();
  await expect(editor(page)).toContainText("Ref: facturas.cliente > clientes.id");
});

test("UI-TEST-041 (nombre duplicado): el error sale junto al campo y se conserva el nombre anterior", async ({ page }) => {
  const p = await abrirVentas(page, "Duplicado");
  await nodo(page, "clientes").click();
  await page.keyboard.press("F2");
  const campo = inspector(page).getByRole("textbox", { name: "Nuevo nombre de clientes" });
  await campo.fill("pedidos");
  await campo.press("Enter");
  await expect(inspector(page).getByRole("alert").filter({ hasText: "Ya existe un elemento con ese nombre. Se conserva el nombre anterior." })).toBeVisible();
  await expect(campo).toHaveAttribute("aria-invalid", "true");
  await expect(editor(page)).toContainText("Table clientes {");
  expect(readFileSync(p.documento, "utf8")).toBe(VENTAS);
});

test("UI-TEST-042 y escenario 8: una operación que la matriz no admite aparece deshabilitada y su motivo es la descripción accesible del botón", async ({ page }) => {
  await abrirVentas(page, "NoAdmitida");
  await nodo(page, "clientes").click();
  const boton = inspector(page).getByRole("button", { name: "Mover columna" });
  await expect(boton).toBeVisible();
  await expect(boton).toBeDisabled();
  await expect(boton).toHaveAccessibleDescription(/varias interpretaciones en el texto/);
  await expect(inspector(page).getByRole("button", { name: /^Renombrar/ })).toBeEnabled();
});

test("UI-TEST-043 y escenario 7: con la escena obsoleta mover está deshabilitado con motivo, el texto sigue editable y al corregir vuelve la edición gráfica", async ({ page }) => {
  const p = await abrirVentas(page, "Obsoleta");
  await nodo(page, "clientes").click();
  await expect(inspector(page).getByRole("button", { name: "Mover", exact: true })).toBeEnabled();
  // Se rompe la sintaxis: la escena queda obsoleta.
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type("\nTable {\n");
  const mover = inspector(page).getByRole("button", { name: "Mover", exact: true });
  await expect(mover).toBeDisabled({ timeout: 15_000 });
  await expect(mover).toHaveAccessibleDescription("La vista está obsoleta: corrige la fuente");
  await expect(inspector(page).getByRole("button", { name: /^Renombrar/ })).toBeDisabled();
  // El texto sigue editable y la fuente no se sobrescribe.
  await page.keyboard.type("  id integer\n}\n");
  await expect(editor(page)).toContainText("id integer");
  expect(readFileSync(p.documento, "utf8")).toBe(VENTAS);
  // Al corregir, vuelve la edición gráfica.
  await editor(page).fill(VENTAS);
  await expect(mover).toBeEnabled({ timeout: 15_000 });
});

test("UI-TEST-044 (un grupo bloqueado): con un documento en conflicto el diálogo no deja aplicar, nombra el bloqueado y Cancelar conserva la fuente", async ({ page }) => {
  const p = await abrirVentas(page, "Bloqueado", [{ ruta: "facturas.dbml", tipo: "dbml", texto: FACTURAS }]);
  // facturas.dbml queda en conflicto: cambio local y cambio externo.
  await abrirDeProyecto(page, "Bloqueado", "facturas.dbml");
  await editor(page).fill(`${FACTURAS}// local\n`);
  writeFileSync(join(p.carpeta, "modelos", "facturas.dbml"), `${FACTURAS}// externo\n`);
  await editor(page).press("Control+s");
  await expect(page.getByRole("tab", { name: /facturas\.dbml, en conflicto/ })).toBeVisible();
  await page.getByRole("tab", { name: /^ventas\.dbml/ }).click();
  await expect(nodo(page, "clientes")).toBeVisible();
  await nodo(page, "clientes").click();
  await page.keyboard.press("F2");
  const campo = inspector(page).getByRole("textbox", { name: "Nuevo nombre de clientes" });
  await campo.fill("cuentas");
  await campo.press("Enter");
  const dialogo = page.getByRole("dialog", { name: "Renombrar clientes → cuentas" });
  const grupos = dialogo.getByTestId("grupos");
  await expect(grupos).toContainText("Bloqueado");
  await expect(grupos).toContainText("facturas.dbml");
  await expect(grupos).toContainText("el documento tiene un conflicto sin resolver");
  await expect(dialogo).toContainText("Todos los grupos están bloqueados");
  await expect(dialogo.getByRole("button", { name: "Aplicar 0 cambios" })).toBeDisabled();
  await dialogo.getByRole("button", { name: "Cancelar" }).click();
  await expect(dialogo).toBeHidden();
  await expect(editor(page)).toContainText("Table clientes {");
  expect(readFileSync(p.documento, "utf8")).toBe(VENTAS);
});
