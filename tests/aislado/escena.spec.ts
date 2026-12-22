// 003 T014 · UI-TEST-020 a UI-TEST-023 sobre la interfaz aislada: componentes
// reales de escena con puertos falsos programables (frontend/src/aislado).
// NO son extremo a extremo (TESTING.md). Ruta distinta de tests/e2e/escena.spec.ts
// por esa razón; ver specs/003-renderizado/ejecucion.md.
import { expect, test, type Page } from "@playwright/test";

const rango = { desde: 6, hasta: 14 };

async function abrir(page: Page, tema: "light" | "dark" = "light"): Promise<void> {
  await page.goto(`/aislado.html?escenario=escena&tema=${tema}`);
  await expect(page.getByRole("textbox", { name: "Fuente del documento" })).toBeVisible();
}

/** Pide una escena y devuelve el identificador de la operación. */
async function pedir(page: Page): Promise<string> {
  return page.evaluate(async () => {
    const e = window.__dobles.escena;
    const antes = e.solicitudes.length;
    e.pedir();
    while (e.solicitudes.length === antes) await new Promise((r) => setTimeout(r, 5));
    return `op-${e.solicitudes.length}`;
  });
}

/** Termina una operación con una escena de n elementos y los diagnósticos dados. */
async function terminar(
  page: Page,
  op: string,
  o: { n?: number; estado?: "vigente" | "obsoleta"; resultado?: "terminada" | "fallida"; diagnosticos?: unknown[]; sinEscena?: boolean },
): Promise<void> {
  await page.evaluate(
    ([op, o]) => {
      const n = o.n ?? 60;
      const escena = {
        documentoId: "doc-aislado", revision: 1, estado: o.estado ?? "vigente", motor: { nombre: "doble", version: "1" },
        elementos: Array.from({ length: n }, (_, i) => ({ id: `tabla:${i}`, tipo: "tabla", geometria: { x: 0, y: i, ancho: 1, alto: 1 }, etiqueta: `tabla_${i}` })),
        relaciones: [], limites: { x: 0, y: 0, ancho: 1, alto: n },
      };
      window.__dobles.escena.terminar(op, { estado: o.resultado ?? "terminada", escena: o.sinEscena ? null : escena, diagnosticos: o.diagnosticos ?? [] });
    },
    [op, o] as const,
  );
}

const errorDbml = { codigo: "DBML-SINTAXIS", gravedad: "error", clase: "sintaxis", rango, documentoId: "doc-aislado" };

declare global {
  interface Window {
    // Superficie de pruebas expuesta por frontend/src/aislado/EscenarioEscena.svelte.
    __dobles: {
      escena: {
        solicitudes: unknown[];
        canceladas: string[];
        irAlError: { desde: number; hasta: number }[];
        pedir(): void;
        terminar(op: string, r: object): void;
      };
    };
  }
}

test.describe("UI-TEST-020 · progreso desde 500 ms con la escena anterior interactiva", () => {
  test("aparece pasados 500 ms y se puede seguir desplazando la escena anterior", async ({ page }) => {
    await abrir(page);
    await terminar(page, await pedir(page), {});
    const escena = page.getByRole("region", { name: /Escena anterior/ });
    await expect(escena).toBeVisible();

    const inicio = Date.now();
    const op = await pedir(page);
    await expect(page.getByRole("progressbar")).toHaveCount(0);
    await expect(page.getByRole("progressbar")).toBeVisible();
    expect(Date.now() - inicio).toBeGreaterThanOrEqual(450);

    // La escena anterior sigue ahí y se desplaza con la rueda.
    await expect(escena).toBeVisible();
    await escena.hover();
    await page.mouse.wheel(0, 200);
    await expect.poll(() => escena.evaluate((el) => el.scrollTop)).toBeGreaterThan(0);

    await terminar(page, op, {});
    await expect(page.getByRole("progressbar")).toHaveCount(0);
  });

  test("una respuesta rápida no muestra nunca el progreso", async ({ page }) => {
    await abrir(page);
    const op = await pedir(page);
    await terminar(page, op, {});
    await page.waitForTimeout(700);
    await expect(page.getByRole("progressbar")).toHaveCount(0);
  });
});

