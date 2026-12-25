// 011 T023 · UI-TEST-053 a UI-TEST-058 contra la server build con el Go real.
// Son pruebas de navegador: los diálogos nativos del sistema no existen en la
// server build y se sustituyen por la ruta escrita (como en 002).
import { expect, test, type Page } from "@playwright/test";
import { copyFileSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { abrir, datos, fijarSistema } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto } from "./proyectos/ayuda";

// Generar PDF, PNG y SVG con la máquina cargada supera los 30 s por omisión.
test.setTimeout(90_000);

test.afterEach(async ({ page }) => {
  fijarSistema({});
  // Un diálogo abierto por una prueba fallida taparía el cierre de los documentos.
  for (let i = 0; i < 3 && (await page.getByRole("dialog").count()) > 0; i++) await page.keyboard.press("Escape");
  await cerrarTodo(page);
});

let n = 0;
function carpetaSalida(): string {
  const c = join(datos(), "salidas", `s${Date.now()}-${n++}`);
  mkdirSync(c, { recursive: true });
  return c.replace(/\\/g, "/");
}

async function abrirProyecto(page: Page, nombre: string, texto?: string) {
  const p = copiaProyecto(nombre);
  if (texto !== undefined) writeFileSync(p.documento, texto);
  await abrir(page);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(page.getByRole("textbox", { name: /^Texto de / })).toBeVisible();
  return p;
}

const grande = Array.from({ length: 90 }, (_, i) => `Table t${i} {\n  id integer [pk]\n  nombre varchar\n  detalle varchar\n}\n`).join("\n");

test("UI-TEST-053: PNG del documento activo en tres pasos desde Ctrl+E, a 2x", async ({ page }) => {
  await abrirProyecto(page, "ExpPng");
  const salida = carpetaSalida();
  await page.keyboard.press("Control+e"); // paso 1
  const d = page.getByRole("dialog", { name: "Exportar" });
  await expect(d).toBeVisible();
  await expect(d.getByRole("radio", { name: "PNG" })).toBeChecked();
  await expect(d.getByLabel("Escala de la imagen")).toHaveValue("2");
  await d.getByLabel("Carpeta de destino").fill(salida); // paso 2
  await d.getByRole("button", { name: "Exportar", exact: true }).click(); // paso 3
  await expect(d.getByText(/^Exportado en /)).toBeVisible({ timeout: 40_000 });
  const png = join(salida, "modelos", "ventas.png");
  expect(existsSync(png)).toBe(true);
  const b = readFileSync(png);
  expect(b.subarray(0, 4).toString("latin1")).toBe("\x89PNG");
  // 2x: el ancho en píxeles es el doble de la escena más el margen.
  expect(b.readUInt32BE(16)).toBeGreaterThan(300);
});

test("UI-TEST-054: con el gráfico roto los formatos gráficos se deshabilitan con motivo y el consolidado incompleto pide confirmación", async ({ page }) => {
  await abrirProyecto(page, "ExpRoto", "Table {\n");
  const salida = carpetaSalida();
  await page.keyboard.press("Control+e");
  const d = page.getByRole("dialog", { name: "Exportar" });
  await expect(d.getByText(/Los formatos gráficos no están disponibles/)).toBeVisible({ timeout: 15_000 });
  for (const f of ["PNG", "SVG", "PDF", "Draw.io"]) await expect(d.getByRole("radio", { name: f })).toBeDisabled();
  await d.getByRole("button", { name: "Publicar documentación…" }).click();
  const pub = page.getByRole("tabpanel", { name: /^Publicación/ });
  await pub.getByLabel("modelos/ventas.dbml").check({ force: true });
  await pub.getByLabel("Carpeta de destino").fill(salida);
  await pub.getByRole("button", { name: "Calcular el plan" }).click();
  await expect(pub.getByText(/1 gráficos no se pueden producir/)).toBeVisible();
  const generar = pub.getByRole("button", { name: "Generar" });
  await expect(generar).toBeDisabled();
  await pub.getByLabel("Generar de todos modos (incompleto)").check({ force: true });
  await generar.click();
  await expect(pub.getByText(/Incompleto/)).toBeVisible({ timeout: 60_000 });
  expect(existsSync(join(salida, "ExpRoto.pdf"))).toBe(true);
});

