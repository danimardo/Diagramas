// Genera frontend/src/design-system/tokens.json y su copia incrustada en
// internal/styles/tokens.json desde los tokens CSS del sistema de diseño
// (005 T017). Uso: node tests/tokens/generar.mjs
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const raiz = join(dirname(fileURLToPath(import.meta.url)), "..", "..");
const css = readFileSync(join(raiz, "frontend", "src", "design-system", "tokens", "tokens.css"), "utf8");

function bloque(selector) {
  const i = css.indexOf(`${selector} {`);
  if (i < 0) throw new Error(`falta ${selector}`);
  const resto = css.slice(i);
  return resto.slice(0, resto.indexOf("\n}"));
}

function tema(selector) {
  const d = {};
  for (const m of bloque(selector).matchAll(/(--(?:canvas|canvas-grid|canvas-relation|cat-[0-7]|cat-text)):\s*(#[0-9A-Fa-f]{6})\s*;/g)) {
    d[m[1]] = m[2].toUpperCase();
  }
  return {
    lienzo: d["--canvas"],
    rejilla: d["--canvas-grid"],
    relacion: d["--canvas-relation"],
    categorias: Array.from({ length: 8 }, (_, i) => d[`--cat-${i}`]),
    textoCategoria: d["--cat-text"],
  };
}

const doc = { version: 1, temas: { claro: tema(":root"), oscuro: tema(':root[data-theme="dark"]') } };
const texto = JSON.stringify(doc, null, 2) + "\n";
writeFileSync(join(raiz, "frontend", "src", "design-system", "tokens.json"), texto);
writeFileSync(join(raiz, "internal", "styles", "tokens.json"), texto);
console.log("tokens.json generado");
