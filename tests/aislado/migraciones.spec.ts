// 015 T016 · UI-TEST-077 a UI-TEST-082 sobre la interfaz aislada: componentes
// reales con puertos falsos (frontend/src/aislado/EscenarioMigraciones). NO son
// extremo a extremo (TESTING.md): la server build no lleva conexiones a bases
// de datos. Ruta distinta de tests/e2e/migraciones.spec.ts por esa razón,
// como en ingenieria-inversa.spec.ts; ver specs/015-migraciones/ejecucion.md.
import { expect, test, type Page } from "@playwright/test";

async function abrir(page: Page, vista: "comparacion" | "migracion", extra = ""): Promise<void> {
  await page.goto(`/aislado.html?escenario=migraciones${extra}`);
  await page.getByRole("navigation", { name: "Vista" }).getByRole("button", { name: vista }).click();
}

test("UI-TEST-077: lista y mapa muestran las mismas diferencias, distinguibles sin color, y elegir una la resalta en ambos", async ({ page }) => {
  await abrir(page, "comparacion");
  const lista = page.getByRole("list", { name: "Lista de diferencias" });
  const mapa = page.getByRole("list", { name: "Mapa de diferencias" });
  await expect(lista.getByRole("listitem")).toHaveCount(3);
  await expect(mapa.getByRole("listitem")).toHaveCount(3);
  await expect(lista.getByText("Alta", { exact: true })).toBeVisible();
  await expect(lista.getByText("Baja", { exact: true })).toBeVisible();
  await lista.getByRole("button", { name: /viejo/ }).click();
  await expect(mapa.locator('[data-nodo="d2"]')).toContainText("Resaltada");
  await expect(lista.getByRole("button", { name: /viejo/ })).toHaveAttribute("aria-pressed", "true");
});

test("UI-TEST-078: vincular dos columnas solo con teclado", async ({ page }) => {
  await abrir(page, "comparacion");
  await page.getByLabel("Columna de origen").focus();
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Tab");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("status").filter({ hasText: "Vinculadas: public.t.nombre con public.t.name" })).toBeVisible();
  const enlaces = await page.evaluate(() => (window as unknown as { __dobles: { migraciones: { enlaces: unknown[] } } }).__dobles.migraciones.enlaces);
  expect(enlaces).toHaveLength(1);
});

test("UI-TEST-079: las destructivas aparecen excluidas; incluirlas exige autorizarlas", async ({ page }) => {
  await abrir(page, "migracion");
  const baja = page.locator('[data-op="op-baja"]');
  await expect(baja).toContainText("Excluida");
  await expect(baja.getByRole("checkbox", { name: "Incluir op-baja" })).not.toBeChecked();
  await baja.getByRole("checkbox", { name: "Autorizar la operación destructiva op-baja" }).check();
  await expect(baja).toContainText("Incluida");
});

test("UI-TEST-080: excluir una tabla con dependientes muestra el árbol con el requisito que falta", async ({ page }) => {
  await abrir(page, "migracion");
  await page.getByRole("checkbox", { name: "Incluir op-crear" }).uncheck();
  const arbol = page.getByRole("group", { name: "Dependencias afectadas por op-crear" });
  await expect(arbol).toContainText("op-dep");
  await expect(arbol).toContainText("falta: op-crear");
});

test("UI-TEST-081: con riesgo alto Generar está deshabilitado con motivo hasta simular; cambiar el destino desactualiza la simulación", async ({ page }) => {
  await abrir(page, "migracion");
  const generar = page.getByRole("button", { name: "Generar", exact: true });
  await expect(generar).toBeDisabled();
  await expect(page.getByText("Generar no está disponible: MIG-SIMULACION-REQUERIDA")).toBeVisible();
  await page.getByRole("button", { name: "Simular" }).click();
  await expect(generar).toBeEnabled();
  await page.getByLabel("Motor de destino").selectOption("mysql");
  await expect(page.getByText("Simulación desactualizada")).toBeVisible();
  await expect(generar).toBeDisabled();
});

test("UI-TEST-082: con todo bloqueado el informe explica que no hay SQL principal y los anteriores siguen", async ({ page }) => {
  await abrir(page, "migracion", "&bloqueado=1");
  await page.getByRole("button", { name: "Generar", exact: true }).click();
  await expect(page.getByText(/No hay SQL principal que generar/)).toBeVisible();
  await expect(page.getByText("Los archivos anteriores siguen en su sitio.")).toBeVisible();
  await expect(page.getByRole("list", { name: "Archivos generados" })).toContainText("informe.md");
});
