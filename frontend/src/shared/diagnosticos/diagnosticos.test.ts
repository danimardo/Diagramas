// 003 T012 · CA-101: el texto de un diagnóstico se compone en el idioma
// activo a partir del código y los parámetros; el código no cambia.
import { describe, expect, it } from "vitest";
import { crearTraductor } from "../i18n/index.svelte";
import { IDIOMAS } from "../contratos";
import { CODIGOS_RENDER, componerDiagnostico, type Diagnostico } from "./diagnosticos";

const tope: Diagnostico = { codigo: "REN-TOPE-SUPERADO", gravedad: "error", clase: "semantica", parametros: { maximo: "25000" }, documentoId: "d1" };

describe("diagnósticos", () => {
  it("cambiar el idioma cambia el texto y conserva el código", () => {
    const t = crearTraductor("es");
    const es = componerDiagnostico(t, tope);
    t.fijar("en");
    const en = componerDiagnostico(t, tope);
    expect(es.codigo).toBe("REN-TOPE-SUPERADO");
    expect(en.codigo).toBe(es.codigo);
    expect(en.texto).not.toBe(es.texto);
    t.fijar("es");
    const aviso = componerDiagnostico(t, { ...tope, gravedad: "advertencia" }).gravedad;
    t.fijar("en");
    expect(componerDiagnostico(t, { ...tope, gravedad: "advertencia" }).gravedad).not.toBe(aviso);
    expect(es.texto).toContain("25000");
  });

  it.each(IDIOMAS)("cada código de 003 tiene texto propio en %s", (idioma) => {
    const t = crearTraductor(idioma);
    const generico = componerDiagnostico(t, { ...tope, codigo: "XXX-NO-EXISTE" }).texto;
    for (const codigo of CODIGOS_RENDER) {
      const texto = componerDiagnostico(t, { ...tope, codigo, parametros: { maximo: "1", campo: "fuente", lenguaje: "dbml", motivo: "x" } }).texto;
      expect(texto, codigo).not.toBe(generico);
      expect(texto, codigo).not.toMatch(/\{\w+\}/);
    }
  });

  it("un código sin texto muestra un aviso genérico con el código, nunca la clave", () => {
    const d = componerDiagnostico(crearTraductor("es"), { ...tope, codigo: "DBML-NUEVO" });
    expect(d.texto).toContain("DBML-NUEVO");
    expect(d.texto).not.toContain("diag.");
  });

  it("un parámetro que falta no deja marcas sin sustituir", () => {
    const d = componerDiagnostico(crearTraductor("es"), { ...tope, parametros: {} });
    expect(d.texto).not.toMatch(/\{\w+\}/);
  });
});
