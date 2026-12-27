// 005 · Modelo de las divisiones del área de documento (RF-017): un árbol de
// paneles con las vistas del documento («codigo» y «lienzo»), movimiento de
// vistas entre paneles, maximizar y restaurar, y distribuciones guardadas con
// nombre. Es lógica pura: la interfaz solo lo pinta.

export type VistaId = "codigo" | "lienzo";
export type Direccion = "horizontal" | "vertical";
/** Borde del panel sobre el que se suelta una pestaña; centro la junta con las que hay. */
export type Lado = "izquierda" | "derecha" | "arriba" | "abajo" | "centro";

/** Lado que corresponde a un punto del panel, en fracciones de su ancho y su alto. */
export function ladoDe(fx: number, fy: number): Lado {
  const d: [Lado, number][] = [["izquierda", fx], ["derecha", 1 - fx], ["arriba", fy], ["abajo", 1 - fy]];
  const [lado, distancia] = d.reduce((a, b) => (b[1] < a[1] ? b : a));
  return distancia <= 0.25 ? lado : "centro";
}

export interface Panel {
  tipo: "panel";
  id: string;
  vistas: VistaId[];
  activa: VistaId;
}
export interface Division {
  tipo: "division";
  id: string;
  /** horizontal: uno al lado del otro; vertical: uno sobre el otro. */
  direccion: Direccion;
  /** Fracción del primer hijo, entre 0,1 y 0,9. */
  ratio: number;
  a: Nodo;
  b: Nodo;
}
export type Nodo = Panel | Division;

export interface Instantanea {
  raiz: Nodo;
  /** Vistas que están en otra ventana (no se pintan aquí). */
  externas: VistaId[];
}

export interface DistribucionGuardada extends Instantanea {
  nombre: string;
}

let contador = 0;
const nuevoId = (p: string) => `${p}${++contador}`;

/** Ancho mínimo de ventana del contrato visual: por debajo, sin elección propia, pestañas (RF-150). */
export const ANCHO_MINIMO = 1024;

/** RF-150 · Distribución inicial: código a la izquierda y lienzo a la derecha, al 50 %; en una ventana estrecha, pestañas. */
export function distribucionInicial(estrecha = false): Instantanea {
  if (estrecha) return { raiz: { tipo: "panel", id: nuevoId("p"), vistas: ["codigo", "lienzo"], activa: "codigo" }, externas: [] };
  return {
    raiz: {
      tipo: "division",
      id: nuevoId("d"),
      direccion: "horizontal",
      ratio: 0.5,
      a: { tipo: "panel", id: nuevoId("p"), vistas: ["codigo"], activa: "codigo" },
      b: { tipo: "panel", id: nuevoId("p"), vistas: ["lienzo"], activa: "lienzo" },
    },
    externas: [],
  };
}

const copiar = <T>(x: T): T => JSON.parse(JSON.stringify(x)) as T;

/** Identificadores nuevos: los de una distribución guardada pueden chocar con los de esta sesión. */
function reid(n: Nodo): Nodo {
  return n.tipo === "panel" ? { ...n, id: nuevoId("p") } : { ...n, id: nuevoId("d"), a: reid(n.a), b: reid(n.b) };
}

function paneles(n: Nodo): Panel[] {
  return n.tipo === "panel" ? [n] : [...paneles(n.a), ...paneles(n.b)];
}

/** Quita un panel vacío colapsando su división. Devuelve el árbol resultante. */
function sinVacios(n: Nodo): Nodo | null {
  if (n.tipo === "panel") return n.vistas.length > 0 ? n : null;
  const a = sinVacios(n.a);
  const b = sinVacios(n.b);
  if (a && b) return { ...n, a, b };
  return a ?? b;
}

export const MAX_DISTRIBUCIONES = 20;
export const MAX_NOMBRE = 60;

