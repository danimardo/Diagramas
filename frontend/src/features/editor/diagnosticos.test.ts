// 004 T011 · CA-050, CA-106, UI-TEST-014/015/019 · Diagnósticos del editor con
// escenas simuladas: subrayado por gravedad, retirada con una revisión nueva y
// texto por idioma.
import { ChangeSet, EditorState } from "@codemirror/state";
import { EditorView } from "@codemirror/view";
import { afterEach, describe, expect, it } from "vitest";
import type { DiagnosticoDTO } from "../../shared/contratos-escena";
import { componerDiagnostico } from "../../shared/diagnosticos/diagnosticos";
import { crearTraductor } from "../../shared/i18n/index.svelte";
import { aDiagnostico } from "../escena/diagnostico";
import { campoDiagnosticos, diagnosticosDe, diagnosticosEn, extensionDiagnosticos, fijarDiagnosticos, saltarDiagnostico, trasladarDiagnosticos, type DiagnosticoVista } from "./diagnosticos";

const vistas: EditorView[] = [];
afterEach(() => {
  while (vistas.length) vistas.pop()!.destroy();
});

const anuncios: string[] = [];
function editor(doc: string): EditorView {
  anuncios.length = 0;
  const v = new EditorView({
    state: EditorState.create({ doc, extensions: [extensionDiagnosticos({ anunciar: (t) => anuncios.push(t), codigoEtiqueta: (d) => d.codigo })] }),
    parent: document.body,
  });
  vistas.push(v);
  return v;
}

function vista(d: DiagnosticoDTO, idioma: "es" | "en" = "es"): DiagnosticoVista {
  const t = crearTraductor(idioma);
  const c = componerDiagnostico(t, aDiagnostico(d));
  return { desde: d.rango!.desde, hasta: d.rango!.hasta, gravedad: d.gravedad, codigo: d.codigo, texto: c.texto, gravedadTexto: c.gravedad };
}

const dto = (gravedad: DiagnosticoDTO["gravedad"], desde: number, hasta: number, codigo = "DBML-SINTAXIS"): DiagnosticoDTO => ({
  codigo, gravedad, clase: "sintaxis", rango: { desde, hasta }, documentoId: "doc",
});

describe("subrayado por gravedad", () => {
  it("cada gravedad tiene su clase y su marca, y se ve en su rango", () => {
    const v = editor("Table a {\n  id int\n}\nTable b {}");
    v.dispatch({
      effects: fijarDiagnosticos.of([vista(dto("error", 0, 5)), vista(dto("advertencia", 6, 7)), vista(dto("recomendacion", 12, 14)), vista(dto("informacion", 22, 27))]),
    });
    for (const g of ["error", "advertencia", "recomendacion", "informacion"]) {
      const marcas = v.dom.querySelectorAll(`.cm-diag-${g}`);
      expect(marcas.length, g).toBeGreaterThan(0);
    }
    expect(v.dom.querySelector(".cm-diag-error")!.textContent).toBe("Table");
    expect(v.dom.querySelector(".cm-diag-advertencia")!.textContent).toBe("a");
  });

  it("un diagnóstico sin extensión se marca con un punto en su posición", () => {
    const v = editor("Table a {");
    v.dispatch({ effects: fijarDiagnosticos.of([vista(dto("error", 9, 9, "DBML-DELIMITADOR"))]) });
    const p = v.dom.querySelector(".cm-diag-punto.cm-diag-error");
    expect(p).not.toBeNull();
    expect(p!.getAttribute("data-codigo")).toBe("DBML-DELIMITADOR");
  });

  it("el margen muestra el icono de la gravedad más alta de la línea", () => {
    const v = editor("Table a {\n  id int\n}");
    v.dispatch({ effects: fijarDiagnosticos.of([vista(dto("informacion", 12, 14)), vista(dto("error", 15, 18)), vista(dto("advertencia", 0, 5))]) });
    const iconos = [...v.dom.querySelectorAll(".cm-diag-icono[data-gravedad]")].map((e) => e.getAttribute("data-gravedad"));
    expect(iconos).toEqual(["advertencia", "error"]);
  });
});

