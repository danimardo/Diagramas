// 016 T018 · UI-TEST-059 a UI-TEST-064 contra la server build. Es una prueba
// de navegador y no sustituye a la nativa (T019).
// - 059 y 060: la server build no lleva actualizador, así que el servicio se
//   simula (T034, R2-11). La espera real de Go se prueba en
//   services/actualizacion_test.go y la firma en services/actualizador_test.go.
// - 061: política real con una clave efímera y un servidor propio, porque la
//   mínima nunca baja y dejaría restringidas las demás pruebas. La banda se
//   comprueba durante una exportación real (un guardado no cuenta como trabajo
//   en curso, RF-073) y, aparte, con la política simulada.
// - 062 y 063: servicios reales.
// - 064 no está aquí: es el desinstalador NSIS, sin interfaz web (T034, T019).
import { expect, test, type Page } from "@playwright/test";
import { spawn, type ChildProcess } from "node:child_process";
import { generateKeyPairSync, sign } from "node:crypto";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { abrir, datos } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

// Identificadores de frontend/bindings (generados).
const ACTUALIZACION_ESTADO = 862222081;
const ACTUALIZACION_INSTALAR = 207246269;
const POLITICA_IMPORTAR = 3708126903;
const DOCUMENTOS_GUARDAR = 1448345899;
const EXPORTACION_EXPORTAR = 519262847;

/** Un modelo grande: su exportación dura lo bastante para recibir la política entretanto. */
function modeloGrande(tablas: number): string {
  return Array.from({ length: tablas }, (_, i) => {
    const columnas = Array.from({ length: 8 }, (_, c) => `  c${c} varchar`).join("\n");
    const ref = i > 0 ? `\n  anterior integer [ref: > t${Math.floor((i - 1) / 2)}.id]` : "";
    return `Table t${i} {\n  id integer [pk]\n${columnas}${ref}\n}\n`;
  }).join("\n");
}

const indicador = (page: Page) => page.locator("[data-indicador='actualizacion']");
const banda = (page: Page) => page.locator("[data-region='UI-REG-011']");

function metodo(cuerpo: string | null): number | undefined {
  return (JSON.parse(cuerpo ?? "{}") as { args?: { methodID?: number } }).args?.methodID;
}

function actualizacion(parcial: Record<string, unknown>) {
  return { disponible: true, versionInstalada: "0.1.0", estado: "al-dia", escrito: 0, total: 0, intentos: 0, bloqueos: [], canal: "estable", automatica: false, ...parcial };
}

function politica(parcial: Record<string, unknown>) {
  return { modo: "normal", version: "0.1.0", enCurso: 0, bloqueadas: [], avisos: [], ...parcial };
}

/** Entrega un evento de Go a la ventana, como lo haría el runtime de Wails. */
async function evento(page: Page, name: string, data: unknown): Promise<void> {
  await page.evaluate((e) => (window as unknown as { _wails: { dispatchWailsEvent(e: unknown): void } })._wails.dispatchWailsEvent(e), { name, data });
}

/** Sustituye ActualizacionService: estado fijo y cuenta de «Reiniciar e instalar». */
async function simularActualizador(page: Page, estado: Record<string, unknown>): Promise<{ instalaciones: number }> {
  const llamadas = { instalaciones: 0 };
  await page.route("**/wails/runtime*", async (ruta) => {
    const id = metodo(ruta.request().postData());
    if (id === ACTUALIZACION_ESTADO) return ruta.fulfill({ json: estado });
    if (id === ACTUALIZACION_INSTALAR) {
      llamadas.instalaciones++;
      return ruta.fulfill({ body: "", contentType: "text/plain" });
    }
    return ruta.continue();
  });
  return llamadas;
}

