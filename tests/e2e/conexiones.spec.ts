// 013 · UI-TEST-065 a UI-TEST-070 contra la server build con el Go real.
// Las conexiones son SQLite de archivos desechables creados por la prueba y un
// ODBC con un controlador inexistente; no se usa ninguna base real ni
// credenciales. Lo que necesita un servidor que rechace credenciales o un
// permiso insuficiente (clases de RF-123) y el aviso de una comprobación
// automática sin credenciales se prueba en tests/aislado/conexiones.spec.ts
// con puertos falsos: la server build no puede producir esos fallos sin una
// base de datos de red. Ver specs/013-conectores/ejecucion.md.
import { expect, test, type Locator, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { mkdirSync } from "node:fs";
import { join } from "node:path";
import { DatabaseSync } from "node:sqlite";
import { abrir, datos } from "./ayuda";
import { abrirCarpeta, cerrarTodo, copiaProyecto } from "./proyectos/ayuda";

/** Crea un SQLite desechable con una tabla y lo cierra (sin WAL ni auxiliares). */
function baseSqlite(nombre: string): string {
  const dir = join(datos(), "bases");
  mkdirSync(dir, { recursive: true });
  const ruta = join(dir, `${nombre}-${randomUUID().slice(0, 8)}.db`);
  const bd = new DatabaseSync(ruta);
  bd.exec("create table clientes (id integer primary key, nombre text not null);");
  bd.close();
  return ruta;
}

const barraEstado = (page: Page) => page.locator("[data-region='UI-REG-010']");
const dialogo = (page: Page, nombre: RegExp | string) => page.getByRole("dialog", { name: nombre });

async function abrirProyecto(page: Page, nombre: string): Promise<void> {
  await abrirCarpeta(page, copiaProyecto(nombre).carpeta);
}

async function abrirConexiones(page: Page): Promise<void> {
  const boton = page.getByRole("button", { name: "Conexiones", exact: true });
  if ((await boton.getAttribute("aria-pressed")) !== "true") await boton.click();
  await expect(page.getByRole("button", { name: "Nueva conexión" })).toBeVisible();
}

interface Datos {
  nombre: string;
  motor?: string;
  ruta?: string;
  controlador?: string;
  autenticacion?: string;
  categoria?: string;
}

async function crear(page: Page, d: Datos): Promise<Locator> {
  await page.getByRole("button", { name: "Nueva conexión" }).click();
  const dlg = dialogo(page, "Nueva conexión");
  await expect(dlg.getByLabel("Nombre")).toBeFocused();
  await dlg.getByLabel("Nombre").fill(d.nombre);
  await dlg.getByLabel("Motor").selectOption(d.motor ?? "sqlite");
  if (d.ruta) await dlg.getByLabel("Archivo SQLite").fill(d.ruta);
  if (d.controlador) await dlg.getByLabel("Controlador ODBC").fill(d.controlador);
  if (d.autenticacion) await dlg.getByLabel("Autenticación").selectOption(d.autenticacion);
  if (d.categoria) {
    await dlg.getByRole("tab", { name: "Entorno" }).click();
    await dlg.getByLabel("Categoría de entorno").selectOption({ label: d.categoria });
  }
  await dlg.getByRole("button", { name: "Guardar", exact: true }).click();
  await expect(dlg).toBeHidden();
  return fila(page, d.nombre);
}

/** Marca una casilla pulsando su etiqueta, como haría la persona (la casilla nativa queda bajo su dibujo). */
async function marcar(dlg: Locator, texto: string): Promise<void> {
  await dlg.locator("label").filter({ hasText: texto }).click();
  await expect(dlg.getByRole("checkbox", { name: new RegExp(texto) })).toBeChecked();
}

const fila = (page: Page, nombre: string) => page.locator(`li[data-conexion="${nombre}"]`);

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  // Un fallo a mitad no deja un diálogo abierto que impida cerrar las pestañas.
  for (let i = 0; i < 3 && (await page.getByRole("dialog").count()) > 0; i++) await page.keyboard.press("Escape");
  await cerrarTodo(page);
});