test("011 T032 y T033: ancho y dimensiones en PNG, y «de todos modos» exporta un PDF incompleto confirmado", async ({ page }) => {
  await abrirProyecto(page, "ExpOpc");
  const salida = carpetaSalida();
  await page.keyboard.press("Control+e");
  const d = page.getByRole("dialog", { name: "Exportar" });
  await expect(d.getByText(/^Dimensiones: \d+ × \d+ píxeles$/)).toBeVisible({ timeout: 40_000 });
  await d.getByLabel("Anchura (px)").fill("300");
  await expect(d.getByLabel("Escala de la imagen")).toBeDisabled();
  await expect(d.getByText(/^Dimensiones: 300 × \d+ píxeles$/)).toBeVisible({ timeout: 40_000 });
  await d.getByLabel("Carpeta de destino").fill(salida);
  await d.getByRole("button", { name: "Exportar", exact: true }).click();
  await expect(d.getByText(/^Exportado en /)).toBeVisible({ timeout: 40_000 });
  expect(readFileSync(join(salida, "modelos", "ventas.png")).readUInt32BE(16)).toBe(300);
  await page.keyboard.press("Escape");
  await cerrarTodo(page);

  await abrirProyecto(page, "ExpRotoPdf", "Table {\n");
  const salidaRoto = carpetaSalida();
  await page.keyboard.press("Control+e");
  await d.getByRole("button", { name: "Exportar de todos modos (incompleto)" }).click({ timeout: 15_000 });
  await d.getByRole("button", { name: "Confirmar exportación incompleta" }).click();
  await expect(d.getByRole("radio", { name: "PDF" })).toBeChecked();
  await expect(d.getByRole("radio", { name: "PNG" })).toBeDisabled();
  await d.getByLabel("Carpeta de destino").fill(salidaRoto);
  await d.getByRole("button", { name: "Exportar", exact: true }).click();
  await expect(d.getByText(/^Exportado incompleto en /)).toBeVisible({ timeout: 60_000 });
  expect(readFileSync(join(salidaRoto, "modelos", "ventas.pdf")).subarray(0, 5).toString("latin1")).toBe("%PDF-");
});

test("UI-TEST-055: un diagrama grande en A4 con ajuste avisa del texto, ofrece mosaico y muestra las páginas antes de generar", async ({ page }) => {
  await abrirProyecto(page, "ExpGrande", grande);
  const salida = carpetaSalida();
  await page.keyboard.press("Control+e");
  await page.getByRole("button", { name: "Publicar documentación…" }).click();
  const pub = page.getByRole("tabpanel", { name: /^Publicación/ });
  await pub.getByLabel("modelos/ventas.dbml").check({ force: true });
  await pub.getByLabel("Carpeta de destino").fill(salida);
  await pub.getByLabel("Composición").selectOption("ajuste");
  await pub.getByRole("button", { name: "Calcular el plan" }).click();
  await expect(pub.getByText(/El texto quedará en .* pt, por debajo del mínimo de 10 pt/)).toBeVisible({ timeout: 60_000 });
  await expect(pub.getByRole("status").filter({ hasText: /^\d+ páginas$/ })).toBeVisible();
  await expect(pub.getByRole("button", { name: "Generar" })).toBeEnabled();
  await pub.getByRole("button", { name: "Usar mosaico" }).click();
  await expect(pub.getByLabel("Composición")).toHaveValue("mosaico");
  await pub.getByRole("button", { name: "Calcular el plan" }).click();
  const paginas = pub.getByRole("status").filter({ hasText: /^\d+ páginas$/ });
  await expect(paginas).toBeVisible({ timeout: 60_000 });
  expect(Number.parseInt((await paginas.textContent()) ?? "0", 10)).toBeGreaterThan(1);
  expect(existsSync(join(salida, "ExpGrande.pdf"))).toBe(false); // nada se escribe antes de generar
  // UI-SCR-021 es una pestaña: se cambia al documento y la selección se conserva.
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await page.getByRole("tab", { name: /ventas\.dbml/ }).click();
  await expect(pub.getByRole("button", { name: "Generar" })).toHaveCount(0);
  await page.getByRole("tab", { name: "Publicación · ExpGrande" }).click();
  await expect(pub.getByLabel("modelos/ventas.dbml")).toBeChecked();
  await expect(pub.getByRole("button", { name: "Generar" })).toBeDisabled(); // el plan se recalcula
  await pub.getByRole("button", { name: "Cancelar", exact: true }).click();
  await expect(page.getByRole("tab", { name: "Publicación · ExpGrande" })).toHaveCount(0);
});

