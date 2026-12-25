// 006 · Estado de la vista ER de un documento: vista de trabajo (las tablas
// que se ven), exploración con previsualización, indicadores de tablas
// ausentes, niveles de detalle, sugerencias y vistas guardadas. Habla con
// ModeloService solo por `PuertosModelo`; nunca cambia la fuente (RF-055).
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { GrafoLinaje, SentidoLinaje, VistaBaseDTO } from "../../shared/contratos-ingenieria";
import type { PuertosIngenieria } from "../../shared/puertos-ingenieria";
import type {
  DiferenciasVistaDTO,
  ExploracionPreviaDTO,
  Direccion,
  ExploracionParametros,
  NivelDetalle,
  RelacionLogicaDTO,
  SugerenciaDTO,
  TablaDetalleDTO,
  TipoRelacionModelo,
  VistaGuardadaDTO,
  VistaResumenDTO,
} from "../../shared/contratos-modelo";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosModelo } from "../../shared/puertos-modelo";
import type { DecoracionNodo, Decoraciones } from "../lienzo/motor";
import type { Seleccion } from "../lienzo/seleccion.svelte";
import { construirEscena, ausentes, idsTablas, relacionadasPorTabla, type RelacionExtra } from "./modelo";
import { SIN_NIVELES, type ConfigNiveles } from "./niveles";

/** Lo que la vista ER usa de 014: vistas de la base y linaje. */
export type PuertosVistasBd = Pick<PuertosIngenieria["inversa"], "vistasBase" | "linaje">;

export interface ErrorModelo {
  codigo: string;
  parametros?: Record<string, string>;
}

export interface EstadoExploracion {
  activa: boolean;
  origen: string;
  profundidad: number;
  direccion: Direccion;
  tipos: TipoRelacionModelo[];
  esquemas: string[];
}

const EXPLORACION_INICIAL: EstadoExploracion = { activa: false, origen: "", profundidad: 1, direccion: "ambas", tipos: ["fisica", "logica"], esquemas: [] };

const unir = (a: readonly string[], b: Iterable<string>) => [...new Set([...a, ...b])];  

export class EstadoDbml {
  completa = $state.raw<EscenaDTO | null>(null);
  revision = $state(0);
  sugerencias = $state.raw<SugerenciaDTO[]>([]);
  logicas = $state.raw<RelacionLogicaDTO[]>([]);
  detalle = $state.raw<ReadonlyMap<string, TablaDetalleDTO>>(new Map()); // eslint-disable-line svelte/prefer-svelte-reactivity -- se sustituye entero
  /** Tablas de la vista de trabajo; null es el modelo completo. */
  tablasVista = $state.raw<string[] | null>(null);
  /** Último resultado del servicio: las tablas con su nivel de recorrido. */
  previa = $state.raw<ExploracionPreviaDTO | null>(null);
  previsualizadas = $state.raw<ReadonlySet<string>>(new Set()); // eslint-disable-line svelte/prefer-svelte-reactivity -- se sustituye entero
  exploracion = $state<EstadoExploracion>({ ...EXPLORACION_INICIAL });
  niveles = $state<ConfigNiveles>({ ...SIN_NIVELES, porTabla: {} });
  vistas = $state.raw<VistaResumenDTO[]>([]);
  vistaActiva = $state<string | null>(null);
  diferencias = $state.raw<DiferenciasVistaDTO | null>(null);
  distribucionVista = $state.raw<Readonly<Record<string, { x: number; y: number }>>>({});
  ocultarIndicadores = $state(false);
  ocultarSugeridas = $state(false);
  /** Tabla cuyas relacionadas ausentes se consultan (el indicador de un nodo la fija). */
  consulta = $state<string | null>(null);
  error = $state<ErrorModelo | null>(null);
  /** Diálogo «Guardar como vista» (UI-SCR-018). */
  dialogoVista = $state(false);
  /** Vistas de la base de la importación (014 RF-057a). */
  vistasBd = $state.raw<VistaBaseDTO[]>([]);
  ocultarVistasBd = $state(false);
  linaje = $state.raw<{ objeto: string; grafo: GrafoLinaje } | null>(null);
  errorLinaje = $state<ErrorModelo | null>(null);
  textoVistaBd = $state<(materializada: boolean) => string>((m) => (m ? "Vista materializada" : "Vista de la base de datos"));
  /** Texto accesible del indicador; la interfaz lo sustituye por el traducido. */
  textoIndicador = $state<(n: number) => string>((n) => `Tablas relacionadas fuera de la vista: ${n}`);