test("UI-TEST-065: la barra de estado cambia de entorno con texto e icono y se distingue en escala de grises", async ({ page }) => {
  await abrirConexiones(page);
  await crear(page, { nombre: "e65-dev", ruta: baseSqlite("dev"), categoria: "DES · Desarrollo" });
  await crear(page, { nombre: "e65-pro", ruta: baseSqlite("pro"), categoria: "PRO · Producción" });
  const entorno = barraEstado(page).locator("[data-indicador='entorno']");

  await fila(page, "e65-dev").getByRole("button", { pressed: false }).first().click();
  await expect(entorno).toContainText("DES");
  await expect(entorno).toContainText("Desarrollo");
  const dev = await entorno.locator("svg").first().innerHTML();

  await fila(page, "e65-pro").getByRole("button", { pressed: false }).first().click();
  await expect(entorno).toContainText("PRO");
  await expect(entorno).toContainText("Producción");
  // La diferencia no depende del color: el texto y el dibujo del icono cambian.
  expect(await entorno.locator("svg").first().innerHTML()).not.toBe(dev);
  await page.addStyleTag({ content: "html { filter: grayscale(1); }" });
  await expect(entorno).toContainText("Producción");
  await expect(entorno.locator("[data-clase='produccion']")).toBeVisible();
});

test("UI-TEST-066: autorizar en producción exige la casilla y muestra las tres próximas ejecuciones con fecha y zona", async ({ page }) => {
  await abrirProyecto(page, "e66");
  await abrirConexiones(page);
  await crear(page, { nombre: "e66-pro", ruta: baseSqlite("pro66"), categoria: "PRO · Producción" });
  await fila(page, "e66-pro").getByRole("button", { name: "Editar e66-pro" }).click();
  const dlg = dialogo(page, /Conexión «e66-pro»/);
  await dlg.getByRole("tab", { name: "Comprobaciones" }).click();
  await dlg.getByLabel("Cada (minutos)").fill("60");
  await dlg.getByRole("button", { name: "Programar" }).click();

  const aut = dialogo(page, "Autorizar comprobaciones en producción");
  await expect(aut).toBeVisible();
  await expect(aut.getByRole("button", { name: "Autorizar", exact: true })).toBeDisabled();
  const proximas = aut.getByRole("list", { name: "Próximas ejecuciones" }).getByRole("listitem");
  await expect(proximas).toHaveCount(3);
  // Fecha y zona: «2026-12-21 17:00 · Europe/Madrid».
  for (const li of await proximas.all()) await expect(li).toHaveText(/\d{4}-\d{2}-\d{2}.*\d{2}:\d{2} · \S+/);
  await expect(aut.getByText("PRO", { exact: true })).toBeVisible();
  await expect(aut.getByText("Producción", { exact: true })).toBeVisible();

  await marcar(aut, "Entiendo que se leerá el catálogo de producción");
  await expect(aut.getByRole("button", { name: "Autorizar", exact: true })).toBeEnabled();
  await aut.getByRole("button", { name: "Autorizar", exact: true }).click();
  await expect(aut).toBeHidden();
  await expect(dlg.getByText("Comprobaciones autorizadas.")).toBeVisible();

  // UI-DEC-027: suspender y reanudar sin volver a autorizar (Go real).
  await dlg.getByRole("button", { name: "Suspender", exact: true }).click();
  await expect(dlg.getByText(/^Suspendidas temporalmente hasta /)).toBeVisible();
  await dlg.getByRole("button", { name: "Reanudar", exact: true }).click();
  await expect(dlg.getByText("Comprobaciones autorizadas.")).toBeVisible();
});

test("UI-TEST-067: cambiar el destino de una conexión autorizada suspende las comprobaciones con acción para volver a autorizar", async ({ page }) => {
  await abrirProyecto(page, "e67");
  await abrirConexiones(page);
  await crear(page, { nombre: "e67-pro", ruta: baseSqlite("pro67"), categoria: "PRO · Producción" });
  await fila(page, "e67-pro").getByRole("button", { name: "Editar e67-pro" }).click();
  let dlg = dialogo(page, /Conexión «e67-pro»/);
  await dlg.getByRole("tab", { name: "Comprobaciones" }).click();
  await dlg.getByRole("button", { name: "Programar" }).click();
  const aut = dialogo(page, "Autorizar comprobaciones en producción");
  await marcar(aut, "Entiendo");
  await aut.getByRole("button", { name: "Autorizar", exact: true }).click();
  await expect(dlg.getByText("Comprobaciones autorizadas.")).toBeVisible();

  // Cambio sensible: otro archivo.
  await dlg.getByRole("tab", { name: "General" }).click();
  await dlg.getByLabel("Archivo SQLite").fill(baseSqlite("pro67b"));
  await dlg.getByRole("button", { name: "Guardar", exact: true }).click();
  await expect(dlg).toBeHidden();
  const f = fila(page, "e67-pro");
  await expect(f.getByText("Suspendidas: la conexión cambió.")).toBeVisible();
  await f.getByRole("button", { name: "Revisar y autorizar" }).click();
  dlg = dialogo(page, /Conexión «e67-pro»/);
  await expect(dlg.getByRole("tab", { name: "Comprobaciones", selected: true })).toBeVisible();
  await expect(dlg.getByText("Suspendidas: la conexión cambió.")).toBeVisible();
  await dlg.getByRole("button", { name: "Revisar y autorizar" }).click();
  await expect(dialogo(page, "Autorizar comprobaciones en producción")).toBeVisible();
});

