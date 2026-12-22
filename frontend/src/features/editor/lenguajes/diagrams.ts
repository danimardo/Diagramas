// 007 R-007 · Resaltado de la sintaxis de secuencias propia de Diagramas
// (archivos .seq): un subconjunto de Mermaid sin cabecera obligatoria y con
// comentarios «//» y «#». Tokenizador propio en modo flujo, sin dependencias.
import { StreamLanguage, type StringStream } from "@codemirror/language";

const CLAVES = new Set(
  [
    "participant", "actor", "as", "note", "over", "left", "right", "of", "loop", "alt", "else", "opt", "par", "and",
    "critical", "option", "break", "rect", "activate", "deactivate", "end", "autonumber", "title",
  ],
);

function token(s: StringStream): string | null {
  if (s.eatSpace()) return null;
  if (s.match("//") || s.match("#")) {
    s.skipToEnd();
    return "comment";
  }
  if (s.match(/^"[^"]*"?/)) return "string";
  if (s.match(/^-?\d+(?:\.\d+)?/)) return "number";
  // Flechas: ->, -->, ->>, -->>, -x, --x, -), --) con + o - de activación.
  if (s.match(/^<?-{1,2}[>xX)]{1,2}[+-]?/)) return "operator";
  if (s.match(/^\w+/)) {
    const w = s.current();
    if (w === "sequenceDiagram") return "keyword";
    return CLAVES.has(w.toLowerCase()) ? "keyword" : "variableName";
  }
  if (s.match(/^[:,;]/)) return "punctuation";
  s.next();
  return null;
}

export const diagrams = StreamLanguage.define<null>({
  name: "diagrams",
  startState: () => null,
  token,
  languageData: { commentTokens: { line: "//" } },
});
