// 004 T010 · T021 · RF-106 / CA-106 / UI-TEST-014: el resaltado distingue
// palabras clave, literales y comentarios de cada lenguaje, y sus colores
// alcanzan 4,5:1 en ambos temas.
import { highlightTree, tagHighlighter, tags as t } from "@lezer/highlight";
import { language, type Language } from "@codemirror/language";
import { EditorState } from "@codemirror/state";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { xml } from "@codemirror/lang-xml";
import { dbml } from "../lenguajes/dbml";
import { diagrams } from "../lenguajes/diagrams";
import { lenguajeDeTipo } from "../lenguajes";
import { bpmnTextual, esXml } from "../lenguajes/bpmn";
import { mermaid } from "../lenguajes/mermaid";
import { plantuml } from "../lenguajes/plantuml";
import { ESTILOS } from "./estilo";

const marcador = tagHighlighter([
  { tag: [t.keyword, t.controlKeyword, t.definitionKeyword, t.operatorKeyword], class: "clave" },
  { tag: [t.comment, t.lineComment, t.blockComment], class: "comentario" },
  { tag: [t.string, t.special(t.string)], class: "texto" },
  { tag: [t.number, t.atom, t.bool], class: "numero" },
  { tag: t.typeName, class: "tipo" },
  { tag: t.variableName, class: "ident" },
  { tag: t.operator, class: "operador" },
  { tag: t.meta, class: "meta" },
  { tag: t.tagName, class: "etiqueta" },
  { tag: t.attributeName, class: "atributo" },
]);

/** Fragmentos con clase de resaltado: «clase:texto». */
function tokens(lenguaje: Language, texto: string): string[] {
  const arbol = lenguaje.parser.parse(texto);
  const out: string[] = [];
  highlightTree(arbol, marcador, (desde, hasta, clase) => out.push(`${clase}:${texto.slice(desde, hasta)}`));
  return out;
}

describe("DBML", () => {
  const fuente = "// tabla\nTable ventas.clientes {\n  id int [pk, increment]\n  nombre varchar(40) [note: 'texto']\n  /* varias\n  líneas */\n}\nRef: a.id > b.id";
  const salida = tokens(dbml, fuente);
  it("distingue palabras clave, tipos, literales y comentarios", () => {
    expect(salida).toContain("comentario:// tabla");
    expect(salida).toContain("clave:Table");
    expect(salida).toContain("tipo:int");
    expect(salida).toContain("clave:pk");
    expect(salida).toContain("tipo:varchar");
    expect(salida).toContain("numero:40");
    expect(salida).toContain("texto:'texto'");
    expect(salida).toContain("clave:Ref");
    expect(salida).toContain("operador:>");
  });
  it("sigue un comentario de bloque en varias líneas", () => {
    expect(salida.filter((s) => s.startsWith("comentario:")).length).toBeGreaterThanOrEqual(3);
  });
  it("una cadena larga de tres comillas ocupa varias líneas", () => {
    const s = tokens(dbml, "Note: '''uno\ndos\ntres'''\nTable t {}");
    expect(s.filter((x) => x.startsWith("texto:")).length).toBe(3);
    expect(s).toContain("clave:Table");
  });
});

describe("PlantUML", () => {
  const salida = tokens(plantuml, "@startuml\n' comentario\nparticipant Cliente as C\nC -> Servidor : pedir()\nalt éxito\n  Servidor --> C : \"ok\"\nend\n@enduml");
  it("distingue palabras clave, comentarios, literales y directivas", () => {
    expect(salida).toContain("meta:@startuml");
    expect(salida).toContain("comentario:' comentario");
    expect(salida).toContain("clave:participant");
    expect(salida).toContain("clave:alt");
    expect(salida).toContain("clave:end");
    expect(salida).toContain("texto:\"ok\"");
    expect(salida.some((s) => s.startsWith("operador:->"))).toBe(true);
    expect(salida).toContain("meta:@enduml");
  });
  it("sigue un comentario de bloque", () => {
    const s = tokens(plantuml, "/' uno\ndos '/\nactor A");
    expect(s.filter((x) => x.startsWith("comentario:")).length).toBe(2);
    expect(s).toContain("clave:actor");
  });
});

describe("Diagrams (.seq)", () => {
  const salida = tokens(diagrams, "# nota\nsequenceDiagram\n// otra\nparticipant A as Cliente\nA->>+B: \"hola\" 42\nalt éxito\n  B-->>-A: ok\nend");
  it("distingue comentarios con # y //, palabras clave, operadores y literales", () => {
    expect(salida).toContain("comentario:# nota");
    expect(salida).toContain("comentario:// otra");
    expect(salida).toContain("clave:sequenceDiagram");
    expect(salida).toContain("clave:participant");
    expect(salida).toContain("clave:alt");
    expect(salida).toContain("clave:end");
    expect(salida).toContain("texto:\"hola\"");
    expect(salida.some((x) => x.startsWith("operador:->>"))).toBe(true);
  });
  it("el tipo diagrams del documento usa este lenguaje", () => {
    expect(lenguajeDeTipo("diagrams")).toBe(diagrams);
  });
});

describe("Mermaid", () => {
  const salida = tokens(mermaid, "%% comentario\nflowchart LR\n  A[\"Inicio\"] --> B{¿Listo?}\n  B -->|sí| C\nsubgraph s\nend\nsequenceDiagram\n  participant A\n  A->>B: hola 42");
  it("distingue palabras clave, comentarios, literales y flechas", () => {
    expect(salida).toContain("comentario:%% comentario");
    expect(salida).toContain("clave:flowchart");
    expect(salida).toContain("clave:sequenceDiagram");
    expect(salida).toContain("clave:subgraph");
    expect(salida).toContain("clave:participant");
    expect(salida).toContain("texto:\"Inicio\"");
    expect(salida).toContain("operador:-->");
    expect(salida).toContain("operador:->>");
    expect(salida).toContain("numero:42");
  });
});

