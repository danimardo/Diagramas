// 002 · T042, CA-015a (RF-015a): un proyecto ya abierto desde otra ruta avisa;
// Cancelar no abre nada y «Abrir en solo lectura» abre una copia aislada.
import { expect, test } from "@playwright/test";
import { cpSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { abrir } from "../ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

test("CA-015a: el aviso de duplicado, Cancelar y Abrir en solo lectura, también tras recargar", async ({ page }) => {
  const { carpeta, documento } = copiaProyecto("Duplicable");
  const otra = `${carpeta}-copia`;
  cpSync(carpeta, otra, { recursive: true }); // mismo identificador de proyecto y de documento
  await abrirCarpeta(page, carpeta);
  await conceder(page, "Duplicable", { escritura: true });
  await abrirDocumento(page, "Duplicable");
  await expect(editor(page)).not.toHaveAttribute("aria-readonly", "true");

  await abrirCarpeta(page, otra);
  const aviso = page.getByRole("dialog", { name: "Este proyecto ya está abierto" });
  await expect(aviso).toBeVisible();
  await expect(aviso).toContainText(carpeta);
  await aviso.getByRole("button", { name: "Cancelar" }).last().click();
  await expect(aviso).toBeHidden();
  await expect(page.getByRole("treeitem", { expanded: true })).toHaveCount(1);

  await abrirCarpeta(page, otra);
  await aviso.getByRole("button", { name: "Abrir en solo lectura" }).click();
  await expect(aviso).toBeHidden();
  const copia = page.getByRole("treeitem").filter({ has: page.locator("[data-copia]") });
  await expect(copia).toHaveCount(1);
  await expect(copia).toContainText("Copia duplicada");
  await copia.getByRole("button", { name: /^ventas\.dbml/ }).click();
  await expect(editor(page)).toHaveAttribute("aria-readonly", "true");
  await expect(page.locator("[data-indicador='solo-lectura']")).toContainText("copia duplicada");
  // El editor no expone saltos de línea en textContent: se compara el archivo en disco.
  const textoCopia = (await editor(page).textContent()) ?? "";
  const archivoCopia = readFileSync(join(otra, "modelos", "ventas.dbml"), "utf8");

  // El original sigue editable, y guardarlo no toca la copia.
  await page.getByRole("tab", { name: /^ventas\.dbml/ }).first().click();
  await expect(editor(page)).not.toHaveAttribute("aria-readonly", "true");
  await editor(page).fill("Table solo_original {}\n");
  await editor(page).press("Control+s");
  await expect.poll(() => readFileSync(documento, "utf8")).toBe("Table solo_original {}\n");
  expect(readFileSync(join(otra, "modelos", "ventas.dbml"), "utf8")).toBe(archivoCopia);

  // Tras recargar, las dos pestañas siguen distinguidas y la copia en solo lectura.
  await page.waitForTimeout(1000);
  await page.reload();
  await expect(page.getByRole("tab", { name: /^ventas\.dbml/ })).toHaveCount(2);
  await expect(page.getByRole("dialog", { name: "Este proyecto ya está abierto" })).toHaveCount(0);
  await expect(page.locator("[data-copia]")).toHaveCount(1);
  await page.getByRole("tab", { name: /^ventas\.dbml/ }).last().click();
  await expect(editor(page)).toHaveAttribute("aria-readonly", "true");
  await expect(editor(page)).toContainText(textoCopia);
});
