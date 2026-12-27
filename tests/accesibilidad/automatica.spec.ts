// 017 T016 · axe-core sobre las pantallas principales en los dos temas. Cubre
// las reglas WCAG 2.x A y AA, incluida `target-size` (2.5.8), que viene
// desactivada. No acredita por sí sola ningún criterio: los recorridos manuales
// (T017) siguen siendo necesarios (criterios.md).
import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { abrir, abrirPreferencias, categoria, fijarSistema } from "../e2e/ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, crearEnBlanco, editor, proyectoEnArbol, renombrar } from "../e2e/proyectos/ayuda";

test.setTimeout(90_000);

const ETIQUETAS = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22a", "wcag22aa"];

async function revisar(page: Page, pantalla: string, incluir?: string) {
  // A media entrada, la opacidad mezcla los colores con el fondo y axe mide un
  // contraste que no es el final. Las animaciones sin fin no cuentan.
  await page.evaluate(() => Promise.all(document.getAnimations()
    .filter((a) => a.effect?.getComputedTiming().endTime !== Infinity)
    .map((a) => a.finished.catch(() => {}))));
  const axe = new AxeBuilder({ page });
  if (incluir) axe.include(incluir);
  const r = await axe.options({ runOnly: { type: "tag", values: ETIQUETAS }, rules: { "target-size": { enabled: true } } }).analyze();
  const resumen = r.violations.map((v) => ({ regla: v.id, impacto: v.impact, criterios: v.tags.filter((t) => /^wcag\d{3,}$/.test(t)), nodos: v.nodes.map((n) => `${n.target.join(" ")} · ${n.failureSummary?.split("\n").slice(1, 3).join(" ").trim()}`) }));
  await test.info().attach(`axe-${pantalla}.json`, { body: JSON.stringify({ violaciones: resumen, incompletas: r.incomplete.map((x) => x.id), superadas: r.passes.map((x) => x.id) }, null, 2), contentType: "application/json" });
  expect.soft(resumen, pantalla).toEqual([]);
  expect(r.passes.length, `${pantalla}: axe debe haber evaluado reglas`).toBeGreaterThan(5);
}

async function abrirProyecto(page: Page, nombre: string) {
  const p = copiaProyecto(nombre);
  writeFileSync(p.documento, "Table clientes {\n  id integer [pk]\n  nombre varchar\n}\n\nTable pedidos {\n  id integer [pk]\n  cliente_id integer [ref: > clientes.id]\n}\n");
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
}

