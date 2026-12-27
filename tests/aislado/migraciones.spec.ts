// 015 T016 · UI-TEST-077 a UI-TEST-082 sobre la interfaz aislada: componentes
// reales con puertos falsos (frontend/src/aislado/EscenarioMigraciones). NO son
// extremo a extremo (TESTING.md): la server build no lleva conexiones a bases
// de datos. Ruta distinta de tests/e2e/migraciones.spec.ts por esa razón,
// como en ingenieria-inversa.spec.ts; ver specs/015-migraciones/ejecucion.md.
import { expect, test, type Page } from "@playwright/test";

async function abrir(page: Page, vista: "comparacion" | "migracion" | "pantalla", extra = ""): Promise<void> {
  await page.goto(`/aislado.html?escenario=migraciones${extra}`);
  await page.getByRole("navigation", { name: "Vista" }).getByRole("button", { name: vista }).click();
}

test("UI-TEST-077: lista y gráfico muestran las mismas diferencias, distinguibles sin color, y elegir una la resalta en ambos", async ({ page }) => {
  await abrir(page, "comparacion");
  const lista = page.getByRole("list", { name: "Lista de diferencias" });
  const grafico = page.getByRole("group", { name: "Gráfico en paralelo" });
  await expect(lista.getByRole("listitem")).toHaveCount(5);
  // Cinco diferencias; el cambio de tipo está en los dos lados.
  await expect(grafico.locator("[data-nodo]")).toHaveCount(6);
  await expect(lista.getByText("Alta", { exact: true }).first()).toBeVisible();
  await expect(lista.getByText("Baja", { exact: true }).first()).toBeVisible();
  await lista.getByRole("button", { name: /viejo/ }).click();
  await expect(grafico.locator('[data-nodo="d2"]')).toContainText("Resaltada");
  await expect(lista.getByRole("button", { name: /viejo/ })).toHaveAttribute("aria-pressed", "true");
});

