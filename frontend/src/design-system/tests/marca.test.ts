// T030 · RF-091 y R-010: el sistema derivado no lleva recursos ni nombres de la marca de origen.
import { describe, expect, it } from "vitest";
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative } from "node:path";

const raiz = join(import.meta.dirname, "..", "..", "..");
// INVENTARIO.md documenta el origen y es la única excepción admitida.
const excepciones = new Set(["src/design-system/INVENTARIO.md", "src/design-system/tests/marca.test.ts"]);
const prohibido = /becall|be call|poppins|brandlogo|brand-book/i;
const extensionesBinarias = /\.(png|jpe?g|gif|ico|svg|webp|pdf|woff2?|ttf|otf)$/i;

function recorrer(dir: string): string[] {
  if (!existsSync(dir)) return [];
  return readdirSync(dir).flatMap((nombre: string) => {
    const ruta = join(dir, nombre);
    return statSync(ruta).isDirectory() ? recorrer(ruta) : [ruta];
  });
}

const archivos = [...recorrer(join(raiz, "src")), ...recorrer(join(raiz, "dist"))].map((r) => relative(raiz, r).replaceAll("\\", "/"));

describe("sin recursos de la marca de origen", () => {
  it("ningún archivo lleva el nombre de la marca", () => {
    expect(archivos.filter((a) => prohibido.test(a))).toEqual([]);
  });

  it("ningún texto menciona la marca, su tipografía o su logotipo", () => {
    const conMencion = archivos
      .filter((a) => !excepciones.has(a) && !extensionesBinarias.test(a))
      .filter((a) => prohibido.test(readFileSync(join(raiz, a), "utf8")));
    expect(conMencion).toEqual([]);
  });

  it("el inventario existe y registra el origen y la autorización", () => {
    const inventario = join(raiz, "src/design-system/INVENTARIO.md");
    expect(existsSync(inventario)).toBe(true);
    const texto = readFileSync(inventario, "utf8");
    expect(texto).toMatch(/1\.14\.0/);
    expect(texto).toMatch(/ASM-002/);
  });
});
