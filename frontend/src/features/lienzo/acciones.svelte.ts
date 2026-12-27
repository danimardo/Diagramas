// 005 · Acciones del lienzo sobre la selección y el historial. Las usan el
// lienzo (atajos de teclado) y la cinta (RF-152), con el mismo comportamiento.
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { ClaveTexto } from "../../shared/i18n/index.svelte";
import type { ControlesLienzo } from "./controles.svelte";
import type { EstadoLienzo } from "./estado.svelte";
import type { Lenguaje } from "./extensiones";
import { alinear, distribuirUniforme, type EjeDistribucion, type ModoAlineacion } from "./geometria";
import { motorPara } from "./motores";
import { lenguajeDeDibujo } from "./secuencia";

export interface EntradaAcciones {
  estado: EstadoLienzo;
  escena: EscenaDTO;
  lenguaje: Lenguaje | undefined;
  soloLectura: boolean;
  controles: ControlesLienzo;
  t: (clave: ClaveTexto) => string;
}

const ALINEAR: ModoAlineacion[] = ["izquierda", "centro-h", "derecha", "arriba", "centro-v", "abajo"];

export class AccionesLienzo {
  readonly #entrada: () => EntradaAcciones;

  constructor(entrada: () => EntradaAcciones) {
    this.#entrada = entrada;
  }

  get motor() {
    const { lenguaje, escena } = this.#entrada();
    return motorPara(lenguajeDeDibujo(lenguaje, escena));
  }
  /** Por qué no se puede editar; vacío si se puede. */
  get motivo(): string {
    const { soloLectura, escena, t } = this.#entrada();
    return soloLectura ? t("lienzo.motivo.soloLectura") : escena.estado === "obsoleta" ? t("lienzo.motivo.obsoleta") : "";
  }
  get editable(): boolean {
    const { soloLectura, escena } = this.#entrada();
    return !soloLectura && escena.estado !== "obsoleta";
  }
  get calculando(): boolean {
    return this.#entrada().estado.reorganizacion === "calculando";
  }

