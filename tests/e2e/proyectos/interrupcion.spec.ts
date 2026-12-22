// 002 · UI-TEST-009 (RF-090): una operación interrumpida avisa con una banda,
// deja en solo lectura los documentos afectados y no impide editar otro
// proyecto. La server build no puede cortar su propio proceso a mitad de una
// escritura: la prueba escribe <datos>/interrupcion-simulada.json y el
// servidor deja en el diario una operación de guardado sin completar. El corte
// real del proceso y el reinicio de Windows quedan para el recorrido nativo
// (T027, reserva humana).
import { expect, test } from "@playwright/test";
import { writeFileSync } from "node:fs";
import { join } from "node:path";
import { abrir, datos } from "../ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor, proyectoEnArbol } from "./ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

test("UI-TEST-009: la banda aparece, el proyecto afectado queda en solo lectura y otro se edita con normalidad", async ({ page }) => {
  const afectado = copiaProyecto("Afectado");
  const otro = copiaProyecto("Normal");
  await abrirCarpeta(page, afectado.carpeta);
  await conceder(page, "Afectado", { escritura: true });
  await abrirCarpeta(page, otro.carpeta);
  await conceder(page, "Normal", { escritura: true });
  await abrirDocumento(page, "Afectado");
  await expect(editor(page)).not.toHaveAttribute("aria-readonly", "true");

  writeFileSync(join(datos(), "interrupcion-simulada.json"), JSON.stringify({ carpeta: afectado.carpeta }));

  const banda = page.getByRole("region", { name: "Avisos" }).getByText("Hay operaciones interrumpidas en 1 proyecto(s).", { exact: false });
  await expect(banda).toBeVisible();
  await expect(editor(page)).toHaveAttribute("aria-readonly", "true");

  await abrirDocumento(page, "Normal");
  await expect(editor(page)).not.toHaveAttribute("aria-readonly", "true");
  await editor(page).fill("Table normal {}");
  await expect(editor(page)).toContainText("Table normal {}");
  await expect(proyectoEnArbol(page, "Afectado")).toBeVisible();

  // Recuperación: resolver la operación quita la banda y devuelve la edición.
  await page.getByRole("button", { name: "Abrir Recuperación" }).click();
  await page.getByRole("button", { name: "Revertir" }).click();
  await expect(banda).toBeHidden();
  await abrirDocumento(page, "Afectado");
  await expect(editor(page)).not.toHaveAttribute("aria-readonly", "true");
});