test.describe("UI-TEST-021 · escena obsoleta", () => {
  for (const tema of ["light", "dark"] as const) {
    test(`etiqueta legible en el tema ${tema} y llevada al primer error`, async ({ page }) => {
      await abrir(page, tema);
      await terminar(page, await pedir(page), {});
      await terminar(page, await pedir(page), { estado: "obsoleta", diagnosticos: [errorDbml] });

      const etiqueta = page.getByRole("button", { name: "Vista obsoleta · se muestra la última escena válida" });
      await expect(etiqueta).toBeVisible();
      await expect(etiqueta.locator("svg")).toBeVisible(); // texto e icono, no solo color

      const contraste = await etiqueta.evaluate((el) => {
        const lienzo = document.createElement("canvas").getContext("2d", { willReadFrequently: true })!;
        const rgb = (css: string) => {
          lienzo.clearRect(0, 0, 1, 1);
          lienzo.fillStyle = "#000";
          lienzo.fillStyle = css;
          lienzo.fillRect(0, 0, 1, 1);
          const [r = 0, g = 0, b = 0] = lienzo.getImageData(0, 0, 1, 1).data;
          return [r, g, b].map((c) => {
            const s = c / 255;
            return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
          });
        };
        const luz = ([r = 0, g = 0, b = 0]: number[]) => 0.2126 * r + 0.7152 * g + 0.0722 * b;
        const estilo = getComputedStyle(el);
        const a = luz(rgb(estilo.color));
        const b = luz(rgb(estilo.backgroundColor));
        return (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
      });
      expect(contraste).toBeGreaterThanOrEqual(4.5);

      await etiqueta.click();
      await expect(page.getByRole("textbox", { name: "Fuente del documento" })).toBeFocused();
      const seleccion = await page.getByRole("textbox", { name: "Fuente del documento" }).evaluate((t: HTMLTextAreaElement) => [t.selectionStart, t.selectionEnd]);
      expect(seleccion).toEqual([rango.desde, rango.hasta]);
      expect(await page.evaluate(() => window.__dobles.escena.irAlError)).toEqual([rango]);
    });
  }

  test("la región viva anuncia la etiqueta una sola vez aunque se siga escribiendo", async ({ page }) => {
    await abrir(page);
    await terminar(page, await pedir(page), {});
    const estado = page.getByRole("region", { name: "Lienzo de la escena" }).locator("[role=status]");
    await estado.evaluate((el) => {
      (window as unknown as { __anuncios: number }).__anuncios = 0;
      new MutationObserver((ms) => {
        for (const m of ms) if ([...m.addedNodes].some((n) => (n.textContent ?? "").includes("Vista obsoleta"))) (window as unknown as { __anuncios: number }).__anuncios++;
      }).observe(el, { childList: true, subtree: true, characterData: true });
    });
    const fuente = page.getByRole("textbox", { name: "Fuente del documento" });
    await fuente.focus();
    for (const letra of "abcde") {
      await page.keyboard.type(letra);
      const op = `op-${await page.evaluate(() => window.__dobles.escena.solicitudes.length)}`;
      await terminar(page, op, { estado: "obsoleta", diagnosticos: [errorDbml] });
      await expect(page.getByRole("button", { name: /Vista obsoleta/ })).toBeVisible();
    }
    expect(await page.evaluate(() => (window as unknown as { __anuncios: number }).__anuncios)).toBe(1);
  });
});

test.describe("UI-TEST-022 · cancelado y error del motor", () => {
  test("«Cancelado» en Actividad sin modal y la escena anterior permanece", async ({ page }) => {
    await abrir(page);
    await terminar(page, await pedir(page), {});
    await pedir(page);
    await page.getByRole("button", { name: "Cancelar dibujo" }).click();

    const actividad = page.getByRole("region", { name: "Actividad y problemas" });
    await expect(actividad.getByRole("status")).toHaveText("Cancelado");
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(page.getByRole("alertdialog")).toHaveCount(0);
    await expect(page.getByRole("region", { name: /Escena anterior: 60 elementos/ })).toBeVisible();
    expect(await page.evaluate(() => window.__dobles.escena.canceladas)).toEqual(["op-2"]);
  });

  test("el error del motor se lista en Problemas con su código y la escena anterior se conserva", async ({ page }) => {
    await abrir(page);
    await terminar(page, await pedir(page), {});
    const op = await pedir(page);
    await terminar(page, op, {
      resultado: "fallida", sinEscena: true,
      diagnosticos: [{ codigo: "REN-MOTOR-FALLO", gravedad: "error", clase: "semantica", documentoId: "doc-aislado" }],
    });
    const problema = page.getByRole("listitem").filter({ hasText: "REN-MOTOR-FALLO" });
    await expect(problema).toBeVisible();
    await expect(problema).toContainText("No se pudo dibujar el diagrama");
    await expect(page.getByRole("region", { name: /Escena anterior: 60 elementos/ })).toBeVisible();
  });

  test("un fallo al solicitar es un diagnóstico, no un bloqueo", async ({ page }) => {
    await abrir(page);
    await page.evaluate(() => window.__dobles.escena.fallarSolicitud("REN-LENGUAJE-NO-ADMITIDO"));
    await page.evaluate(() => window.__dobles.escena.pedir());
    await expect(page.getByRole("listitem").filter({ hasText: "REN-LENGUAJE-NO-ADMITIDO" })).toBeVisible();
    await expect(page.getByRole("textbox", { name: "Fuente del documento" })).toBeEditable();
  });
});

test.describe("UI-TEST-023 · escena demasiado grande", () => {
  test("banda con la explicación del tope y la fuente editable", async ({ page }) => {
    await abrir(page);
    const op = await pedir(page);
    await terminar(page, op, {
      resultado: "fallida", sinEscena: true,
      diagnosticos: [{ codigo: "REN-TOPE-SUPERADO", gravedad: "error", clase: "semantica", parametros: { maximo: "200 tablas" }, documentoId: "doc-aislado" }],
    });
    const banda = page.getByRole("alert").filter({ hasText: "Escena demasiado grande" });
    await expect(banda).toBeVisible();
    await expect(banda).toContainText("200 tablas");
    await expect(banda).toContainText("El texto sigue siendo editable y no se ha perdido nada.");
    await expect(banda.getByRole("button", { name: "Modo de rendimiento" })).toBeDisabled();

    const fuente = page.getByRole("textbox", { name: "Fuente del documento" });
    await expect(fuente).toBeEditable();
    await fuente.fill("Table otra { id int }");
    await expect(fuente).toHaveValue("Table otra { id int }");
  });
});
