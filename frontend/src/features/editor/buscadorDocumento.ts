// 004 · Ctrl+F: buscador flotante en la esquina superior del editor (T4 de
// ui-spec), con recuento «3 de 12», Entrar y Mayús+Entrar para navegar y
// Escape para cerrar devolviendo el foco al texto. Usa @codemirror/search para
// la consulta, la navegación y el resaltado; el panel es propio para usar el
// sistema de diseño y la i18n.
import {
  SearchQuery,
  closeSearchPanel,
  findNext,
  findPrevious,
  getSearchQuery,
  search,
  searchKeymap,
  setSearchQuery,
} from "@codemirror/search";
import type { Extension } from "@codemirror/state";
import { EditorView, keymap, type Panel, type ViewUpdate } from "@codemirror/view";
import type { ClaveTexto } from "../../shared/i18n/index.svelte";

type Traducir = (clave: ClaveTexto, marcas?: Record<string, string | number>) => string;

/** Coincidencias que se cuentan como máximo: el recuento no debe frenar la edición. */
const MAX_CONTADAS = 5000;

export function contarCoincidencias(view: EditorView, q: SearchQuery): { actual: number; total: number } {
  if (!q.valid) return { actual: 0, total: 0 };
  const sel = view.state.selection.main;
  const cursor = q.getCursor(view.state);
  let total = 0;
  let actual = 0;
  for (let r = cursor.next(); !r.done && total < MAX_CONTADAS; r = cursor.next()) {
    total++;
    const v = r.value;
    if (actual === 0 && v.from >= sel.from && (v.from > sel.from || v.to >= sel.to)) actual = total;
  }
  return { actual: actual === 0 && total > 0 ? 0 : actual, total };
}

function crearPanel(t: Traducir): (view: EditorView) => Panel {
  return (view) => {
    const dom = document.createElement("div");
    dom.className = "cm-buscador";
    dom.setAttribute("role", "search");
    dom.setAttribute("aria-label", t("buscarDoc.region"));
    dom.addEventListener("keydown", (e) => {
      if (e.key === "Escape") {
        e.preventDefault();
        e.stopPropagation();
        closeSearchPanel(view);
        view.focus();
      }
    });

    const campo = document.createElement("input");
    campo.type = "search";
    campo.className = "cm-buscador__campo";
    campo.setAttribute("main-field", "true");
    campo.setAttribute("aria-label", t("buscarDoc.campo"));
    campo.setAttribute("autocomplete", "off");
    campo.spellcheck = false;
    campo.value = getSearchQuery(view.state).search;

    const contador = document.createElement("span");
    contador.className = "cm-buscador__contador";
    contador.setAttribute("role", "status");
    contador.setAttribute("aria-live", "polite");

    const opcion = (clave: ClaveTexto, texto: string): HTMLButtonElement => {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "cm-buscador__opcion";
      b.setAttribute("aria-pressed", "false");
      // El nombre contiene el texto visible (WCAG 2.5.3).
      b.setAttribute("aria-label", `${t(clave)}: ${texto}`);
      b.title = t(clave);
      b.textContent = texto;
      return b;
    };
    const mayus = opcion("buscarDoc.mayusculas", "Aa");
    const palabra = opcion("buscarDoc.palabra", "ab");
    const regex = opcion("buscarDoc.regex", ".*");
    const boton = (clave: ClaveTexto, texto: string, accion: () => void): HTMLButtonElement => {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "cm-buscador__boton";
      b.setAttribute("aria-label", t(clave));
      b.title = t(clave);
      b.textContent = texto;
      b.addEventListener("click", accion);
      return b;
    };
    const anterior = boton("buscarDoc.anterior", "↑", () => findPrevious(view));
    const siguiente = boton("buscarDoc.siguiente", "↓", () => findNext(view));
    const cerrar = boton("buscarDoc.cerrar", "✕", () => {
      closeSearchPanel(view);
      view.focus();
    });

    const consulta = () =>
      new SearchQuery({
        search: campo.value,
        caseSensitive: mayus.getAttribute("aria-pressed") === "true",
        wholeWord: palabra.getAttribute("aria-pressed") === "true",
        regexp: regex.getAttribute("aria-pressed") === "true",
      });
    const aplicar = () => {
      const q = consulta();
      if (!q.eq(getSearchQuery(view.state))) view.dispatch({ effects: setSearchQuery.of(q) });
      pintar();
    };
    const pintar = () => {
      const q = getSearchQuery(view.state);
      const { actual, total } = contarCoincidencias(view, q);
      campo.setAttribute("aria-invalid", q.search !== "" && !q.valid ? "true" : "false");
      if (q.search === "") contador.textContent = "";
      else if (total === 0) contador.textContent = t("buscarDoc.sinResultados");
      else contador.textContent = t("buscarDoc.contador", { n: actual || 1, total });
    };

    campo.addEventListener("input", aplicar);
    campo.addEventListener("keydown", (e) => {
      if (e.key === "Enter") {
        e.preventDefault();
        if (e.shiftKey) findPrevious(view);
        else findNext(view);
        pintar();
      }
    });
    for (const o of [mayus, palabra, regex]) {
      o.addEventListener("click", () => {
        o.setAttribute("aria-pressed", o.getAttribute("aria-pressed") === "true" ? "false" : "true");
        aplicar();
      });
    }
    dom.append(campo, contador, mayus, palabra, regex, anterior, siguiente, cerrar);

    return {
      dom,
      top: true,
      mount() {
        campo.focus();
        campo.select();
        pintar();
      },
      update(u: ViewUpdate) {
        for (const tr of u.transactions) {
          for (const e of tr.effects) {
            if (e.is(setSearchQuery) && !e.value.eq(consulta())) {
              campo.value = e.value.search;
              mayus.setAttribute("aria-pressed", String(e.value.caseSensitive));
              palabra.setAttribute("aria-pressed", String(e.value.wholeWord));
              regex.setAttribute("aria-pressed", String(e.value.regexp));
            }
          }
        }
        if (u.docChanged || u.selectionSet || u.transactions.some((tr) => tr.effects.some((e) => e.is(setSearchQuery)))) pintar();
      },
    };
  };
}

