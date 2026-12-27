// 004 · UI-TEST-014 a 018 contra la server build con el Go real (T016): edición
// enlazada a la fuente, deshacer de Go, buscador del documento, autocompletado,
// plegado de DBML y actividad Buscar, y los UI-TEST-014 a 019 de la ui-spec
// (contraste en ambos temas, error subrayado, F8, Ctrl+., Buscar con el lienzo,
// expresión no válida y corrección antes del primer diagnóstico). Los cuatro
// niveles de gravedad y la respuesta tardía de una revisión anterior se
// provocan con dobles en el componente (diagnosticos.test.ts, Editor.test.ts):
// la server build solo emite errores. El anuncio de Narrador es reserva humana.
import { expect, test, type Page } from "@playwright/test";
import { readFileSync, writeFileSync } from "node:fs";
import { abrir, fijarSistema } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

async function abrirEditable(page: Page, nombre: string) {
  const p = copiaProyecto(nombre);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  return p;
}

test("UI-TEST-014: el texto se resalta, se edita y llega a Go y a disco", async ({ page }) => {
  const { documento } = await abrirEditable(page, "Edicion");
  // Resaltado: «Table» no es texto plano sino un token con estilo propio.
  await expect(page.locator(".cm-line span").filter({ hasText: /^Table$/ }).first()).toBeVisible();
  await editor(page).click();
  await page.keyboard.press("Control+End");
  // Un comentario: sin sugerencias que se coman la tecla Entrar al teclear deprisa.
  await page.keyboard.type("\n// nota extra\n");
  await page.keyboard.press("Control+s");
  await expect.poll(() => readFileSync(documento, "utf8")).toContain("// nota extra");
  await expect(page.getByRole("tab", { name: /ventas\.dbml/ })).not.toHaveAttribute("data-estado-documento", "modificado");
});

test("UI-TEST-015: Ctrl+Z y Ctrl+Y usan el historial de Go", async ({ page }) => {
  await abrirEditable(page, "Historia");
  await editor(page).click();
  await page.keyboard.press("Control+Home");
  // Sin espacios ni saltos de línea: cada uno abre un paso de deshacer y cuántas
  // pulsaciones caben en cada petición depende de lo que tarde Go en responder.
  await page.keyboard.type("//nota");
  await expect(editor(page)).toContainText("//nota");
  // La pausa cierra el grupo de deshacer.
  await page.waitForTimeout(1300);
  await page.keyboard.press("Control+z");
  await expect(editor(page)).not.toContainText("//nota");
  await page.keyboard.press("Control+y");
  await expect(editor(page)).toContainText("//nota");
});

test("UI-TEST-016: Ctrl+F busca en el documento con recuento y Escape devuelve el foco al texto", async ({ page }) => {
  await abrirEditable(page, "Buscador");
  await editor(page).click();
  await page.keyboard.press("Control+f");
  const buscador = page.getByRole("search", { name: "Buscador del documento" });
  await expect(buscador).toBeVisible();
  const campo = buscador.getByRole("searchbox", { name: "Buscar en el documento" });
  await expect(campo).toBeFocused();
  await campo.fill("integer");
  await expect(buscador.getByRole("status")).toContainText(/\d+ de 3/);
  await campo.press("Enter");
  await expect(buscador.getByRole("status")).toContainText("1 de 3");
  await campo.press("Enter");
  await expect(buscador.getByRole("status")).toContainText("2 de 3");
  await campo.press("Shift+Enter");
  await expect(buscador.getByRole("status")).toContainText("1 de 3");
  await campo.press("Escape");
  await expect(buscador).toBeHidden();
  await expect(editor(page)).toBeFocused();
});

test("PAR-037: el autocompletado ofrece tablas y columnas del documento", async ({ page }) => {
  await abrirEditable(page, "Completar");
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type("\nRef: ped");
  const lista = page.getByRole("listbox");
  await expect(lista).toContainText("pedidos");
  // CodeMirror ignora Entrar en los primeros 75 ms de la lista para no aceptar sin querer.
  await page.waitForTimeout(200);
  await page.keyboard.press("Enter");
  await page.keyboard.type(".");
  await expect(page.getByRole("listbox")).toContainText("cliente_id");
  await page.keyboard.press("Escape");
});