export class Disposicion {
  raiz = $state<Nodo>(distribucionInicial().raiz);
  externas = $state<VistaId[]>([]);
  maximizado = $state<string | null>(null);
  guardadas = $state<DistribucionGuardada[]>([]);
  /** Panel con el foco para las operaciones por teclado. */
  enfocado = $state<string>("");
  /** RF-150 · La persona ha elegido una distribución: ya no la cambia el ancho de la ventana. */
  elegida = $state(false);
  #estrecha = false;

  constructor(guardadas: readonly DistribucionGuardada[] = [], actual: Nodo | null = null) {
    this.guardadas = copiar([...guardadas]);
    if (actual) {
      this.raiz = reid(copiar(actual));
      this.elegida = true;
    }
    this.enfocado = paneles(this.raiz)[0]?.id ?? "";
  }

  /** El diagrama se ve en esta ventana: activo en un panel visible. */
  get lienzoVisible(): boolean {
    return this.paneles.some((p) => p.activa === "lienzo" && (!this.maximizado || p.id === this.maximizado));
  }

  get paneles(): Panel[] {
    return paneles(this.raiz);
  }

  /** Cambia el ancho de la ventana: sin elección propia, división o pestañas (RF-150). */
  fijarAncho(ancho: number): void {
    const estrecha = ancho < ANCHO_MINIMO;
    if (estrecha === this.#estrecha) return;
    this.#estrecha = estrecha;
    if (!this.elegida && this.externas.length === 0) this.#inicial();
  }

  #inicial(): void {
    const i = distribucionInicial(this.#estrecha);
    this.maximizado = null;
    this.#fijar(i.raiz);
    this.enfocado = paneles(i.raiz)[0]?.id ?? "";
  }

  panelDe(vista: VistaId): Panel | undefined {
    return this.paneles.find((p) => p.vistas.includes(vista));
  }

  #reemplazar(n: Nodo, id: string, f: (p: Panel) => Nodo): Nodo {
    if (n.tipo === "panel") return n.id === id ? f(n) : n;
    return { ...n, a: this.#reemplazar(n.a, id, f), b: this.#reemplazar(n.b, id, f) };
  }

  #fijar(n: Nodo | null) {
    const raiz = n ?? distribucionInicial().raiz;
    this.raiz = raiz;
    const ps = paneles(raiz);
    if (!ps.some((p) => p.id === this.enfocado)) this.enfocado = ps[0]?.id ?? "";
    if (this.maximizado && !ps.some((p) => p.id === this.maximizado)) this.maximizado = null;
  }

  /**
   * Divide el panel dejando las vistas en paneles distintos. Con un solo panel y
   * varias vistas, la activa pasa a un panel nuevo; si las vistas ya están en
   * paneles distintos, se reorienta la división que las separa.
   */
  dividir(direccion: Direccion): boolean {
    const hecho = this.#dividir(direccion);
    if (hecho) this.elegida = true;
    return hecho;
  }

