// 015 T015/T016 · Recorrido real contra la server build: dos modelos DBML del
// mismo proyecto, correspondencia manual, conjunto guardado y aplicado,
// simulación y archivos SQL escritos. No interviene ninguna base de datos.
// Los estados que dependen de una conexión están en tests/aislado.
import { expect, test } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { mkdirSync, readdirSync, readFileSync, unlinkSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { abrir, datos } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.setTimeout(60_000);
test.afterEach(async ({ page }) => cerrarTodo(page));

test("comparar dos modelos, vincular, guardar y aplicar un conjunto, simular y generar el SQL", async ({ page }) => {
  const p = copiaProyecto("Migrar");
  writeFileSync(p.documento, "Table cliente {\n  id integer [pk]\n  apodo varchar(80)\n}\n");
  writeFileSync(join(p.carpeta, "modelos", "anterior.dbml"), "Table persona {\n  codigo bigint [pk]\n}\n");
  const manifiesto = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(manifiesto, "utf8"));
  m.documentos.push({ ...m.documentos[0], id: randomUUID(), ruta: "modelos/anterior.dbml" });
  writeFileSync(manifiesto, JSON.stringify(m, null, 2));

  await abrir(page);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "Migrar", { escritura: true });
  await abrirDocumento(page, "Migrar");
  // Abrir un documento lo activa cuando termina la apertura: si aún no ha terminado,
  // esa activación tardía sustituye a «Comparar y migrar» y oculta la pantalla.
  await expect(editor(page)).toBeVisible();
  await page.getByRole("button", { name: "Cambios del catálogo" }).click();
  await page.getByRole("button", { name: "Comparar y migrar" }).click();

  const pantalla = page.locator('[data-pantalla="migracion"]');
  const comparar = async () => {
    await pantalla.getByLabel(/^Modelo/).selectOption({ label: "modelos/ventas.dbml" });
    await pantalla.getByLabel("Estado actual (a actualizar)").selectOption({ label: "modelos/anterior.dbml" });
    await pantalla.getByRole("button", { name: "Comparar", exact: true }).click();
    await expect(pantalla.getByRole("list", { name: "Lista de diferencias" })).toBeVisible();
  };
  await comparar();
  const actual = pantalla.getByLabel("Elemento actual");
  await actual.selectOption({ label: "persona" });
  await pantalla.getByLabel("Elemento del modelo").selectOption({ label: "cliente" });
  await pantalla.getByRole("button", { name: "Vincular", exact: true }).click();
  await expect(pantalla.getByRole("list", { name: "Correspondencias" })).toContainText("Confirmada");
  // Con la tabla vinculada se comparan sus columnas.
  await expect(pantalla.getByRole("list", { name: "Lista de diferencias" })).toContainText("apodo");

  const pasos = pantalla.getByRole("navigation", { name: "Pasos" });
  await pasos.getByRole("button", { name: "Correspondencias" }).click();
  await pantalla.getByLabel("Nombre del conjunto").fill("Clientes");
  await pantalla.getByRole("button", { name: "Guardar las confirmadas (1)" }).click();
  await expect(pantalla.getByRole("heading", { name: "Clientes" })).toBeVisible();

  // Una comparación nueva empieza sin correspondencias y las recupera del conjunto.
  await comparar();
  await expect(pantalla.getByRole("list", { name: "Correspondencias" })).toHaveCount(0);
  await pasos.getByRole("button", { name: "Correspondencias" }).click();
  await pantalla.getByRole("button", { name: "Aplicar…" }).click();
  await pantalla.getByRole("button", { name: "Aplicar a la comparación" }).click();
  await expect(pantalla.getByText("Correspondencias aplicadas: 1.")).toBeVisible();
  await pasos.getByRole("button", { name: "Diferencias" }).click();
  await expect(pantalla.getByRole("list", { name: "Correspondencias" })).toContainText("Confirmada");

  await pantalla.getByRole("button", { name: "Preparar migración" }).click();
  await pantalla.getByRole("button", { name: "Simular" }).click();
  await expect(pantalla.getByText(/^Correctas: \d+/)).toBeVisible();

  // Editar el modelo en su pestaña rehace las operaciones y recalcula sin perder la pantalla.
  await page.getByRole("tab", { name: /ventas\.dbml/ }).click();
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.insertText("\nTable aviso {\n  id integer [pk]\n}\n");
  await page.getByRole("tab", { name: "Comparar y migrar" }).click();
  await expect(pantalla.getByRole("list", { name: "Operaciones" })).toContainText("aviso", { timeout: 15_000 });
  await expect(pantalla.getByText("Simulación vigente.")).toBeVisible({ timeout: 15_000 });
  const salida = join(datos(), "salidas", `mig-${randomUUID().slice(0, 8)}`).replace(/\\/g, "/");
  mkdirSync(salida, { recursive: true });
  await pantalla.getByLabel("Carpeta de destino").fill(salida);
  await pantalla.getByRole("button", { name: "Generar", exact: true }).click();
  await expect(pantalla.getByText(/^Se guardaron \d+ archivos en /)).toBeVisible();
  const sql = readdirSync(salida, { recursive: true, encoding: "utf8" }).filter((f) => f.endsWith(".sql")).map((f) => readFileSync(join(salida, f), "utf8")).join("\n");
  expect(sql).toMatch(/RENAME TO "?cliente/i);
  expect(sql).toMatch(/apodo/);
  expect(sql).toMatch(/CREATE TABLE [^\n]*aviso/i);

  // RF-062j: se guarda y se reabre sin la fuente (CA-062v).
  await pasos.getByRole("button", { name: "Diferencias" }).click();
  await pantalla.getByLabel("Nombre de la comparación").fill("Antes de publicar");
  await pantalla.getByRole("button", { name: "Guardar comparación" }).click();
  const guardadas = pantalla.getByRole("list", { name: "Comparaciones guardadas" });
  await expect(guardadas).toContainText("Antes de publicar");
  unlinkSync(join(p.carpeta, "modelos", "anterior.dbml"));
  await guardadas.getByRole("button", { name: /Antes de publicar/ }).click();
  await expect(pantalla.getByText(/Solo consulta/)).toBeVisible();
  await expect(pantalla.getByRole("list", { name: "Lista de diferencias" })).toContainText("apodo");
  const grafico = pantalla.getByRole("group", { name: "Gráfico en paralelo" });
  await expect(grafico.getByRole("group", { name: "Gráfico: Modelo" })).toContainText("cliente");
  await expect(pantalla.getByRole("button", { name: "Preparar migración" })).toHaveCount(0);
});
