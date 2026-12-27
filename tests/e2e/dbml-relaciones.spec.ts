// 006 · UI-TEST-140 (RF-054g) y UI-TEST-141 (RF-054h) contra la server build:
// la enumeración es una tarjeta, y las líneas de relación y sus etiquetas se
// leen en claro y oscuro.
import { expect, test, type Page } from "@playwright/test";
import { writeFileSync } from "node:fs";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

const FUENTE = `Enum estado_pedido {
  nuevo
  pagado
  enviado
}

Table clientes {
  id integer [pk]
}

Table pedidos {
  id integer [pk]
  cliente_id integer [ref: > clientes.id]
  estado estado_pedido
}

TableGroup ventas {
  clientes
  pedidos
}
`;

test.beforeEach(async ({ page }) => {
  await abrir(page);
  const p = copiaProyecto("Relaciones");
  writeFileSync(p.documento, FUENTE);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "Relaciones", { escritura: true });
  await abrirDocumento(page, "Relaciones");
  await expect(editor(page)).toBeVisible();
  await expect(page.locator(".svelte-flow__edge").first()).toBeAttached({ timeout: 15_000 });
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

/** Contraste de la línea sobre el lienzo y de la etiqueta sobre su fondo, con los colores ya calculados. */
const contrastes = (page: Page) =>
  page.evaluate(() => {
    const rgb = (css: string) => {
      const c = document.createElement("canvas").getContext("2d", { willReadFrequently: true })!;
      c.fillStyle = css;
      c.fillRect(0, 0, 1, 1);
      const [r, g, b, a] = c.getImageData(0, 0, 1, 1).data;
      return { canales: [r!, g!, b!], opaco: a === 255 };
    };
    const lum = (c: number[]) => {
      const [r, g, b] = c.map((v) => (v / 255 <= 0.03928 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4));
      return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!;
    };
    const razon = (a: number[], b: number[]) => (Math.max(lum(a), lum(b)) + 0.05) / (Math.min(lum(a), lum(b)) + 0.05);
    /** Primer fondo opaco bajo el elemento. */
    const fondo = (el: Element | null): number[] => {
      for (; el; el = el.parentElement) {
        const c = rgb(getComputedStyle(el).backgroundColor);
        if (c.opaco) return c.canales;
      }
      return [255, 255, 255];
    };
    const linea = document.querySelector<SVGPathElement>(".svelte-flow__edge-path")!;
    const etiqueta = document.querySelector<HTMLElement>(".svelte-flow__edge-label")!;
    const trazo = rgb(getComputedStyle(linea).stroke);
    return {
      linea: razon(trazo.canales, fondo(document.querySelector(".svelte-flow"))),
      etiqueta: razon(rgb(getComputedStyle(etiqueta).color).canales, fondo(etiqueta)),
      texto: etiqueta.textContent,
    };
  });

for (const tema of ["light", "dark"] as const) {
  test(`UI-TEST-141: relaciones legibles en ${tema}`, async ({ page }) => {
    await page.evaluate((t) => (document.documentElement.dataset.theme = t), tema);
    const c = await contrastes(page);
    expect(c.texto).toBe("N:1");
    expect(c.linea).toBeGreaterThanOrEqual(3);
    expect(c.etiqueta).toBeGreaterThanOrEqual(4.5);
  });
}

test("UI-TEST-141: las líneas pasan por delante de la zona y por detrás de las tablas", async ({ page }) => {
  const z = await page.evaluate(() => {
    const capa = (s: string) => Number(getComputedStyle(document.querySelector(s)!).zIndex) || 0;
    const zona = document.querySelector(".nodo--zona")!.closest<HTMLElement>(".svelte-flow__node")!;
    const linea = document.querySelector(".svelte-flow__edge")!.closest("svg")!;
    const tabla = document.querySelector(".nodo--tarjeta")!.closest<HTMLElement>(".svelte-flow__node")!;
    const lineaDespues = (a: Element) => Boolean(a.compareDocumentPosition(linea) & Node.DOCUMENT_POSITION_FOLLOWING);
    return { zona: Number(getComputedStyle(zona).zIndex), linea: capa(".svelte-flow__edges svg"), tabla: Number(getComputedStyle(tabla).zIndex), trasZona: lineaDespues(zona) };
  });
  expect(z.linea > z.zona || (z.linea === z.zona && z.trasZona)).toBe(true);
  expect(z.tabla).toBeGreaterThan(z.linea);
});

test("UI-TEST-140: la enumeración es una tarjeta con icono de lista y sus valores", async ({ page }) => {
  const tarjeta = page.locator(".nodo--tarjeta").filter({ has: page.locator(".nodo__titulo", { hasText: /^estado_pedido$/ }) });
  await expect(tarjeta).toHaveAttribute("data-color", "cat-6");
  await expect(tarjeta.locator(".nodo__simbolo [data-icono='list']")).toBeVisible();
  await expect(tarjeta.getByRole("listitem")).toHaveCount(3);
  await expect(tarjeta.locator("[data-columna]")).toHaveCount(0);
  expect(await tarjeta.getByRole("listitem").first().evaluate((f) => (f as HTMLElement).offsetHeight)).toBe(24);
});
