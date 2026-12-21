// 004 T009/T019 · El editor real contra un «Go» en memoria: edición enlazada a
// AplicarCambios, deshacer de Go, edición de otra vista, rebase por revisión
// obsoleta, diagnósticos que no resucitan y correcciones.
import { render, waitFor } from "@testing-library/svelte";
import { EditorView } from "@codemirror/view";
import { afterEach, describe, expect, it } from "vitest";
import ContextoEditor from "../../aislado/ContextoEditor.svelte";
import { crearDoblesEditor, type DoblesEditor } from "../../aislado/dobles-editor";
import type { DiagnosticoDTO } from "../../shared/contratos-escena";
import type { Espacio } from "../proyectos/espacio.svelte";
import { diagnosticosDe } from "./diagnosticos";

const TEXTO = "Table a {\n  id int\n}\n";

function montar(over: { texto?: string; diagnosticos?: DiagnosticoDTO[]; revisionDiagnosticos?: number | null } = {}) {
  const dobles = crearDoblesEditor("d1", over.texto ?? TEXTO);
  const r = render(ContextoEditor, {
    props: { puertosEspacio: dobles.espacio, puertosEditor: dobles.editor, documentoId: "d1", diagnosticos: over.diagnosticos ?? [], revisionDiagnosticos: over.revisionDiagnosticos ?? null },
  });
  return { dobles, r };
}

const vista = (c: HTMLElement) => EditorView.findFromDOM(c.querySelector(".cm-editor") as HTMLElement)!;
const editorListo = async (c: HTMLElement) => {
  await waitFor(() => expect(c.querySelector(".cm-editor")).not.toBeNull());
  return vista(c);
};
const asentar = (d: DoblesEditor, texto: string) => waitFor(() => expect(d.servidor.texto).toBe(texto));

afterEach(() => document.body.replaceChildren());

describe("Editor enlazado a Go (T009)", () => {
  it("muestra el texto de la fuente y expone una región con nombre accesible", async () => {
    const { r } = montar();
    const v = await editorListo(r.container);
    expect(v.state.doc.toString()).toBe(TEXTO);
    expect(r.container.querySelector(".cm-content")?.getAttribute("aria-label")).toContain("doc.dbml");
  });

  it("el texto es la única parada de tabulación y declara su foco (axe scrollable-region-focusable)", async () => {
    const { r } = montar();
    await editorListo(r.container);
    const contenido = r.container.querySelector(".cm-content");
    // El área que se desplaza contiene un elemento enfocable de forma explícita, sin añadir otra parada ni otro nombre.
    expect(contenido?.getAttribute("tabindex")).toBe("0");
    const paradas = [...r.container.querySelectorAll<HTMLElement>("[tabindex]")].filter((e) => e.tabIndex >= 0);
    expect(paradas).toEqual([contenido]);
    expect(r.container.querySelector(".cm-scroller")?.hasAttribute("aria-label")).toBe(false);
  });

  it("una edición viaja a AplicarCambios con la revisión base y el texto de Go converge", async () => {
    const { r, dobles } = montar();
    const v = await editorListo(r.container);
    v.dispatch({ changes: { from: 0, insert: "// x\n" } });
    await asentar(dobles, `// x\n${TEXTO}`);
    expect(dobles.servidor.peticiones[0]!.revisionBase).toBe(0);
    expect(dobles.servidor.revision).toBe(1);
  });

  it("la edición de otra vista llega a esta sin perder lo que se está escribiendo", async () => {
    const { r, dobles } = montar();
    const v = await editorListo(r.container);
    dobles.servidor.retener = true;
    v.dispatch({ changes: { from: v.state.doc.length, insert: "fin\n" } });
    dobles.servidor.externo(0, 0, "// otra vista\n");
    dobles.servidor.retener = false;
    dobles.servidor.liberar();
    await waitFor(() => expect(v.state.doc.toString()).toBe(`// otra vista\n${TEXTO}fin\n`));
    await asentar(dobles, `// otra vista\n${TEXTO}fin\n`);
  });

  it("un fallo del servicio conserva el texto local y lo señala (recuperación)", async () => {
    const { r, dobles } = montar();
    const v = await editorListo(r.container);
    dobles.servidor.fallar("DOC-ERROR");
    v.dispatch({ changes: { from: 0, insert: "a" } });
    await waitFor(() => expect(r.container.querySelector("[role=alert]")).not.toBeNull());
    expect(v.state.doc.toString()).toBe(`a${TEXTO}`);
    // Una nueva edición vuelve a intentarlo y se recupera.
    v.dispatch({ changes: { from: 0, insert: "b" } });
    await waitFor(() => expect(r.container.querySelector("[role=alert]")).toBeNull());
    await asentar(dobles, `ba${TEXTO}`);
  });

  it("guardar espera a lo pendiente: el texto tecleado llega a Go antes de guardar", async () => {
    const { r, dobles } = montar();
    let listo!: { espacio: Espacio };
    r.unmount();
    document.body.replaceChildren();
    const x = render(ContextoEditor, { props: { puertosEspacio: dobles.espacio, puertosEditor: dobles.editor, documentoId: "d1", alListo: (l: { espacio: Espacio }) => (listo = l) } });
    const v = await editorListo(x.container);
    await waitFor(() => expect(listo).toBeDefined());
    dobles.servidor.retener = true;
    v.dispatch({ changes: { from: 0, insert: "pendiente " } });
    const guardado = listo.espacio.guardar("d1");
    dobles.servidor.retener = false;
    dobles.servidor.liberar();
    await guardado;
    expect(dobles.servidor.texto).toBe(`pendiente ${TEXTO}`);
    expect(dobles.servidor.guardados).toEqual([`pendiente ${TEXTO}`]);
  });

  it("Ctrl+Z deshace con el historial de Go y la vista sigue a la fuente", async () => {
    const { r, dobles } = montar();
    const v = await editorListo(r.container);
    v.dispatch({ changes: { from: 0, insert: "zz" } });
    await asentar(dobles, `zz${TEXTO}`);
    v.contentDOM.dispatchEvent(new KeyboardEvent("keydown", { key: "z", ctrlKey: true, bubbles: true, cancelable: true }));
    await waitFor(() => expect(v.state.doc.toString()).toBe(TEXTO));
    expect(dobles.servidor.texto).toBe(TEXTO);
  });
});

