/**
 * RF-151 · Colocación de menús, desplegables y globos flotantes. Van en la capa
 * superior del navegador (atributo `popover`), así que ningún contenedor con
 * `overflow` o `backdrop-filter` los recorta, y se colocan dentro de la ventana.
 */
export interface Rectangulo {
  x: number;
  y: number;
  ancho: number;
  alto: number;
}
export interface Tamano {
  ancho: number;
  alto: number;
}
export type Lado = "abajo" | "derecha";
export interface Colocacion {
  x: number;
  y: number;
  anchoMaximo: number;
  altoMaximo: number;
}

const MARGEN = 4;
/** Con menos hueco que esto a un lado y otro del control, se usa toda la altura de la ventana. */
const HUECO_MINIMO = 96;
const entre = (v: number, min: number, max: number) => Math.max(min, Math.min(v, max));

export function colocar(ancla: Rectangulo, tam: Tamano, ventana: Tamano, lado: Lado): Colocacion {
  const anchoMaximo = Math.max(0, ventana.ancho - 2 * MARGEN);
  const altoVentana = Math.max(0, ventana.alto - 2 * MARGEN);
  const ancho = Math.min(tam.ancho, anchoMaximo);
  const alto = Math.min(tam.alto, altoVentana);
  const maxX = ventana.ancho - MARGEN - ancho;
  const maxY = ventana.alto - MARGEN - alto;

  if (lado === "derecha") {
    const derecha = ancla.x + ancla.ancho;
    const x = derecha + ancho <= ventana.ancho - MARGEN ? derecha : ancla.x - ancho;
    return { x: entre(x, MARGEN, maxX), y: entre(ancla.y, MARGEN, maxY), anchoMaximo, altoMaximo: altoVentana };
  }

  const x = entre(ancla.x, MARGEN, maxX);
  const debajo = ancla.y + ancla.alto;
  const abajo = ventana.alto - MARGEN - debajo;
  const arriba = ancla.y - MARGEN;
  if (alto <= abajo) return { x, y: debajo, anchoMaximo, altoMaximo: abajo };
  if (alto <= arriba) return { x, y: ancla.y - alto, anchoMaximo, altoMaximo: arriba };
  if (Math.max(abajo, arriba) < HUECO_MINIMO) return { x, y: entre(debajo, MARGEN, maxY), anchoMaximo, altoMaximo: altoVentana };
  if (abajo >= arriba) return { x, y: debajo, anchoMaximo, altoMaximo: abajo };
  return { x, y: MARGEN, anchoMaximo, altoMaximo: arriba };
}

export interface OpcionesFlotante {
  /** Control junto al que se abre; por omisión, el elemento anterior. */
  ancla?: (() => Pick<Element, "getBoundingClientRect"> | null | undefined) | undefined;
  lado?: Lado | undefined;
}

/**
 * `use:flotar` — muestra el nodo en la capa superior y lo mantiene dentro de la
 * ventana. Con `null` lo oculta (para nodos que siguen en el DOM).
 */
export function flotar(nodo: HTMLElement, opciones: OpcionesFlotante | null = {}) {
  let actuales = opciones;
  let escuchando = false;

  function colocarNodo() {
    if (!actuales) return;
    const ancla = actuales.ancla?.() ?? nodo.previousElementSibling ?? nodo.parentElement;
    if (!ancla) return;
    const s = nodo.style;
    s.maxWidth = "";
    s.maxHeight = "";
    s.left = "0px";
    s.top = "0px";
    const r = ancla.getBoundingClientRect();
    const p = colocar(
      { x: r.left, y: r.top, ancho: r.width, alto: r.height },
      { ancho: nodo.offsetWidth, alto: Math.max(nodo.offsetHeight, nodo.scrollHeight) },
      { ancho: document.documentElement.clientWidth, alto: document.documentElement.clientHeight },
      actuales.lado ?? "abajo",
    );
    s.left = `${p.x}px`;
    s.top = `${p.y}px`;
    // Solo para recortar: fijarlo siempre anularía el ancho propio del panel.
    if (nodo.offsetWidth > p.anchoMaximo) s.maxWidth = `${p.anchoMaximo}px`;
    s.maxHeight = `${p.altoMaximo}px`;
  }
  const alDesplazar = (e: Event) => {
    if (e.target !== nodo) colocarNodo();
  };

  function abrir() {
    // Sin la capa superior (jsdom), el nodo se ve igual en su sitio.
    const capaSuperior = typeof nodo.showPopover === "function";
    if (capaSuperior) nodo.setAttribute("popover", "manual");
    Object.assign(nodo.style, { position: "fixed", inset: "auto", margin: "0", overflow: "auto" });
    nodo.dataset["abierto"] = "";
    if (capaSuperior && nodo.isConnected) {
      try {
        nodo.showPopover();
      } catch {
        /* ya estaba abierto */
      }
    }
    colocarNodo();
    if (!escuchando) {
      escuchando = true;
      window.addEventListener("resize", colocarNodo);
      window.addEventListener("scroll", alDesplazar, true);
    }
  }
  function cerrar() {
    delete nodo.dataset["abierto"];
    if (typeof nodo.hidePopover === "function") {
      try {
        nodo.hidePopover();
      } catch {
        /* no estaba abierto */
      }
    }
    if (escuchando) {
      escuchando = false;
      window.removeEventListener("resize", colocarNodo);
      window.removeEventListener("scroll", alDesplazar, true);
    }
  }

  if (actuales) abrir();
  return {
    update(nuevas: OpcionesFlotante | null) {
      actuales = nuevas;
      if (actuales) abrir();
      else cerrar();
    },
    destroy: cerrar,
  };
}
