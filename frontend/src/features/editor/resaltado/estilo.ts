// 004 T010 · Colores del resaltado. Todo sale de los tokens del sistema de
// diseño (RF-091, DS-002): ningún literal de color. Palabras clave en negrita y
// comentarios en cursiva, para no depender solo del color.
import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import type { Extension } from "@codemirror/state";
import { tags as t, type Tag } from "@lezer/highlight";

export interface EstiloToken {
  nombre: string;
  tags: Tag[];
  /** Token de color del sistema de diseño. */
  color: string;
  negrita?: boolean;
  cursiva?: boolean;
}

export const ESTILOS: readonly EstiloToken[] = [
  { nombre: "palabra clave", tags: [t.keyword, t.controlKeyword, t.definitionKeyword, t.moduleKeyword, t.operatorKeyword], color: "--text-accent", negrita: true },
  { nombre: "comentario", tags: [t.comment, t.lineComment, t.blockComment, t.docComment], color: "--text-secondary", cursiva: true },
  { nombre: "literal de texto", tags: [t.string, t.special(t.string), t.character], color: "--status-success" },
  { nombre: "número y constante", tags: [t.number, t.integer, t.float, t.atom, t.bool, t.null], color: "--status-info" },
  { nombre: "tipo", tags: [t.typeName, t.className], color: "--status-warning" },
  { nombre: "identificador", tags: [t.variableName, t.name, t.definition(t.variableName)], color: "--text-primary" },
  { nombre: "propiedad y atributo", tags: [t.propertyName, t.attributeName], color: "--status-info" },
  { nombre: "etiqueta", tags: [t.tagName, t.angleBracket], color: "--text-accent" },
  { nombre: "operador y puntuación", tags: [t.operator, t.punctuation, t.separator, t.bracket], color: "--text-secondary" },
  { nombre: "directiva", tags: [t.meta, t.processingInstruction], color: "--status-loss" },
  { nombre: "inválido", tags: [t.invalid], color: "--text-danger" },
];

export const estiloResaltado: Extension = syntaxHighlighting(
  HighlightStyle.define(
    ESTILOS.map((e) => ({
      tag: e.tags,
      color: `var(${e.color})`,
      ...(e.negrita ? { fontWeight: "600" } : {}),
      ...(e.cursiva ? { fontStyle: "italic" } : {}),
    })),
  ),
);