describe("Solo lectura", () => {
  it("sigue siendo enfocable y navegable pero no admite cambios ni envía nada a Go", async () => {
    const dobles = crearDoblesEditor("d1", TEXTO, "dbml", true);
    const r = render(ContextoEditor, { props: { puertosEspacio: dobles.espacio, puertosEditor: dobles.editor, documentoId: "d1" } });
    const v = await editorListo(r.container);
    const contenido = r.container.querySelector(".cm-content")!;
    expect(contenido.getAttribute("contenteditable")).toBe("true");
    expect(contenido.getAttribute("aria-readonly")).toBe("true");
    v.dispatch({ changes: { from: 0, insert: "no" } });
    expect(v.state.doc.toString()).toBe(TEXTO);
    v.dispatch({ selection: { anchor: 0, head: 5 } });
    expect(v.state.selection.main.to).toBe(5);
    expect(dobles.servidor.peticiones).toHaveLength(0);
  });
});

describe("Diagnósticos en el editor (T011, UI-TEST-019)", () => {
  const diag = (desde: number, hasta: number): DiagnosticoDTO => ({ codigo: "DBML-X", gravedad: "error", clase: "sintaxis", parametros: {}, documentoId: "d1", rango: { desde, hasta } });

  it("muestra los diagnósticos de la escena en su rango", async () => {
    const { r } = montar({ diagnosticos: [diag(10, 12)], revisionDiagnosticos: 0 });
    const v = await editorListo(r.container);
    await waitFor(() => expect(diagnosticosDe(v.state)).toHaveLength(1));
    expect(diagnosticosDe(v.state)[0]).toMatchObject({ desde: 10, hasta: 12 });
  });

  it("un diagnóstico de una revisión anterior ya corregida no vuelve a aparecer", async () => {
    const { r, dobles } = montar({ diagnosticos: [], revisionDiagnosticos: 0 });
    const v = await editorListo(r.container);
    // La persona corrige el rango 10-12 (revisión 0 → 1)…
    v.dispatch({ changes: { from: 10, to: 12, insert: "xx" } });
    await asentar(dobles, TEXTO.slice(0, 10) + "xx" + TEXTO.slice(12));
    // …y llega tarde la respuesta de la revisión 0 con ese error.
    await r.rerender({ puertosEspacio: dobles.espacio, puertosEditor: dobles.editor, documentoId: "d1", diagnosticos: [diag(10, 12), diag(0, 5)], revisionDiagnosticos: 0 });
    await waitFor(() => expect(diagnosticosDe(v.state).length).toBeGreaterThan(0));
    const lista = diagnosticosDe(v.state);
    expect(lista.find((d) => d.desde === 10)).toBeUndefined();
    expect(lista.some((d) => d.desde === 0 && d.hasta === 5)).toBe(true);
  });
});

