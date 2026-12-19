// 004 T021 · Resaltado de Mermaid. mermaid 13 no publica gramáticas de
// CodeMirror (ni @mermaid-js/parser, que usa Langium): tokenizador propio en
// modo flujo, sin dependencias. Cubre las familias admitidas: flujo, secuencia,
// clases, estados, entidad-relación, Gantt, circular, recorrido, git, mapa
// mental y línea de tiempo.
import { StreamLanguage, type StringStream } from "@codemirror/language";

const DIAGRAMAS = new Set(
  [
    "graph", "flowchart", "sequencediagram", "classdiagram", "statediagram", "statediagram-v2", "erdiagram", "gantt",
    "pie", "journey", "gitgraph", "mindmap", "timeline", "quadrantchart", "requirementdiagram", "c4context",
    "xychart-beta", "sankey-beta", "block-beta",
  ],
);
const CLAVES = new Set(
  [
    "subgraph", "end", "direction", "participant", "actor", "as", "note", "over", "left", "right", "of", "loop", "alt",
    "else", "opt", "par", "and", "critical", "break", "rect", "activate", "deactivate", "autonumber", "title", "class",
    "state", "section", "dateformat", "axisformat", "excludes", "style", "classdef", "linkstyle", "click", "commit",
    "branch", "checkout", "merge", "cherry-pick", "accdescr", "acctitle", "tickinterval", "todaymarker", "link",
    "interface", "enum", "namespace", "callback", "box", "create", "destroy", "td", "lr", "rl", "bt", "tb",
  ],
);

interface Estado {
  cabecera: boolean;
}

function token(s: StringStream, e: Estado): string | null {
  if (s.eatSpace()) return null;
  if (s.match("%%")) {
    s.skipToEnd();
    return "comment";
  }
  if (s.match(/^"[^"]*"?/) || s.match(/^'[^']*'?/)) return "string";
  if (s.match(/^`[^`]*`?/)) return "string";
  if (s.match(/^-?\d+(?:\.\d+)?%?/)) return "number";
  // Flechas y enlaces: -->, ---, -.->, ==>, ->>, -->>, --x, --o, <-->, ||--o{ …
  if (s.match(/^(?:<?(?:-{2,}|={2,}|-\.+-|\.-+)[>xo]?>?|<?-{1,2}>>?|[|}o]{1,2}(?:--|\.\.)[|{o]{1,2}|~~~|:::)/)) return "operator";
  if (s.match(/^\w+(?:-\w+)*/)) {
    const w = s.current().toLowerCase();
    if (s.sol() || e.cabecera) {
      if (DIAGRAMAS.has(w)) return "keyword";
    }
    if (CLAVES.has(w)) return "keyword";
    return "variableName";
  }
  if (s.match(/^[[\](){}<>|:;,&@#]/)) return "punctuation";
  s.next();
  return null;
}

export const mermaid = StreamLanguage.define<Estado>({
  name: "mermaid",
  startState: () => ({ cabecera: true }),
  token,
  copyState: (e) => ({ ...e }),
  languageData: { commentTokens: { line: "%%" } },
});
