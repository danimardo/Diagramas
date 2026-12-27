// 002 · UI-TEST-007, 008, 010, 011 y 012 contra la server build (T026).
// UI-TEST-009 y 013 y la segunda instancia (T039) se cubren en Go: la server
// build no simula cortes, reinicios ni instancias (ver ejecucion.md).
import { expect, test } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { abrir, datos } from "../ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol, renombrar, seleccionar, textoSeleccionado } from "./ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

test("UI-TEST-012: un proyecto ajeno abre restringido y conceder lectura no concede escritura", async ({ page }) => {
  const { carpeta } = copiaProyecto("Recibido");
  await abrirCarpeta(page, carpeta);
  await abrirDocumento(page, "Recibido");
  const avisos = page.getByRole("region", { name: "Avisos" });
  await expect(avisos).toContainText("Proyecto recibido");
  await expect(avisos).toContainText("No se ejecuta nada");
  await expect(editor(page)).toHaveAttribute("aria-readonly", "true");
  await expect(page.locator("[data-indicador='solo-lectura']")).toContainText("proyecto recibido");

  await conceder(page, "Recibido", { lectura: true });
  await expect(editor(page)).toHaveAttribute("aria-readonly", "true");

  await conceder(page, "Recibido", { escritura: true });
  await expect(editor(page)).not.toHaveAttribute("aria-readonly", "true");
  await expect(page.getByText("No se ejecuta nada")).toHaveCount(0);
});

test("UI-TEST-008: un cambio externo abre una sola banda que persiste hasta decidir", async ({ page }) => {
  const { carpeta, documento } = copiaProyecto("Conflicto");
  await abrirCarpeta(page, carpeta);
  await conceder(page, "Conflicto", { escritura: true });
  await abrirDocumento(page, "Conflicto");
  await editor(page).fill("Table local {}\n");
  writeFileSync(documento, "Table externa {}\n");
  await editor(page).press("Control+s");

  const banda = page.getByRole("region", { name: "Avisos" }).getByText("ventas.dbml cambió fuera de Diagramas");
  await expect(banda).toHaveCount(1);
  await expect(page.getByRole("tab", { name: /ventas\.dbml, en conflicto/ })).toBeVisible();
  await page.getByRole("button", { name: "Más tarde" }).click();
  await expect(banda).toHaveCount(1);
  expect(readFileSync(documento, "utf8")).toBe("Table externa {}\n");

  await page.getByRole("button", { name: "Recargar" }).click();
  await expect(banda).toHaveCount(0);
  await expect(editor(page)).toContainText("Table externa {}");
});

test("UI-TEST-010: dos documentos homónimos muestran su proyecto en la pestaña", async ({ page }) => {
  const a = copiaProyecto("Norte");
  const b = copiaProyecto("Sur");
  await abrirCarpeta(page, a.carpeta);
  await abrirCarpeta(page, b.carpeta);
  await abrirDocumento(page, "Norte");
  await abrirDocumento(page, "Sur");
  await expect(page.getByRole("tab", { name: /^ventas\.dbml — Norte/ })).toBeVisible();
  await expect(page.getByRole("tab", { name: /^ventas\.dbml — Sur/ })).toBeVisible();
});

test("UI-TEST-011: un reciente movido muestra el motivo con Quitar y Relocalizar", async ({ page }) => {
  const { carpeta } = copiaProyecto("Movido");
  await abrirCarpeta(page, carpeta);
  await renombrar(carpeta, `${carpeta}-nuevo`);
  await page.reload();
  const fila = page.locator("[data-reciente]").filter({ hasText: "Movido" });
  await expect(fila).toHaveAttribute("data-reciente", "no-disponible");
  await expect(fila).toContainText("No encontrado");
  await expect(fila.getByRole("button", { name: "Relocalizar…" })).toBeVisible();

  await fila.getByRole("button", { name: "Relocalizar…" }).click();
  const dialogo = page.getByRole("dialog", { name: "Relocalizar…" });
  await dialogo.getByLabel("Ruta absoluta").fill(`${carpeta}-nuevo`);
  await dialogo.getByRole("button", { name: "Aceptar" }).click();
  await expect(proyectoEnArbol(page, "Movido")).toBeVisible();

  await page.getByRole("tab", { name: "Bienvenida" }).click();
  const disponible = page.locator("[data-reciente='disponible']").filter({ hasText: "Movido" });
  await disponible.getByRole("button", { name: "Quitar Movido de recientes" }).click();
  await expect(page.locator("[data-reciente]").filter({ hasText: "Movido" })).toHaveCount(0);
});