describe("BPMN (XML)", () => {
  it("distingue etiquetas, atributos, literales y comentarios", () => {
    const s = tokens(xml().language, '<!-- c -->\n<process id="p1"><task name="Revisar"/></process>');
    expect(s.some((x) => x.startsWith("comentario:"))).toBe(true);
    expect(s).toContain("etiqueta:process");
    expect(s).toContain("atributo:id");
    expect(s).toContain('texto:"p1"');
  });
});

describe("BPMN textual (PAR-009)", () => {
  const salida = tokens(
    bpmnTextual,
    '# apunte\n  // otro\nLane "Ventas"\n  start s "Inicio"\n  task a Revisar pedido\n  xor and "¿Sí?"\ns -> a : "ok"\nand -> a\ntask -> a',
  );
  it("distingue palabras clave, comentarios, literales, flujos e identificadores", () => {
    expect(salida).toContain("comentario:# apunte");
    expect(salida).toContain("comentario:// otro");
    for (const c of ["Lane", "start", "task", "xor"]) expect(salida).toContain(`clave:${c}`);
    expect(salida).toContain('texto:"Ventas"');
    expect(salida).toContain('texto:"ok"');
    expect(salida).toContain("operador:->");
    expect(salida).toContain("ident:s");
  });
  it("un identificador con nombre de tipo no es palabra clave", () => {
    expect(salida.filter((x) => x === "clave:and")).toEqual([]);
    expect(salida.filter((x) => x === "clave:task")).toHaveLength(1);
  });
  it("distingue el XML como Go: el primer carácter significativo es «<»", () => {
    expect(esXml('\uFEFF  \n<?xml version="1.0"?>')).toBe(true);
    expect(esXml("<definitions/>")).toBe(true);
    expect(esXml("")).toBe(false);
    expect(esXml('# <no>\nlane "L"')).toBe(false);
  });
  it("cambia de lenguaje cuando el texto cambia de formato", () => {
    let estado = EditorState.create({ doc: 'lane "L"', extensions: lenguajeDeTipo("bpmn", 'lane "L"') });
    expect(estado.facet(language)?.name).toBe("bpmn-textual");
    estado = estado.update({ changes: { from: 0, to: estado.doc.length, insert: "<definitions/>" } }).state;
    expect(estado.facet(language)?.name).not.toBe("bpmn-textual");
    estado = estado.update({ changes: { from: 0, to: estado.doc.length, insert: "lane L" } }).state;
    expect(estado.facet(language)?.name).toBe("bpmn-textual");
  });
});

// Contraste de los tokens de resaltado sobre las superficies del editor (CA-106).
const css = readFileSync(join(import.meta.dirname, "..", "..", "..", "design-system", "tokens", "tokens.css"), "utf8").replace(/\/\*[\s\S]*?\*\//g, "");
type Tema = Map<string, string>;
function bloques(selector: RegExp): Tema {
  const tema: Tema = new Map();
  for (const m of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    const sel = (m[1] ?? "").split(";").pop()?.trim() ?? "";
    if (!selector.test(sel)) continue;
    for (const d of (m[2] ?? "").matchAll(/(--[\w-]+)\s*:\s*([^;]+);/g)) tema.set(d[1]!, d[2]!.trim());
  }
  return tema;
}
const claro = bloques(/^:root$/);
const oscuro = new Map([...claro, ...bloques(/^:root\[data-theme="dark"\]$/)]);
type RGB = [number, number, number];
function resolver(tema: Tema, valor: string): RGB {
  const v = valor.trim();
  if (v.startsWith("#")) {
    const n = parseInt(v.slice(1, 7), 16);
    return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
  }
  const ref = /^var\((--[\w-]+)\)$/.exec(v);
  if (!ref) throw new Error(`valor no resoluble: ${v}`);
  const destino = tema.get(ref[1]!);
  if (!destino) throw new Error(`token sin definir: ${ref[1]}`);
  return resolver(tema, destino);
}
const luminancia = (c: RGB) => {
  const [r, g, b] = c.map((v) => {
    const s = v / 255;
    return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  }) as RGB;
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};
const relacion = (a: RGB, b: RGB) => (Math.max(luminancia(a), luminancia(b)) + 0.05) / (Math.min(luminancia(a), luminancia(b)) + 0.05);

describe.each([
  ["claro", claro],
  ["oscuro", oscuro],
])("contraste de los tokens de resaltado · tema %s", (_n, tema) => {
  it("cada color alcanza 4,5:1 sobre las superficies del editor", () => {
    const fallos: string[] = [];
    for (const e of ESTILOS) {
      for (const fondo of ["--surface", "--surface-raised", "--surface-sunken"]) {
        const r = relacion(resolver(tema, `var(${e.color})`), resolver(tema, `var(${fondo})`));
        if (r < 4.5) fallos.push(`${e.nombre} (${e.color}) sobre ${fondo}: ${r.toFixed(2)}`);
      }
    }
    expect(fallos).toEqual([]);
  });
  it("palabras clave y comentarios se distinguen por color y por forma", () => {
    const clave = ESTILOS.find((e) => e.nombre === "palabra clave")!;
    const comentario = ESTILOS.find((e) => e.nombre === "comentario")!;
    expect(clave.color).not.toBe(comentario.color);
    expect(clave.negrita && comentario.cursiva).toBe(true);
    expect(resolver(tema, `var(${clave.color})`)).not.toEqual(resolver(tema, `var(${comentario.color})`));
  });
});
