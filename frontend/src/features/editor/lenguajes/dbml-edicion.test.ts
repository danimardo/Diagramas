// 004 T022 · PAR-037 (autocompletado) y PAR-038 (plegado) de DBML.
import { CompletionContext, type CompletionResult } from "@codemirror/autocomplete";
import { codeFolding, foldable, foldEffect, foldedRanges, unfoldEffect } from "@codemirror/language";
import { EditorState } from "@codemirror/state";
import { EditorView } from "@codemirror/view";
import { afterEach, describe, expect, it } from "vitest";
import { fuenteDbml } from "../completado";
import { dbml, plegadoDbml } from "./dbml";
import { leerSimbolosDbml } from "./simbolosDbml";

const FUENTE = `// ventas
Table ventas.clientes as c {
  id int [pk, increment]
  "nombre completo" varchar(40) [not null]
  indexes {
    id [unique]
  }
}

Enum estado {
  activo
  baja
}

Table pedidos {
  id int [pk]
  cliente_id int [ref: > ventas.clientes.id]
}

TableGroup comercial {
  pedidos
}
`;

describe("lectura de símbolos", () => {
  const s = leerSimbolosDbml(FUENTE);
  it("lee tablas con sus columnas, sin confundir índices ni notas", () => {
    expect(s.tablas.map((t) => t.nombre)).toEqual(["ventas.clientes", "pedidos"]);
    expect(s.tablas[0]!.columnas.map((c) => c.nombre)).toEqual(["id", "nombre completo"]);
    expect(s.tablas[0]!.columnas[1]!.tipo).toBe("varchar(40)");
    expect(s.tablas[1]!.columnas.map((c) => c.nombre)).toEqual(["id", "cliente_id"]);
  });
  it("lee enumeraciones y no toma sus valores por columnas", () => {
    expect(s.enumeraciones).toEqual(["estado"]);
  });
  it("tolera un texto vacío o con un bloque sin cerrar", () => {
    expect(leerSimbolosDbml("")).toEqual({ tablas: [], enumeraciones: [] });
    expect(leerSimbolosDbml("Table a {\n id int").tablas[0]!.columnas.map((c) => c.nombre)).toEqual(["id"]);
  });
});

function contexto(doc: string, pos: number, explicit = false) {
  const state = EditorState.create({ doc, extensions: [dbml] });
  return new CompletionContext(state, pos, explicit);
}

/** Opciones que ofrece la fuente (la fuente de DBML es síncrona). */
function opciones(ctx: CompletionContext) {
  const r = fuenteDbml(ctx) as CompletionResult | null;
  return r ? r.options : null;
}

describe("autocompletado (PAR-037)", () => {
  it("sugiere palabras clave, tipos y tablas al escribir", () => {
    const doc = `${FUENTE}\nRe`;
    const r = opciones(contexto(doc, doc.length));
    expect(r).not.toBeNull();
    const etiquetas = r!.map((o) => o.label);
    expect(etiquetas).toContain("Ref");
    expect(etiquetas).toContain("Table");
    expect(etiquetas).toContain("varchar");
    expect(etiquetas).toContain("ventas.clientes");
    expect(etiquetas).toContain("pedidos");
    expect(etiquetas).toContain("estado");
  });

  it("tras «tabla.» sugiere las columnas de esa tabla", () => {
    const doc = `${FUENTE}\nRef: pedidos.cliente_id > ventas.clientes.`;
    const r = opciones(contexto(doc, doc.length));
    expect(r!.map((o) => o.label)).toEqual(["id", "nombre completo"]);
    const doc2 = `${FUENTE}\nRef: pedidos.`;
    const r2 = opciones(contexto(doc2, doc2.length));
    expect(r2!.map((o) => o.label)).toEqual(["id", "cliente_id"]);
  });

  it("no sugiere dentro de un comentario ni de una cadena, ni para una tabla desconocida", () => {
    const doc = `${FUENTE}\n// pedi`;
    expect(opciones(contexto(doc, doc.length))).toBeNull();
    const doc2 = `${FUENTE}\nNote: 'pedi`;
    expect(opciones(contexto(doc2, doc2.length))).toBeNull();
    const doc3 = `${FUENTE}\nRef: inexistente.`;
    expect(opciones(contexto(doc3, doc3.length))).toBeNull();
  });

  it("sin texto escrito solo sugiere si se pide de forma explícita", () => {
    const doc = `${FUENTE}\n`;
    expect(opciones(contexto(doc, doc.length, false))).toBeNull();
    expect(opciones(contexto(doc, doc.length, true))).not.toBeNull();
  });
});

const vistas: EditorView[] = [];
afterEach(() => {
  while (vistas.length) vistas.pop()!.destroy();
});

describe("plegado (PAR-038)", () => {
  const estado = EditorState.create({ doc: FUENTE, extensions: [dbml, plegadoDbml] });
  const linea = (n: number) => estado.doc.line(n);

  it("pliega los bloques de tablas, enumeraciones y grupos, desde la llave hasta la línea de cierre", () => {
    for (const [n, cierre] of [[2, 8], [10, 13], [15, 18], [20, 22]] as const) {
      const f = foldable(estado, linea(n).from, linea(n).to);
      expect(f, `línea ${n}`).not.toBeNull();
      expect(f!.from).toBe(linea(n).from + linea(n).text.lastIndexOf("{") + 1);
      expect(f!.to).toBe(linea(cierre).from);
    }
  });

  it("el bloque anidado de índices no hace plegar la tabla por error y una línea de columna no pliega", () => {
    expect(foldable(estado, linea(3).from, linea(3).to)).toBeNull();
    expect(foldable(estado, linea(1).from, linea(1).to)).toBeNull();
  });

  it("plegar y desplegar con las acciones del editor", () => {
    const v = new EditorView({ state: EditorState.create({ doc: FUENTE, extensions: [dbml, plegadoDbml, codeFolding()] }), parent: document.body });
    vistas.push(v);
    const f = foldable(v.state, linea(2).from, linea(2).to)!;
    v.dispatch({ effects: foldEffect.of(f) });
    let n = 0;
    foldedRanges(v.state).between(0, v.state.doc.length, () => void n++);
    expect(n).toBe(1);
    v.dispatch({ effects: unfoldEffect.of(f) });
    n = 0;
    foldedRanges(v.state).between(0, v.state.doc.length, () => void n++);
    expect(n).toBe(0);
  });

  it("no pliega un bloque de una sola línea ni uno sin cerrar", () => {
    const s = EditorState.create({ doc: "Table a { id int }\nTable b {\n id int\n", extensions: [dbml, plegadoDbml] });
    expect(foldable(s, s.doc.line(1).from, s.doc.line(1).to)).toBeNull();
    expect(foldable(s, s.doc.line(2).from, s.doc.line(2).to)).toBeNull();
  });
});