  #dividir(direccion: Direccion): boolean {
    const ps = this.paneles;
    const p = ps.find((x) => x.id === this.enfocado) ?? ps[0];
    if (!p) return false;
    if (p.vistas.length > 1) {
      const sale = p.activa;
      const resto = p.vistas.filter((v) => v !== sale);
      const dividido: Division = {
        tipo: "division",
        id: nuevoId("d"),
        direccion,
        ratio: 0.5,
        a: { ...p, vistas: resto, activa: resto[0] ?? sale },
        b: { tipo: "panel", id: nuevoId("p"), vistas: [sale], activa: sale },
      };
      this.#fijar(this.#reemplazar(this.raiz, p.id, () => dividido));
      this.enfocado = dividido.b.id;
      return true;
    }
    const orientar = (n: Nodo): Nodo => (n.tipo === "division" ? { ...n, direccion, a: orientar(n.a), b: orientar(n.b) } : n);
    if (this.raiz.tipo !== "division") return false;
    this.#fijar(orientar(this.raiz));
    return true;
  }

  /** Mueve una vista a otro panel (arrastrar o mover por teclado). */
  moverVista(vista: VistaId, panelDestino: string): boolean {
    const origen = this.panelDe(vista);
    const destino = this.paneles.find((p) => p.id === panelDestino);
    if (!origen || !destino || origen.id === destino.id) return false;
    let raiz = this.#reemplazar(this.raiz, origen.id, (p) => ({ ...p, vistas: p.vistas.filter((v) => v !== vista), activa: p.vistas.find((v) => v !== vista) ?? p.activa }));
    raiz = this.#reemplazar(raiz, destino.id, (p) => ({ ...p, vistas: [...p.vistas, vista], activa: vista }));
    this.#fijar(sinVacios(raiz));
    this.elegida = true;
    return true;
  }

  /** Suelta la vista en un borde del panel, que se divide, o en su centro, que la une a sus pestañas. */
  soltarEn(vista: VistaId, panelDestino: string, lado: Lado): boolean {
    if (lado === "centro") return this.moverVista(vista, panelDestino);
    const origen = this.panelDe(vista);
    const destino = this.paneles.find((p) => p.id === panelDestino);
    if (!origen || !destino || (origen.id === destino.id && destino.vistas.length < 2)) return false;
    const nuevo: Panel = { tipo: "panel", id: nuevoId("p"), vistas: [vista], activa: vista };
    const raiz = this.#reemplazar(this.raiz, origen.id, (p) => ({ ...p, vistas: p.vistas.filter((v) => v !== vista), activa: p.activa === vista ? (p.vistas.find((v) => v !== vista) ?? p.activa) : p.activa }));
    const antes = lado === "izquierda" || lado === "arriba";
    this.#fijar(
      sinVacios(
        this.#reemplazar(raiz, destino.id, (p) => ({
          tipo: "division",
          id: nuevoId("d"),
          direccion: lado === "izquierda" || lado === "derecha" ? "horizontal" : "vertical",
          ratio: 0.5,
          a: antes ? nuevo : p,
          b: antes ? p : nuevo,
        })),
      ),
    );
    this.enfocado = nuevo.id;
    this.elegida = true;
    return true;
  }

  /** Junta las vistas en un solo panel con pestañas, para quien no arrastra. */
  unir(): boolean {
    const [primero, segundo] = this.paneles;
    const vista = segundo?.vistas[0];
    return Boolean(primero && vista && this.moverVista(vista, primero.id));
  }

  activar(panelId: string, vista: VistaId): void {
    this.#fijar(this.#reemplazar(this.raiz, panelId, (p) => (p.vistas.includes(vista) ? { ...p, activa: vista } : p)));
    this.enfocado = panelId;
  }

  ajustarRatio(divisionId: string, ratio: number): void {
    const r = Math.min(0.9, Math.max(0.1, ratio));
    const rec = (n: Nodo): Nodo => (n.tipo === "panel" ? n : { ...n, ratio: n.id === divisionId ? r : n.ratio, a: rec(n.a), b: rec(n.b) });
    this.raiz = rec(this.raiz);
    this.elegida = true;
  }

  alternarMaximizado(): void {
    this.maximizado = this.maximizado ? null : (this.enfocado || null);
  }

  /** Saca una vista del área principal porque se abre en otra ventana. */
  sacarAVentana(vista: VistaId): boolean {
    if (this.externas.includes(vista) || !this.panelDe(vista) || this.paneles.reduce((n, p) => n + p.vistas.length, 0) < 2) return false;
    const ps = this.paneles;
    let raiz = this.raiz;
    for (const p of ps) if (p.vistas.includes(vista)) raiz = this.#reemplazar(raiz, p.id, (q) => ({ ...q, vistas: q.vistas.filter((v) => v !== vista), activa: q.vistas.find((v) => v !== vista) ?? q.activa }));
    this.externas = [...this.externas, vista];
    this.#fijar(sinVacios(raiz));
    return true;
  }

  /** La vista vuelve del otro monitor al área principal. */
  traerDeVentana(vista: VistaId): void {
    if (!this.externas.includes(vista)) return;
    this.externas = this.externas.filter((v) => v !== vista);
    if (!this.elegida) return this.#inicial();
    const destino = this.paneles[0];
    if (destino) {
      this.#fijar(this.#reemplazar(this.raiz, destino.id, (p) => ({ ...p, vistas: [...p.vistas, vista] })));
      this.#dividir("horizontal");
    }
  }

  restablecer(): void {
    this.externas = [];
    this.elegida = false;
    this.#inicial();
  }

  /** Guarda la distribución actual con nombre; el mismo nombre la sustituye. */
  guardar(nombre: string): boolean {
    const n = nombre.trim();
    if (!n || n.length > MAX_NOMBRE) return false;
    const ya = this.guardadas.findIndex((g) => g.nombre === n);
    if (ya < 0 && this.guardadas.length >= MAX_DISTRIBUCIONES) return false;
    const g: DistribucionGuardada = { nombre: n, ...copiar({ raiz: this.raiz, externas: this.externas }) };
    this.guardadas = ya >= 0 ? this.guardadas.map((x, i) => (i === ya ? g : x)) : [...this.guardadas, g];
    return true;
  }

  aplicar(nombre: string): boolean {
    const g = this.guardadas.find((x) => x.nombre === nombre);
    if (!g) return false;
    const c = copiar(g);
    this.maximizado = null;
    this.externas = c.externas;
    this.#fijar(reid(c.raiz));
    this.elegida = true;
    return true;
  }

  borrar(nombre: string): void {
    this.guardadas = this.guardadas.filter((g) => g.nombre !== nombre);
  }

  /** Para persistir: las distribuciones guardadas y, si la persona eligió una con las dos vistas aquí, la actual. */
  serializar(): string {
    const completa = this.elegida && this.externas.length === 0;
    return JSON.stringify({ version: 1, guardadas: this.guardadas, ...(completa ? { actual: this.raiz } : {}) });
  }
}

