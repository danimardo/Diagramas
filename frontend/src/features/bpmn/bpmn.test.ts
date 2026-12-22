// 008 · Lógica del lado de la interfaz de BPMN sin dibujo: tipos de nodo,
// etiqueta del tipo y contenido que no se ejecuta (RF-113, UI-TEST-045 a 047).
import { describe, expect, it } from "vitest";
import type { DiagnosticoDTO, EscenaDTO } from "../../shared/contratos-escena";
import { tipoNodo } from "../lienzo/extensiones";
import { ejecutablesPorElemento, etiquetaTipo, FORMAS, registrarBpmn } from "./registro";

const rect = { x: 0, y: 0, ancho: 100, alto: 60 };
const el = (id: string, tipo: string, desde: number, hasta: number, padre?: string): EscenaDTO["elementos"][number] => ({
  id,
  tipo,
  geometria: rect,
  rango: { desde, hasta },
  ...(padre ? { padre } : {}),
});
const escena = {
  documentoId: "d",
  revision: 1,
  estado: "vigente",
  motor: { nombre: "bpmn", version: "1" },
  elementos: [el("proceso:p", "proceso", 0, 1000), el("carril:c", "carril", 10, 900, "proceso:p"), el("nodo:s", "tarea-script", 100, 300, "carril:c"), el("nodo:t", "tarea", 400, 500, "carril:c")],
  relaciones: [],
  limites: rect,
} as unknown as EscenaDTO;
const diag = (desde: number, hasta: number, tipo = "script"): DiagnosticoDTO => ({
  codigo: "BPMN-NO-SE-EJECUTA",
  gravedad: "informacion",
  clase: "semantica",
  rango: { desde, hasta },
  parametros: { elemento: "s", tipo },
  documentoId: "d",
});

describe("registro de BPMN", () => {
  it("registra carriles, participantes, procesos y subprocesos como contenedores", () => {
    registrarBpmn();
    for (const t of ["participante", "proceso", "carril", "subproceso"]) expect(tipoNodo("bpmn", t).contenedor, t).toBe(true);
    expect(tipoNodo("bpmn", "tarea").contenedor).toBeFalsy();
  });

  it("distingue los tipos por forma, no solo por color", () => {
    expect(FORMAS["evento-inicio"]).toBe("circulo");
    expect(FORMAS["compuerta-exclusiva"]).toBe("rombo");
    expect(FORMAS["tarea-usuario"]).toBe("redondeada");
    expect(tipoNodo("bpmn", "compuerta-paralela").forma).toBe("rombo");
  });

  it("la etiqueta del tipo cae al valor crudo si no se conoce", () => {
    const t = (k: string) => (k === "bpmn.tipo.tarea-script" ? "Tarea de script" : k);
    expect(etiquetaTipo("tarea-script", t)).toBe("Tarea de script");
    expect(etiquetaTipo("raro", t)).toBe("raro");
  });
});

describe("contenido que no se ejecuta", () => {
  it("se asigna al elemento más interno que contiene el rango, no a sus contenedores", () => {
    const m = ejecutablesPorElemento(escena, [diag(150, 250)]);
    expect([...m.keys()]).toEqual(["nodo:s"]);
    expect(m.get("nodo:s")?.[0]?.parametros?.["tipo"]).toBe("script");
  });

  it("ignora otros diagnósticos, los que no tienen rango y los que no caen en ningún elemento", () => {
    const otro: DiagnosticoDTO = { ...diag(150, 250), codigo: "BPMN-RAMA-SIN-DESTINO" };
    const sinRango: DiagnosticoDTO = { codigo: "BPMN-NO-SE-EJECUTA", gravedad: "informacion", clase: "semantica", documentoId: "d" };
    expect(ejecutablesPorElemento(escena, [otro, sinRango, diag(2000, 2100)]).size).toBe(0);
  });
});
