// Contra la server build: nada se sale del diálogo Exportar (011) ni el botón
// «Distribución» tapa la barra de la vista ER al dividir a la derecha (005,
// 006). Se mide en los anchos en que se informó.
import { expect, test } from "@playwright/test";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

async function abrirModelo(page: import("@playwright/test").Page, nombre: string) {
  await abrir(page);
  const p = copiaProyecto(nombre);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
}

test("los campos de ancho, alto y resolución caben en el diálogo Exportar", async ({ page }) => {
  await abrirModelo(page, "ExpAncho");
  await page.keyboard.press("Control+e");
  const d = page.getByRole("dialog", { name: "Exportar" });
  await expect(d).toBeVisible();
  const dialogo = (await d.boundingBox())!;
  const campos = d.locator(".tamano input");
  await expect(campos).toHaveCount(3);
  for (const campo of await campos.all()) {
    const c = (await campo.boundingBox())!;
    expect(c.x).toBeGreaterThanOrEqual(dialogo.x);
    expect(c.x + c.width, "el campo se sale por la derecha").toBeLessThanOrEqual(dialogo.x + dialogo.width);
  }
  await page.keyboard.press("Escape");
});

for (const ancho of [1366, 1600, 1920]) {
  test(`con el lienzo a la derecha, «Distribución» no tapa la barra de la vista ER (${ancho}x900)`, async ({ page }) => {
    await page.setViewportSize({ width: ancho, height: 900 });
    await abrirModelo(page, `Dividir${ancho}`);
    await page.getByRole("toolbar", { name: "Distribución" }).getByRole("button", { name: "Distribución" }).click();
    await page.getByRole("menuitem", { name: "Dividir a la derecha" }).click();
    const barra = page.locator("[data-region='dbml-barra']");
    await expect(barra).toBeVisible();
    // La disposición se guarda entre pruebas: se restablece al terminar.
    try {
      for (const boton of await barra.locator("button, select").all()) {
        const tapado = () =>
          boton.evaluate((e) => {
            const r = e.getBoundingClientRect();
            return [0.05, 0.5, 0.95].some((f) => {
              const arriba = document.elementFromPoint(r.x + r.width * f, r.y + r.height / 2);
              return !arriba || !(e === arriba || e.contains(arriba));
            });
          });
        await expect.poll(tapado, (await boton.textContent()) ?? "selector").toBe(false);
      }
    } finally {
      await page.getByRole("toolbar", { name: "Distribución" }).getByRole("button", { name: "Distribución" }).click();
      await page.getByRole("menuitem", { name: "Restablecer distribución inicial" }).click();
    }
  });
}