test("PAR-025: un reciente disponible se reabre desde la lista y un archivo suelto movido explica que no está", async ({ page }) => {
  const id = randomUUID().slice(0, 8);
  const nombre = `suelto-${id}.dbml`;
  const ruta = join(datos(), `suelto-${id}.dbml`);
  writeFileSync(ruta, "Table suelta {\n  id integer [pk]\n}\n");
  await page.getByRole("tab", { name: "Bienvenida" }).click();
  await page.getByRole("button", { name: "Abrir archivo o paquete…" }).click();
  const dialogo = page.getByRole("dialog", { name: "Abrir archivo o paquete" });
  await dialogo.getByLabel("Ruta absoluta").fill(ruta);
  await dialogo.getByRole("button", { name: "Aceptar" }).click();
  await expect(dialogo).toBeHidden();
  const pestana = page.getByRole("tab", { name: new RegExp(`^${nombre}`) });
  await expect(editor(page)).toContainText("Table suelta");
  await page.getByRole("button", { name: new RegExp(`^Cerrar ${nombre}`) }).click();
  await expect(pestana).toHaveCount(0);

  await page.getByRole("tab", { name: "Bienvenida" }).click();
  const fila = page.locator("[data-reciente]").filter({ hasText: nombre });
  await expect(fila).toHaveAttribute("data-reciente", "disponible");
  await fila.getByRole("button", { name: new RegExp(`^${nombre}`) }).click();
  await expect(pestana).toHaveAttribute("aria-selected", "true");
  await expect(editor(page)).toContainText("Table suelta");
  await page.getByRole("button", { name: new RegExp(`^Cerrar ${nombre}`) }).click();
  await expect(pestana).toHaveCount(0);

  await renombrar(ruta, `${ruta}.movido`);
  await page.reload();
  await expect(fila).toHaveAttribute("data-reciente", "no-disponible");
  await expect(fila).toContainText("No encontrado");
  await expect(fila.getByRole("button", { name: "Relocalizar…" })).toBeVisible();
  await fila.getByRole("button", { name: `Quitar ${nombre} de recientes` }).click();
  await expect(fila).toHaveCount(0);
});

test("UI-TEST-007: cerrar con cambios pide decidir y mantener borradores no toca los originales", async ({ page }) => {
  const { carpeta, documento } = copiaProyecto("Cierre");
  const original = readFileSync(documento, "utf8");
  await abrirCarpeta(page, carpeta);
  await conceder(page, "Cierre", { escritura: true });
  await abrirDocumento(page, "Cierre");
  await editor(page).fill("Table sin guardar {}\n");

  await page.getByRole("tab", { name: "Bienvenida" }).click();
  await page.getByRole("button", { name: "Nuevo documento…" }).click();
  await page.getByRole("dialog", { name: "Nuevo documento" }).getByRole("button", { name: "Crear" }).click();
  await expect(page.getByRole("tab", { name: /^Sin título \d+/ })).toBeVisible();
  await editor(page).fill("graph TD; a-->b");

  await page.getByRole("button", { name: /^Cerrar Sin título/ }).click();
  const dialogo = page.getByRole("dialog", { name: "Hay cambios sin guardar" });
  await expect(dialogo.getByRole("checkbox", { name: /^Sin título/ })).toBeChecked();
  await expect(dialogo.getByRole("button", { name: "Guardar seleccionados" })).toBeFocused();
  await dialogo.getByRole("button", { name: "Mantener como borradores" }).click();
  await expect(dialogo).toBeHidden();
  await expect(page.getByRole("tab", { name: /^Sin título/ })).toHaveCount(0);

  await page.getByRole("button", { name: /^Cerrar ventas\.dbml/ }).click();
  await expect(dialogo.getByRole("checkbox", { name: "ventas.dbml" })).toBeChecked();
  await dialogo.getByRole("button", { name: "Descartar…" }).click();
  await expect(dialogo.getByRole("alert")).toContainText("ventas.dbml");
  await dialogo.getByRole("button", { name: "Descartar cambios" }).click();
  await expect(page.getByRole("tab", { name: /^ventas\.dbml/ })).toHaveCount(0);
  expect(readFileSync(documento, "utf8")).toBe(original);
});