test("UI-TEST-056: un documento excluido por el perfil aparece marcado y no se puede seleccionar", async ({ page }) => {
  const p = await abrirProyecto(page, "ExpPerfil");
  const perfiles = join(p.carpeta, "perfiles");
  mkdirSync(perfiles, { recursive: true });
  writeFileSync(
    join(perfiles, "publico.json"),
    JSON.stringify({
      formato: "diagramas.perfil",
      version: 1,
      nombre: "publico",
      seleccion: { manual: [] },
      exclusiones: { documentos: ["modelos/ventas.dbml"], fuente: true },
      salida: { formatos: ["pdf"] },
    }),
  );
  await page.keyboard.press("Control+e");
  await page.getByRole("button", { name: "Publicar documentación…" }).click();
  const pub = page.getByRole("tabpanel", { name: /^Publicación/ });
  await expect(pub.getByLabel("Perfil").locator("option", { hasText: "publico" })).toHaveCount(1);
  await pub.getByLabel("Perfil").selectOption("publico");
  const casilla = pub.getByLabel("modelos/ventas.dbml");
  await expect(casilla).toBeDisabled();
  await expect(casilla).not.toBeChecked();
  await expect(pub.getByText("Excluido por el perfil")).toBeVisible();
  await expect(pub.getByLabel("Incluir la fuente de los documentos")).toBeDisabled();
  await expect(pub.getByText("Elige al menos un documento para generar.")).toBeVisible();
});

test("RF-034, CA-034: guardar, reutilizar y borrar un perfil desde Publicación", async ({ page }) => {
  const p = await abrirProyecto(page, "ExpPerfilNuevo");
  const archivo = join(p.carpeta, "perfiles", "cliente.json");
  await page.keyboard.press("Control+e");
  await page.getByRole("button", { name: "Publicar documentación…" }).click();
  const pub = page.getByRole("tabpanel", { name: /^Publicación/ });
  await pub.getByLabel("Carpetas", { exact: true }).fill("modelos");
  const casilla = pub.getByLabel("modelos/ventas.dbml");
  await expect(casilla).toBeChecked();
  await expect(casilla).toBeDisabled();
  await pub.getByRole("button", { name: "Guardar perfil…" }).click();
  await pub.getByLabel("Nombre del perfil").fill("cliente");
  await pub.getByRole("button", { name: "Guardar el perfil" }).click();
  await expect(pub.getByLabel("Perfil", { exact: true })).toHaveValue("cliente");
  const guardado = readFileSync(archivo, "utf8");
  expect(JSON.parse(guardado)).toMatchObject({ nombre: "cliente", seleccion: { dinamica: { carpetas: ["modelos"] } }, exclusiones: { fuente: true } });
  expect(guardado).not.toContain(p.carpeta.replace(/\\/g, "/")); // sin rutas privadas
  // Al volver a la selección manual y elegirlo de nuevo se obtiene lo mismo.
  await pub.getByLabel("Perfil", { exact: true }).selectOption("");
  await expect(pub.getByLabel("Carpetas", { exact: true })).toHaveValue("");
  await pub.getByLabel("Perfil", { exact: true }).selectOption("cliente");
  await expect(pub.getByLabel("Carpetas", { exact: true })).toHaveValue("modelos");
  await expect(casilla).toBeChecked();
  await pub.getByRole("button", { name: "Borrar perfil" }).click();
  await pub.getByRole("button", { name: "Borrar el perfil" }).click();
  await expect(pub.getByLabel("Perfil", { exact: true }).locator("option")).toHaveCount(1);
  expect(existsSync(archivo)).toBe(false);
});