test("PAR-038: los bloques de tabla se pliegan y se despliegan desde el margen", async ({ page }) => {
  await abrirEditable(page, "Plegar");
  const pliegues = page.locator(".cm-foldGutter span[title='Plegar línea']");
  await expect(pliegues.first()).toBeVisible();
  await pliegues.first().click();
  await expect(page.locator(".cm-foldPlaceholder")).toHaveCount(1);
  await expect(editor(page)).not.toContainText("nombre varchar");
  await page.locator(".cm-foldPlaceholder").click();
  await expect(editor(page)).toContainText("nombre varchar");
});

test("UI-TEST-017/018: la actividad Buscar agrupa resultados, avisa de una expresión no válida y navega", async ({ page }) => {
  await abrirEditable(page, "Proyecto");
  await editor(page).click();
  await page.keyboard.press("Control+Shift+f");
  const campo = page.getByRole("searchbox", { name: "Texto a buscar" });
  await expect(campo).toBeFocused();

  // Expresión no válida: mensaje bajo el campo y ninguna búsqueda.
  const regex = page.locator("label").filter({ hasText: "Expresión regular" });
  await regex.click();
  await campo.fill("([");
  await expect(page.getByRole("alert").filter({ hasText: "no es válida" })).toBeVisible();
  await expect(page.locator("[data-buscar]").getByRole("button", { name: "Buscar", exact: true })).toBeDisabled();
  await regex.click();

  await campo.fill("clientes");
  await campo.press("Enter");
  await expect(page.getByText(/coincidencias? en \d+ documentos?/)).toBeVisible({ timeout: 15_000 });
  const resultado = page.getByRole("button", { name: /Ir a ventas\.dbml — Proyecto:/ }).last();
  await resultado.click();
  await expect(editor(page)).toBeFocused();
});

test("Escenario 6 (respuesta obsoleta): dos vistas del mismo documento convergen sin perder lo tecleado", async ({ page, context }) => {
  const { carpeta, documento } = await abrirEditable(page, "DosVistas");
  const otra = await context.newPage();
  await abrir(otra);
  await abrirCarpeta(otra, carpeta);
  await abrirDocumento(otra, "DosVistas");
  await expect(editor(otra)).toContainText("Table clientes");

  // Cada vista escribe en un punto distinto, casi a la vez.
  await editor(page).click();
  await page.keyboard.press("Control+Home");
  await page.keyboard.type("// desde A\n");
  await editor(otra).click();
  await otra.keyboard.press("Control+End");
  await otra.keyboard.type("// desde B\n");

  for (const p of [page, otra]) {
    await expect(editor(p)).toContainText("// desde A");
    await expect(editor(p)).toContainText("// desde B");
  }
  await page.keyboard.press("Control+s");
  await expect.poll(() => readFileSync(documento, "utf8")).toMatch(/^\/\/ desde A\n[\s\S]*\/\/ desde B\n$/);
  await otra.close();
});

test("desde Inicio, el documento que ya estaba activo se vuelve a mostrar al pulsarlo en el explorador", async ({ page }) => {
  await abrirEditable(page, "VolverAlActivo");
  await page.getByRole("tab", { name: "Inicio", exact: true }).click();
  await expect(editor(page)).toBeHidden();
  await abrirDocumento(page, "VolverAlActivo");
  await expect(editor(page)).toContainText("Table clientes");
});

const ROTO = "\n// comentario\nTable roto {\n  id integer\n  nombre varchar [default: 'x']\n";

async function escribirRoto(page: Page) {
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type(ROTO);
}

