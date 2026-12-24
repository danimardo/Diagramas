// 013 T021 · UI-TEST-068 y UI-TEST-069 sobre la interfaz aislada: componentes
// reales con puertos falsos (frontend/src/aislado/EscenarioConexiones). NO son
// extremo a extremo: la server build no puede producir un servidor que rechace
// credenciales ni un permiso insuficiente, ni disparar una comprobación
// automática sin credenciales. UI-TEST-065 a 067 y 070 están en
// tests/e2e/conexiones.spec.ts contra el Go real.
import { expect, test, type Page } from "@playwright/test";

interface Dobles {
  fallos: Record<string, { codigo: string; parametros?: Record<string, string> }>;
  credenciales: { id: string; guardar: boolean; longitud: number }[];
  almacenNoDisponible: boolean;
  emitirAviso(e: { conexionId: string; codigo: string }): void;
}
const dobles = (page: Page) => page.evaluateHandle(() => (window as unknown as { __dobles: { conexiones: Dobles } }).__dobles.conexiones);

test.beforeEach(async ({ page }) => {
  await page.goto("/aislado.html?escenario=conexiones");
  await expect(page.getByRole("button", { name: "Nueva conexión" })).toBeVisible();
  await expect(page.locator("li[data-conexion]")).toHaveCount(3);
});

const fila = (page: Page, nombre: string) => page.locator(`li[data-conexion="${nombre}"]`);

test("UI-TEST-068: una comprobación automática sin credenciales añade un aviso y el foco no se mueve", async ({ page }) => {
  const editor = page.getByLabel("Editor simulado");
  await editor.click();
  await page.keyboard.type("Table clientes");
  await page.evaluate(() => (window as unknown as { __dobles: { conexiones: Dobles } }).__dobles.conexiones.emitirAviso({ conexionId: "c2", codigo: "CON-SIN-CREDENCIALES" }));
  const estado = fila(page, "Ventas producción").getByRole("status").filter({ hasText: "Faltan credenciales" });
  await expect(estado).toBeVisible();
  // Sin diálogo y con el foco donde estaba: se puede seguir escribiendo.
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(editor).toBeFocused();
  await page.keyboard.type(" {}");
  await expect(editor).toHaveValue("Table clientes {}");
  // La acción es de la persona: «Introducir credenciales» abre UI-SCR-027 con las opciones por defecto.
  await fila(page, "Ventas producción").getByRole("button", { name: "Introducir credenciales", exact: true }).click();
  const dlg = page.getByRole("dialog", { name: /Credenciales de «Ventas producción»/ });
  await expect(dlg.getByRole("radio", { name: "Solo esta sesión" })).toBeChecked();
  await expect(dlg.getByRole("radio", { name: "Guardar en el almacén de Windows" })).not.toBeChecked();
});

test("UI-TEST-069: conectividad, credenciales rechazadas y permiso insuficiente muestran su texto y su acción", async ({ page }) => {
  await (
    await dobles(page)
  ).evaluate((d) => {
    d.fallos["c1"] = { codigo: "CON-CONECTIVIDAD" };
    d.fallos["c2"] = { codigo: "CON-CREDENCIALES-RECHAZADAS" };
    d.fallos["c3"] = { codigo: "CON-PERMISOS", parametros: { objeto: "ventas.facturas" } };
  });
  await fila(page, "Ventas desarrollo").getByRole("button", { name: "Probar Ventas desarrollo" }).click();
  await expect(fila(page, "Ventas desarrollo").getByRole("status").filter({ hasText: "Sin conexión" })).toBeVisible();

  const pro = fila(page, "Ventas producción");
  await pro.getByRole("button", { name: "Probar Ventas producción" }).click();
  // Producción avisa antes de abrir la conexión (CA-CONEX-05).
  await page.getByRole("dialog", { name: "Vas a conectar a producción" }).getByRole("button", { name: "Conectar" }).click();
  await expect(pro.getByRole("status").filter({ hasText: "Credenciales rechazadas · reintentos suspendidos" })).toBeVisible();
  await expect(pro.getByRole("button", { name: "Revisar credenciales" })).toBeVisible();

  const pru = fila(page, "Ventas pruebas");
  await pru.getByRole("button", { name: "Probar Ventas pruebas" }).click();
  await expect(pru.getByRole("status").filter({ hasText: "Permiso insuficiente en ventas.facturas" })).toBeVisible();
  // Los estados son texto, no solo color: un lector de pantalla los lee como estado.
  await expect(pro.getByRole("status").first()).toHaveAttribute("data-gravedad", "error");
});

test("las credenciales no se muestran, se vacían y el almacén caído se explica sin perder la sesión", async ({ page }) => {
  await (await dobles(page)).evaluate((d) => (d.almacenNoDisponible = true));
  await fila(page, "Ventas desarrollo").getByRole("button", { name: "Credenciales de Ventas desarrollo" }).click();
  const dlg = page.getByRole("dialog", { name: /Credenciales de/ });
  const campo = dlg.getByLabel("Contraseña");
  await expect(campo).toHaveAttribute("type", "password");
  await campo.fill("secreto-de-prueba");
  await dlg.locator("label").filter({ hasText: "Guardar en el almacén de Windows" }).click();
  await dlg.getByRole("button", { name: "Usar credenciales" }).click();
  await expect(dlg.getByRole("alert")).toContainText("El almacén de Windows no está disponible");
  await expect(dlg.getByRole("radio", { name: "Guardar en el almacén de Windows" })).toBeDisabled();
  await expect(campo).toHaveValue("");
  const llegadas = await (await dobles(page)).evaluate((d) => d.credenciales);
  expect(llegadas).toEqual([{ id: "c1", guardar: true, longitud: 17 }]);
});

test("sacar una conexión de producción exige confirmarlo con los nombres de ambas categorías", async ({ page }) => {
  await fila(page, "Ventas producción").getByRole("button", { name: "Editar Ventas producción" }).click();
  const dlg = page.getByRole("dialog", { name: /Conexión «Ventas producción»/ });
  await dlg.getByRole("tab", { name: "Entorno" }).click();
  await dlg.getByLabel("Categoría de entorno").selectOption({ label: "DES · Desarrollo" });
  await expect(dlg.getByText(/pasa de «Producción» \(producción\) a «Desarrollo»/)).toBeVisible();
  const guardar = dlg.getByRole("button", { name: "Guardar", exact: true });
  await expect(guardar).toBeDisabled();
  await dlg.locator("label").filter({ hasText: "Confirmo que ya no es de producción" }).click();
  await expect(guardar).toBeEnabled();
});
