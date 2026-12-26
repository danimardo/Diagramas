// 004 T010 · Lenguaje del editor según el tipo de documento de 002.
import type { Extension } from "@codemirror/state";
import { bpmn } from "./bpmn";
import { dbml, plegadoDbml } from "./dbml";
import { diagrams } from "./diagrams";
import { mermaid } from "./mermaid";
import { plantuml } from "./plantuml";

export type TipoDocumento = "dbml" | "mermaid" | "plantuml" | "diagrams" | "bpmn" | string;

/** Lenguaje de resaltado y plegado propio de cada tipo; un tipo desconocido se edita como texto plano. */
export function lenguajeDeTipo(tipo: TipoDocumento, texto = ""): Extension {
  switch (tipo) {
    case "dbml":
      return [dbml, plegadoDbml];
    case "mermaid":
      return mermaid;
    case "plantuml":
      return plantuml;
    case "diagrams":
      return diagrams;
    case "bpmn":
      return bpmn(texto);
    default:
      return [];
  }
}

export { dbml, diagrams, mermaid, plantuml };
