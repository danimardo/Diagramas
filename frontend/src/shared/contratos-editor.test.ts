// 004 T006 · VAL-001: Zod da el mensaje inmediato con los mismos casos que Go
// (tests/validation/casos-004.json). Donde RE2 y JavaScript discrepan, Go decide.
import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { correccionDTO, resultadoBusquedaDTO, validarConsulta, type ConsultaBusquedaDTO } from "./contratos-editor";

interface Caso {
  nombre: string;
  texto?: string;
  repetirTexto?: number;
  modo: string;
  ambito: string;
  documentoId?: string;
  regex?: boolean;
  codigo: string;
  soloGo?: boolean;
}

const { consultaBusqueda } = JSON.parse(
  readFileSync(join(import.meta.dirname, "..", "..", "..", "tests", "validation", "casos-004.json"), "utf8"),
) as { consultaBusqueda: Caso[] };

describe("casos compartidos de la consulta de búsqueda", () => {
  it.each(consultaBusqueda.map((c) => [c.nombre, c] as const))("%s", (_n, c) => {
    const texto = c.repetirTexto ? "a".repeat(c.repetirTexto) : (c.texto ?? "");
    const consulta = { texto, modo: c.modo, ambito: c.ambito, regex: c.regex, documentoId: c.documentoId } as unknown as ConsultaBusquedaDTO;
    const veredicto = validarConsulta(consulta);
    if (c.soloGo) {
      // JavaScript acepta lo que RE2 rechaza: el mensaje inmediato no lo ve y Go decide.
      expect([null, c.codigo]).toContain(veredicto);
    } else {
      expect(veredicto).toBe(c.codigo === "" ? null : c.codigo);
    }
  });
});

describe("respuestas de Go", () => {
  it("normaliza listas nulas y valida el estado del resultado", () => {
    const r = resultadoBusquedaDTO.parse({ operacionId: "op-1", terminada: true, estado: "parcial", grupos: null });
    expect(r.grupos).toEqual([]);
    expect(resultadoBusquedaDTO.safeParse({ operacionId: "op-1", terminada: true, estado: "raro", grupos: [] }).success).toBe(false);
  });
  it("una corrección sin diferencias llega como lista vacía", () => {
    const c = correccionDTO.parse({ id: "a", diagnosticoCodigo: "X-Y", documentoId: "d", revisionBase: 1, diferencias: null });
    expect(c.diferencias).toEqual([]);
  });
});