/** Contraste WCAG de una clase de token contra el fondo del editor, resuelto con el navegador (admite cualquier formato de color). */
async function contrastes(page: Page): Promise<Record<string, number>> {
  return page.evaluate(() => {
    const rgba = (css: string): [number, number, number, number] => {
      const c = document.createElement("canvas").getContext("2d", { willReadFrequently: true })!;
      c.clearRect(0, 0, 1, 1);
      c.fillStyle = css;
      c.fillRect(0, 0, 1, 1);
      const d = c.getImageData(0, 0, 1, 1).data;
      return [d[0]!, d[1]!, d[2]!, d[3]!];
    };
    const lum = ([r, g, b]: number[]) => {
      const f = (v: number) => ((v /= 255) <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4);
      return 0.2126 * f(r!) + 0.7152 * f(g!) + 0.0722 * f(b!);
    };
    let fondo: [number, number, number, number] = [255, 255, 255, 255];
    for (let e: Element | null = document.querySelector(".cm-editor"); e; e = e.parentElement) {
      const x = rgba(getComputedStyle(e).backgroundColor);
      if (x[3] === 255) {
        fondo = x;
        break;
      }
    }
    const razon = (el: Element) => {
      const t = lum(rgba(getComputedStyle(el).color));
      const b = lum(fondo);
      return (Math.max(t, b) + 0.05) / (Math.min(t, b) + 0.05);
    };
    const spans = [...document.querySelectorAll(".cm-content .cm-line span")];
    const buscar = (f: (t: string) => boolean) => spans.reverse().find((x) => x.children.length === 0 && f(x.textContent ?? ""));
    const out: Record<string, number> = {};
    const palabra = buscar((t) => t === "Table");
    const literal = buscar((t) => t.includes("'x'"));
    const comentario = buscar((t) => t.startsWith("// comentario"));
    if (palabra) out["palabra clave"] = razon(palabra);
    if (literal) out["literal"] = razon(literal);
    if (comentario) out["comentario"] = razon(comentario);
    return out;
  });
}

for (const tema of ["claro", "oscuro"] as const) {
  test(`UI-TEST-014 (${tema}): palabras clave, literales y comentarios se distinguen con 4,5:1 y el error se subraya y desaparece al corregirlo`, async ({ page }) => {
    fijarSistema({ tema });
    try {
      await abrir(page);
      await expect(page.locator("html")).toHaveAttribute("data-theme", tema === "claro" ? "light" : "dark");
      await abrirEditable(page, `Contraste${tema}`);
      await escribirRoto(page);
      await expect.poll(async () => Object.keys(await contrastes(page)).length, { timeout: 15_000 }).toBe(3);
      for (const [nombre, razon] of Object.entries(await contrastes(page))) {
        expect(razon, `${nombre} en tema ${tema}`).toBeGreaterThanOrEqual(4.5);
      }
      // Falta la llave de cierre: el error se subraya en su rango y se retira al corregirlo.
      const error = page.locator(".cm-diag-error").first();
      await expect(error).toBeVisible({ timeout: 15_000 });
      await page.keyboard.type("}\n");
      await expect(page.locator(".cm-diag-error")).toHaveCount(0, { timeout: 15_000 });
    } finally {
      fijarSistema({});
    }
  });
}

test("UI-TEST-015: el error se distingue por su icono y su texto, no solo por el color, y F8 anuncia gravedad y mensaje", async ({ page }) => {
  await abrirEditable(page, "Gravedad");
  await escribirRoto(page);
  const marca = page.locator(".cm-diag-margen .cm-diag-icono-error[data-gravedad='error'] svg");
  await expect(marca.first()).toBeVisible({ timeout: 15_000 });
  await editor(page).click();
  await page.keyboard.press("Control+Home");
  await page.keyboard.press("F8");
  const vivo = page.locator("[data-anuncio]");
  await expect(vivo).toHaveText(/^Error: .+/, { timeout: 5_000 });
});