test("UI-TEST-069 (conectividad real): un archivo ausente se muestra como «Sin conexión» con su texto, sin crearlo", async ({ page }) => {
  await abrirConexiones(page);
  const ruta = join(datos(), "bases", `ausente-${randomUUID().slice(0, 8)}.db`);
  await crear(page, { nombre: "e69-ausente", ruta });
  const f = fila(page, "e69-ausente");
  await f.getByRole("button", { name: "Probar e69-ausente" }).click();
  await expect(f.getByRole("status").filter({ hasText: "Sin conexión" })).toBeVisible();
});

test("UI-TEST-070: sin el controlador ODBC la conexión lo nombra y otra conexión sigue funcionando", async ({ page }) => {
  await abrirConexiones(page);
  await crear(page, { nombre: "e70-odbc", motor: "odbc", controlador: "Controlador Diagramas Inexistente", autenticacion: "ninguna" });
  await crear(page, { nombre: "e70-sqlite", ruta: baseSqlite("ok70") });
  const odbc = fila(page, "e70-odbc");
  await odbc.getByRole("button", { name: "Probar e70-odbc" }).click();
  await expect(odbc.getByRole("status").filter({ hasText: "Falta el controlador Controlador Diagramas Inexistente" })).toBeVisible();
  const sqlite = fila(page, "e70-sqlite");
  await sqlite.getByRole("button", { name: "Probar e70-sqlite" }).click();
  await expect(sqlite.getByRole("status").filter({ hasText: "Última lectura correcta" })).toBeVisible();
  await expect(odbc.getByRole("status").filter({ hasText: "Falta el controlador" })).toBeVisible();
});

test("CA-CONEX-05: producción avisa antes de conectar y el aviso se puede desactivar", async ({ page }) => {
  await abrirConexiones(page);
  await crear(page, { nombre: "ca05-pro", ruta: baseSqlite("ca05"), categoria: "PRO · Producción" });
  const f = fila(page, "ca05-pro");
  await f.getByRole("button", { name: "Probar ca05-pro", exact: true }).click();
  const aviso = dialogo(page, "Vas a conectar a producción");
  await expect(aviso).toContainText("ca05-pro");
  await expect(aviso).toContainText("Producción");
  await aviso.getByRole("button", { name: "Cancelar" }).last().click();
  await expect(aviso).toBeHidden();
  await expect(f.getByRole("status").filter({ hasText: "Sin comprobar" })).toBeVisible();

  const casilla = "Avisar antes de conectar a las conexiones de «Producción»";
  const alternar = async (marcada: boolean) => {
    await f.getByRole("button", { name: "Editar ca05-pro" }).click();
    const dlg = dialogo(page, /Conexión «ca05-pro»/);
    await dlg.getByRole("tab", { name: "Entorno" }).click();
    await dlg.locator("label").filter({ hasText: casilla }).click();
    await expect(dlg.getByRole("checkbox", { name: casilla })).toBeChecked({ checked: marcada });
    if (!marcada) {
      // PR-013-2: desactivarlo se confirma con la lista de conexiones afectadas.
      await expect(dlg.getByRole("group", { name: "Desactivar el aviso" })).toContainText("ca05-pro");
      await dlg.locator("label").filter({ hasText: "Confirmo que no quiero el aviso en estas conexiones" }).click();
    }
    await dlg.getByRole("button", { name: "Guardar", exact: true }).click();
    await expect(dlg).toBeHidden();
  };
  await alternar(false);
  await f.getByRole("button", { name: "Probar ca05-pro", exact: true }).click();
  await expect(f.getByRole("status").filter({ hasText: "Última lectura correcta" })).toBeVisible();
  // La categoría es de la biblioteca del equipo: se deja como estaba.
  await alternar(true);
});