  #antes: { tablas: string[] | null; vista: string | null; distribucion: Readonly<Record<string, { x: number; y: number }>> } | null = null;
  #token = 0;
  #ramas: Record<string, string[]> = {};
  #ultima: ExploracionParametros | null = null;

  constructor(
    private readonly puertos: PuertosModelo,
    readonly documentoId: string,
    readonly seleccion: Seleccion,
    private readonly ingenieria?: PuertosVistasBd,
  ) {}

  // ---- derivados ----

  extras = $derived.by<RelacionExtra[]>(() => [
    ...this.logicas.map((l) => ({ id: l.id, tipo: "logica" as const, origen: l.origen.tabla, destino: l.destino.tabla })),
    ...this.sugerencias.filter((s) => s.estado === "propuesta").map((s) => ({ id: s.id, tipo: "sugerida" as const, origen: s.origen.tabla, destino: s.destino.tabla })),
  ]);

  escenaVista = $derived.by<EscenaDTO | null>(() =>
    this.completa
      ? construirEscena(this.completa, { tablas: this.tablasVista, previsualizadas: this.previsualizadas, extras: this.extras, distribucion: this.distribucionVista, ocultarSugeridas: this.ocultarSugeridas, vistasBd: this.ocultarVistasBd ? [] : this.vistasBd })
      : null,
  );

  #relacionadas = $derived.by(() => (this.completa ? relacionadasPorTabla(this.completa, this.extras) : new Map<string, Set<string>>())); // eslint-disable-line svelte/prefer-svelte-reactivity -- valor derivado

  /** Tablas que se ven (sin las previsualizadas). */
  visibles = $derived.by<string[]>(() => this.tablasVista ?? (this.completa ? idsTablas(this.completa) : []));

  /** Con un ciclo, el recorrido vuelve a la tabla de origen (UI-DEC-009): se avisa en el inspector. */
  ciclo = $derived.by<string | null>(() => {
    const o = this.exploracion.origen;
    if (!this.exploracion.activa || !this.previa || !o) return null;
    const rel = this.#relacionadas;
    return this.previa.tablas.some((t) => t.nivel >= 2 && rel.get(t.id)?.has(o)) ? o : null;
  });

  enPrevisualizacion = $derived(this.exploracion.activa || this.previsualizadas.size > 0);