describe("retirada de diagnósticos", () => {
  it("un cambio que toca el rango retira el diagnóstico y uno ajeno solo lo desplaza", () => {
    const v = editor("Table a {}\nTable b {}");
    v.dispatch({ effects: fijarDiagnosticos.of([vista(dto("error", 0, 5)), vista(dto("error", 11, 16))]) });
    v.dispatch({ changes: { from: 0, to: 0, insert: "// c\n" } }); // antes de ambos: se desplazan
    expect(diagnosticosDe(v.state).map((d) => [d.desde, d.hasta])).toEqual([
      [5, 10],
      [16, 21],
    ]);
    v.dispatch({ changes: { from: 5, to: 10, insert: "Tabla" } }); // corregir la primera
    expect(diagnosticosDe(v.state).map((d) => [d.desde, d.hasta])).toEqual([[16, 21]]);
    expect(v.dom.querySelectorAll(".cm-diag-error").length).toBe(1);
  });

  it("la revisión nueva sustituye la lista completa; sin diagnósticos no queda nada", () => {
    const v = editor("Table a {}");
    v.dispatch({ effects: fijarDiagnosticos.of([vista(dto("error", 0, 5))]) });
    v.dispatch({ effects: fijarDiagnosticos.of([vista(dto("advertencia", 6, 7))]) });
    expect(v.dom.querySelector(".cm-diag-error")).toBeNull();
    expect(v.dom.querySelector(".cm-diag-advertencia")).not.toBeNull();
    v.dispatch({ effects: fijarDiagnosticos.of([]) });
    expect(v.dom.querySelector(".cm-diag")).toBeNull();
  });

  it("descarta lo que queda fuera del documento actual", () => {
    const v = editor("abc");
    v.dispatch({ effects: fijarDiagnosticos.of([vista(dto("error", 2, 99))]) });
    expect(diagnosticosDe(v.state)).toEqual([]);
  });

  it("una respuesta tardía de una revisión anterior no repone un error ya corregido", () => {
    // Revisión 1: el error está en «Tabel» (0–5). La persona lo corrige y el diagnóstico llega después.
    const antes = ChangeSet.of({ from: 0, to: 5, insert: "Table" }, 8);
    const tardia = trasladarDiagnosticos([vista(dto("error", 0, 5))], antes);
    expect(tardia).toEqual([]);
    // Otro diagnóstico más adelante sí llega, desplazado por la edición.
    const insertar = ChangeSet.of({ from: 0, insert: "// c\n" }, 8);
    expect(trasladarDiagnosticos([vista(dto("error", 6, 8))], insertar).map((d) => d.desde)).toEqual([11]);
  });
});

describe("texto por idioma", () => {
  it("compone el texto y la gravedad en el idioma activo", () => {
    const es = vista(dto("error", 0, 5, "DBML-SINTAXIS"), "es");
    const en = vista(dto("error", 0, 5, "DBML-SINTAXIS"), "en");
    expect(es.gravedadTexto).toBe("Error");
    expect(en.gravedadTexto).toBe("Error");
    expect(vista(dto("advertencia", 0, 5, "DBML-SINTAXIS"), "es").gravedadTexto).toBe("Advertencia");
    expect(vista(dto("advertencia", 0, 5, "DBML-SINTAXIS"), "en").gravedadTexto).toBe("Warning");
    expect(es.texto.length).toBeGreaterThan(0);
  });
});

describe("navegación F8", () => {
  it("salta al siguiente y al anterior, circular, y anuncia gravedad y mensaje", () => {
    const v = editor("Table a {}\nTable b {}\nTable c {}");
    v.dispatch({
      effects: fijarDiagnosticos.of([vista(dto("error", 0, 5)), vista(dto("advertencia", 11, 16)), vista(dto("informacion", 22, 27))]),
      selection: { anchor: 0 },
    });
    expect(saltarDiagnostico(v, 1)).toBe(true);
    expect(v.state.selection.main.from).toBe(11);
    expect(anuncios.at(-1)).toMatch(/^Advertencia: /);
    saltarDiagnostico(v, 1);
    expect(v.state.selection.main.from).toBe(22);
    saltarDiagnostico(v, 1); // vuelve al primero
    expect(v.state.selection.main.from).toBe(0);
    expect(anuncios.at(-1)).toMatch(/^Error: /);
    saltarDiagnostico(v, -1); // y hacia atrás, al último
    expect(v.state.selection.main.from).toBe(22);
  });

  it("sin diagnósticos no hace nada", () => {
    const v = editor("abc");
    expect(saltarDiagnostico(v, 1)).toBe(false);
  });

  it("diagnosticosEn devuelve primero el más grave", () => {
    const v = editor("Table a {}");
    v.dispatch({ effects: fijarDiagnosticos.of([vista(dto("informacion", 0, 5)), vista(dto("error", 0, 5))]) });
    expect(diagnosticosEn(v.state, 2).map((d) => d.gravedad)).toEqual(["error", "informacion"]);
    expect(v.state.field(campoDiagnosticos).lista).toHaveLength(2);
  });
});