test("UI-TEST-016: Ctrl+. completa el delimitador, Ctrl+Z lo deshace y no se inventa una clave en la tabla sin ella", async ({ page }) => {
  const { documento } = await abrirEditable(page, "Correccion");
  await escribirRoto(page);
  await expect(page.locator(".cm-diag-error").first()).toBeVisible({ timeout: 15_000 });
  const antes = await editor(page).innerText();
  // El cursor está al final del texto, dentro del rango del error de la llave sin cerrar.
  await page.keyboard.press("Control+.");
  const propuesta = page.getByRole("menuitem").first();
  await expect(propuesta).toBeVisible({ timeout: 10_000 });
  await propuesta.click();
  await expect(page.locator(".cm-diag-error")).toHaveCount(0, { timeout: 15_000 });
  const despues = await editor(page).innerText();
  expect(despues).toContain("}");
  expect(despues).not.toContain("[pk]\n}\n".repeat(2));
  // La tabla sin clave sigue sin clave: la corrección solo añadió el delimitador.
  expect(despues.split("Table roto")[1]).not.toMatch(/\[pk\]|primary key/i);
  await page.keyboard.press("Control+z");
  await expect(editor(page)).not.toContainText(/roto \{[\s\S]*varchar \[default: 'x'\]\s*\}/);
  expect((await editor(page).innerText()).length).toBeLessThan(despues.length);
  expect(antes.length).toBeLessThanOrEqual(despues.length);
  void documento;
});

test("UI-TEST-017: Buscar enfoca el código y resalta el elemento en el lienzo; volver al panel conserva la consulta", async ({ page }) => {
  await abrirEditable(page, "BuscarLienzo");
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
  await editor(page).click();
  await page.keyboard.press("Control+Shift+f");
  const campo = page.getByRole("searchbox", { name: "Texto a buscar" });
  await campo.fill("pedidos");
  await campo.press("Enter");
  await expect(page.getByText(/coincidencias? en \d+ documentos?/)).toBeVisible({ timeout: 15_000 });
  await page.getByRole("button", { name: /Ir a ventas\.dbml — BuscarLienzo:/ }).first().click();
  await expect(editor(page)).toBeFocused();
  await expect(page.locator(".svelte-flow__node.selected").filter({ hasText: "pedidos" })).toBeVisible({ timeout: 10_000 });
  // Cambiar de actividad y volver conserva la consulta y los resultados.
  await page.getByRole("button", { name: "Explorador" }).first().click();
  await page.getByRole("button", { name: "Buscar", exact: true }).first().click();
  await expect(page.getByRole("searchbox", { name: "Texto a buscar" })).toHaveValue("pedidos");
  await expect(page.getByText(/coincidencias? en \d+ documentos?/)).toBeVisible();
});

test("UI-TEST-017: un resultado de un documento sin abrir, de otro proyecto, se ve con su nombre y se abre", async ({ page }) => {
  // La marca es única: el servidor conserva los proyectos de pruebas anteriores.
  const marca = `marca${Date.now()}`;
  const otro = copiaProyecto("SinAbrir");
  writeFileSync(otro.documento, `Table ${marca} {\n  id integer [pk]\n}\n`);
  await abrirCarpeta(page, otro.carpeta);
  await abrirEditable(page, "Delante");
  await page.keyboard.press("Control+Shift+f");
  const campo = page.getByRole("searchbox", { name: "Texto a buscar" });
  await campo.fill(marca);
  await campo.press("Enter");
  await expect(page.locator(".buscar__titulo")).toHaveText("ventas.dbml — SinAbrir (1)", { timeout: 15_000 });
  await page.getByRole("button", { name: `Ir a ventas.dbml — SinAbrir: Table ${marca} {` }).click();
  await expect(page.getByText("DOC-NO-ENCONTRADO")).toHaveCount(0);
  await expect(editor(page)).toContainText(marca);
});

test("UI-TEST-019: un error corregido antes del primer diagnóstico no reaparece ni mueve el cursor", async ({ page }) => {
  await abrirEditable(page, "Tardia");
  await editor(page).click();
  await page.keyboard.press("Control+End");
  // Se introduce el error y se corrige sin dar tiempo al primer diagnóstico.
  await page.keyboard.type("\nTable t {\n  a integer\n", { delay: 0 });
  await page.keyboard.type("}\n", { delay: 0 });
  await page.keyboard.type("// cursor");
  // Pasado el tiempo de los diagnósticos, no queda ningún error y el cursor sigue tras lo escrito.
  await page.waitForTimeout(3_000);
  await expect(page.locator(".cm-diag-error")).toHaveCount(0);
  await page.keyboard.type("!");
  await expect(editor(page)).toContainText("// cursor!");
});
