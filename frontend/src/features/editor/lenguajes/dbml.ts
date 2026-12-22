// 004 T010 · Resaltado de DBML con un tokenizador propio en modo flujo, sin
// dependencias (R-002): palabras clave, tipos, identificadores, literales y
// comentarios. También el plegado de bloques de tablas, enumeraciones y
// grupos (PAR-038, T022).
import { foldService, StreamLanguage, type StringStream } from "@codemirror/language";
import type { EditorState } from "@codemirror/state";

const CLAVES = new Set(
  [
    "table", "tablegroup", "enum", "ref", "project", "note", "indexes", "as", "null", "not", "pk", "primary", "key",
    "unique", "increment", "default", "delete", "update", "cascade", "restrict", "action", "set", "type", "name",
    "headercolor", "tablepartial", "records",
  ],
);
const TIPOS = new Set(
  [
    "int", "integer", "bigint", "smallint", "tinyint", "serial", "bigserial", "varchar", "char", "text", "boolean",
    "bool", "date", "datetime", "time", "timestamp", "timestamptz", "decimal", "numeric", "float", "double", "real",
    "uuid", "json", "jsonb", "blob", "binary", "bytea", "money", "bit",
  ],
);
const ATOMOS = new Set(["true", "false"]);

interface Estado {
  comentario: boolean;
  cadenaLarga: boolean;
}

function token(s: StringStream, e: Estado): string | null {
  if (e.comentario) {
    if (s.match(/^.*?\*\//)) e.comentario = false;
    else s.skipToEnd();
    return "comment";
  }
  if (e.cadenaLarga) {
    if (s.match(/^.*?'''/)) e.cadenaLarga = false;
    else s.skipToEnd();
    return "string";
  }
  if (s.eatSpace()) return null;
  if (s.match("//")) {
    s.skipToEnd();
    return "comment";
  }
  if (s.match("/*")) {
    e.comentario = true;
    if (s.match(/^.*?\*\//)) e.comentario = false;
    else s.skipToEnd();
    return "comment";
  }
  if (s.match("'''")) {
    e.cadenaLarga = true;
    if (s.match(/^.*?'''/)) e.cadenaLarga = false;
    else s.skipToEnd();
    return "string";
  }
  if (s.match(/^'(?:[^'\\]|\\.)*'?/) || s.match(/^"(?:[^"\\]|\\.)*"?/)) return "string";
  if (s.match(/^`[^`]*`?/)) return "string";
  if (s.match(/^-?\d+(?:\.\d+)?/)) return "number";
  if (s.match(/^[A-Za-z_][\w$]*/)) {
    const w = s.current().toLowerCase();
    if (ATOMOS.has(w)) return "atom";
    if (CLAVES.has(w)) return "keyword";
    if (TIPOS.has(w)) return "typeName";
    return "variableName";
  }
  if (s.match(/^(?:<>|<|>|-)/)) return "operator";
  if (s.match(/^[{}[\](),:.]/)) return "punctuation";
  s.next();
  return null;
}

export const dbml = StreamLanguage.define<Estado>({
  name: "dbml",
  startState: () => ({ comentario: false, cadenaLarga: false }),
  token,
  copyState: (e) => ({ ...e }),
  languageData: { commentTokens: { line: "//", block: { open: "/*", close: "*/" } } },
});

const APERTURA = /^\s*(?:table|tablegroup|enum)\b[^{]*\{\s*(?:\/\/.*)?$/i;

/** Fin del bloque que abre una línea, contando llaves sin mirar las de cadenas o comentarios de línea. */
export function finDeBloque(texto: string, desdeLinea: number): number | null {
  const lineas = texto.split("\n");
  let profundidad = 0;
  for (let i = desdeLinea; i < lineas.length; i++) {
    const limpia = (lineas[i] ?? "").replace(/\/\/.*$/, "").replace(/'(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*"/g, "");
    for (const c of limpia) {
      if (c === "{") profundidad++;
      else if (c === "}" && --profundidad === 0) return i;
    }
  }
  return null;
}

/** Plegado de bloques de Table, TableGroup y Enum: de la llave de apertura al inicio de la línea de cierre. */
export const plegadoDbml = foldService.of((state: EditorState, desde: number) => {
  const linea = state.doc.lineAt(desde);
  if (!APERTURA.test(linea.text)) return null;
  const fin = finDeBloque(state.doc.toString(), linea.number - 1);
  if (fin === null || fin + 1 === linea.number) return null;
  const cierre = state.doc.line(fin + 1);
  const llave = linea.text.lastIndexOf("{");
  return { from: linea.from + llave + 1, to: cierre.from };
});