test("PAR-027: cancelar el cierre de una pestaña con cambios conserva el texto y el estado", async ({ page }) => {
  const { carpeta, documento } = copiaProyecto("Cancelar");
  const original = readFileSync(documento, "utf8");
  await abrirCarpeta(page, carpeta);
  await conceder(page, "Cancelar", { escritura: true });
  await abrirDocumento(page, "Cancelar");
  await editor(page).fill("Table pendiente {}\n");

  await page.getByRole("button", { name: /^Cerrar ventas\.dbml/ }).click();
  const dialogo = page.getByRole("dialog", { name: "Hay cambios sin guardar" });
  await expect(dialogo).toBeVisible();
  await dialogo.getByRole("button", { name: "Cancelar" }).last().click();
  await expect(dialogo).toBeHidden();
  await expect(page.getByRole("tab", { name: /^ventas\.dbml/ })).toHaveCount(1);
  await expect(editor(page)).toContainText("Table pendiente {}");
  expect(readFileSync(documento, "utf8")).toBe(original);
});

test("PAR-024: cambiar de pestaña y volver recupera la selección del documento", async ({ page }) => {
  const a = copiaProyecto("Este");
  const b = copiaProyecto("Oeste");
  await abrirCarpeta(page, a.carpeta);
  await abrirCarpeta(page, b.carpeta);
  await abrirDocumento(page, "Este");
  await seleccionar(page, 6, 8);
  await abrirDocumento(page, "Oeste");
  await page.getByRole("tab", { name: /^ventas\.dbml — Este/ }).click();
  await expect.poll(() => textoSeleccionado(page)).toBe("clientes");
});

test("UI-TEST-013 y PAR-028: al recargar vuelven las pestañas, la activa, la selección y el «Sin título» sin guardar", async ({ page }) => {
  const { carpeta } = copiaProyecto("Sesion");
  await abrirCarpeta(page, carpeta);
  await abrirDocumento(page, "Sesion");
  await seleccionar(page, 3, 6);
  await page.getByRole("tab", { name: "Bienvenida" }).click();
  await page.getByRole("button", { name: "Nuevo documento…" }).click();
  await page.getByRole("dialog", { name: "Nuevo documento" }).getByRole("button", { name: "Crear" }).click();
  const sinTitulo = page.getByRole("tab", { name: /^Sin título \d+/ });
  await expect(sinTitulo).toBeVisible();
  const nombre = (await sinTitulo.textContent())?.match(/Sin título \d+/)?.[0] ?? "";
  await editor(page).fill("Table borrador {}\n");
  await page.waitForTimeout(1500);

  await page.reload();
  await expect(page.getByRole("tab", { name: new RegExp(`^${nombre}`) })).toHaveAttribute("aria-selected", "true");
  await expect(editor(page)).toContainText("Table borrador {}");
  await page.getByRole("tab", { name: /^ventas\.dbml/ }).click();
  await expect.poll(() => textoSeleccionado(page)).toBe("le cli");
});

test("Escenario 10: abrir, editar, guardar, cerrar con cambios y reabrir la sesión", async ({ page }) => {
  const { carpeta, documento } = copiaProyecto("Recorrido");
  await abrirCarpeta(page, carpeta);
  await conceder(page, "Recorrido", { escritura: true });
  await abrirDocumento(page, "Recorrido");
  await editor(page).fill("Table primera {}\n");
  await editor(page).press("Control+s");
  await expect.poll(() => readFileSync(documento, "utf8")).toBe("Table primera {}\n");

  await editor(page).fill("Table segunda {}\n");
  await page.getByRole("button", { name: /^Cerrar ventas\.dbml/ }).click();
  const dialogo = page.getByRole("dialog", { name: "Hay cambios sin guardar" });
  await dialogo.getByRole("button", { name: "Guardar seleccionados" }).click();
  await expect(dialogo).toBeHidden();
  await expect.poll(() => readFileSync(documento, "utf8")).toBe("Table segunda {}\n");
  await expect(page.getByRole("tab", { name: /^ventas\.dbml/ })).toHaveCount(0);

  await abrirDocumento(page, "Recorrido");
  await page.waitForTimeout(1000);
  await page.reload();
  await expect(page.getByRole("tab", { name: /^ventas\.dbml/ })).toBeVisible();
  await expect(editor(page)).toContainText("Table segunda {}");
});
