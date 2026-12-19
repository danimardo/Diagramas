// 004 T010 · Lenguaje del editor según el tipo de documento de 002.
import { xml } from "@codemirror/lang-xml";
import type { Extension } from "@codemirror/state";
import { dbml, plegadoDbml } from "./dbml";
import { mermaid } from "./mermaid";
import { plantuml } from "./plantuml";

export type TipoDocumento = "dbml" | "mermaid" | "plantuml" | "bpmn" | string;

/** Lenguaje de resaltado y plegado propio de cada tipo; un tipo desconocido se edita como texto plano. */
export function lenguajeDeTipo(tipo: TipoDocumento): Extension {
  switch (tipo) {
    case "dbml":
      return [dbml, plegadoDbml];
    case "mermaid":
      return mermaid;
    case "plantuml":
      return plantuml;
    case "bpmn":
      return xml();
    default:
      return [];
  }
}

export { dbml, mermaid, plantuml };