test("T032: «Comprobar ahora» real deja el reintento pendiente visible y los reintentos se configuran", async ({ page }) => {
  await abrirProyecto(page, "t032");
  await abrirConexiones(page);
  const ruta = join(datos(), "bases", `ausente-${randomUUID().slice(0, 8)}.db`);
  await crear(page, { nombre: "t032-ausente", ruta });
  const f = fila(page, "t032-ausente");
  await f.getByRole("button", { name: "Editar t032-ausente" }).click();
  let dlg = dialogo(page, /Conexión «t032-ausente»/);
  await dlg.getByRole("tab", { name: "Comprobaciones" }).click();
  await expect(dlg.getByLabel("Esperas en minutos")).toHaveValue("1, 5, 15");
  await dlg.getByLabel("Esperas en minutos").fill("30, 60");
  await dlg.getByRole("button", { name: "Guardar", exact: true }).click();
  await expect(dlg).toBeHidden();

  await f.getByRole("button", { name: "Comprobar ahora t032-ausente" }).click();
  // Una comprobación manual fallida no inicia reintentos automáticos (RF-CRED-05).
  await expect(f.getByRole("status").filter({ hasText: "Sin conexión" })).toBeVisible();
  await f.getByRole("button", { name: "Editar t032-ausente" }).click();
  dlg = dialogo(page, /Conexión «t032-ausente»/);
  await dlg.getByRole("tab", { name: "Comprobaciones" }).click();
  await expect(dlg.getByLabel("Esperas en minutos")).toHaveValue("30, 60");
});

test("CA-CONEX-04: crear, personalizar y borrar categorías; una en uso no se borra", async ({ page }) => {
  await abrirProyecto(page, "categorias");
  await abrirConexiones(page);
  const nombre = `Ensayo ${randomUUID().slice(0, 6)}`;
  await page.getByRole("button", { name: "Categorías de entorno" }).click();
  const dlg = dialogo(page, "Categorías de entorno");
  await dlg.getByRole("button", { name: "Nueva categoría" }).click();
  await dlg.getByLabel("Nombre de la categoría").fill(nombre);
  await dlg.getByLabel("Etiqueta corta").fill("ENS");
  await dlg.getByLabel("Color (#rrggbb, vacío: sin color)").fill("#336699");
  await dlg.getByRole("button", { name: "Guardar categoría" }).click();
  await expect(dlg.getByRole("button", { name: `Editar la categoría ${nombre}` })).toBeVisible();
  await page.keyboard.press("Escape");

  const conexion = `cat-${randomUUID().slice(0, 6)}`;
  await crear(page, { nombre: conexion, ruta: baseSqlite("categorias"), categoria: `ENS · ${nombre}` });
  await page.getByRole("button", { name: "Categorías de entorno" }).click();
  await dlg.getByRole("button", { name: `Borrar la categoría ${nombre}` }).click();
  await dlg.getByRole("group").getByRole("button", { name: "Borrar", exact: true }).click();
  await expect(dlg.getByRole("alert")).toContainText("Hay conexiones que usan esta categoría");

  await dlg.getByRole("button", { name: `Editar la categoría ${nombre}` }).click();
  await dlg.getByLabel("Etiqueta corta").fill("EN2");
  await dlg.getByRole("button", { name: "Guardar categoría" }).click();
  await page.keyboard.press("Escape");
  await expect(fila(page, conexion)).toContainText("EN2");

  // Al borrar la conexión, la categoría se puede borrar.
  await page.getByRole("button", { name: `Borrar ${conexion}` }).click();
  await dialogo(page, new RegExp(conexion)).getByRole("button", { name: "Borrar", exact: true }).click();
  await expect(fila(page, conexion)).toHaveCount(0);
  await page.getByRole("button", { name: "Categorías de entorno" }).click();
  await dlg.getByRole("button", { name: `Borrar la categoría ${nombre}` }).click();
  await dlg.getByRole("group").getByRole("button", { name: "Borrar", exact: true }).click();
  await expect(dlg.getByRole("button", { name: `Borrar la categoría ${nombre}` })).toHaveCount(0);
});
