// 004 T010 · Resaltado de PlantUML (secuencias) con un tokenizador propio en
// modo flujo y sin dependencias (R-002).
import { StreamLanguage, type StringStream } from "@codemirror/language";

const CLAVES = new Set(
  [
    "participant", "actor", "boundary", "control", "entity", "database", "collections", "queue", "as", "alt", "else",
    "opt", "loop", "par", "break", "critical", "group", "end", "note", "over", "left", "right", "of", "activate",
    "deactivate", "destroy", "create", "return", "autonumber", "title", "ref", "box", "legend", "endlegend", "skinparam",
    "hide", "show", "footbox", "newpage", "divider", "delay", "header", "footer", "endnote", "rnote", "hnote", "order",
  ],
);

interface Estado {
  comentario: boolean;
}

function token(s: StringStream, e: Estado): string | null {
  if (e.comentario) {
    if (s.match(/^.*?'\//)) e.comentario = false;
    else s.skipToEnd();
    return "comment";
  }
  if (s.eatSpace()) return null;
  if (s.match("/'")) {
    e.comentario = true;
    if (s.match(/^.*?'\//)) e.comentario = false;
    else s.skipToEnd();
    return "comment";
  }
  if (s.sol() && s.peek() === "'") {
    s.skipToEnd();
    return "comment";
  }
  if (s.match(/^@(?:start|end)\w*/)) return "meta";
  if (s.match(/^![\w]+/)) return "meta";
  if (s.match(/^"(?:[^"\\]|\\.)*"?/)) return "string";
  if (s.match(/^#[0-9A-Fa-f]{3,8}\b/) || s.match(/^#\w+/)) return "atom";
  if (s.match(/^\d+(?:\.\d+)?/)) return "number";
  if (s.match(/^(?:<?[-.]+[>\\/xo]*>?|<\|?[-.]+|[-.]+\|?>|\?[-.]+>|<[-.]+\?)(?:\[[^\]]*\])?/) && /[-.]/.test(s.current())) return "operator";
  if (s.match(/^[A-Za-z_][\w]*/)) return CLAVES.has(s.current().toLowerCase()) ? "keyword" : "variableName";
  if (s.match(/^[:,(){}[\]]/)) return "punctuation";
  s.next();
  return null;
}

export const plantuml = StreamLanguage.define<Estado>({
  name: "plantuml",
  startState: () => ({ comentario: false }),
  token,
  copyState: (e) => ({ ...e }),
  languageData: { commentTokens: { line: "'", block: { open: "/'", close: "'/" } } },
});