test("UI-TEST-059 (servicio simulado): «Reiniciar e instalar» lista el proceso de la CLI como bloqueo y continúa al terminar", async ({ page }) => {
  const lista = actualizacion({ estado: "lista", version: "1.3.0" });
  const llamadas = await simularActualizador(page, lista);
  await abrir(page);
  await indicador(page).click();
  const panel = page.getByRole("dialog", { name: "Actualización 1.3.0" });
  await panel.getByRole("button", { name: "Reiniciar e instalar" }).click();
  await expect.poll(() => llamadas.instalaciones).toBe(1);
  // Go responde con los bloqueos y deja la instalación pendiente.
  await evento(page, "actualizacion:estado", { ...lista, bloqueos: [{ tipo: "proceso-cli", detalle: "4242" }] });
  await expect(panel.getByRole("listitem")).toHaveText(["Proceso de la CLI en marcha · 4242"]);
  await expect(panel.getByRole("status")).toContainText("se reanudará sola");
  // Al terminar el proceso, Go reanuda sin otra pulsación.
  await evento(page, "actualizacion:estado", { ...lista, estado: "instalando" });
  await expect(panel.getByRole("listitem")).toHaveCount(0);
  // En carga, el Button del sistema de diseño oculta su texto (y el nombre).
  await expect(panel.locator("button[aria-busy='true']")).toBeDisabled();
  expect(llamadas.instalaciones).toBe(1);
});

test("UI-TEST-060 (servicio simulado): una firma no válida se explica y no deja indicador de «lista»", async ({ page }) => {
  await simularActualizador(page, actualizacion({ estado: "fallo", version: "1.3.0", error: "ACT-FIRMA" }));
  await abrir(page);
  await expect(banda(page).getByText("Paquete de actualización descartado")).toBeVisible();
  await expect(indicador(page)).toHaveCount(0);
});

test("UI-TEST-061 (política simulada): con trabajo en curso avisa en la banda y después entra en modo restringido", async ({ page }) => {
  await abrir(page);
  const restringida = politica({ modo: "restringido", minima: "1.3.0" });
  await evento(page, "politica:estado", { ...restringida, enCurso: 1 });
  await expect(banda(page).getByText(/Se requiere actualizar a 1\.3\.0\. Puedes terminar o cancelar/)).toBeVisible();
  await expect(page.locator("[data-estado='UI-EST-012']")).toHaveCount(0);
  await evento(page, "politica:estado", restringida);
  await expect(page.locator("[data-estado='UI-EST-012']")).toContainText("Modo restringido");
});

