// 009 · Etiqueta de la familia en la barra del documento (RF-114, UI-TEST-048
// y UI-TEST-049): se deduce de la matriz de capacidades y de los diagnósticos.
import { describe, expect, it } from "vitest";
import type { CapacidadDTO } from "../../shared/contratos-mermaid";
import type { DiagnosticoDTO } from "../../shared/contratos-escena";
import { FAMILIAS, familiaDe, resumenCapacidades } from "./familia";

const cap = (familia: string, operacion: string, estado = "admitida"): CapacidadDTO => ({ lenguaje: "mermaid", familia, operacion, estado });
const diag = (codigo: string, parametros?: Record<string, string>): DiagnosticoDTO => ({
  codigo,
  gravedad: "error",
  clase: "semantica",
  documentoId: "d",
  ...(parametros ? { parametros } : {}),
});

describe("familiaDe", () => {
  it("toma la familia de la matriz de capacidades", () => {
    expect(familiaDe([cap("flowchart", "estilo"), cap("flowchart", "mover", "no-admitida")], [])).toEqual({ tipo: "admitida", id: "flowchart" });
  });

  it("una familia excluida sale del diagnóstico, con el identificador de la familia", () => {
    expect(familiaDe([], [diag("MMD-FAMILIA-NO-ADMITIDA", { familia: "zenuml", motivo: "renderizador-externo" })])).toEqual({ tipo: "excluida", id: "zenuml" });
  });

  it("una cabecera desconocida no inventa una familia", () => {
    expect(familiaDe([], [diag("MMD-FAMILIA-DESCONOCIDA")])).toEqual({ tipo: "desconocida" });
  });

  it("sin datos todavía no hay familia", () => {
    expect(familiaDe([], [])).toBeNull();
  });

  it("el inventario trae las 33 familias admitidas y la excluida con nombre", () => {
    expect(FAMILIAS).toHaveLength(34);
    expect(new Set(FAMILIAS).size).toBe(34);
  });
});

describe("resumenCapacidades", () => {
  it("separa lo que se puede editar gráficamente de lo que no", () => {
    const r = resumenCapacidades([cap("class", "estilo"), cap("class", "etiqueta"), cap("class", "mover", "no-admitida")]);
    expect(r).toEqual({ admitidas: ["estilo", "etiqueta"], noAdmitidas: ["mover"] });
  });
});