for (const tema of ["claro", "oscuro"] as const) {
  test.describe(`tema ${tema}`, () => {
    test.beforeEach(async ({ page }) => {
      fijarSistema({ tema });
      await abrir(page);
      await expect(page.locator("html")).toHaveAttribute("data-theme", tema === "claro" ? "light" : "dark");
    });
    test.afterEach(async ({ page }) => {
      await cerrarTodo(page);
      fijarSistema({});
    });

    test("Inicio y Preferencias", async ({ page }) => {
      await revisar(page, "inicio");
      // UI-DEC-044: con recientes, uno disponible y otro que ya no está.
      await abrirCarpeta(page, copiaProyecto(`Reciente${tema}`).carpeta);
      const movido = copiaProyecto(`Movido${tema}`).carpeta;
      await abrirCarpeta(page, movido);
      await renombrar(movido, `${movido}-nuevo`);
      await page.reload();
      await expect(page.locator("[data-reciente='no-disponible']").first()).toBeVisible();
      await revisar(page, "inicio con recientes");
      await abrirPreferencias(page);
      await revisar(page, "preferencias");
    });

    test("documento con editor, lienzo, inspector y estructura", async ({ page }) => {
      await abrirProyecto(page, `Acceso${tema}`);
      await revisar(page, "documento");
      await page.locator(".svelte-flow__node").first().click();
      await revisar(page, "documento con selección");
      // 006 RF-055h: la columna seleccionada, su inspector y la vista estructurada.
      await page.locator(".svelte-flow__node .nodo__cab").first().click();
      await page.locator(".svelte-flow__node [data-columna]").first().click();
      await expect(page.getByRole("textbox", { name: "Tipo de dato" })).toBeVisible();
      await page.getByRole("button", { name: "Estructura del diagrama" }).click();
      await expect(page.getByRole("treeitem", { name: /^columna / }).first()).toBeVisible();
      await revisar(page, "documento con una columna seleccionada");
    });

    test("Paleta de órdenes", async ({ page }) => {
      await page.keyboard.press("Control+Shift+P");
      await expect(page.getByRole("combobox", { name: "Buscar una orden" })).toBeFocused();
      await revisar(page, "paleta");
      await page.keyboard.press("Escape");
    });

    test("Preferencias, Almacenamiento", async ({ page }) => {
      await abrirPreferencias(page);
      await categoria(page, "Almacenamiento");
      await expect(page.getByRole("heading", { name: "Límites del historial" })).toBeVisible();
      await expect(page.getByRole("heading", { name: "Cachés e índices" })).toBeVisible();
      await expect(page.getByRole("heading", { name: "Cambios apartados" })).toBeVisible();
      await revisar(page, "almacenamiento");
    });

    test("Buscar y Exportar", async ({ page }) => {
      await abrirProyecto(page, `Panel${tema}`);
      await editor(page).click();
      await page.keyboard.press("Control+Shift+f");
      await page.getByRole("searchbox", { name: "Texto a buscar" }).fill("clientes");
      await page.keyboard.press("Enter");
      await expect(page.getByText(/coincidencias? en \d+ documentos?/)).toBeVisible({ timeout: 15_000 });
      await revisar(page, "buscar");
      await page.keyboard.press("Control+e");
      await expect(page.getByRole("dialog")).toBeVisible();
      await revisar(page, "exportar");
      await page.getByRole("button", { name: "Publicar documentación…" }).click();
      await expect(page.getByRole("heading", { name: "Publicar documentación" })).toBeFocused();
      await revisar(page, "publicación");
    });

    test("Conexiones y nueva conexión", async ({ page }) => {
      await page.getByRole("button", { name: "Conexiones", exact: true }).click();
      await page.getByRole("button", { name: "Nueva conexión" }).click();
      const dialogo = page.getByRole("dialog");
      await expect(dialogo).toBeVisible();
      for (const pestana of await dialogo.getByRole("tab").all()) {
        await pestana.click();
        await revisar(page, `conexión, ${await pestana.innerText()}`);
      }
      await page.keyboard.press("Escape");
      await revisar(page, "conexiones");
    });

    test("Historial, avisos, comparación, correspondencias y migración", async ({ page }) => {
      const nombre = `Migra${tema}`;
      const p = copiaProyecto(nombre);
      writeFileSync(p.documento, "Table cliente {\n  id integer [pk]\n  apodo varchar(80)\n}\n");
      writeFileSync(join(p.carpeta, "modelos", "anterior.dbml"), "Table persona {\n  codigo bigint [pk]\n}\n");
      const manifiesto = join(p.carpeta, "manifest.json");
      const m = JSON.parse(readFileSync(manifiesto, "utf8"));
      m.documentos.push({ ...m.documentos[0], id: randomUUID(), ruta: "modelos/anterior.dbml" });
      writeFileSync(manifiesto, JSON.stringify(m, null, 2));
      await abrirCarpeta(page, p.carpeta);
      await conceder(page, nombre, { escritura: true });
      await abrirDocumento(page, nombre);
      await expect(editor(page)).toBeVisible();
      await page.getByRole("button", { name: "Historial", exact: true }).click();
      await expect(page.getByRole("region", { name: "Historial del documento" })).toBeVisible();
      await revisar(page, "historial");

      await page.getByRole("button", { name: "Cambios del catálogo" }).click();
      await revisar(page, "avisos");
      await page.getByRole("button", { name: "Comparar y migrar" }).click();
      const pantalla = page.locator('[data-pantalla="migracion"]');
      await pantalla.getByLabel(/^Modelo/).selectOption({ label: "modelos/ventas.dbml" });
      await pantalla.getByLabel("Estado actual (a actualizar)").selectOption({ label: "modelos/anterior.dbml" });
      await pantalla.getByRole("button", { name: "Comparar", exact: true }).click();
      await pantalla.getByLabel("Elemento actual").selectOption({ label: "persona" });
      await pantalla.getByLabel("Elemento del modelo").selectOption({ label: "cliente" });
      await pantalla.getByRole("button", { name: "Vincular", exact: true }).click();
      await expect(pantalla.getByRole("list", { name: "Correspondencias" })).toContainText("Confirmada");
      await revisar(page, "comparación");
      await pantalla.getByRole("navigation", { name: "Pasos" }).getByRole("button", { name: "Correspondencias" }).click();
      await pantalla.getByLabel("Nombre del conjunto").fill("Clientes");
      await pantalla.getByRole("button", { name: "Guardar las confirmadas (1)" }).click();
      await pantalla.getByRole("button", { name: "Aplicar…" }).click();
      await expect(pantalla.getByRole("group", { name: "Efecto de aplicar el conjunto" })).toBeVisible();
      await revisar(page, "correspondencias");
      await pantalla.getByRole("navigation", { name: "Pasos" }).getByRole("button", { name: "Diferencias" }).click();
      await pantalla.getByRole("button", { name: "Preparar migración" }).click();
      await pantalla.getByRole("button", { name: "Simular" }).click();
      await expect(pantalla.getByText(/^Correctas: \d+/)).toBeVisible();
      await revisar(page, "migración");
    });

    test("Nuevo documento y documento .seq (tipo diagrams)", async ({ page }) => {
      await page.getByRole("button", { name: "Nuevo documento", exact: true }).click();
      const dialogo = page.getByRole("dialog", { name: "Nuevo documento" });
      await expect(dialogo.getByRole("radio", { name: "Diagrams (.seq)" })).toBeAttached();
      await revisar(page, "nuevo documento");
      await page.keyboard.press("Escape");
      const nombre = `Seq${tema}`;
      const p = copiaProyecto(nombre);
      writeFileSync(join(p.carpeta, "modelos", "flujo.seq"), "participant A\nparticipant B\nA->>B: pedir\nB-->>A: responder\n");
      const manifiesto = join(p.carpeta, "manifest.json");
      const m = JSON.parse(readFileSync(manifiesto, "utf8"));
      m.documentos.push({ ...m.documentos[0], id: randomUUID(), ruta: "modelos/flujo.seq", tipo: "diagrams" });
      writeFileSync(manifiesto, JSON.stringify(m, null, 2));
      await abrirCarpeta(page, p.carpeta);
      await conceder(page, nombre, { escritura: true });
      await proyectoEnArbol(page, nombre).getByRole("button", { name: /^flujo\.seq/ }).click();
      await expect(editor(page)).toContainText("A->>B: pedir");
      await expect(page.locator("[data-motor='konva'][data-listo='1']")).toBeVisible({ timeout: 20_000 });
      await revisar(page, "documento .seq");
      await page.getByRole("button", { name: "Convertir a…" }).click();
      await expect(page.getByRole("menuitem", { name: "Mermaid" })).toBeVisible();
      await revisar(page, "menú de conversión desde .seq");
    });

    test("Estructura BPMN en árbol", async ({ page }) => {
      const nombre = `Bpmn${tema}`;
      const p = copiaProyecto(nombre);
      const manifiesto = join(p.carpeta, "manifest.json");
      const m = JSON.parse(readFileSync(manifiesto, "utf8"));
      copyFileSync(join(__dirname, "..", "corpus", "bpmn", "pedido.bpmn"), join(p.carpeta, "modelos", "pedido.bpmn"));
      m.documentos.push({ ...m.documentos[0], id: randomUUID(), ruta: "modelos/pedido.bpmn", tipo: "bpmn" });
      writeFileSync(manifiesto, JSON.stringify(m, null, 2));
      await abrirCarpeta(page, p.carpeta);
      await conceder(page, nombre, { escritura: true });
      await proyectoEnArbol(page, nombre).getByRole("button", { name: /^pedido\.bpmn/ }).click();
      await expect(editor(page)).toBeVisible();
      await page.getByRole("button", { name: "Estructura del diagrama" }).click();
      const arbol = page.getByRole("tree", { name: "Estructura del diagrama" });
      await arbol.getByRole("treeitem", { level: 2 }).first().focus();
      await page.keyboard.press("ArrowRight");
      await expect(arbol.getByRole("treeitem", { level: 3 }).first()).toBeVisible();
      await revisar(page, "estructura BPMN en árbol");
    });

    test("Nuevo proyecto, convertir carpeta y añadir al proyecto", async ({ page }) => {
      await page.locator("#documento").getByRole("button", { name: "Nuevo proyecto", exact: true }).click();
      await expect(page.getByRole("dialog", { name: "Nuevo proyecto" })).toBeVisible();
      await revisar(page, "nuevo proyecto");
      await page.keyboard.press("Escape");
      const carpeta = join(process.env.DIAGRAMAS_DATOS!, `convertir-${randomUUID()}`);
      mkdirSync(carpeta);
      writeFileSync(join(carpeta, "a.dbml"), "Table a {}\n");
      await abrirCarpeta(page, carpeta);
      await expect(page.getByRole("dialog", { name: "Convertir la carpeta en proyecto" })).toBeVisible();
      await revisar(page, "convertir carpeta");
      await page.keyboard.press("Escape");
      await crearEnBlanco(page);
      await page.getByRole("button", { name: "Añadir al proyecto…" }).click();
      await expect(page.getByRole("dialog", { name: "Añadir al proyecto" })).toBeVisible();
      await revisar(page, "añadir al proyecto");
      await page.keyboard.press("Escape");
    });

    test("Explorador con las vistas guardadas de un modelo", async ({ page }) => {
      const nombre = `Vistas${tema}`;
      const p = copiaProyecto(nombre);
      await abrirCarpeta(page, p.carpeta);
      await conceder(page, nombre, { escritura: true });
      await abrirDocumento(page, nombre);
      await expect(editor(page)).toBeVisible();
      await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
      await page.locator("[data-region='cinta']").getByRole("button", { name: "Guardar como vista…" }).click();
      const dialogo = page.getByRole("dialog", { name: "Guardar como vista" });
      await dialogo.getByLabel("Nombre de la vista").fill("Resumen");
      await dialogo.getByRole("button", { name: "Guardar vista" }).click();
      await expect(dialogo).toBeHidden();
      await proyectoEnArbol(page, nombre).getByRole("button", { name: /^ventas\.dbml/ }).focus();
      await page.keyboard.press("ArrowRight");
      await expect(page.getByRole("button", { name: "Resumen, vista estática" })).toBeVisible();
      await revisar(page, "explorador con vistas guardadas", '[role="tree"]');
      // 014 T025 (UI-DEC-021): los diálogos de renombrar y borrar.
      const vista = page.getByRole("button", { name: "Resumen, vista estática" });
      await vista.focus();
      await page.keyboard.press("F2");
      await expect(page.getByRole("dialog", { name: "Renombrar vista" })).toBeVisible();
      await revisar(page, "diálogo de renombrar una vista", '[role="dialog"]');
      await page.keyboard.press("Escape");
      await vista.focus();
      await page.keyboard.press("Delete");
      await expect(page.getByRole("dialog", { name: "Borrar vista" })).toBeVisible();
      await revisar(page, "diálogo de borrar una vista", '[role="dialog"]');
      await page.keyboard.press("Escape");
    });

    test("Revisión de una conversión", async ({ page }) => {
      const nombre = `Convierte${tema}`;
      const p = copiaProyecto(nombre);
      writeFileSync(join(p.carpeta, "modelos", "pedido.puml"), "@startuml\nparticipant A\nparticipant B\n== Inicio ==\nA -> B : pedir\n@enduml\n");
      const manifiesto = join(p.carpeta, "manifest.json");
      const m = JSON.parse(readFileSync(manifiesto, "utf8"));
      m.documentos.push({ ...m.documentos[0], id: randomUUID(), ruta: "modelos/pedido.puml", tipo: "plantuml" });
      writeFileSync(manifiesto, JSON.stringify(m, null, 2));
      await abrirCarpeta(page, p.carpeta);
      await conceder(page, nombre, { escritura: true });
      await proyectoEnArbol(page, nombre).getByRole("button", { name: /^pedido\.puml/ }).click();
      await expect(editor(page)).toBeVisible();
      await page.getByRole("button", { name: "Convertir a…" }).click();
      await revisar(page, "menú de conversión");
      await page.getByRole("menuitem", { name: "Mermaid" }).click();
      await expect(page.getByRole("region", { name: /^Conversión: / })).toBeVisible();
      await revisar(page, "conversión");
    });
  });
}