/** Lee las distribuciones guardadas; lo ilegible o de otra versión se ignora. */
export function leerGuardadas(texto: string | null): DistribucionGuardada[] {
  if (!texto || texto.length > 200_000) return [];
  try {
    const d = JSON.parse(texto) as { version?: number; guardadas?: unknown };
    if (d.version !== 1 || !Array.isArray(d.guardadas)) return [];
    return d.guardadas.filter(valida).slice(0, MAX_DISTRIBUCIONES);
  } catch {
    return [];
  }
}

/** La distribución que la persona dejó, o null si nunca eligió (o la sesión es anterior a RF-150). */
export function leerElegida(texto: string | null): Nodo | null {
  if (!texto || texto.length > 200_000) return null;
  try {
    const d = JSON.parse(texto) as { version?: number; actual?: unknown };
    if (d.version !== 1 || !nodoValido(d.actual)) return null;
    const nodo = d.actual as Nodo;
    const vistas = paneles(nodo).flatMap((p) => p.vistas);
    return vistas.includes("codigo") && vistas.includes("lienzo") ? nodo : null;
  } catch {
    return null;
  }
}

function nodoValido(n: unknown, prof = 0): boolean {
  if (typeof n !== "object" || n === null || prof > 8) return false;
  const o = n as Record<string, unknown>;
  if (o["tipo"] === "panel") {
    const v = o["vistas"];
    return Array.isArray(v) && v.length > 0 && v.every((x) => x === "codigo" || x === "lienzo") && (o["activa"] === "codigo" || o["activa"] === "lienzo") && typeof o["id"] === "string";
  }
  return o["tipo"] === "division" && (o["direccion"] === "horizontal" || o["direccion"] === "vertical") && typeof o["ratio"] === "number" && nodoValido(o["a"], prof + 1) && nodoValido(o["b"], prof + 1);
}
function valida(g: unknown): g is DistribucionGuardada {
  if (typeof g !== "object" || g === null) return false;
  const o = g as Record<string, unknown>;
  return typeof o["nombre"] === "string" && o["nombre"].length <= MAX_NOMBRE && Array.isArray(o["externas"]) && nodoValido(o["raiz"]);
}