test("UI-TEST-092: los dos lados comparten escala y desplazamiento, y se manejan con teclado", async ({ page }) => {
  await abrir(page, "comparacion");
  const actual = page.getByRole("group", { name: "Gráfico: Estado actual" });
  const modelo = page.getByRole("group", { name: "Gráfico: Modelo" });
  await actual.focus();
  await page.keyboard.press("+");
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("ArrowDown");
  for (const lado of [actual, modelo]) {
    await expect(lado).toHaveAttribute("data-escala", "1.25");
    await expect(lado.locator("> div")).toHaveCSS("transform", /^matrix\(1\.25, 0, 0, 1\.25, -?\d/);
  }
  expect(await actual.getAttribute("data-x")).toBe(await modelo.getAttribute("data-x"));
  // Arrastrar uno mueve los dos.
  const antes = await modelo.getAttribute("data-y");
  const caja = (await actual.boundingBox())!;
  await page.mouse.move(caja.x + caja.width - 10, caja.y + caja.height - 10);
  await page.mouse.down();
  await page.mouse.move(caja.x + caja.width - 40, caja.y + caja.height - 60);
  await page.mouse.up();
  await expect(modelo).not.toHaveAttribute("data-y", antes!);
  await page.getByRole("button", { name: "Restablecer vista" }).click();
  await expect(modelo).toHaveAttribute("data-y", "0");
});

test("UI-TEST-078: vincular dos columnas solo con teclado", async ({ page }) => {
  await abrir(page, "comparacion");
  await page.getByLabel("Elemento actual").focus();
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Tab");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("status").filter({ hasText: "Vinculadas: public.t.nombre con public.t.name" })).toBeVisible();
  const enlaces = await page.evaluate(() => (window as unknown as { __dobles: { migraciones: { enlaces: unknown[] } } }).__dobles.migraciones.enlaces);
  expect(enlaces).toEqual([{ origen: "columna:public.t.nombre", destino: "columna:public.t.name" }]);
  await expect(page.getByRole("list", { name: "Correspondencias" })).toContainText("Confirmada");
  await expect(page.getByRole("list", { name: "Lista de diferencias" }).getByText("Renombrado", { exact: true })).toBeVisible();
});

test("UI-TEST-079: las destructivas aparecen excluidas; incluirlas exige autorizarlas", async ({ page }) => {
  await abrir(page, "migracion");
  const baja = page.locator('[data-op="op-baja"]');
  await expect(baja).toContainText("Excluida");
  await expect(baja.getByRole("checkbox", { name: "Incluir op-baja" })).not.toBeChecked();
  await baja.getByRole("checkbox", { name: "Autorizar la operación destructiva op-baja" }).check();
  await expect(baja).toContainText("Incluida");
});

test("UI-TEST-080: excluir una tabla con dependientes muestra el árbol con el requisito que falta", async ({ page }) => {
  await abrir(page, "migracion");
  await page.getByRole("checkbox", { name: "Incluir op-crear" }).uncheck();
  const arbol = page.getByRole("group", { name: "Dependencias afectadas por op-crear" });
  await expect(arbol).toContainText("foranea:public.nueva.fk");
  await expect(arbol).toContainText("falta: Crear tabla tabla:public.nueva");
});

test("UI-TEST-081: con riesgo alto Generar está deshabilitado con motivo hasta simular; cambiar el destino desactualiza la simulación", async ({ page }) => {
  await abrir(page, "migracion");
  const generar = page.getByRole("button", { name: "Generar", exact: true });
  await expect(generar).toBeDisabled();
  await expect(page.getByText("Generar no está disponible: hace falta una simulación vigente")).toBeVisible();
  await page.getByRole("button", { name: "Simular" }).click();
  await expect(generar).toBeEnabled();
  await page.getByLabel("Motor de destino").selectOption("mysql");
  await expect(page.getByText("Simulación desactualizada")).toBeVisible();
  await expect(generar).toBeDisabled();
});

test("UI-TEST-082: con todo bloqueado el informe explica que no hay SQL principal y los anteriores siguen", async ({ page }) => {
  await abrir(page, "migracion", "&bloqueado=1");
  await page.getByRole("button", { name: "Generar", exact: true }).click();
  await expect(page.getByText(/No hay SQL principal que generar/)).toBeVisible();
  await expect(page.getByText("Los archivos anteriores siguen en su sitio.")).toBeVisible();
  await expect(page.getByRole("list", { name: "Archivos generados" })).toContainText("informe.md");
});

test("015 T015: recorrido completo por la pantalla, con conjunto guardado, aplicado y excepción", async ({ page }) => {
  await abrir(page, "pantalla");
  const comparar = page.getByRole("button", { name: "Comparar", exact: true });
  await expect(comparar).toBeDisabled();
  await page.getByLabel("Estado actual (a actualizar)").selectOption("conexion:c1");
  await comparar.click();
  await page.getByLabel("Elemento actual").selectOption("tabla:public.viejo");
  // Una tabla solo se vincula con otra tabla.
  await expect(page.getByLabel("Elemento del modelo").locator("option")).toHaveCount(2);
  await page.getByLabel("Elemento del modelo").selectOption("tabla:public.nueva");
  await page.getByRole("button", { name: "Vincular", exact: true }).click();

  const pasos = page.getByRole("navigation", { name: "Pasos" });
  await pasos.getByRole("button", { name: "Correspondencias" }).click();
  await page.getByLabel("Ubicación").selectOption("biblioteca");
  await page.getByLabel("Nombre del conjunto").fill("Común");
  await page.getByRole("button", { name: "Guardar las confirmadas (1)" }).click();
  const comun = page.locator('[data-conjunto="cj-1"]');
  await comun.getByRole("button", { name: "Aplicar…" }).click();
  await expect(comun.getByRole("group", { name: "Efecto de aplicar el conjunto" })).toContainText("Se aplicarán: 1");
  await comun.getByRole("button", { name: "Aplicar a la comparación" }).click();
  await comun.getByRole("button", { name: "Vincular al proyecto" }).click();
  const propio = page.locator('[data-conjunto="cj-2"]');
  await propio.getByRole("button", { name: "Cambiar solo aquí" }).click();
  await propio.getByLabel("Nuevo destino de public.viejo").fill("public.otra");
  await propio.getByRole("button", { name: "Guardar excepción" }).click();
  await expect(propio).toContainText("Excepción del proyecto; en la biblioteca: public.nueva");
  await propio.getByRole("button", { name: "Publicar en la biblioteca" }).click();
  await propio.getByRole("button", { name: "Eliminar…" }).click();
  await propio.getByRole("button", { name: "Eliminar definitivamente" }).click();
  await expect(propio).toHaveCount(0);

  await pasos.getByRole("button", { name: "Diferencias" }).click();
  await page.getByRole("button", { name: "Preparar migración" }).click();
  await page.getByRole("button", { name: "Simular" }).click();
  await page.getByRole("button", { name: "Vista previa" }).click();
  await page.getByText("001-migracion.sql").click();
  await expect(page.getByText("CREATE TABLE nueva ();")).toBeVisible();
  const generar = page.getByRole("button", { name: "Generar", exact: true });
  await expect(generar).toBeDisabled();
  await page.getByLabel("Carpeta de destino").fill("C:/salida");
  await generar.click();
  await expect(page.getByText(/Se guardaron 2 archivos en C:\/salida/)).toBeVisible();
});

test("RF-130: en modo restringido no se compara y se explica el motivo", async ({ page }) => {
  await abrir(page, "pantalla", "&restringido=1");
  await expect(page.getByRole("button", { name: "Comparar", exact: true })).toBeDisabled();
  await expect(page.getByText("El modo restringido no permite comparar ni generar migraciones.")).toBeVisible();
});

test("RF-063q: un recálculo lento ofrece pasar a manual sin detenerse", async ({ page }) => {
  await abrir(page, "migracion");
  await expect(page.getByLabel("Avisar si tarda más de")).toHaveValue("10");
  const progreso = (e: string) => page.evaluate((x) => (window as unknown as { __dobles: { migraciones: { progreso(e: string): void } } }).__dobles.migraciones.progreso(x), e);
  await progreso("en-curso");
  await expect(page.getByText("Simulando en segundo plano. Puedes seguir trabajando.")).toBeVisible();
  await progreso("lenta");
  const oferta = page.getByRole("group", { name: "Cálculo lento" });
  await expect(oferta).toContainText("más de 10 segundos y continúa");
  await expect(page.getByRole("button", { name: "Cancelar simulación" })).toBeVisible();
  await oferta.getByRole("button", { name: "Pasar a manual" }).click();
  await expect(oferta).toHaveCount(0);
  await expect(page.getByText("Recálculo manual por tu elección en este equipo.")).toBeVisible();
  await expect(page.getByText("Simulando en segundo plano. Puedes seguir trabajando.")).toBeVisible();
});

test("RF-063q y RF-018a: la duración previa solo ofrece pasar a manual, y la interfaz dice de dónde viene el ajuste", async ({ page }) => {
  await abrir(page, "migracion");
  const dobles = (e: string) => page.evaluate((x) => (window as unknown as { __dobles: { migraciones: Record<string, (e?: string) => void> } }).__dobles.migraciones[x]!(), e);
  await expect(page.getByText("Valor predeterminado")).toHaveCount(2);
  // La simulación anterior superó el umbral: se ofrece, pero el modo sigue siendo automático.
  await dobles("ofrecerManual");
  await page.getByRole("button", { name: "Simular", exact: true }).click();
  const oferta = page.getByRole("group", { name: "Cálculo lento" });
  await expect(oferta).toContainText("La simulación anterior tardó más de 10 segundos");
  await expect(page.getByLabel("Al perder vigencia")).toHaveValue("automatico");
  // Rechazar: sigue en automático, es una excepción del proyecto y no se vuelve a ofrecer.
  await oferta.getByRole("button", { name: "Seguir en automático" }).click();
  await expect(oferta).toHaveCount(0);
  await expect(page.getByLabel("Al perder vigencia")).toHaveValue("automatico");
  await expect(page.getByText("Excepción de este proyecto")).toHaveCount(1);
  // Volver al ajuste general quita la excepción.
  await page.getByRole("button", { name: "Volver al ajuste general" }).click();
  await expect(page.getByText("Excepción de este proyecto")).toHaveCount(0);
  await expect(page.getByText("Valor predeterminado")).toHaveCount(2);
});

test("UI-TEST-155: comparación, destino, estrategia, simulación y archivos SQL tienen su explicación", async ({ page }) => {
  const explica = async (tema: string, texto: RegExp) => {
    await page.getByRole("button", { name: `Ayuda sobre ${tema}`, exact: true }).click();
    await expect(page.locator(".ds-toggletip__panel")).toContainText(texto);
    await page.keyboard.press("Escape");
    await expect(page.locator(".ds-toggletip__panel")).toHaveCount(0);
  };
  await abrir(page, "pantalla");
  await explica("Comparación", /comparar no modifica nada/);
  await abrir(page, "migracion");
  await explica("Destino", /no cambia tu modelo ni conecta/);
  await explica("Estrategia", /no recupera datos borrados/);
  await explica("Simulación", /No se conecta a la base ni ejecuta nada/);
  await explica("Archivos SQL", /nunca los ejecuta/);
});