  decoraciones = $derived.by<Decoraciones>(() => {
    // eslint-disable-next-line svelte/prefer-svelte-reactivity -- valor derivado que se recrea entero
    const nodos = new Map<string, DecoracionNodo>();
    const vis = new Set(this.visibles); // eslint-disable-line svelte/prefer-svelte-reactivity -- valor puro
    for (const id of [...this.visibles, ...this.previsualizadas]) {
      const d: DecoracionNodo = {};
      const propia = this.niveles.porTabla[id];
      if (propia?.fijada) {
        d.nivel = propia.nivel;
        d.nivelFijado = true;
      } else if (this.niveles.global) d.nivel = this.niveles.global;
      const det = this.detalle.get(id);
      if (det) d.extra = det;
      if (this.previsualizadas.has(id) && !vis.has(id)) d.previsualizacion = true;
      else if (!this.ocultarIndicadores && this.tablasVista !== null) {
        const n = ausentes(id, vis, this.#relacionadas).length;
        if (n > 0) d.indicador = { texto: `+${n}`, nombre: this.textoIndicador(n), alActivar: () => this.consultar(id) };
      }
      nodos.set(id, d);
    }
    for (const v of this.vistasBd) nodos.set(v.id, { extra: this.textoVistaBd(v.materializada) });
    for (const id of this.#cadena) nodos.set(id, { ...nodos.get(id), resaltado: true });
    return { nodos };
  });

  /** Elementos del diagrama que contienen algún nodo de la cadena de linaje. */
  #cadena = $derived.by<string[]>(() => {
    const e = this.escenaVista;
    if (!this.linaje || !e) return [];
    const padres = new Map(e.elementos.map((x) => [x.id, x.padre])); // eslint-disable-line svelte/prefer-svelte-reactivity -- valor puro
    const tipos = new Map(e.elementos.map((x) => [x.id, x.tipo])); // eslint-disable-line svelte/prefer-svelte-reactivity -- valor puro
    const r = this.linaje.grafo.nodos.map((n) => (tipos.get(n.id) === "columna" ? padres.get(n.id) : n.id));
    return [...new Set(r.filter((x): x is string => x !== undefined && padres.has(x)))]; // eslint-disable-line svelte/prefer-svelte-reactivity -- valor puro
  });

  async verLinaje(objeto: string, sentido: SentidoLinaje, profundidad: number): Promise<void> {
    if (!this.ingenieria) return;
    this.errorLinaje = null;
    try {
      this.linaje = { objeto, grafo: await this.ingenieria.linaje(this.documentoId, objeto, sentido, profundidad) };
    } catch (e) {
      this.linaje = null;
      this.errorLinaje = { codigo: e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO" };
    }
  }

  cerrarLinaje(): void {
    this.linaje = null;
    this.errorLinaje = null;
  }

  /** Sin importación, sin 014 o con un fallo, el diagrama se ve sin vistas. */
  async #cargarVistasBd(): Promise<void> {
    if (!this.ingenieria) return;
    try {
      this.vistasBd = await this.ingenieria.vistasBase(this.documentoId);
    } catch {
      this.vistasBd = [];
    }
  }

  ausentesDe(tabla: string): string[] {
    return ausentes(tabla, new Set(this.visibles), this.#relacionadas); // eslint-disable-line svelte/prefer-svelte-reactivity -- valor puro
  }

  vistasQueContienen(tabla: string): VistaResumenDTO[] {
    return this.vistas.filter((v) => v.tablas.includes(tabla) && v.id !== this.vistaActiva);
  }

  // ---- carga ----

  async #intentar<T>(f: () => Promise<T>): Promise<T | undefined> {
    try {
      const r = await f();
      return r;
    } catch (e) {
      this.error = e instanceof FalloDominio ? (e.parametros ? { codigo: e.codigo, parametros: e.parametros } : { codigo: e.codigo }) : { codigo: "APP-ERROR-DESCONOCIDO" };
      return undefined;
    }
  }

  async cargar(escena: EscenaDTO, revision: number = escena.revision): Promise<void> {
    this.completa = escena;
    this.revision = revision;
    if (escena.estado !== "vigente") return; // el servicio exige la revisión vigente
    this.error = null;
    this.cerrarLinaje(); // la cadena era de la revisión anterior
    const [sug, log, det, vis] = await Promise.all([
      this.#intentar(() => this.puertos.sugerencias(this.documentoId, revision)),
      this.#intentar(() => this.puertos.logicas(this.documentoId, revision)),
      this.#intentar(() => this.puertos.detalle(this.documentoId, revision)),
      this.#intentar(() => this.puertos.vistas(this.documentoId, revision)),
      this.#cargarVistasBd(),
    ]);
    if (this.revision !== revision) return; // llegó otra escena mientras tanto
    if (sug) this.sugerencias = sug;
    if (log) this.logicas = log;
    if (det) this.detalle = new Map(det.map((t) => [t.id, t])); // eslint-disable-line svelte/prefer-svelte-reactivity -- se sustituye entero
    if (vis) this.vistas = vis;
  }

