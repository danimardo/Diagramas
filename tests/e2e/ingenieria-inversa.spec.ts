// 014 · Montaje de la ingeniería inversa en la ventana (D-EJ-10): «Importar
// catálogo» de la vista de conexiones abre UI-SCR-028 y crea el documento. La
// conexión es un SQLite desechable creado por la prueba; no hay credenciales.
// UI-TEST-071 a 076 con puertos falsos siguen en tests/aislado/ingenieria-inversa.spec.ts:
// la server build no produce permisos parciales ni cambios de esquema programados.
import { expect, test, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { DatabaseSync } from "node:sqlite";
import { abrir, datos } from "./ayuda";
import { abrirCarpeta, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

function baseSqlite(): string {
  const dir = join(datos(), "bases");
  mkdirSync(dir, { recursive: true });
  const ruta = join(dir, `ing-${randomUUID().slice(0, 8)}.db`);
  const bd = new DatabaseSync(ruta);
  bd.exec("create table clientes (id integer primary key, nombre text not null); create table pedidos (id integer primary key, cliente_id integer references clientes(id));");
  bd.close();
  return ruta;
}

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  for (let i = 0; i < 3 && (await page.getByRole("dialog").count()) > 0; i++) await page.keyboard.press("Escape");
  await cerrarTodo(page);
});

async function crearConexion(page: Page, nombre: string, ruta: string): Promise<void> {
  await page.getByRole("button", { name: "Nueva conexión" }).click();
  const dlg = page.getByRole("dialog", { name: "Nueva conexión" });
  await dlg.getByLabel("Nombre").fill(nombre);
  await dlg.getByLabel("Motor").selectOption("sqlite");
  await dlg.getByLabel("Archivo SQLite").fill(ruta);
  await dlg.getByRole("button", { name: "Guardar", exact: true }).click();
  await expect(dlg).toBeHidden();
}

test("«Importar catálogo» desde las conexiones abre UI-SCR-028 y crea el documento del proyecto", async ({ page }) => {
  const p = copiaProyecto("ing014");
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "ing014", { lectura: true, escritura: true });
  await page.getByRole("button", { name: "Conexiones", exact: true }).click();
  const importar = page.getByRole("button", { name: "Importar catálogo" });
  await expect(importar).toBeDisabled();
  await expect(page.getByText("Elige una conexión de la lista para importar su catálogo.")).toBeVisible();

  await crearConexion(page, "ing-sqlite", baseSqlite());
  // Crearla la deja como activa: la barra de estado muestra su entorno.
  await expect(page.locator("[data-region='UI-REG-010'] [data-indicador='entorno']")).toContainText("DES");
  await expect(importar).toBeEnabled();
  await importar.click();

  const dlg = page.getByRole("dialog", { name: "Importar catálogo" });
  await expect(dlg.getByRole("checkbox", { name: "clientes" })).toBeChecked();
  await expect(dlg.getByRole("checkbox", { name: "pedidos" })).toBeChecked();
  await expect(dlg.getByText("2 objetos y 0 dependencias añadidas")).toBeVisible();
  await expect(dlg.getByRole("checkbox", { name: "Conservar definiciones completas" })).not.toBeChecked();
  await dlg.getByRole("button", { name: "Importar", exact: true }).click();
  await expect(dlg).toBeHidden();
  // El documento nuevo queda abierto con las dos tablas.
  await expect(editor(page)).toContainText("Table \"main\".\"clientes\"");
  await expect(editor(page)).toContainText("Table \"main\".\"pedidos\"");
});

test("014 T030: pulsar la notificación del sistema abre la comparación", async ({ page }) => {
  await expect(page.getByRole("button", { name: "Conexiones", exact: true })).toBeVisible();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  // La server build no muestra notificaciones: se simula su respuesta.
  writeFileSync(join(datos(), "pulsar-notificacion.json"), JSON.stringify({ proyecto: "p1", aviso: "a1" }));
  await expect(page.getByRole("dialog", { name: "Comparación con la importación" })).toBeVisible();
});
