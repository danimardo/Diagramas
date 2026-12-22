// T030 · UI-TEST-006 · RF-091: contraste WCAG 2.2 AA de los pares de tokens en ambos temas,
// incluido el vidrio sobre el peor fondo (UI-DEU-004).
import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const css = readFileSync(join(import.meta.dirname, "..", "tokens", "tokens.css"), "utf8").replace(/\/\*[\s\S]*?\*\//g, "");

type Tema = Map<string, string>;

function bloques(selector: RegExp): Tema {
  const tema: Tema = new Map();
  for (const m of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    const sel = (m[1] ?? "").split(";").pop()?.trim() ?? "";
    if (!selector.test(sel)) continue;
    for (const d of (m[2] ?? "").matchAll(/(--[\w-]+)\s*:\s*([^;]+);/g)) tema.set(d[1]!, d[2]!.trim());
  }
  return tema;
}

const claro = bloques(/^:root$/);
const oscuro = new Map([...claro, ...bloques(/^:root\[data-theme="dark"\]$/)]);

type RGB = [number, number, number];

function hex(valor: string): RGB {
  const h = valor.replace("#", "");
  const n = parseInt(h.length === 3 ? [...h].map((c) => c + c).join("") : h.slice(0, 6), 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

function mezcla(a: RGB, b: RGB, t: number): RGB {
  return [0, 1, 2].map((i) => a[i]! * t + b[i]! * (1 - t)) as RGB;
}

function resolver(tema: Tema, valor: string, profundidad = 0): RGB {
  if (profundidad > 10) throw new Error(`referencia circular en ${valor}`);
  const v = valor.trim();
  if (v.startsWith("#")) return hex(v);
  const ref = /^var\((--[\w-]+)\)$/.exec(v);
  if (ref) {
    const destino = tema.get(ref[1]!);
    if (!destino) throw new Error(`token sin definir: ${ref[1]}`);
    return resolver(tema, destino, profundidad + 1);
  }
  const mix = /^color-mix\(in srgb,\s*(.+?)\s+(\d+(?:\.\d+)?)%,\s*(.+)\)$/.exec(v);
  if (mix) return mezcla(resolver(tema, mix[1]!, profundidad + 1), resolver(tema, mix[3]!, profundidad + 1), Number(mix[2]) / 100);
  throw new Error(`valor no resoluble: ${v}`);
}

function color(tema: Tema, token: string): RGB {
  return resolver(tema, `var(${token})`);
}

function luminancia(c: RGB): number {
  const [r, g, b] = c.map((v) => {
    const s = v / 255;
    return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  }) as RGB;
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

export function relacion(a: RGB, b: RGB): number {
  const [x, y] = [luminancia(a), luminancia(b)];
  return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
}

const TEXTO = 4.5;
const GRAFICO = 3;
const fondosTexto = ["--surface", "--surface-raised", "--surface-sunken", "--canvas"];
const estados = ["--status-success", "--status-warning", "--status-danger", "--status-info", "--status-loss"];
const categorias = Array.from({ length: 8 }, (_, i) => `--cat-${i}`);

function pares(tema: Tema): Array<[string, RGB, RGB, number]> {
  const p: Array<[string, RGB, RGB, number]> = [];
  const par = (fg: string, bg: string, min: number) => p.push([`${fg} / ${bg}`, color(tema, fg), color(tema, bg), min]);

  for (const bg of fondosTexto) par("--text-primary", bg, TEXTO);
  for (const bg of ["--surface", "--surface-raised", "--surface-sunken"]) par("--text-secondary", bg, TEXTO);
  for (const bg of ["--surface", "--surface-raised"]) {
    par("--text-interactive", bg, TEXTO);
    par("--text-accent", bg, TEXTO);
    par("--border-strong", bg, GRAFICO);
    par("--focus", bg, GRAFICO);
    par("--indicator-accent", bg, GRAFICO);
    for (const e of estados) par(e, bg, TEXTO);
  }
  par("--color-on-primary", "--surface-button-primary", TEXTO);
  par("--color-on-primary", "--interactive-hover", TEXTO);
  par("--color-on-primary", "--interactive-active", TEXTO);
  par("--color-on-accent", "--surface-button-accent", TEXTO);
  par("--color-on-accent", "--accent-hover", TEXTO);
  par("--focus", "--canvas", GRAFICO);
  par("--canvas-relation", "--canvas", GRAFICO);
  for (const c of categorias) {
    par(c, "--canvas", GRAFICO);
    par("--cat-text", c, TEXTO);
  }

  // Avisos: título y texto sobre el fondo tintado de Alert (12 % del estado sobre --surface).
  for (const e of estados) {
    const tintado = mezcla(color(tema, e), color(tema, "--surface"), 0.12);
    p.push([`${e} / aviso tintado`, color(tema, e), tintado, TEXTO]);
    p.push([`--text-primary / aviso ${e}`, color(tema, "--text-primary"), tintado, TEXTO]);
  }

  // Vidrio (UI-DEU-004): tinte con la opacidad más baja sobre el peor fondo posible del lienzo.
  const opacidad = Number(tema.get("--glass-opacity-subtle"));
  const tinte = color(tema, "--glass-tint");
  for (const bajo of [...categorias, "--canvas-relation", "--text-primary", "--canvas"]) {
    const vidrio = mezcla(tinte, color(tema, bajo), opacidad);
    p.push([`--text-primary / vidrio sobre ${bajo}`, color(tema, "--text-primary"), vidrio, TEXTO]);
  }
  return p;
}

describe.each([
  ["claro", claro],
  ["oscuro", oscuro],
])("tema %s", (_nombre, tema) => {
  it("cada par de tokens alcanza el contraste mínimo", () => {
    const fallos = pares(tema)
      .map(([nombre, fg, bg, min]) => ({ nombre, r: relacion(fg, bg), min }))
      .filter(({ r, min }) => r < min)
      .map(({ nombre, r, min }) => `${nombre}: ${r.toFixed(2)} < ${min}`);
    expect(fallos).toEqual([]);
  });
});

describe("cálculo de contraste", () => {
  it("negro sobre blanco es 21:1", () => {
    expect(relacion([0, 0, 0], [255, 255, 255])).toBeCloseTo(21, 5);
  });
});