  // Memorizados: la cinta los consulta muchas veces y un modelo puede tener miles de elementos.
  readonly #cajas = $derived.by(() => {
    const { estado, escena } = this.#entrada();
    return estado.cajas(escena);
  });
  // Las columnas se dibujan dentro de su tabla: no se alinean, fijan ni estilan (006 RF-055h).
  readonly #seleccionados = $derived.by(() => {
    const { estado, escena } = this.#entrada();
    const ids = estado.seleccion.ids;
    if (ids.length === 0) return [];
    const columnas = new Set(escena.elementos.filter((e) => e.tipo === "columna").map((e) => e.id)); // eslint-disable-line svelte/prefer-svelte-reactivity -- local, no se muta después
    return ids.filter((id) => this.#cajas.has(id) && !columnas.has(id));
  });
  get seleccionados(): string[] {
    return this.#seleccionados;
  }
  #cajasSueltas() {
    const s = this.#seleccionados;
    if (s.length === 0) return [];
    const { estado } = this.#entrada();
    return s.map((id) => this.#cajas.get(id)!).filter((c) => !estado.fijados.has(c.id));
  }
  get todosFijados(): boolean {
    const { estado } = this.#entrada();
    const s = this.#seleccionados;
    return s.length > 0 && s.every((id) => estado.fijados.has(id));
  }

  get opcionesReorganizar() {
    const { t } = this.#entrada();
    const n = this.seleccionados.length;
    return [
      { id: "automatica:todo", texto: t("lienzo.reorg.automaticaTodo") },
      { id: "automatica:seleccion", texto: t("lienzo.reorg.automaticaSel"), deshabilitada: n === 0, motivo: t("lienzo.motivo.sinSeleccion") },
      { id: "inteligente:todo", texto: t("lienzo.reorg.inteligenteTodo") },
      { id: "inteligente:seleccion", texto: t("lienzo.reorg.inteligenteSel"), deshabilitada: n === 0, motivo: t("lienzo.motivo.sinSeleccion") },
    ];
  }
  get opcionesAlinear() {
    const { t } = this.#entrada();
    const n = this.#cajasSueltas().length;
    return [
      ...ALINEAR.map((m) => ({ id: `alinear:${m}`, texto: t(`lienzo.alinear.${m}` as ClaveTexto), deshabilitada: n < 2, motivo: t("lienzo.motivo.variosElementos") })),
      { id: "distribuir:horizontal", texto: t("lienzo.distribuir.horizontal"), deshabilitada: n < 3, motivo: t("lienzo.motivo.tresElementos") },
      { id: "distribuir:vertical", texto: t("lienzo.distribuir.vertical"), deshabilitada: n < 3, motivo: t("lienzo.motivo.tresElementos") },
    ];
  }

  /** Opción de «Reorganizar» o de «Alinear y distribuir». */
  async elegir(id: string): Promise<void> {
    const { estado, escena } = this.#entrada();
    const [tipo, arg] = id.split(":") as [string, string];
    if (tipo === "alinear" || tipo === "distribuir") {
      const cajas = this.#cajasSueltas();
      const movs = tipo === "alinear" ? alinear(cajas, arg as ModoAlineacion) : distribuirUniforme(cajas, arg as EjeDistribucion);
      if (movs.length > 0) await estado.mover(movs, escena);
      return;
    }
    await estado.reorganizar({ modo: tipo as "automatica" | "inteligente", alcance: arg as "todo" | "seleccion" }, escena.revision, escena);
  }
  async alternarFijado(): Promise<void> {
    const { estado, escena } = this.#entrada();
    await estado.fijar(this.seleccionados, !this.todosFijados, escena);
  }
  async quitarFormato(): Promise<void> {
    const { estado, escena } = this.#entrada();
    await estado.aplicar(
      this.seleccionados.map((id) => ({ tipo: "restablecer" as const, elementoId: id })),
      "restablecer",
      escena,
    );
  }
  #copiarFormato() {
    const { estado, controles } = this.#entrada();
    const id = this.seleccionados[0];
    const el = estado.complemento?.elementos.find((e) => e.id === id);
    controles.formatoCopiado = el ? { ...el.ajustes } : {};
  }
  async #pegarFormato() {
    const { estado, escena, controles } = this.#entrada();
    const formato = controles.formatoCopiado;
    if (!formato) return;
    const cambios = this.seleccionados.flatMap((id) => Object.entries(formato).map(([propiedad, valor]) => ({ tipo: "ajuste" as const, elementoId: id, propiedad, valor })));
    await estado.aplicar(cambios, "pegar-formato", escena);
  }

  /** Atajos del lienzo, con el foco en él o en la cinta. */
  teclear(e: KeyboardEvent): void {
    const { estado, escena, controles } = this.#entrada();
    const k = e.key.toLowerCase();
    if (e.target instanceof HTMLElement && e.target.closest("input, textarea, select, [contenteditable]")) return;
    if (e.ctrlKey && !e.altKey && k === "z" && !e.shiftKey) {
      e.preventDefault();
      e.stopPropagation();
      void estado.deshacer(escena);
    } else if (e.ctrlKey && !e.altKey && (k === "y" || (k === "z" && e.shiftKey))) {
      e.preventDefault();
      e.stopPropagation();
      void estado.rehacer(escena);
    } else if (e.ctrlKey && !e.altKey && !e.shiftKey && k === "0") {
      e.preventDefault();
      controles.ajuste++;
    } else if (e.ctrlKey && e.altKey && k === "c") {
      e.preventDefault();
      this.#copiarFormato();
    } else if (e.ctrlKey && e.altKey && k === "v" && this.editable) {
      e.preventDefault();
      void this.#pegarFormato();
    }
  }
}