test("UI-TEST-057: un SQL ambiguo pregunta el dialecto, los errores salen en su línea y cancelar no crea nada", async ({ page }) => {
  await abrirProyecto(page, "ImpSql");
  const sql = join(datos(), "salidas", `amb-${Date.now()}.sql`);
  mkdirSync(join(datos(), "salidas"), { recursive: true });
  writeFileSync(sql, "CREATE TABLE clientes (id int, nombre varchar(40), PRIMARY KEY (id));\nCREATE TABLE roto (id int,, );\n");
  const pestanas = await page.getByRole("tab").count();
  await page.getByRole("navigation", { name: "Barra de actividades" }).getByRole("button", { name: "Importar" }).click();
  const d = page.getByRole("dialog", { name: "Importar" });
  await d.getByLabel("Archivo .drawio, .xml o .sql").fill(sql.replace(/\\/g, "/"));
  await d.getByRole("button", { name: "Revisar", exact: true }).click();
  await expect(d.getByText("El SQL puede ser de varios dialectos. Elige el que corresponde:")).toBeVisible({ timeout: 60_000 });
  await d.getByLabel("Dialecto del SQL").selectOption({ index: 0 });
  await d.getByRole("button", { name: "Revisar con este dialecto" }).click();
  await expect(d.getByText("Línea 2")).toBeVisible({ timeout: 60_000 });
  await expect(d.getByRole("checkbox", { name: /clientes/ })).toBeChecked();
  await d.getByRole("button", { name: "Cancelar", exact: true }).click();
  await expect(d).toBeHidden();
  expect(await page.getByRole("tab").count()).toBe(pestanas);
});

test("UI-TEST-058: con el editor en oscuro la exportación sale en claro salvo que se elija otro tema", async ({ page }) => {
  fijarSistema({ tema: "oscuro" });
  await abrirProyecto(page, "ExpTema");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  const salida = carpetaSalida();
  await page.keyboard.press("Control+e");
  const d = page.getByRole("dialog", { name: "Exportar" });
  await d.getByRole("radio", { name: "SVG" }).check({ force: true });
  await expect(d.getByLabel("Tema de exportación")).toHaveValue("claro");
  await d.getByLabel("Carpeta de destino").fill(salida);
  await d.getByRole("button", { name: "Exportar", exact: true }).click();
  await expect(d.getByText(/^Exportado en /)).toBeVisible({ timeout: 40_000 });
  const claro = readFileSync(join(salida, "modelos", "ventas.svg"), "utf8");
  expect(claro).toContain("#f8fafc");
  expect(claro).not.toContain("#1e293b");
  await d.getByLabel("Tema de exportación").selectOption("oscuro");
  await d.getByRole("button", { name: "Exportar", exact: true }).click();
  const sobrescribir = d.getByLabel("Sustituir los archivos que ya existen");
  await expect(sobrescribir).toBeVisible();
  await sobrescribir.check({ force: true });
  await d.getByRole("button", { name: "Exportar", exact: true }).click();
  await expect(d.getByText(/^Exportado en /)).toBeVisible({ timeout: 40_000 });
  expect(readFileSync(join(salida, "modelos", "ventas.svg"), "utf8")).toContain("#1e293b");
});

