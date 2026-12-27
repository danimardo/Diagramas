// 005 RF-154a y 009 RF-115a a c: el aspecto en la aplicación montada.
import { expect, test } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { abrir } from "./ayuda";
import { abrirCarpeta, cerrarTodo, conceder, copiaProyecto, proyectoEnArbol } from "./proyectos/ayuda";

const FLUJO = `flowchart TD
  A([Alta]) --> B{Decidir}
  subgraph V [Validación]
    B --> C[Guardar]
  end
  C --> D[(Datos)]
`;
const TABLAS = `Table clientes {
  id int [pk]
  nombre varchar
}
`;

test("formas, zonas y texto legible sobre un fondo propio", async ({ page }) => {
  await abrir(page);
  const p = copiaProyecto("Aspecto");
  const manifest = join(p.carpeta, "manifest.json");
  const m = JSON.parse(readFileSync(manifest, "utf8"));
  rmSync(p.documento);
  m.vistas = [];
  writeFileSync(join(p.carpeta, "modelos", "flujo.mmd"), FLUJO);
  writeFileSync(join(p.carpeta, "modelos", "tablas.dbml"), TABLAS);
  writeFileSync(join(p.carpeta, "modelos", "tablas.dbml.diagramas.json"), JSON.stringify({ formato: 1, posiciones: {}, estilos: { "tabla:public.clientes": { manual: { relleno: "#E000E0" } }, "tabla:clientes": { manual: { relleno: "#E000E0" } } } }));
  m.documentos = [
    { id: randomUUID(), ruta: "modelos/flujo.mmd", tipo: "mermaid", vinculado: false },
    { id: randomUUID(), ruta: "modelos/tablas.dbml", tipo: "dbml", vinculado: false },
  ];
  writeFileSync(manifest, JSON.stringify(m, null, 2));
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "Aspecto", { escritura: true });

  await proyectoEnArbol(page, "Aspecto").getByRole("button", { name: /^flujo\.mmd/ }).click();
  for (const forma of ["estadio", "rombo", "rectangulo", "cilindro", "zona"]) {
    await expect(page.locator(`.nodo[data-forma="${forma}"]`).first()).toBeVisible({ timeout: 30_000 });
  }
  await expect(page.locator(".svelte-flow__edge path[marker-end]").first()).toBeAttached();

  await proyectoEnArbol(page, "Aspecto").getByRole("button", { name: /^tablas\.dbml/ }).click();
  const tabla = page.locator(".nodo--tarjeta.nodo--tinta");
  await expect(tabla).toBeVisible({ timeout: 30_000 });
  for (const s of [".nodo__titulo", ".nodo__nombre", ".nodo__tipo"]) {
    await expect(tabla.locator(s).first()).toHaveCSS("color", "rgb(0, 0, 0)");
  }
  await cerrarTodo(page);
});
