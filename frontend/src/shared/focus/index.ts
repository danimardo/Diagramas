// Estado de foco de la ventana (data-model.md, RF-094). Guarda el último control
// activo por región y en total; no se persiste.
import { getContext, setContext } from "svelte";

const ENFOCABLES =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

interface Region {
  id: string;
  el: HTMLElement;
  orden: number;
  ultimo: HTMLElement | null;
}

export interface GestorFoco {
  /** Registra una región en el recorrido de F6. Devuelve la función que la retira. */
  registrarRegion(id: string, el: HTMLElement, orden: number): () => void;
  /** Mueve el foco a la región siguiente (1) o anterior (-1) entre las visibles. */
  moverRegion(delta: 1 | -1): void;
  /** Lleva el foco a una región concreta. */
  enfocarRegion(id: string): void;
  /** Guarda el control activo y devuelve la función que lo vuelve a enfocar. */
  recordarOrigen(): () => void;
  conectar(): void;
  desconectar(): void;
}

function visible(el: HTMLElement): boolean {
  return el.isConnected && !el.closest("[hidden], [inert]");
}

function enfocable(el: HTMLElement | null): el is HTMLElement {
  return !!el && visible(el) && el.matches(ENFOCABLES + ", [tabindex]");
}

export function crearGestorFoco(doc: Document = document): GestorFoco {
  const regiones = new Map<string, Region>();
  let ultimoGlobal: HTMLElement | null = null;
  const win = doc.defaultView;

  const ordenadas = () => [...regiones.values()].filter((r) => visible(r.el)).sort((a, b) => a.orden - b.orden);
  const regionDe = (el: Element | null) => (el ? ordenadas().find((r) => r.el.contains(el)) : undefined);

  function enfocarEn(r: Region): void {
    const destino = enfocable(r.ultimo) && r.el.contains(r.ultimo) ? r.ultimo : r.el.querySelector<HTMLElement>(ENFOCABLES);
    if (destino && visible(destino)) {
      destino.focus();
      return;
    }
    if (!r.el.hasAttribute("tabindex")) r.el.tabIndex = -1;
    r.el.focus();
  }

  function restaurar(el: HTMLElement | null): void {
    if (el && visible(el) && (el.matches(ENFOCABLES + ", [tabindex]") || el.tabIndex === -1)) {
      el.focus();
      return;
    }
    const r = [...regiones.values()].find((x) => x.ultimo === el || (el && x.el.contains(el)));
    if (r && visible(r.el)) enfocarEn(r);
  }

  const alEntrar = (e: FocusEvent) => {
    const el = e.target instanceof HTMLElement ? e.target : null;
    if (!el) return;
    ultimoGlobal = el;
    const r = regionDe(el);
    if (r) r.ultimo = el;
  };

  const alTeclear = (e: KeyboardEvent) => {
    if (e.key !== "F6" || e.ctrlKey || e.altKey || e.metaKey) return;
    e.preventDefault();
    gestor.moverRegion(e.shiftKey ? -1 : 1);
  };

  const alVolver = () => {
    const activo = doc.activeElement;
    if (!activo || activo === doc.body) restaurar(ultimoGlobal);
  };

  const gestor: GestorFoco = {
    registrarRegion(id, el, orden) {
      regiones.set(id, { id, el, orden, ultimo: null });
      return () => {
        if (regiones.get(id)?.el === el) regiones.delete(id);
      };
    },
    moverRegion(delta) {
      const lista = ordenadas();
      if (lista.length === 0) return;
      const actual = regionDe(doc.activeElement);
      const i = actual ? lista.indexOf(actual) : delta === 1 ? -1 : 0;
      enfocarEn(lista[(i + delta + lista.length) % lista.length]!);
    },
    enfocarRegion(id) {
      const r = regiones.get(id);
      if (r && visible(r.el)) enfocarEn(r);
    },
    recordarOrigen() {
      const origen = doc.activeElement instanceof HTMLElement ? doc.activeElement : null;
      return () => restaurar(origen);
    },
    conectar() {
      doc.addEventListener("focusin", alEntrar);
      doc.addEventListener("keydown", alTeclear);
      win?.addEventListener("focus", alVolver);
    },
    desconectar() {
      doc.removeEventListener("focusin", alEntrar);
      doc.removeEventListener("keydown", alTeclear);
      win?.removeEventListener("focus", alVolver);
    },
  };
  return gestor;
}

const CLAVE = Symbol("foco");

export function fijarGestorFoco(g: GestorFoco): void {
  setContext(CLAVE, g);
}

export function usarGestorFoco(): GestorFoco {
  const g = getContext<GestorFoco | undefined>(CLAVE);
  if (!g) throw new Error("Gestor de foco sin fijar");
  return g;
}
