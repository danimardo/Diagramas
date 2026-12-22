// 004 T022 (PAR-037) · Autocompletado de DBML: palabras clave, tipos, tablas y
// columnas, con @codemirror/autocomplete. Las tablas y columnas salen del texto
// abierto (ver simbolosDbml.ts). No sugiere dentro de comentarios ni cadenas.
import { autocompletion, type Completion, type CompletionContext, type CompletionResult, type CompletionSource } from "@codemirror/autocomplete";
import { syntaxTree } from "@codemirror/language";
import type { Extension } from "@codemirror/state";
import { EditorView } from "@codemirror/view";
import { leerSimbolosDbml } from "./lenguajes/simbolosDbml";

const CLAVES = ["Table", "TableGroup", "Enum", "Ref", "Project", "Note", "indexes", "as", "null", "not null", "pk", "primary key", "unique", "increment", "default", "ref", "note"];
const TIPOS = ["int", "integer", "bigint", "smallint", "serial", "varchar", "char", "text", "boolean", "date", "datetime", "timestamp", "decimal", "numeric", "float", "double", "uuid", "json", "jsonb"];

const claves: Completion[] = CLAVES.map((label) => ({ label, type: "keyword", boost: -1 }));
const tipos: Completion[] = TIPOS.map((label) => ({ label, type: "type", boost: -2 }));

function enTextoLibre(ctx: CompletionContext): boolean {
  const n = syntaxTree(ctx.state).resolveInner(ctx.pos, -1).name;
  return /comment|string/i.test(n);
}

/** Fuente de sugerencias de DBML. */
export const fuenteDbml: CompletionSource = (ctx: CompletionContext): CompletionResult | null => {
  const p = ctx.matchBefore(/[\w$."]*/);
  if (!p || (p.from === p.to && !ctx.explicit)) return null;
  if (enTextoLibre(ctx)) return null;
  const { tablas, enumeraciones } = leerSimbolosDbml(ctx.state.doc.toString());
  const punto = p.text.lastIndexOf(".");
  if (punto >= 0) {
    // «tabla.» o «esquema.tabla.»: columnas de esa tabla.
    const previo = p.text.slice(0, punto).replace(/"/g, "");
    const tabla = tablas.find((t) => t.nombre === previo || t.nombre.endsWith(`.${previo}`));
    if (!tabla) return null;
    return {
      from: p.from + punto + 1,
      options: tabla.columnas.map((c) => ({ label: c.nombre, type: "property", detail: c.tipo })),
      validFor: /^[\w$"]*$/,
    };
  }
  const nombres: Completion[] = [
    ...tablas.map((t) => ({ label: t.nombre, type: "class", detail: "tabla", boost: 1 })),
    ...enumeraciones.map((n) => ({ label: n, type: "enum", detail: "enum", boost: 0 })),
  ];
  return { from: p.from, options: [...nombres, ...claves, ...tipos], validFor: /^[\w$"]*$/ };
};

/** Extensión de autocompletado para documentos DBML. */
export function extensionAutocompletadoDbml(): Extension {
  return [
    autocompletion({ override: [fuenteDbml], icons: false, activateOnTyping: true }),
    EditorView.baseTheme({
      ".cm-tooltip.cm-tooltip-autocomplete": { background: "var(--surface-raised)", border: "1px solid var(--border)", borderRadius: "var(--radius-sm)", boxShadow: "var(--shadow-floating)" },
      ".cm-tooltip-autocomplete ul li": { color: "var(--text-primary)" },
      ".cm-tooltip-autocomplete ul li[aria-selected]": { background: "var(--surface-accent-subtle)", color: "var(--text-primary)" },
      ".cm-completionDetail": { color: "var(--text-secondary)" },
    }),
  ];
}
