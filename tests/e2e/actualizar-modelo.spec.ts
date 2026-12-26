// 015 T030 (RF-060b, UI-TEST-095) · «Actualizar el modelo» contra la server
// build: se importa una base SQLite desechable, la base cambia y la
// comparación a tres versiones escribe el cambio en el DBML. Solo lee la base.
import { expect, test } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { existsSync, mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { DatabaseSync } from "node:sqlite";
import { abrir, datos } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.setTimeout(60_000);
test.afterEach(async ({ page }) => cerrarTodo(page));

function sql(ruta: string, orden: string): void {
  const bd = new DatabaseSync(ruta);
  bd.exec(orden);
  bd.close();
}

test("ver antes y después, actualizar el modelo y deshacerlo, solo con teclado", async ({ page }) => {
  const dir = join(datos(), "bases");
  mkdirSync(dir, { recursive: true });
  const base = join(dir, `act-${randomUUID().slice(0, 8)}.db`);
  sql(base, "create table clientes (id integer primary key, nombre text not null);");
  const p = copiaProyecto("Actualizar");
  await abrir(page);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "Actualizar", { lectura: true, escritura: true });

  await page.getByRole("button", { name: "Conexiones", exact: true }).click();
  await page.getByRole("button", { name: "Nueva conexión" }).click();
  const dlg = page.getByRole("dialog", { name: "Nueva conexión" });
  const conexion = `act-${randomUUID().slice(0, 6)}`;
  await dlg.getByLabel("Nombre").fill(conexion);
  await dlg.getByLabel("Motor").selectOption("sqlite");
  await dlg.getByLabel("Archivo SQLite").fill(base);
  await dlg.getByRole("button", { name: "Guardar", exact: true }).click();
  await page.getByRole("button", { name: "Importar catálogo" }).click();
  const importar = page.getByRole("dialog", { name: "Importar catálogo" });
  await importar.getByRole("button", { name: "Importar", exact: true }).click();
  await expect(editor(page)).toContainText('Table "main"."clientes"');
  // Preparación del caso: el modelo de la comparación es un documento del
  // proyecto. Se guarda lo importado sobre ventas.dbml y se apunta el registro
  // de la importación a ese documento (hoy 014 lo deja ligado al documento sin
  // título, que no figura entre los modelos del proyecto).
  await editor(page).click();
  await page.keyboard.press("Control+s");
  const destino = page.getByRole("dialog", { name: "Elegir destino" });
  const copia = join(p.carpeta, "importado.txt");
  await destino.getByLabel("Ruta absoluta").fill(copia);
  await destino.getByRole("button", { name: "Aceptar" }).click();
  await expect(destino).toBeHidden();
  await expect.poll(() => existsSync(copia)).toBe(true);
  await cerrarTodo(page);
  writeFileSync(p.documento, readFileSync(copia));
  const manifiesto = JSON.parse(readFileSync(join(p.carpeta, "manifest.json"), "utf8"));
  const ventas: string = manifiesto.documentos[0].id;
  const registros = join(p.carpeta, "ingenieria");
  const [nombre] = readdirSync(registros);
  const registro = JSON.parse(readFileSync(join(registros, nombre!), "utf8"));
  registro.documentoId = ventas;
  writeFileSync(join(registros, `${ventas}.json`), JSON.stringify(registro));
  await page.getByRole("button", { name: "Explorador", exact: true }).click();
  await abrirDocumento(page, "Actualizar");
  await expect(editor(page)).toContainText('Table "main"."clientes"');

  // La base cambia después de importar.
  sql(base, "alter table clientes add column alta text;");
  await page.getByRole("button", { name: "Cambios del catálogo" }).click();
  await page.getByRole("button", { name: "Comparar y migrar" }).click();
  const pantalla = page.locator('[data-pantalla="migracion"]');
  const modelo = pantalla.getByLabel(/^Modelo/);
  await modelo.selectOption({ label: "modelos/ventas.dbml" });
  await pantalla.getByLabel("Estado actual (a actualizar)").selectOption({ label: `Conexión ${conexion}` });
  await pantalla.getByLabel("Comparar también con la importación original").check();
  await pantalla.getByRole("button", { name: "Comparar", exact: true }).click();

  const actualizar = pantalla.getByRole("button", { name: "Actualizar el modelo" });
  await actualizar.focus();
  await page.keyboard.press("Enter");
  const cambios = pantalla.getByRole("region", { name: "Cambios en el modelo" });
  await expect(cambios.getByRole("heading", { name: "Cambios en el modelo" })).toBeFocused();
  await expect(cambios).toContainText("alta");

  // Cancelar no escribe y devuelve el foco.
  await cambios.getByRole("button", { name: "Cancelar" }).focus();
  await page.keyboard.press("Enter");
  await expect(actualizar).toBeFocused();
  await page.keyboard.press("Enter");
  await cambios.getByRole("button", { name: "Aplicar al modelo" }).focus();
  await page.keyboard.press("Enter");
  await expect(pantalla.getByRole("status", { name: "Actualización del modelo" })).toContainText("Modelo actualizado");
  await expect(pantalla.getByRole("button", { name: "Preparar migración" })).toBeDisabled();

  const pestana = page.getByRole("tab", { name: /ventas\.dbml/ });
  await pestana.click();
  await expect(editor(page)).toContainText("alta TEXT");
  await page.getByRole("tab", { name: "Comparar y migrar" }).click();
  await pantalla.getByRole("button", { name: "Deshacer la actualización" }).focus();
  await page.keyboard.press("Enter");
  await expect(pantalla.getByRole("status", { name: "Actualización del modelo" })).toContainText("deshecha");
  await pestana.click();
  await expect(editor(page)).not.toContainText("alta TEXT");
});
