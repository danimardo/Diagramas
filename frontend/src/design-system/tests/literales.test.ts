// T030 · Principio VI: fuera del sistema de diseño no hay colores ni medidas literales.
import { describe, expect, it } from "vitest";
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative } from "node:path";

const src = join(import.meta.dirname, "..", "..");
const carpetas = ["features", "shared", "app"];
const color = /#[0-9a-f]{3,8}\b|\b(?:rgba?|hsla?|oklch|oklab|lab|lch|hwb)\(/i;
// Medidas en px, rem o em dentro de estilos; 0 y 1px de borde se admiten.
const medida = /(?<![\w-])(?!0(?:px|rem|em)\b)(?!1px\b)\d*\.?\d+(?:px|rem|em)\b/;

function recorrer(dir: string): string[] {
  if (!existsSync(dir)) return [];
  return readdirSync(dir).flatMap((nombre: string) => {
    const ruta = join(dir, nombre);
    return statSync(ruta).isDirectory() ? recorrer(ruta) : [ruta];
  });
}

function bloquesDeEstilo(ruta: string, texto: string): string[] {
  if (ruta.endsWith(".css")) return [texto];
  const bloques = [...texto.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1] ?? "");
  const atributos = [...texto.matchAll(/style(?::[\w-]+)?="([^"]*)"/g)].map((m) => m[1] ?? "");
  return [...bloques, ...atributos];
}

export function literalesEn(ruta: string, texto: string): string[] {
  return bloquesDeEstilo(ruta, texto)
    .flatMap((b) => b.replace(/\/\*[\s\S]*?\*\//g, "").split("\n"))
    .filter((linea) => color.test(linea) || medida.test(linea))
    .map((linea) => linea.trim());
}

describe("sin literales fuera de los tokens", () => {
  it("detecta un literal de color o de medida", () => {
    expect(literalesEn("x.svelte", "<style>.a { color: #fff; }</style>")).toHaveLength(1);
    expect(literalesEn("x.svelte", "<style>.a { padding: 12px; }</style>")).toHaveLength(1);
    expect(literalesEn("x.svelte", "<style>.a { padding: var(--space-3); border: 1px solid var(--border); }</style>")).toEqual([]);
  });

  it("App y las carpetas de la aplicación solo usan tokens", () => {
    const archivos = [join(src, "App.svelte"), ...carpetas.flatMap((c) => recorrer(join(src, c)))].filter((r) =>
      /\.(svelte|css)$/.test(r),
    );
    const hallazgos = archivos.flatMap((r) =>
      literalesEn(r, readFileSync(r, "utf8")).map((l) => `${relative(src, r)}: ${l}`),
    );
    expect(hallazgos).toEqual([]);
  });
});
