// 003 · T020 (R1-34): cada código de diagnóstico que emite un motor en Go
// tiene texto en los cuatro idiomas. Lee los códigos del propio código Go
// para que un código nuevo sin texto rompa esta prueba.
import { readFileSync, readdirSync } from "node:fs";
import { join, resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { en } from "../locales/en";
import { es } from "../locales/es";
import { fr } from "../locales/fr";
import { pt } from "../locales/pt";
import { CODIGOS_RENDER } from "../../diagnosticos/diagnosticos";

const raiz = resolve(__dirname, "..", "..", "..", "..", "..");

/** Códigos declarados como constantes de diagnóstico en los paquetes de motor. */
function codigosGo(): string[] {
  // 009: los códigos MMD- del adaptador Mermaid, incluidos los motivos de su
  // matriz de edición, también llegan a la interfaz.
  const dirs = [join(raiz, "internal", "diagrams"), join(raiz, "internal", "languages", "mermaid")];
  const motores = join(raiz, "internal", "engines");
  try {
    for (const d of readdirSync(motores, { withFileTypes: true, recursive: true })) {
      if (d.isDirectory()) dirs.push(join(d.parentPath, d.name));
    }
  } catch {
    // aún no hay motores (T011)
  }
  const codigos = new Set<string>();
  for (const dir of dirs) {
    for (const f of readdirSync(dir)) {
      if (!f.endsWith(".go") || f.endsWith("_test.go")) continue;
      for (const m of readFileSync(join(dir, f), "utf8").matchAll(/Codigo\w*\s*=\s*"([A-Z]+(?:-[A-Z0-9]+)+)"/g)) {
        codigos.add(m[1]!);
      }
    }
  }
  return [...codigos].sort();
}

describe("catálogo de diagnósticos", () => {
  const go = codigosGo();

  it("encuentra los códigos de 003 en Go y coinciden con CODIGOS_RENDER", () => {
    expect(go.filter((c) => c.startsWith("REN-"))).toEqual([...CODIGOS_RENDER].sort());
  });

  it.each(Object.entries({ es, en, pt, fr }))("cada código emitido tiene texto en %s", (_, catalogo) => {
    const faltan = go.filter((c) => !(`diag.${c}` in catalogo) || !(catalogo as Record<string, string>)[`diag.${c}`]);
    expect(faltan).toEqual([]);
  });
});