test.describe("UI-TEST-061 (política real)", () => {
  const puerto = String(Number(process.env.DIAGRAMAS_PUERTO ?? "34117") + 1);
  const { publicKey, privateKey } = generateKeyPairSync("ed25519");
  const clave = publicKey.export({ type: "spki", format: "der" }).subarray(-32).toString("base64");
  let servidor: ChildProcess | undefined;

  test.use({ baseURL: `http://127.0.0.1:${puerto}` });

  test.beforeAll(async () => {
    const raiz = resolve(__dirname, "..", "..");
    const binario = join(raiz, ".task", process.platform === "win32" ? "diagramas-server.exe" : "diagramas-server");
    const propios = mkdtempSync(join(tmpdir(), "diagramas-e2e-politica-"));
    servidor = spawn(binario, [], {
      stdio: "ignore",
      env: {
        ...process.env,
        DIAGRAMAS_DATOS: propios,
        DIAGRAMAS_PUERTO: puerto,
        DIAGRAMAS_IDIOMA_SISTEMA: "es-ES",
        DIAGRAMAS_CLAVES_POLITICA: `prueba:${clave}`,
        OneDrive: join(propios, "OneDrive"),
      },
    });
    await expect
      .poll(() => fetch(`http://127.0.0.1:${puerto}/health`).then((r) => r.ok, () => false), { timeout: 30_000 })
      .toBe(true);
  });

  test.afterAll(() => {
    servidor?.kill();
  });

  test("una mínima superior recibida durante una exportación y un guardado: ambos terminan, avisa, restringe, deshabilita editar con motivo y deja exportar", async ({ page }) => {
    test.setTimeout(150_000);
    const carpetaPolitica = mkdtempSync(join(tmpdir(), "diagramas-politica-"));
    const rutaPolitica = join(carpetaPolitica, "diagramas-policy.json");
    const firmada = Buffer.from(JSON.stringify({ formato: 1, emitida: "2026-12-10T00:00:00Z", min_version: "9.0.0", avisos: [] }));
    writeFileSync(rutaPolitica, firmada);
    writeFileSync(`${rutaPolitica}.sig`, sign(null, firmada, privateKey).toString("base64"));

    await abrir(page);
    const p = copiaProyecto("Minima");
    writeFileSync(p.documento, modeloGrande(50));
    await abrirCarpeta(page, p.carpeta);
    await conceder(page, "Minima", { escritura: true });
    await abrirDocumento(page, "Minima");
    await editor(page).click();
    await page.keyboard.press("Control+Home");
    await page.keyboard.type("// antes de la minima\n");
    await expect(page.getByRole("tab", { name: /^ventas\.dbml, .*sin guardar/ })).toBeVisible();

    // El guardado queda en camino mientras llega la política.
    let soltar = () => {};
    const puerta = new Promise<void>((s) => (soltar = s));
    let retenido = false;
    await page.route("**/wails/runtime*", async (ruta) => {
      if (metodo(ruta.request().postData()) !== DOCUMENTOS_GUARDAR) return ruta.continue();
      retenido = true;
      await puerta;
      await ruta.continue();
    });
    await page.keyboard.press("Control+s");
    await expect.poll(() => retenido).toBe(true);

    // Un trabajo real en curso: la exportación del modelo grande.
    const salida = join(datos(), "salidas", "minima");
    mkdirSync(salida, { recursive: true });
    await page.keyboard.press("Control+e");
    const exportar = page.getByRole("dialog", { name: "Exportar" });
    await exportar.getByLabel("Carpeta de destino").fill(salida);
    // Las dimensiones solo salen con el gráfico ya dibujado: antes, PNG no está disponible.
    await expect(exportar.getByText(/^Dimensiones: /)).toBeVisible({ timeout: 60_000 });
    const lanzada = page.waitForResponse((r) => metodo(r.request().postData()) === EXPORTACION_EXPORTAR, { timeout: 60_000 });
    await exportar.getByRole("button", { name: "Exportar", exact: true }).click();
    await lanzada;
    await page.evaluate(
      async ([id, ruta]) => {
        const r = await fetch("/wails/runtime", {
          method: "POST",
          headers: { "Content-Type": "application/json", "x-wails-client-id": "prueba" },
          body: JSON.stringify({ object: 0, method: 0, args: { "call-id": "importar", methodID: id, args: [ruta] } }),
        });
        if (!r.ok) throw new Error(await r.text());
      },
      [POLITICA_IMPORTAR, rutaPolitica] as const,
    );
    await expect(banda(page).getByText(/Se requiere actualizar a 9\.0\.0\. Puedes terminar o cancelar/)).toBeVisible();
    soltar();
    // La exportación termina y entonces entra el modo restringido.
    await expect(exportar.getByText(/^Exportado en /)).toBeVisible({ timeout: 60_000 });
    expect(existsSync(join(salida, "modelos", "ventas.png"))).toBe(true);
    await expect(page.locator("[data-estado='UI-EST-012']")).toContainText("Modo restringido");
    await page.keyboard.press("Escape");
    await expect.poll(() => readFileSync(p.documento, "utf8")).toContain("// antes de la minima");

    // Editar: deshabilitado, con candado y motivo.
    await expect(editor(page)).toHaveAttribute("aria-readonly", "true");
    await editor(page).click();
    await page.keyboard.type("x");
    await expect(editor(page)).not.toContainText("x// antes");
    await expect(page.locator("[data-indicador='solo-lectura']")).toHaveText("Solo lectura: No disponible por debajo de la versión mínima");
    await expect(page.getByRole("tab", { name: "ventas.dbml, solo lectura" })).toBeVisible();

    // Exportar una copia sigue disponible ya en modo restringido.
    const otra = join(datos(), "salidas", "minima-restringida");
    mkdirSync(otra, { recursive: true });
    await page.keyboard.press("Control+e");
    await exportar.getByLabel("Carpeta de destino").fill(otra);
    await expect(exportar.getByText(/^Dimensiones: /)).toBeVisible({ timeout: 60_000 });
    await exportar.getByRole("button", { name: "Exportar", exact: true }).click();
    await expect(exportar.getByText(/^Exportado en /)).toBeVisible({ timeout: 60_000 });
    expect(existsSync(join(otra, "modelos", "ventas.png"))).toBe(true);
    await page.keyboard.press("Escape");
    await cerrarTodo(page);
  });
});

