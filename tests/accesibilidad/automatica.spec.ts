// 017 T016 · axe-core sobre las pantallas principales en los dos temas. Cubre
// las reglas WCAG 2.x A y AA, incluida `target-size` (2.5.8), que viene
// desactivada. No acredita por sí sola ningún criterio: los recorridos manuales
// (T017) siguen siendo necesarios (criterios.md).
import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { writeFileSync } from "node:fs";
import { abrir, abrirPreferencias, fijarSistema } from "../e2e/ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "../e2e/proyectos/ayuda";

test.setTimeout(90_000);

const ETIQUETAS = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22a", "wcag22aa"];

async function revisar(page: Page, pantalla: string) {
  const r = await new AxeBuilder({ page }).options({ runOnly: { type: "tag", values: ETIQUETAS }, rules: { "target-size": { enabled: true } } }).analyze();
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

    test("Bienvenida y Preferencias", async ({ page }) => {
      await revisar(page, "bienvenida");
      await abrirPreferencias(page);
      await revisar(page, "preferencias");
    });

    test("documento con editor, lienzo, inspector y estructura", async ({ page }) => {
      await abrirProyecto(page, `Acceso${tema}`);
      await revisar(page, "documento");
      await page.locator(".svelte-flow__node").first().click();
      await revisar(page, "documento con selección");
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
      await page.keyboard.press("Escape");
    });
  });
}
