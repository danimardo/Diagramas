// 017 T010 · UI-TEST-051 y UI-TEST-052 contra la server build con el Go real,
// incluido el escenario de estrés de CA-072 (5.000 tablas y 15.000 relaciones).
// Narrador es una reserva humana (T017); aquí se comprueba la región viva.
import { expect, test, type Page } from "@playwright/test";
import { writeFileSync } from "node:fs";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.setTimeout(120_000);
test.beforeEach(async ({ page }) => {
  await abrir(page);
});
test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

/** Modelo determinista: una columna por tabla cabe en el tope de 25.000 elementos (PLN-002). */
function modelo(tablas: number, porTabla: number): string {
  const n = (i: number) => `t${String(i % tablas).padStart(4, "0")}`;
  const l: string[] = [];
  for (let i = 0; i < tablas; i++) l.push(`Table ${n(i)} {\n  id integer [pk]\n}`);
  for (let k = 1; k <= porTabla; k++) for (let i = 0; i < tablas; i++) l.push(`Ref: ${n(i)}.id > ${n(i + k)}.id`);
  return l.join("\n") + "\n";
}

async function abrirModelo(page: Page, nombre: string, fuente: string) {
  const p = copiaProyecto(nombre);
  writeFileSync(p.documento, fuente);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(page.locator("[data-motor='xyflow']")).toBeVisible({ timeout: 90_000 });
}

const indicador = (page: Page) => page.locator("[data-region='UI-REG-010'] [data-indicador='rendimiento']");
const nodo = (page: Page, texto: string) => page.locator(".svelte-flow__node").filter({ has: page.locator(".nodo__titulo", { hasText: new RegExp(`^${texto}$`) }) });

test("UI-TEST-051: un modelo por encima del límite activa el modo con su motivo, paneles opacos y un solo aviso", async ({ page }) => {
  await expect(page.locator("html")).not.toHaveAttribute("data-effects", /.+/);
  await abrirModelo(page, "Grande", modelo(1001, 1));
  await expect(indicador(page)).toHaveText("Modo de rendimiento");
  await expect(indicador(page)).toHaveAccessibleDescription(/supera el tamaño/);
  await expect(page.locator("[role='status']").filter({ has: page.locator("[data-indicador='rendimiento']") })).toHaveCount(1);
  await expect(page.locator("html")).toHaveAttribute("data-effects", "lite");
  await indicador(page).click();
  const explicacion = page.getByRole("dialog", { name: "Modo de rendimiento" });
  await expect(explicacion).toContainText("La búsqueda sigue completa");
  await page.keyboard.press("Escape");
  await expect(explicacion).toHaveCount(0);
  await expect(indicador(page)).toBeFocused();
  // Al salir del documento, la ventana recupera sus efectos.
  await page.getByRole("tab", { name: "Inicio", exact: true }).click();
  await expect(indicador(page)).toHaveCount(0);
  await expect(page.locator("html")).not.toHaveAttribute("data-effects", /.+/);
});

test("un modelo dentro del límite no activa el modo ni la carga por zonas", async ({ page }) => {
  await abrirModelo(page, "Normal", modelo(40, 1));
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible();
  await expect(page.locator("[data-carga]")).toHaveCount(0);
  await expect(page.locator("[data-zona-sin-cargar]")).toHaveCount(0);
});

test("UI-TEST-052 · CA-072: con 5.000 tablas se busca una no dibujada, se muestra, y cancelar la carga no pierde el modelo", async ({ page }) => {
  const fuente = modelo(5000, 3);
  // La carga dura poco: se pulsa «Detener» en cuanto aparece.
  await page.evaluate(() => {
    const obs = new MutationObserver(() => {
      const b = document.querySelector<HTMLButtonElement>("[data-carga='en-curso'] button");
      if (!b) return;
      obs.disconnect();
      b.click();
    });
    obs.observe(document.body, { childList: true, subtree: true });
  });
  await abrirModelo(page, "Estres", fuente);
  const carga = page.locator("[data-carga]");
  await expect(carga).toHaveAttribute("data-carga", "detenida");
  await expect(carga).toContainText("de 5000");
  await expect(page.locator("[data-motor='xyflow']")).toHaveAttribute("data-total", "5000");
  await expect(nodo(page, "t4990")).toHaveCount(0);
  await page.keyboard.press("Control+Shift+F");
  const campo = page.getByRole("searchbox", { name: "Texto a buscar" });
  await expect(campo).toBeFocused();
  await campo.fill("Table t4990");
  await campo.press("Enter");
  // La búsqueda también ve los proyectos de pruebas anteriores: se elige el de esta.
  await page.getByRole("button", { name: /Ir a ventas\.dbml — Estres: Table t4990/ }).click();
  await expect(nodo(page, "t4990")).toBeVisible();
  await expect(nodo(page, "t4990")).toBeInViewport();
  // A su alrededor, la zona pendiente se ve con patrón y texto.
  await expect(page.getByRole("img", { name: "Zona sin cargar" })).toBeInViewport();

  // El modelo sigue entero: el texto no cambió y la carga se puede terminar.
  await expect(editor(page)).toBeVisible();
  await carga.getByRole("button", { name: "Continuar la carga" }).click();
  await expect(carga).toHaveCount(0, { timeout: 60_000 });
  await expect(page.locator("[data-motor='xyflow']")).toHaveAttribute("data-nodos", "5000");
});

test("017 · un modelo grande visto entero se dibuja como panorámica y al acercar vuelven los nodos", async ({ page }) => {
  await abrirModelo(page, "Panoramica", modelo(400, 1));
  const panoramica = page.locator("[data-panoramica][data-listo='1']");
  await expect(panoramica).toBeVisible({ timeout: 30_000 });
  await expect(panoramica).toHaveAccessibleName(/Vista panorámica de 400 elementos/);
  await expect(page.locator(".svelte-flow__node")).toHaveCount(0);
  await expect(page.getByText("Vista panorámica · acerca el zoom para ver el detalle")).toBeVisible();
  // Acercar con la rueda sobre el lienzo.
  const caja = (await page.locator("[data-motor='xyflow']").boundingBox())!;
  await page.mouse.move(caja.x + caja.width / 2, caja.y + caja.height / 2);
  for (let i = 0; i < 40 && (await page.locator(".svelte-flow__node").count()) === 0; i++) {
    await page.mouse.wheel(0, -400);
    await page.waitForTimeout(60);
  }
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible();
  await expect(panoramica).toHaveCount(0);
});

test("017 · desde la panorámica, ir a un resultado de la búsqueda acerca la vista y dibuja su nodo", async ({ page }) => {
  await abrirModelo(page, "PanoramicaBuscar", modelo(400, 1));
  await expect(page.locator("[data-panoramica][data-listo='1']")).toBeVisible({ timeout: 30_000 });
  await page.keyboard.press("Control+Shift+F");
  const campo = page.getByRole("searchbox", { name: "Texto a buscar" });
  await campo.fill("Table t0399");
  await campo.press("Enter");
  // La búsqueda también ve los proyectos de pruebas anteriores: se elige el de esta.
  await page.getByRole("button", { name: /Ir a ventas\.dbml — PanoramicaBuscar: Table t0399/ }).click();
  await expect(nodo(page, "t0399")).toBeVisible();
  await expect(nodo(page, "t0399")).toBeInViewport();
  await expect(page.locator("[data-panoramica]")).toHaveCount(0);
});