const temaBuscador = EditorView.baseTheme({
  ".cm-panels": { background: "transparent", color: "inherit", border: "none" },
  ".cm-panels-top": { position: "absolute", top: "var(--space-2)", right: "var(--space-4)", left: "auto", zIndex: "var(--z-overlay-local)", width: "auto" },
  ".cm-buscador": {
    display: "flex",
    alignItems: "center",
    gap: "var(--space-1)",
    padding: "var(--space-1) var(--space-2)",
    background: "var(--surface-raised)",
    color: "var(--text-primary)",
    border: "1px solid var(--border)",
    borderRadius: "var(--radius-md)",
    boxShadow: "var(--shadow-floating)",
  },
  ".cm-buscador__campo": {
    minWidth: "calc(var(--space-8) * 3)",
    padding: "var(--space-1) var(--space-2)",
    background: "var(--surface)",
    color: "var(--text-primary)",
    border: "1px solid var(--border-strong)",
    borderRadius: "var(--radius-sm)",
    font: "inherit",
  },
  ".cm-buscador__campo[aria-invalid=true]": { borderColor: "var(--status-danger)" },
  ".cm-buscador__contador": { minWidth: "calc(var(--space-8) * 1.25)", color: "var(--text-secondary)", fontSize: "var(--text-caption-size)" },
  ".cm-buscador__opcion, .cm-buscador__boton": {
    padding: "var(--space-1) var(--space-2)",
    background: "transparent",
    color: "var(--text-primary)",
    border: "1px solid transparent",
    borderRadius: "var(--radius-sm)",
    cursor: "pointer",
    font: "inherit",
  },
  ".cm-buscador__opcion[aria-pressed=true]": { background: "var(--surface-accent-subtle)", borderColor: "var(--indicator-accent)" },
  ".cm-buscador input:focus-visible, .cm-buscador button:focus-visible": { outline: "var(--focus-width) solid var(--focus)", outlineOffset: "1px" },
  ".cm-searchMatch": { background: "var(--surface-accent-subtle)", outline: "1px solid var(--indicator-accent)" },
  ".cm-searchMatch-selected": { background: "var(--surface-accent-subtle)", outline: "2px solid var(--indicator-accent)" },
});

/** Buscador del documento con Ctrl+F, F3 y Mayús+F3. */
export function extensionBuscador(t: Traducir): Extension {
  return [search({ top: true, createPanel: crearPanel(t) }), keymap.of(searchKeymap), temaBuscador];
}
