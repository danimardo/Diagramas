// 002 T086 · Preferencias › Almacenamiento contra la server build con el Go real.
import { expect, test } from "@playwright/test";
import { abrir, abrirPreferencias, categoria } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.setTimeout(60_000);
test.afterEach(async ({ page }) => cerrarTodo(page));

test("RF-088: consumo por proyecto, liberación con vista previa y límites", async ({ page }) => {
  const p = copiaProyecto("Almacen");
  await abrir(page);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "Almacen", { escritura: true });
  await abrirDocumento(page, "Almacen");
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type("\nTable almacen_e2e {\n  id int\n}\n");
  await page.keyboard.press("Control+s");

  await abrirPreferencias(page);
  await categoria(page, "Almacenamiento");
  await expect(page.getByText(/El historial local ocupa/)).toBeVisible();
  // El input nativo va repintado: se pulsa su texto, como haría la persona.
  await page.locator("label").filter({ hasText: /Almacen.* · / }).click();
  await expect(page.getByRole("checkbox", { name: /Almacen.* · / })).toBeChecked();
  await page.getByRole("button", { name: "Ver qué se liberaría" }).click();
  await expect(page.getByText(/Se quitarían \d+ puntos|No hay nada que liberar/)).toBeVisible();

  const dias = page.getByLabel("Días que se conservan los puntos automáticos");
  await dias.fill("0");
  await page.getByRole("button", { name: "Guardar límites" }).click();
  await expect(page.getByRole("alert").filter({ hasText: "entre 1 y 3650" })).toBeVisible();
  await dias.fill("90");
  await page.getByRole("button", { name: "Guardar límites" }).click();
  await expect(page.getByText("Límites guardados.")).toBeVisible();
});
