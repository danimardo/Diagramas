// 011 T022 · cada código IMP-, EXP-, DDL-, SQL-, SQLITE-, DRAWIO- y SVG- que
// emite Go tiene texto en las cuatro lenguas. Lee los códigos del propio
// código Go: un código nuevo sin texto rompe esta prueba.
import { readFileSync, readdirSync } from "node:fs";
import { join, resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { CATALOGOS } from "./index.svelte";

const raiz = resolve(__dirname, "..", "..", "..", "..");
const PREFIJOS = /^(IMP|EXP|DDL|SQL|SQLITE|DRAWIO|SVG)-/;

function archivosGo(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true, recursive: true })
    .filter((d) => d.isFile() && d.name.endsWith(".go") && !d.name.endsWith("_test.go"))
    .map((d) => join(d.parentPath, d.name));
}

function codigosGo(): string[] {
  const fuentes = [
    ...["export", "exporting", "interchange", "profiles"].flatMap((p) => archivosGo(join(raiz, "internal", p))),
    join(raiz, "services", "importacion.go"),
    join(raiz, "services", "exportacion.go"),
  ];
  const codigos = new Set<string>();
  for (const f of fuentes) {
    for (const m of readFileSync(f, "utf8").matchAll(/"([A-Z]+(?:-[A-Z0-9]+)+)"/g)) {
      if (PREFIJOS.test(m[1]!)) codigos.add(m[1]!);
    }
  }
  return [...codigos].sort();
}

describe("catálogo de errores de 011", () => {
  const go = codigosGo();

  it("encuentra los códigos de exportación e importación en Go", () => {
    for (const c of ["EXP-PLAN-CADUCADO", "IMP-DIALECTO-AMBIGUO", "DDL-SALIDA-NO-SEGURA", "SQL-SENTENCIA-SIN-VALIDAR"]) expect(go).toContain(c);
  });

  it.each(Object.entries(CATALOGOS))("%s tiene texto para cada código", (_idioma, catalogo) => {
    const falta = go.filter((c) => !(`error.${c}` in catalogo));
    expect(falta).toEqual([]);
  });
});