test("014 T029: publicar no lleva las definiciones SQL completas si no se marca", async ({ page }) => {
  const p = await abrirProyecto(page, "ExpDef");
  const documentoId = JSON.parse(readFileSync(join(p.carpeta, "manifest.json"), "utf8")).documentos[0].id as string;
  mkdirSync(join(p.carpeta, "ingenieria"), { recursive: true });
  writeFileSync(
    join(p.carpeta, "ingenieria", `${documentoId}.json`),
    JSON.stringify({
      formato: "diagramas.importacion",
      version: 1,
      documentoId,
      conexionId: "c1",
      importacion: {
        id: "i1",
        conexionId: "c1",
        instante: "2026-12-25T00:00:00Z",
        motor: "postgresql",
        perfil: {},
        objetos: [{ id: "vista:public.activos", categoria: "vista", esquema: "public", nombre: "activos" }],
        definicionesConservadas: true,
        definiciones: { "vista:public.activos": "SELECT 'DEFINICION-SECRETA'" },
      },
    }),
  );
  await page.keyboard.press("Control+e");
  await page.getByRole("button", { name: "Publicar documentación…" }).click();
  const pub = page.getByRole("tabpanel", { name: /^Publicación/ });
  await pub.getByLabel("modelos/ventas.dbml").check({ force: true });
  await pub.getByLabel("PDF", { exact: true }).uncheck({ force: true });
  await pub.getByLabel("HTML", { exact: true }).check({ force: true });
  const casilla = pub.getByLabel("Incluir definiciones completas");
  await expect(casilla).not.toBeChecked();
  for (const incluir of [false, true]) {
    const salida = carpetaSalida();
    await casilla.setChecked(incluir, { force: true });
    await pub.getByLabel("Carpeta de destino").fill(salida);
    await pub.getByRole("button", { name: "Calcular el plan" }).click();
    await pub.getByRole("button", { name: "Generar" }).click({ timeout: 60_000 });
    await expect(pub.getByText(/\.html: /)).toBeVisible({ timeout: 60_000 });
    expect(readFileSync(join(salida, "expdef.html"), "utf8").includes("DEFINICION-SECRETA")).toBe(incluir);
  }
});

test("UI-TEST-092: una etiqueta puesta desde el explorador filtra la publicación y queda en el proyecto", async ({ page }) => {
  const p = await abrirProyecto(page, "ExpEtiqueta");
  await page.getByRole("button", { name: "Propiedades de ventas.dbml" }).click();
  const d = page.getByRole("dialog", { name: "Propiedades de ventas.dbml" });
  await d.getByLabel("Etiquetas").fill("cliente, facturación");
  await d.getByRole("button", { name: "Guardar etiquetas" }).click();
  await expect(d).toHaveCount(0);
  const manifiesto = () => JSON.parse(readFileSync(join(p.carpeta, "manifest.json"), "utf8"));
  expect(manifiesto().documentos[0].etiquetas).toEqual(["cliente", "facturación"]);
  await page.keyboard.press("Control+e");
  await page.getByRole("button", { name: "Publicar documentación…" }).click();
  const pub = page.getByRole("tabpanel", { name: /^Publicación/ });
  await pub.getByLabel("cliente", { exact: true }).check({ force: true });
  await expect(pub.getByLabel("modelos/ventas.dbml")).toBeChecked();
  await pub.getByRole("button", { name: "Guardar perfil…" }).click();
  await pub.getByLabel("Nombre del perfil").fill("porEtiqueta");
  await pub.getByRole("button", { name: "Guardar el perfil" }).click();
  await expect(pub.getByLabel("Perfil", { exact: true })).toHaveValue("porEtiqueta");
  expect(JSON.parse(readFileSync(join(p.carpeta, "perfiles", "porEtiqueta.json"), "utf8")).seleccion.dinamica.etiquetas).toEqual(["cliente"]);
});

