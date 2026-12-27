// D28 (002 RF-014): si un guardado no llega al paquete porque cambió fuera,
// reabrirlo conserva los cambios aparte y avisa.
import { expect, test } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { abrir, datos } from "../ayuda";
import { abrirDocumento, cerrarTodo, conceder, editor } from "./ayuda";

test.afterEach(async ({ page }) => cerrarTodo(page));

const fixture = resolve(__dirname, "..", "..", "fixtures", "proyectos", "hostiles", "valido.diagramas");

async function abrirPaquete(page: import("@playwright/test").Page, ruta: string): Promise<void> {
  // Sin pestañas abiertas, «Inicio» es un botón del área de documento.
  await page.getByRole("tab", { name: "Inicio", exact: true }).or(page.getByRole("main").getByRole("button", { name: "Inicio", exact: true })).first().click();
  await page.getByRole("button", { name: "Abrir archivo o paquete" }).click();
  const dialogo = page.getByRole("dialog", { name: /^Abrir archivo o paquete/ });
  await dialogo.getByLabel("Ruta absoluta").fill(ruta);
  await dialogo.getByRole("button", { name: "Aceptar" }).click();
  await expect(dialogo).toBeHidden();
}

test("reabrir un paquete que cambió fuera conserva lo no empaquetado y avisa", async ({ page }) => {
  const dir = join(datos(), "paquetes");
  mkdirSync(dir, { recursive: true });
  const paquete = join(dir, `pend-${randomUUID().slice(0, 8)}.diagramas`);
  const original = readFileSync(fixture);
  writeFileSync(paquete, original);
  await abrir(page);
  await abrirPaquete(page, paquete);
  const nombre = "Ventas";
  await conceder(page, nombre, { lectura: true, escritura: true });
  await abrirDocumento(page, nombre);
  await editor(page).fill("Table solo_en_la_carpeta {}\n");

  // Otro programa reescribe el paquete: mismo contenido, con un comentario zip.
  const fin = Buffer.from(original.subarray(original.length - 22));
  fin.writeUInt16LE(5, 20);
  writeFileSync(paquete, Buffer.concat([original.subarray(0, original.length - 22), fin, Buffer.from("fuera")]));
  await editor(page).click();
  await page.keyboard.press("Control+s");
  await expect(page.getByRole("alert").filter({ hasText: /DOC-CONFLICTO|No se pudo/ }).first()).toBeVisible();
  await cerrarTodo(page);

  await abrirPaquete(page, paquete);
  const aviso = page.getByRole("alert").filter({ hasText: `Cambios apartados de ${nombre}` });
  await expect(aviso).toContainText("pendientes");
  const carpeta = (await aviso.textContent())!.match(/Los cambios se conservan en (.+?): ábrela/)![1]!;
  expect(readFileSync(join(carpeta, "modelos", "ventas.dbml"), "utf8")).toContain("Table solo_en_la_carpeta {}");
  // El paquete comparte identificador de proyecto con el de otras pruebas y el
  // servidor sigue vivo: sin el archivo, abrir otro no cuenta como duplicado.
  await cerrarTodo(page);
  rmSync(paquete);
});
