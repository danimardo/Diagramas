// 002 · T039 (R1-18): las rutas que reenvía otra instancia llegan al flujo de
// apertura. La server build no tiene instancia única nativa: la prueba escribe
// <datos>/segunda-instancia.json, que ejecuta el mismo tratamiento que
// OnSecondInstanceLaunch (validar, registrar y abrir lo aceptado). Lo que no
// cubre, la detección de la segunda instancia por el sistema, queda para el
// recorrido nativo de 001 (T041).
import { expect, test } from "@playwright/test";
import { copyFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { abrir, datos } from "../ayuda";
import { cerrarTodo, copiaProyecto } from "./ayuda";

const hostiles = resolve(__dirname, "..", "..", "fixtures", "proyectos", "hostiles");

/** Simula la llegada de una segunda instancia con estos argumentos. */
async function segundaInstancia(args: string[]): Promise<void> {
  writeFileSync(join(datos(), "segunda-instancia.json"), JSON.stringify({ args, dir: datos() }));
  await new Promise((r) => setTimeout(r, 400)); // el servidor lo vigila cada 150 ms
}

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

test("T039: un documento enviado por otra instancia se abre en una pestaña", async ({ page }) => {
  const { documento } = copiaProyecto("Recibido");
  await segundaInstancia([documento]);
  await expect(page.getByRole("tab", { name: /^ventas\.dbml/ })).toBeVisible();
  await expect(page.getByText(/ruta\(s\) recibidas no se pudieron abrir/)).toHaveCount(0);
});

test("T039: lo no admitido se descarta sin avisar; un paquete hostil cuenta como fallido y lo demás se abre", async ({ page }) => {
  const { documento } = copiaProyecto("Mixto");
  const exe = join(datos(), "intruso.exe");
  writeFileSync(exe, "no es un diagrama");
  const hostil = join(datos(), "ruta-absoluta.diagramas");
  copyFileSync(join(hostiles, "ruta-absoluta.diagramas"), hostil);

  await segundaInstancia([exe, hostil, documento]);
  await expect(page.getByRole("tab", { name: /^ventas\.dbml/ })).toBeVisible();
  await expect(page.getByText("1 ruta(s) recibidas no se pudieron abrir.")).toBeVisible();
  await expect(page.getByRole("tab", { name: /intruso/ })).toHaveCount(0);

  // Recuperación: tras el fallo, otra llegada válida sigue funcionando.
  const otra = copiaProyecto("Despues");
  await segundaInstancia([otra.documento]);
  await expect(page.getByRole("tab", { name: /^ventas\.dbml/ })).toHaveCount(2);
});

test("T039: un paquete válido enviado por otra instancia aparece en el explorador", async ({ page }) => {
  const paquete = join(datos(), "recibido-valido.diagramas");
  copyFileSync(join(hostiles, "valido.diagramas"), paquete);
  await segundaInstancia([paquete]);
  await page.getByRole("button", { name: "Explorador" }).click().catch(() => {});
  await expect(page.getByRole("treeitem").first()).toBeVisible();
  await expect(page.getByText(/ruta\(s\) recibidas no se pudieron abrir/)).toHaveCount(0);
});
