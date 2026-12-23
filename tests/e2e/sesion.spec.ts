// 002 T084 y 004 T062 · RF-006 (vista del lienzo e inicio en Bienvenida) y
// RF-050 (reglas desactivables y persistentes) contra la server build. Recargar
// la página repite el arranque de la interfaz, pero no reinicia Go: el
// reinicio del proceso se cubre en las pruebas de Go. El cierre silencioso
// depende del cierre de la ventana nativa y no se puede probar aquí.
import { expect, test, type Page } from "@playwright/test";
import { writeFileSync } from "node:fs";
import { abrir, abrirPreferencias, categoria, elegir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

async function abrirModelo(page: Page, nombre: string, fuente?: string) {
  const p = copiaProyecto(nombre);
  if (fuente) writeFileSync(p.documento, fuente);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
}

const problema = (page: Page) => page.locator(".escena-panel__problema[data-codigo='DBML-TABLA-SIN-PK']");
const interruptor = (page: Page) => page.getByRole("switch", { name: "DBML: tabla sin clave primaria" });

async function abrirReglas(page: Page) {
  await abrirPreferencias(page);
  await categoria(page, "Editor");
}
async function pulsarRegla(page: Page) {
  await page.locator("label", { has: interruptor(page) }).click();
}

test("RF-050: desactivar una regla retira sus diagnósticos y sigue así al recargar", async ({ page }) => {
  await abrirModelo(page, "Reglas", "Table suelta {\n  nombre text\n}\n");
  await expect(problema(page)).toBeVisible();
  await abrirReglas(page);
  await expect(interruptor(page)).toBeChecked();
  await pulsarRegla(page);
  await expect(interruptor(page)).not.toBeChecked();
  await page.getByRole("tab", { name: /^ventas\.dbml/ }).click();
  await expect(problema(page)).toHaveCount(0);

  await page.waitForTimeout(800); // la sesión se guarda 500 ms después del último cambio
  await page.reload();
  // La sesión se restaura después de arrancar y activa su pestaña.
  await expect(page.getByRole("tab", { name: /^ventas\.dbml/ })).toHaveAttribute("aria-selected", "true");
  await abrirReglas(page);
  await expect(interruptor(page)).not.toBeChecked();
  await pulsarRegla(page);
  await expect(interruptor(page)).toBeChecked();
});

test("RF-006: el zoom y el desplazamiento del lienzo se restauran", async ({ page }) => {
  await abrirModelo(page, "Vista");
  const vista = () => page.locator(".svelte-flow__viewport").evaluate((e) => (e as HTMLElement).style.transform);
  const inicial = await vista();
  const caja = (await page.locator(".svelte-flow__pane").boundingBox())!;
  await page.mouse.move(caja.x + 40, caja.y + 40);
  await page.mouse.wheel(0, 300);
  await page.mouse.down({ button: "middle" });
  await page.mouse.move(caja.x + 140, caja.y + 100, { steps: 4 });
  await page.mouse.up({ button: "middle" });
  await expect.poll(vista).not.toBe(inicial);
  const movida = await vista();
  await page.waitForTimeout(800); // la sesión se guarda 500 ms después del último cambio

  await page.reload();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
  await expect.poll(vista).toBe(movida);
});

test("RF-006: con «Abrir en Bienvenida» no se reabren las pestañas sin cambios", async ({ page }) => {
  await abrirModelo(page, "Inicio");
  await abrirPreferencias(page);
  await elegir(page, "Abrir en Bienvenida");
  await page.waitForTimeout(800);
  await page.reload();
  await expect(page.getByRole("tab", { name: "Bienvenida" })).toHaveAttribute("aria-selected", "true");
  await expect(page.getByRole("tab", { name: /^ventas\.dbml/ })).toHaveCount(0);
  await abrirPreferencias(page);
  await elegir(page, "Restaurar la sesión anterior");
});