async function abrirAcercaDe(page: Page) {
  await abrir(page);
  await page.getByRole("navigation", { name: "Barra de actividades" }).getByRole("button", { name: "Ayuda" }).click();
  const dialogo = page.getByRole("dialog", { name: "Acerca de Diagramas" });
  await expect(dialogo).toBeVisible();
  return dialogo;
}

test("UI-TEST-062: sin red, Acerca de muestra la versión y Novedades termina en la instalada", async ({ page, context }) => {
  const externas: string[] = [];
  context.on("request", (r) => {
    const u = new URL(r.url());
    if (u.hostname !== "127.0.0.1" && u.protocol !== "data:") externas.push(r.url());
  });
  const dialogo = await abrirAcercaDe(page);
  await expect(dialogo.getByText("Versión 0.1.0")).toBeVisible();
  await expect(dialogo.getByText("Licencia del producto: Apache-2.0")).toBeVisible();
  await dialogo.getByRole("tab", { name: "Novedades" }).click();
  const versiones = dialogo.getByRole("heading", { level: 3 });
  await expect(versiones.last()).toHaveText("Versión 0.1.0");
  await dialogo.getByRole("tab", { name: "Licencias de terceros" }).click();
  await expect(dialogo.getByText(/\d+ componentes de terceros/)).toBeVisible();
  await expect(dialogo.getByText(/^zod .* · MIT$/)).toBeVisible();
  await expect(dialogo.getByText(/^elkjs .* · EPL-2\.0 OR GPL-3\.0-or-later$/)).toBeVisible();
  expect(externas).toEqual([]);
});

test("UI-TEST-063: los registros se filtran por nivel con el teclado y no existe acción de envío", async ({ page }) => {
  const acerca = await abrirAcercaDe(page);
  await acerca.getByRole("button", { name: "Diagnóstico…" }).click();
  const diag = page.getByRole("dialog", { name: "Diagnóstico" });
  await expect(diag).toBeVisible();
  const tabla = diag.getByRole("table");
  await expect(tabla).toBeVisible();
  await expect(tabla.getByRole("columnheader")).toHaveText(["Fecha", "Nivel", "Código", "Campos"]);
  const info = diag.getByRole("checkbox", { name: "INFO" });
  await info.focus();
  await page.keyboard.press("Space");
  await expect(info).toBeChecked();
  await diag.getByRole("button", { name: "Filtrar" }).focus();
  await page.keyboard.press("Enter");
  const niveles = tabla.locator("tbody tr td:nth-child(2)");
  await expect(niveles.first()).toHaveText("INFO");
  expect(new Set(await niveles.allTextContents())).toEqual(new Set(["INFO"]));
  await diag.getByRole("button", { name: "Crear paquete de diagnóstico" }).click();
  await expect(diag.getByText("resumen.json")).toBeVisible();
  await expect(diag.getByRole("button", { name: "Guardar en…" })).toBeVisible();
  await expect(diag.getByRole("button", { name: /enviar/i })).toHaveCount(0);
});