test("UI-TEST-093: la identidad de la plantilla llega al resultado; SVG se rechaza y el contraste se avisa", async ({ page }) => {
  const p = await abrirProyecto(page, "ExpIdentidad");
  mkdirSync(join(p.carpeta, "recursos"), { recursive: true });
  // PNG de 1 × 1.
  writeFileSync(join(p.carpeta, "recursos", "logo.png"), Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGNQcEj4DwADBAHAgChw2gAAAABJRU5ErkJggg==", "base64"));
  writeFileSync(join(p.carpeta, "recursos", "logo.svg"), "<svg xmlns='http://www.w3.org/2000/svg'><script>1</script></svg>");
  const salida = carpetaSalida();
  await page.keyboard.press("Control+e");
  await page.getByRole("button", { name: "Publicar documentación…" }).click();
  const pub = page.getByRole("tabpanel", { name: /^Publicación/ });
  await pub.getByLabel("modelos/ventas.dbml").check({ force: true });
  await pub.getByLabel("PDF", { exact: true }).uncheck({ force: true });
  await pub.getByLabel("HTML", { exact: true }).check({ force: true });
  await pub.getByLabel("Carpeta de destino").fill(salida);
  const logotipo = pub.getByLabel("Logotipo (ruta en el proyecto, PNG o JPEG)");
  await logotipo.fill("recursos/logo.svg");
  await pub.getByRole("button", { name: "Calcular el plan" }).click();
  await expect(pub.getByText(/La identidad no es válida/)).toBeVisible();
  await logotipo.fill("recursos/logo.png");
  await pub.getByLabel("Color del texto").fill("#eeeeee");
  await pub.getByLabel("Autor", { exact: true }).fill("Ana Ruiz");
  await pub.getByLabel("Descripción", { exact: true }).fill("Resumen para el cliente");
  await pub.getByRole("button", { name: "Calcular el plan" }).click();
  await expect(pub.getByText(/Color del texto: contraste .*:1, por debajo de 4\.5:1/)).toBeVisible({ timeout: 60_000 });
  await pub.getByRole("button", { name: "Generar" }).click();
  await expect(pub.getByText(/\.html: /)).toBeVisible({ timeout: 60_000 });
  const html = readFileSync(join(salida, "expidentidad.html"), "utf8");
  for (const t of ["Ana Ruiz", "Resumen para el cliente", "data:image/png;base64,", "color:#eeeeee"]) expect(html).toContain(t);
});

test("UI-TEST-094: un gráfico parcial confirmado se exporta con la marca «Incompleto»", async ({ page }) => {
  // BPMN con una rama sin destino: hay dibujo vigente y un error.
  const p = copiaProyecto("ExpParcial");
  const manifest = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(manifest, "utf8"));
  Object.assign(m.documentos[0], { ruta: "modelos/rama.bpmn", tipo: "bpmn" });
  m.vistas = [];
  writeFileSync(manifest, JSON.stringify(m, null, 2));
  rmSync(p.documento);
  copyFileSync(resolve(__dirname, "..", "corpus", "bpmn", "rama-sin-destino.bpmn"), join(p.carpeta, "modelos", "rama.bpmn"));
  await abrir(page);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "ExpParcial", { escritura: true });
  await page.getByRole("treeitem").getByRole("button", { name: /^rama\.bpmn/ }).click();
  await expect(page.locator("li[data-codigo='BPMN-RAMA-SIN-DESTINO']")).toBeVisible({ timeout: 15_000 });
  const salida = carpetaSalida();
  await page.keyboard.press("Control+e");
  const d = page.getByRole("dialog", { name: "Exportar" });
  await d.getByRole("button", { name: "Exportar de todos modos (incompleto)" }).click({ timeout: 15_000 });
  await d.getByRole("button", { name: "Confirmar exportación incompleta" }).click();
  await d.getByRole("radio", { name: "SVG" }).check({ force: true });
  await d.getByLabel("Carpeta de destino").fill(salida);
  await d.getByRole("button", { name: "Exportar", exact: true }).click();
  await expect(d.getByText(/^Exportado incompleto en /)).toBeVisible({ timeout: 40_000 });
  expect(readFileSync(join(salida, "modelos", "rama.svg"), "utf8")).toContain(">Incompleto</text>");
});
