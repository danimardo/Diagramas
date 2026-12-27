// 002 · T041, PAR-026 (RF-002, RF-004): el guardado automático está desactivado
// por omisión y, activado, guarda tras el intervalo elegido en Preferencias.
import { expect, test, type Page } from "@playwright/test";
import { readFileSync, writeFileSync } from "node:fs";
import { abrir, abrirPreferencias, categoria } from "../ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await ajustarGuardado(page, { activado: false, intervalo: "30" });
  await cerrarTodo(page);
});

/** Abre Preferencias con Ctrl+, o, si su pestaña ya existe, la activa. */
async function mostrarPreferencias(page: Page): Promise<void> {
  const pestana = page.getByRole("tab", { name: "Preferencias" });
  if ((await pestana.count()) === 0) await abrirPreferencias(page);
  else await pestana.click();
  await expect(page.getByRole("searchbox")).toBeVisible();
}

/** Deja el interruptor y el intervalo como se piden desde la sección «Guardado y recuperación». */
async function ajustarGuardado(page: Page, { activado, intervalo }: { activado?: boolean; intervalo?: string }): Promise<void> {
  await mostrarPreferencias(page);
  await categoria(page, "Guardado y recuperación");
  if (intervalo !== undefined) await page.locator("#pref-intervaloGuardado").selectOption(intervalo);
  const interruptor = page.getByRole("switch", { name: "Guardado automático" });
  if (activado !== undefined && (await interruptor.isChecked()) !== activado) await interruptor.locator("xpath=..").click();
  if (activado !== undefined) await expect(interruptor).toBeChecked({ checked: activado });
}

test("PAR-026: desactivado no guarda solo; al activarlo guarda tras el intervalo elegido", async ({ page }) => {
  const { carpeta, documento } = copiaProyecto("Autoguardado");
  await abrirCarpeta(page, carpeta);
  await conceder(page, "Autoguardado", { escritura: true });
  await abrirDocumento(page, "Autoguardado");
  await expect(editor(page)).toBeVisible();
  const original = readFileSync(documento, "utf8");

  await mostrarPreferencias(page);
  await categoria(page, "Guardado y recuperación");
  // RF-002: desactivado por omisión; RF-004: 30 s por omisión.
  await expect(page.getByRole("switch", { name: "Guardado automático" })).not.toBeChecked();
  await expect(page.locator("#pref-intervaloGuardado")).toHaveValue("30");
  await ajustarGuardado(page, { intervalo: "5" });

  await page.getByRole("tab", { name: /^ventas\.dbml/ }).click();
  await editor(page).fill("Table automatica {}\n");
  await page.waitForTimeout(8000);
  expect(readFileSync(documento, "utf8")).toBe(original);

  await ajustarGuardado(page, { activado: true });
  await expect.poll(() => readFileSync(documento, "utf8"), { timeout: 15_000 }).toBe("Table automatica {}\n");
});

test("PAR-026: con el intervalo mínimo no guarda antes de 5 s de inactividad", async ({ page }) => {
  const { carpeta, documento } = copiaProyecto("Minimo");
  await abrirCarpeta(page, carpeta);
  await conceder(page, "Minimo", { escritura: true });
  await abrirDocumento(page, "Minimo");
  await expect(editor(page)).toBeVisible();
  await ajustarGuardado(page, { activado: true, intervalo: "5" });
  await page.getByRole("tab", { name: /^ventas\.dbml/ }).click();
  const original = readFileSync(documento, "utf8");
  const antes = Date.now();
  await editor(page).fill("Table minima {}\n");
  // Hasta rozar el intervalo el archivo no cambia; después sí.
  await expect.poll(() => (readFileSync(documento, "utf8") === original ? 0 : Date.now() - antes), { timeout: 15_000, intervals: [100] }).toBeGreaterThanOrEqual(5000);
  expect(readFileSync(documento, "utf8")).toBe("Table minima {}\n");
});