  async decidir(id: string, decision: "aceptar" | "rechazar" | "ocultar"): Promise<boolean> {
    this.error = null;
    const r = await this.#intentar(() => this.puertos.decidir(this.documentoId, id, decision));
    if (!r) return false;
    const [sug, log] = await Promise.all([
      this.#intentar(() => this.puertos.sugerencias(this.documentoId, this.revision)),
      this.#intentar(() => this.puertos.logicas(this.documentoId, this.revision)),
    ]);
    if (sug) this.sugerencias = sug;
    if (log) this.logicas = log;
    return true;
  }

  // ---- niveles de detalle (T010) ----

  fijarNivelGlobal(nivel: NivelDetalle | null): void {
    this.niveles = { ...this.niveles, global: nivel };
  }

  /** Fija (o suelta) el nivel de una tabla: la fijada no cambia con el zoom (RF-054). */
  fijarNivelTabla(tabla: string, nivel: NivelDetalle, fijada: boolean): void {
    this.niveles = { ...this.niveles, porTabla: { ...this.niveles.porTabla, [tabla]: { nivel, fijada } } };
  }

  // ---- exploración y previsualización (T011) ----

  #guardarAntes(): void {
    this.#antes ??= { tablas: this.tablasVista ? [...this.tablasVista] : null, vista: this.vistaActiva, distribucion: this.distribucionVista };
  }

  consultar(tabla: string): void {
    this.consulta = tabla;
    this.seleccion.fijar([tabla]);
  }

  /** Empieza una exploración desde una tabla. Con el modelo completo, la vista de trabajo pasa a ser solo esa tabla. */
  async explorar(origen: string): Promise<void> {
    this.#guardarAntes();
    if (this.tablasVista === null) this.tablasVista = [origen];
    this.exploracion = { ...EXPLORACION_INICIAL, activa: true, origen };
    await this.#previsualizar();
  }

  async ajustarExploracion(cambio: Partial<Omit<EstadoExploracion, "activa" | "origen">>): Promise<void> {
    if (!this.exploracion.activa) return;
    this.exploracion = { ...this.exploracion, ...cambio };
    await this.#previsualizar();
  }

  async #previsualizar(): Promise<void> {
    const token = ++this.#token;
    const x = this.exploracion;
    this.error = null;
    const r = await this.#intentar(() =>
      this.puertos.explorar(this.documentoId, this.revision, { origen: x.origen, profundidad: x.profundidad, direccion: x.direccion, tipos: [...x.tipos], esquemas: [...x.esquemas] }),
    );
    if (token !== this.#token) return; // una exploración más reciente manda
    if (!r) {
      this.previa = null;
      this.previsualizadas = new Set(); // eslint-disable-line svelte/prefer-svelte-reactivity -- se sustituye entero
      return;
    }
    this.previa = r;
    const en = new Set(this.tablasVista ?? []); // eslint-disable-line svelte/prefer-svelte-reactivity -- valor puro
    this.previsualizadas = new Set(r.tablas.map((t) => t.id).filter((id) => !en.has(id))); // eslint-disable-line svelte/prefer-svelte-reactivity -- se sustituye entero
  }

  /** Previsualiza una relacionada ausente sin tocar la vista (RF-055a). */
  previsualizarTabla(tabla: string, desde?: string): void {
    this.#guardarAntes();
    if (desde) this.exploracion = { ...this.exploracion, origen: this.exploracion.activa ? this.exploracion.origen : desde };
    this.previsualizadas = new Set([...this.previsualizadas, tabla]); // eslint-disable-line svelte/prefer-svelte-reactivity -- se sustituye entero
  }

  /** Retira una candidata de la previsualización. */
  descartarPrevia(tabla: string): void {
    const n = new Set(this.previsualizadas); // eslint-disable-line svelte/prefer-svelte-reactivity -- se sustituye entero
    n.delete(tabla);
    this.previsualizadas = n;
    if (n.size === 0 && !this.exploracion.activa) this.#antes = null;
  }

  /** Incorpora a la vista las candidatas, sin duplicar ninguna tabla. */
  async incorporar(): Promise<void> {
    if (this.previsualizadas.size === 0 || this.tablasVista === null) return;
    const origen = this.exploracion.origen || this.seleccion.ids[0] || "";
    const nuevas = [...this.previsualizadas].filter((t) => !this.tablasVista!.includes(t));
    this.tablasVista = unir(this.tablasVista, nuevas);
    if (origen && nuevas.length > 0) this.#ramas[origen] = unir(this.#ramas[origen] ?? [], nuevas);
    if (this.exploracion.activa) this.#ultima = { origen: this.exploracion.origen, profundidad: this.exploracion.profundidad, direccion: this.exploracion.direccion, tipos: [...this.exploracion.tipos], esquemas: [...this.exploracion.esquemas] };
    this.previsualizadas = new Set(); // eslint-disable-line svelte/prefer-svelte-reactivity -- se sustituye entero
    this.previa = null;
    this.exploracion = { ...EXPLORACION_INICIAL };
    this.#antes = null;
    this.#token++;
  }

  /** Cancela: la vista vuelve exactamente a como estaba antes de empezar (Escape). */
  cancelarExploracion(): void {
    this.#token++;
    if (this.#antes) {
      this.tablasVista = this.#antes.tablas;
      this.vistaActiva = this.#antes.vista;
      this.distribucionVista = this.#antes.distribucion;
    }
    this.#antes = null;
    this.previsualizadas = new Set(); // eslint-disable-line svelte/prefer-svelte-reactivity -- se sustituye entero
    this.previa = null;
    this.exploracion = { ...EXPLORACION_INICIAL };
  }

  /** Contrae una rama incorporada sin tocar el resto de la vista (RF-055b). */
  contraerRama(origen: string): void {
    const rama = this.#ramas[origen];
    if (!rama || !this.tablasVista) return;
    const otras = new Set(Object.entries(this.#ramas).filter(([k]) => k !== origen).flatMap(([, v]) => v)); // eslint-disable-line svelte/prefer-svelte-reactivity -- valor puro
    this.tablasVista = this.tablasVista.filter((t) => t === origen || !rama.includes(t) || otras.has(t));
    delete this.#ramas[origen];
  }

  ramaDe(origen: string): readonly string[] {
    return this.#ramas[origen] ?? [];
  }

  /** Pone una lista de tablas como vista de trabajo (la sustituye). */
  abrirVistaDeTablas(tablas: readonly string[]): void {
    this.cancelarExploracion();
    this.tablasVista = [...tablas];
    this.vistaActiva = null;
    this.diferencias = null;
    this.distribucionVista = {};
    this.#ramas = {};
  }

  // ---- vistas guardadas (T012) ----

  #parametrosPorOmision(): ExploracionParametros {
    if (this.exploracion.activa) return { origen: this.exploracion.origen, profundidad: this.exploracion.profundidad, direccion: this.exploracion.direccion, tipos: [...this.exploracion.tipos], esquemas: [...this.exploracion.esquemas] };
    if (this.#ultima) return this.#ultima;
    return { origen: this.visibles[0] ?? "", profundidad: 1, direccion: "ambas", tipos: ["fisica", "logica"], esquemas: [] };
  }

  async cargarVistas(): Promise<void> {
    const v = await this.#intentar(() => this.puertos.vistas(this.documentoId, this.revision));
    if (v) this.vistas = v;
  }

  /** Guarda la vista de trabajo como vista estática o dinámica. `distribucion` son las posiciones actuales. */
  async guardarVista(nombre: string, modalidad: "estatica" | "dinamica", distribucion: Record<string, { x: number; y: number }>): Promise<boolean> {
    const limpio = nombre.trim();
    if (limpio === "") {
      this.error = { codigo: "DBML-VISTA-NOMBRE-VACIO" };
      return false;
    }
    this.error = null;
    const porTabla: Record<string, { nivel: string; fijada: boolean; camposOcultos: string[] }> = {};
    for (const [id, p] of Object.entries(this.niveles.porTabla)) porTabla[id] = { nivel: p.nivel, fijada: p.fijada, camposOcultos: [] };
    const r = await this.#intentar(() =>
      this.puertos.guardarVista({
        documentoId: this.documentoId,
        revision: this.revision,
        nombre: limpio,
        modalidad,
        exploracion: this.#parametrosPorOmision(),
        tablas: [...this.visibles],
        distribucion,
        personalizaciones: porTabla,
      }),
    );
    if (!r) return false;
    // La vista guardada pasa a ser la de trabajo: termina la exploración sin deshacer nada.
    this.#token++;
    this.#antes = null;
    this.previsualizadas = new Set(); // eslint-disable-line svelte/prefer-svelte-reactivity -- se sustituye entero
    this.previa = null;
    if (this.exploracion.activa) this.#ultima = this.#parametrosPorOmision();
    this.exploracion = { ...EXPLORACION_INICIAL };
    this.tablasVista = [...this.visibles];
    this.vistaActiva = r.vistaId;
    await this.cargarVistas();
    return true;
  }

  /**
   * Una vista se renombró o se borró desde fuera de la barra (014 RF-061c). Si la
   * borrada es la abierta, lo que se ve queda como vista de trabajo sin guardar.
   */
  async vistaModificada(id: string, borrada: boolean): Promise<void> {
    if (borrada && this.vistaActiva === id) {
      this.vistaActiva = null;
      this.diferencias = null;
    }
    await this.cargarVistas();
  }

  #aplicarVista(v: VistaGuardadaDTO, id: string): void {
    this.cancelarExploracion();
    this.tablasVista = [...v.tablas];
    this.vistaActiva = id;
    this.distribucionVista = v.distribucion;
    const porTabla: ConfigNiveles["porTabla"] = {};
    for (const [t, p] of Object.entries(v.personalizaciones)) porTabla[t] = { nivel: p.nivel as NivelDetalle, fijada: p.fijada };
    this.niveles = { global: this.niveles.global, porTabla };
    this.#ultima = { origen: v.exploracion.origen, profundidad: v.exploracion.profundidad, direccion: v.exploracion.direccion, tipos: [...v.exploracion.tipos], esquemas: [...v.exploracion.esquemas] };
    this.#ramas = {};
  }

  async abrirVista(id: string): Promise<void> {
    this.error = null;
    const v = await this.#intentar(() => this.puertos.abrirVista(this.documentoId, this.revision, id));
    if (!v) return;
    this.#aplicarVista(v, id);
    this.diferencias = null;
    if (v.modalidad === "dinamica") {
      const d = await this.#intentar(() => this.puertos.diferencias(this.documentoId, this.revision, id));
      if (d && d.altas.length + d.bajas.length > 0) this.diferencias = d;
    }
  }

  async aceptarDiferencias(): Promise<void> {
    const id = this.vistaActiva;
    if (!id) return;
    const v = await this.#intentar(() => this.puertos.aceptarDiferencias(this.documentoId, this.revision, id));
    if (!v) return;
    this.#aplicarVista(v, id);
    this.diferencias = null;
    await this.cargarVistas();
  }

  /** «Ahora no»: la vista sigue como estaba y la marca queda en la lista. */
  descartarDiferencias(): void {
    this.diferencias = null;
  }

  volverAlModelo(): void {
    this.cancelarExploracion();
    this.tablasVista = null;
    this.vistaActiva = null;
    this.diferencias = null;
    this.distribucionVista = {};
    this.#ramas = {};
  }
}
