// 004 RF-106 (PAR-009) · BPMN tiene dos formatos: XML y la notación textual de
// Diagrams (PAR-007). Se distinguen como en Go (`bpmn.FormatoDe`): es XML si el
// primer carácter significativo es «<». El resaltado textual sigue las reglas
// de `internal/languages/bpmn/textual`.
import { StreamLanguage, type StringStream } from "@codemirror/language";
import { xml } from "@codemirror/lang-xml";
import { Compartment, EditorState, type Extension } from "@codemirror/state";

export const esXml = (texto: string): boolean => /^\uFEFF?[ \t\r\n]*</.test(texto);

function token(s: StringStream): string | null {
  if (s.eatSpace()) return null;
  // Comentarios y palabras clave solo cuentan al principio de la línea.
  if (s.string.slice(0, s.pos).trim() === "") {
    if (s.match("#") || s.match("//")) {
      s.skipToEnd();
      return "comment";
    }
    // Seguidas de su nombre: «task -> a» es un flujo del nodo «task».
    if (s.match(/^lane(?=\s+\S)/i) || s.match(/^(?:start|end|task|user|service|script|xor|and|event)(?=\s+[A-Za-z_])/i)) return "keyword";
  }
  if (s.match("->")) return "operator";
  if (s.match(/^"[^"]*"?/) || s.match(/^'[^']*'?/)) return "string";
  if (s.match(":")) return "punctuation";
  if (s.match(/^[A-Za-z_](?:\w|-(?!>))*/)) return "variableName";
  if (s.match(/^[^\s"':A-Za-z_-]+/)) return null;
  s.next();
  return null;
}

export const bpmnTextual = StreamLanguage.define<null>({
  name: "bpmn-textual",
  startState: () => null,
  token,
  languageData: { commentTokens: { line: "#" } },
});

const formato = new Compartment();
const segun = (esDeXml: boolean): Extension => (esDeXml ? xml() : bpmnTextual);
const esDeXml = (estado: EditorState) => esXml(estado.doc.sliceString(0, 4096));

/** Lenguaje según el texto inicial; cambia solo si el texto cambia de formato. */
export function bpmn(texto: string): Extension {
  return [
    formato.of(segun(esXml(texto))),
    EditorState.transactionExtender.of((tr) => {
      if (!tr.docChanged) return null;
      const ahora = esXml(tr.newDoc.sliceString(0, 4096));
      return ahora === esDeXml(tr.startState) ? null : { effects: formato.reconfigure(segun(ahora)) };
    }),
  ];
}