describe("Correcciones (RF-051)", () => {
  it("Ctrl+. abre el menú, aplicar una corrección cambia el texto y confirma", async () => {
    const dobles = crearDoblesEditor("d1", TEXTO);
    dobles.correcciones.propuestas = [
      { id: "c1", diagnosticoCodigo: "DBML-X", documentoId: "d1", revisionBase: 0, diferencias: [{ desde: 10, hasta: 12, antes: "id", despues: "ID" }] },
    ];
    const diag: DiagnosticoDTO = { codigo: "DBML-X", gravedad: "advertencia", clase: "semantica", parametros: {}, documentoId: "d1", rango: { desde: 10, hasta: 12 } };
    const r = render(ContextoEditor, { props: { puertosEspacio: dobles.espacio, puertosEditor: dobles.editor, documentoId: "d1", diagnosticos: [diag], revisionDiagnosticos: 0 } });
    const v = await editorListo(r.container);
    await waitFor(() => expect(diagnosticosDe(v.state)).toHaveLength(1));
    v.dispatch({ selection: { anchor: 11 } });
    v.contentDOM.dispatchEvent(new KeyboardEvent("keydown", { key: ".", ctrlKey: true, bubbles: true, cancelable: true }));
    const item = await waitFor(() => {
      const b = document.querySelector<HTMLButtonElement>("[role=menuitem]");
      expect(b).not.toBeNull();
      return b!;
    });
    item.click();
    await asentar(dobles, TEXTO.slice(0, 10) + "ID" + TEXTO.slice(12));
    await waitFor(() => expect(v.state.doc.toString()).toBe(dobles.servidor.texto));
    expect(r.container.querySelector("[data-confirmacion]")).not.toBeNull();
  });

  it("si el texto cambió desde que se propuso, avisa de que caducó y no aplica nada", async () => {
    const dobles = crearDoblesEditor("d1", TEXTO);
    dobles.correcciones.propuestas = [{ id: "c1", diagnosticoCodigo: "DBML-X", documentoId: "d1", revisionBase: 0, diferencias: [{ desde: 10, hasta: 12, antes: "id", despues: "ID" }] }];
    const diag: DiagnosticoDTO = { codigo: "DBML-X", gravedad: "advertencia", clase: "semantica", parametros: {}, documentoId: "d1", rango: { desde: 10, hasta: 12 } };
    const r = render(ContextoEditor, { props: { puertosEspacio: dobles.espacio, puertosEditor: dobles.editor, documentoId: "d1", diagnosticos: [diag], revisionDiagnosticos: 0 } });
    const v = await editorListo(r.container);
    await waitFor(() => expect(diagnosticosDe(v.state)).toHaveLength(1));
    v.dispatch({ selection: { anchor: 11 } });
    dobles.correcciones.fallo = "DOC-REVISION-OBSOLETA";
    v.contentDOM.dispatchEvent(new KeyboardEvent("keydown", { key: ".", ctrlKey: true, bubbles: true, cancelable: true }));
    await waitFor(() => expect(r.container.querySelector("[data-confirmacion]")).not.toBeNull());
    expect(dobles.correcciones.aplicadas).toEqual([]);
    expect(dobles.servidor.texto).toBe(TEXTO);
  });
});
