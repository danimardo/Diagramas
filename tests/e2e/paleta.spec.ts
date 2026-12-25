// 002 T048 · Paleta de órdenes contra la server build con el Go real. Es una
// prueba de navegador: no comprueba el menú nativo ni «Salir».
import { expect, test } from "@playwright/test";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.setTimeout(60_000);
test.afterEach(async ({ page }) => {
  if ((await page.getByRole("dialog").count()) > 0) await page.keyboard.press("Escape");
  await cerrarTodo(page);
});

test("RF-013 y RF-094: Ctrl+Mayús+P ejecuta órdenes por teclado y devuelve el foco", async ({ page }) => {
  const p = copiaProyecto("Paleta");
  await abrir(page);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "Paleta", { escritura: true });
  await abrirDocumento(page, "Paleta");
  await editor(page).click();

  await page.keyboard.press("Control+Shift+P");
  const paleta = page.getByRole("dialog", { name: "Paleta de órdenes" });
  const campo = paleta.getByRole("combobox", { name: "Buscar una orden" });
  await expect(campo).toBeFocused();
  await expect(paleta.getByRole("option", { name: /Renombrar/ })).toHaveAttribute("aria-disabled", "true");
  await page.keyboard.press("Escape");
  await expect(paleta).toBeHidden();
  await expect(editor(page)).toBeFocused();

  await page.keyboard.press("Control+Shift+P");
  await campo.fill("guardar como");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("dialog", { name: "Elegir destino" })).toBeVisible();
  await page.keyboard.press("Escape");

  await page.keyboard.press("Control+Shift+P");
  await expect(paleta.getByRole("option").first()).toContainText("Guardar como"); // reciente arriba
  await campo.fill("prefer");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("tab", { name: "Preferencias" })).toBeVisible();
});

test("el botón de la pantalla vacía abre la paleta", async ({ page }) => {
  await abrir(page);
  await cerrarTodo(page);
  const boton = page.getByRole("button", { name: "Paleta de órdenes" });
  await boton.click();
  await expect(page.getByRole("combobox", { name: "Buscar una orden" })).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(boton).toBeFocused();
});
