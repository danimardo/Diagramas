// 014 T017 · UI-TEST-071 a UI-TEST-076 sobre la interfaz aislada: componentes
// reales con puertos falsos (frontend/src/aislado/EscenarioIngenieria). NO son
// extremo a extremo (TESTING.md): la server build no lleva conexiones a bases
// de datos. Ruta distinta de tests/e2e/ingenieria-inversa.spec.ts por esa
// razón, como en escena.spec.ts; ver specs/014-ingenieria-inversa/ejecucion.md.
import { expect, test, type Page } from "@playwright/test";

async function abrir(page: Page, vista: "importacion" | "comparacion" | "avisos"): Promise<void> {
  await page.goto("/aislado.html?escenario=ingenieria");
  await page.getByRole("navigation", { name: "Vista" }).getByRole("button", { name: vista }).click();
}

test("UI-TEST-071: la profundidad actualiza el recuento sin cerrar la pestaña y el esquema sin permiso no se marca", async ({ page }) => {
  await abrir(page, "importacion");
  await expect(page.getByText("2 objetos y 0 dependencias añadidas")).toBeVisible();
  const sin = page.getByRole("checkbox", { name: "auditoria" });
  await expect(sin).toBeDisabled();
  await expect(page.getByText("Sin permiso de lectura: no se puede marcar.")).toBeVisible();
  await page.getByLabel("Sentido").selectOption("ambas");
  await page.getByLabel("Profundidad").fill("3");
  await expect(page.getByText("2 objetos y 3 dependencias añadidas")).toBeVisible();
  await expect(page.getByRole("checkbox", { name: "ventas" })).toBeVisible();
});

test("UI-TEST-072: «Conservar definiciones completas» empieza desmarcada y avisa de datos sensibles", async ({ page }) => {
  await abrir(page, "importacion");
  await expect(page.getByRole("checkbox", { name: "Conservar definiciones completas" })).not.toBeChecked();
  await expect(page.getByText(/datos sensibles/)).toBeVisible();
});

test("UI-TEST-073: la importancia se distingue sin color y «Ver comparación» abre la comparación sin aplicar", async ({ page }) => {
  await abrir(page, "avisos");
  const insignia = page.locator(".insignia");
  await expect(insignia).toContainText("▲");
  await expect(insignia).toContainText("Alta");
  await page.getByRole("button", { name: "Ver comparación" }).click();
  await expect(page.getByRole("heading", { name: "Comparación con la importación" })).toBeVisible();
  const aplicaciones = await page.evaluate(() => (window as unknown as { __dobles: { ingenieria: { aplicaciones: unknown[] } } }).__dobles.ingenieria.aplicaciones.length);
  expect(aplicaciones).toBe(0);
});

test("UI-TEST-074: «Mientras no cambie» oculta el aviso, la comparación manual lo sigue mostrando y vuelve si la diferencia cambia", async ({ page }) => {
  await abrir(page, "avisos");
  await page.getByRole("button", { name: "Descartar", exact: true }).click();
  await page.getByRole("menuitem", { name: "Mientras no cambie" }).click();
  await page.getByRole("button", { name: "Descartar aviso" }).click();
  await expect(page.getByText("Sin avisos pendientes.")).toBeVisible();
  await page.getByRole("tab", { name: "Reglas y exclusiones" }).click();
  await expect(page.getByText(/Las exclusiones solo ocultan avisos/)).toBeVisible();
  await page.getByRole("navigation", { name: "Vista" }).getByRole("button", { name: "comparacion" }).click();
  await expect(page.getByText("columna:ventas.pedidos.importe")).toBeVisible();
  await page.getByRole("navigation", { name: "Vista" }).getByRole("button", { name: "avisos" }).click();
  await page.evaluate(() => (window as unknown as { __dobles: { ingenieria: { reaparecer(id: string): void } } }).__dobles.ingenieria.reaparecer("a1"));
  await expect(page.getByRole("button", { name: "Ver comparación" })).toBeVisible();
});

test("UI-TEST-075: programar cada 15 minutos en otra zona muestra la próxima ejecución en hora local con fecha y zona", async ({ page }) => {
  await abrir(page, "importacion");
  await page.getByLabel("Cada (minutos)").fill("15");
  await page.getByLabel("Zona horaria de la conexión").fill("America/New_York");
  await page.getByRole("button", { name: "Programar" }).click();
  await expect(page.getByText("2026-12-21 10:00 · Europe/Madrid (conexión: America/New_York)")).toBeVisible();
});

test("UI-TEST-076: el esquema sin permiso se marca como no leído y su baja solo se aplica si se confirma", async ({ page }) => {
  await abrir(page, "comparacion");
  await expect(page.getByText("Partes no leídas: esquema:auditoria.")).toBeVisible();
  const baja = page.getByRole("checkbox", { name: "Confirmar la baja de tabla:auditoria.registro" });
  await expect(baja).not.toBeChecked();
  await expect(page.getByRole("list", { name: "Objetos no leídos" })).toContainText("No leído");
});