test("PAR-026: un cambio externo detiene el guardado automático, avisa y no sobrescribe", async ({ page }) => {
  const { carpeta, documento } = copiaProyecto("AutoConflicto");
  await abrirCarpeta(page, carpeta);
  await conceder(page, "AutoConflicto", { escritura: true });
  await abrirDocumento(page, "AutoConflicto");
  await expect(editor(page)).toBeVisible();
  await ajustarGuardado(page, { activado: true, intervalo: "5" });
  await page.getByRole("tab", { name: /^ventas\.dbml/ }).click();
  await editor(page).fill("Table local {}\n");
  writeFileSync(documento, "Table externa {}\n");

  const banda = page.getByRole("region", { name: "Avisos" }).getByText("ventas.dbml cambió fuera de Diagramas");
  await expect(banda).toHaveCount(1, { timeout: 15_000 });
  await expect(page.getByRole("tab", { name: /ventas\.dbml, en conflicto/ })).toBeVisible();
  expect(readFileSync(documento, "utf8")).toBe("Table externa {}\n");
  await expect(editor(page)).toContainText("Table local {}");

  // Suspendido: más ediciones y otro intervalo entero tampoco escriben.
  await editor(page).fill("Table local_dos {}\n");
  await page.waitForTimeout(8000);
  expect(readFileSync(documento, "utf8")).toBe("Table externa {}\n");
  await expect(banda).toHaveCount(1);
  await expect(editor(page)).toContainText("Table local_dos {}");

  await page.getByRole("button", { name: "Recargar" }).click();
  await expect(banda).toHaveCount(0);
  await expect(editor(page)).toContainText("Table externa {}");
});

// La apertura puede tardar: lo que la persona pide entretanto manda.
test("un documento que termina de abrirse tarde no tapa las Preferencias pedidas después", async ({ page }) => {
  const DOCUMENTOS_ABRIR = 4209662809; // frontend/bindings (generado)
  const previo = copiaProyecto("Previo");
  await abrirCarpeta(page, previo.carpeta);
  await conceder(page, "Previo", { escritura: true });
  await abrirDocumento(page, "Previo");
  await expect(editor(page)).toBeVisible();
  const { carpeta } = copiaProyecto("AperturaLenta");
  await abrirCarpeta(page, carpeta);
  await conceder(page, "AperturaLenta", { escritura: true });
  let soltar = () => {};
  const puerta = new Promise<void>((s) => (soltar = s));
  await page.route("**/wails/runtime*", async (ruta) => {
    const cuerpo = JSON.parse(ruta.request().postData() ?? "{}") as { args?: { methodID?: number } };
    if (cuerpo.args?.methodID === DOCUMENTOS_ABRIR) await puerta;
    await ruta.continue();
  });
  await abrirDocumento(page, "AperturaLenta");
  await abrirPreferencias(page);
  soltar();
  // El documento llega como pestaña, sin quitar de la vista lo elegido después.
  const pestanas = page.getByRole("tab", { name: /^ventas\.dbml/ });
  await expect(pestanas).toHaveCount(2);
  await expect(page.getByRole("tab", { name: "Preferencias" })).toHaveAttribute("aria-selected", "true");
  await expect(page.getByRole("searchbox")).toBeVisible();
  // Al cerrarlas se vuelve al documento.
  await page.getByRole("button", { name: "Cerrar Preferencias" }).click();
  await expect(pestanas.first()).toHaveAttribute("aria-selected", "true");
  await expect(editor(page)).toBeVisible();
});

test("el intervalo se elige entre 5, 10, 30, 60 y 120 s y se conserva al recargar", async ({ page }) => {
  await ajustarGuardado(page, { intervalo: "120" });
  await page.reload();
  await mostrarPreferencias(page);
  await categoria(page, "Guardado y recuperación");
  await expect(page.locator("#pref-intervaloGuardado")).toHaveValue("120");
  await expect(page.locator("#pref-intervaloGuardado option")).toHaveText(["5 s", "10 s", "30 s", "60 s", "120 s"]);
});

test("UI-TEST-005: buscar «intervalo» muestra el ajuste con su categoría", async ({ page }) => {
  await mostrarPreferencias(page);
  await page.getByRole("searchbox").fill("intervalo");
  const ajuste = page.locator("[data-ajuste='intervaloGuardado']");
  await expect(ajuste).toBeVisible();
  await expect(ajuste).toContainText("Guardado y recuperación");
});
