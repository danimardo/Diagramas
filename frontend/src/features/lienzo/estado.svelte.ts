// 005 · Estado del lienzo de un documento: complemento visual (posiciones,
// tamaño, fijados y estilos), estilos resueltos, selección y reorganización.
// Es la única pieza que habla con los puertos de 005; los motores solo reciben
// lo que `PropsMotor` define.
import { SvelteMap } from "svelte/reactivity";
import type { ComplementoDTO, EstilosDTO, GuardarEstilosDTO, ResultadoDistribucionDTO, SolicitudDistribucionDTO, ValorResueltoDTO } from "../../shared/contratos-lienzo";
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { PuertosLienzo } from "../../shared/puertos-lienzo";
import { FalloDominio } from "../../shared/puertos";
import { limitesDe, type Caja, type Movimiento, type Redimension } from "./geometria";
import type { EscritorGeometria, GeometriaElemento } from "./geometria-fuente";
import type { EstiloElemento } from "./motor";
import { estiloDe } from "./estilo";
import { Seleccion } from "./seleccion.svelte";

/** Más elementos que esto no se resuelven uno a uno: se dibujan con el tema (D-003-1). */
export const MAX_RESOLVER = 200;

/** Geometría pedida de un elemento: solo lo que cambia. */
type Ajuste = { id: string; x?: number; y?: number; ancho?: number; alto?: number };

type Cambios = Parameters<PuertosLienzo["aplicar"]>[0]["cambios"];

/** Un paso del lienzo: solo del complemento, o escrito en la fuente (y quizá también en el complemento). */
type Paso = "complemento" | { operacionId: string; operacion: "mover" | "redimensionar"; geometrias: GeometriaElemento[]; complemento: boolean };

export type EstadoReorganizacion = "inactiva" | "calculando" | "aplicada" | "fallida" | "cancelada";

export class EstadoLienzo {
  readonly seleccion = new Seleccion();
  complemento = $state<ComplementoDTO | null>(null);
  /** La primera lectura del complemento terminó, bien o mal: antes no se sabe dónde va cada elemento. */
  leido = $state(false);
  estilos = new SvelteMap<string, EstiloElemento>();
  reorganizacion = $state<EstadoReorganizacion>("inactiva");
  /** Código del último error de dominio, para mostrarlo traducido. */
  error = $state<{ codigo: string; parametros?: Record<string, string> } | null>(null);
  /** Nº de reorganizaciones aplicadas; la interfaz lo usa para la confirmación transitoria. */
  aplicadas = $state(0);
  #tokenResolver = 0;
  /** Las operaciones se encadenan: cada una necesita la revisión visual que dejó la anterior. */
  #cola: Promise<unknown> = Promise.resolve();
  #operacion: string | null = null;
  /** Posiciones y tamaños pedidos que Go aún no ha contestado: ninguna recarga debe pisarlas. */
  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- contabilidad interna; no se lee desde la interfaz
  #porConfirmar = new Set<Ajuste[]>();
  /** Cambios que Go ya ha contestado y lecturas del complemento pedidas y aplicadas: descartan respuestas atrasadas. */
  #contestados = 0;
  #lecturas = 0;
  #leida = 0;
  /** Última escena cargada, para resolver sus estilos al sincronizar. */
  #escena: EscenaDTO | null = null;
  /** 010 T023 · Con él, mover y redimensionar escriben en la fuente si esta lo admite (BPMN DI). */
  escritor: EscritorGeometria | undefined;
  /** Orden de los gestos de la sesión, para deshacer el último esté donde esté. */
  #hechos: Paso[] = [];
  #deshechos: Paso[] = [];

  constructor(
    private readonly puertos: PuertosLienzo,
    readonly documentoId: string,
  ) {}

  get revisionVisual(): number {
    return this.complemento?.revisionVisual ?? 0;
  }

  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- valor derivado inmutable: se recrea entero, no se muta
  fijados = $derived(new Set((this.complemento?.elementos ?? []).filter((e) => e.fijado).map((e) => e.id)));

  /** Con `mantenerError`, recargar tras una operación no borra el error que ella dejó. */
  async cargar(escena: EscenaDTO | null, mantenerError = false): Promise<void> {
    this.#escena = escena;
    await this.#leer(mantenerError);
    await this.resolverTodo(escena);
  }

  /**
   * Las escenas nuevas recargan fuera de la cola: una respuesta pedida antes de
   * que Go contestase un cambio, o adelantada por otra posterior, se descarta.
   */
  async #leer(mantenerError: boolean): Promise<void> {
    const previo = this.error;
    const contestados = this.#contestados;
    const turno = ++this.#lecturas;
    const lectura = this.puertos.obtener(this.documentoId);
    await lectura.catch(() => {});
    if (contestados !== this.#contestados || turno < this.#leida) return;
    this.#leida = turno;
    await this.#intentar(async () => {
      this.complemento = await lectura;
      for (const movs of this.#porConfirmar) this.#adelantar(movs);
    });
    this.leido = true;
    if (mantenerError && previo) this.error = previo;
  }

  /** Otra ventana cambió el complemento: se recarga tras lo que haya en cola, salvo que ya se tenga. */
  sincronizar(revision: number): Promise<void> {
    return this.#encolar(async () => {
      if (this.complemento && this.revisionVisual !== revision) await this.cargar(this.#escena, true);
    });
  }

  /** Posición y tamaño efectivos: el complemento manda sobre la escena. */
  cajas(escena: EscenaDTO): Map<string, Caja> {
    /* eslint-disable svelte/prefer-svelte-reactivity -- resultado puro recalculado en cada lectura, no se muta después */
    const porId = new Map((this.complemento?.elementos ?? []).map((e) => [e.id, e]));
    const m = new Map<string, Caja>();
    for (const e of escena.elementos) {
      const v = porId.get(e.id);
      m.set(e.id, {
        id: e.id,
        x: v?.x ?? e.geometria.x,
        y: v?.y ?? e.geometria.y,
        ancho: v?.ancho ?? e.geometria.ancho,
        alto: v?.alto ?? e.geometria.alto,
      });
    }
    /* eslint-enable svelte/prefer-svelte-reactivity */
    return m;
  }

  async resolverTodo(escena: EscenaDTO | null): Promise<void> {
    if (!escena) return;
    const token = ++this.#tokenResolver;
    const ids = escena.elementos.slice(0, MAX_RESOLVER).map((e) => e.id);
    const res = await Promise.all(ids.map((id) => this.puertos.resolver(this.documentoId, id).then((v) => [id, estiloDe(v)] as const, () => null)));
    if (token !== this.#tokenResolver) return;
    this.estilos.clear();
    for (const r of res) if (r) this.estilos.set(r[0], r[1]);
  }

  async valoresDe(elementoId: string): Promise<ValorResueltoDTO[]> {
    return this.puertos.resolver(this.documentoId, elementoId);
  }

  estilosEditables(): Promise<EstilosDTO> {
    return this.puertos.estilos(this.documentoId);
  }

  /** Sustituye el conjunto de estilos y reglas y vuelve a resolver el lienzo. */
  guardarEstilos(e: Omit<GuardarEstilosDTO, "documentoId">, escena: EscenaDTO | null): Promise<boolean> {
    return this.#operar(escena, () => this.puertos.guardarEstilos({ documentoId: this.documentoId, ...e }));
  }

  async #intentar(f: () => Promise<void>): Promise<boolean> {
    try {
      await f();
      this.error = null;
      return true;
    } catch (e) {
      if (e instanceof FalloDominio) this.error = e.parametros ? { codigo: e.codigo, parametros: e.parametros } : { codigo: e.codigo };
      else this.error = { codigo: "APP-ERROR-DESCONOCIDO" };
      return false;
    }
  }

  #encolar<T>(f: () => Promise<T>): Promise<T> {
    const r = this.#cola.then(f, f);
    this.#cola = r.catch(() => {});
    return r;
  }

  /** Aplica cambios al complemento y recarga el estado derivado. */
  async aplicar(cambios: Cambios, grupo: string, escena: EscenaDTO | null): Promise<boolean> {
    if (cambios.length === 0) return true;
    const ok = await this.#aplicar(cambios, grupo, escena);
    if (ok) this.#anotar("complemento");
    return ok;
  }

  #anotar(p: Paso): void {
    this.#hechos.push(p);
    this.#deshechos = [];
  }

  #aplicar(cambios: Cambios, grupo: string, escena: EscenaDTO | null): Promise<boolean> {
    const movs = cambios.flatMap((c): Ajuste[] => {
      if (c.tipo === "posicion") return [{ id: c.elementoId!, x: c.x!, y: c.y! }];
      return c.tipo === "tamano" ? [{ id: c.elementoId!, ancho: c.ancho!, alto: c.alto! }] : [];
    });
    this.#porConfirmar.add(movs);
    return this.#encolar(async () => {
      const ok = await this.#intentar(async () => {
        await this.puertos.aplicar({ documentoId: this.documentoId, revisionVisualBase: this.revisionVisual, cambios, grupo });
      });
      this.#porConfirmar.delete(movs); // confirmado o rechazado: desde aquí manda lo que diga Go
      this.#contestados++;
      await this.cargar(escena, !ok); // si falla (p. ej. revisión obsoleta) también se resincroniza
      return ok;
    });
  }

  /** Muestra ya las posiciones y tamaños nuevos; Go los confirma (o los corrige) al recargar. */
  #adelantar(movs: Ajuste[]): void {
    if (!this.complemento) return;
    // eslint-disable-next-line svelte/prefer-svelte-reactivity -- índice local de un solo uso
    const porId = new Map<string, Ajuste>();
    for (const m of movs) porId.set(m.id, { ...porId.get(m.id), ...m });
    const elementos = this.complemento.elementos.map((e) => {
      const m = porId.get(e.id);
      if (!m) return e;
      porId.delete(e.id);
      return { ...e, ...m };
    });
    for (const m of porId.values()) elementos.push({ ...m, fijado: false, ajustes: {} });
    this.complemento = { ...this.complemento, elementos };
  }

  mover(movs: Movimiento[], escena: EscenaDTO | null): Promise<boolean> {
    if (this.escritor && escena) {
      const cajas = this.cajas(escena);
      return this.#enFuente("mover", movs.map((m) => ({ elementoId: m.id, x: m.x, y: m.y, ancho: cajas.get(m.id)?.ancho ?? 0, alto: cajas.get(m.id)?.alto ?? 0 })), escena);
    }
    return this.#moverEnComplemento(movs, escena);
  }

  #moverEnComplemento(movs: Movimiento[], escena: EscenaDTO | null): Promise<boolean> {
    this.#adelantar(movs);
    return this.aplicar(
      movs.map((m) => ({ tipo: "posicion" as const, elementoId: m.id, x: m.x, y: m.y })),
      "mover",
      escena,
    );
  }

  /**
   * 010 RF-116 · El tamaño se guarda en el complemento, como las posiciones, y
   * en el mismo grupo de deshacer que la posición si esta también cambia.
   */
  redimensionar(rs: Redimension[], escena: EscenaDTO | null): Promise<boolean> {
    if (this.escritor && escena) {
      return this.#enFuente("redimensionar", rs.map((r) => ({ elementoId: r.id, x: r.x, y: r.y, ancho: r.ancho, alto: r.alto })), escena);
    }
    return this.#redimensionarEnComplemento(rs, escena);
  }

  /**
   * 010 T023 · Escribe en la fuente lo que tiene forma; el resto va al
   * complemento, que además deja de tapar lo escrito. Cancelar repinta.
   */
  async #enFuente(operacion: "mover" | "redimensionar", geometrias: GeometriaElemento[], escena: EscenaDTO, rehecho = false): Promise<boolean> {
    const r = await this.escritor!.escribir(operacion, escena.revision, geometrias);
    if (r.tipo === "complemento") {
      return operacion === "mover"
        ? this.#moverEnComplemento(geometrias.map((g) => ({ id: g.elementoId, x: g.x, y: g.y })), escena)
        : this.#redimensionarEnComplemento(geometrias.map((g) => ({ id: g.elementoId, x: g.x, y: g.y, ancho: g.ancho, alto: g.alto })), escena);
    }
    if (r.tipo !== "aplicado") {
      // El motor ya dibujó el gesto: se repone lo que había.
      if (this.complemento) this.complemento = { ...this.complemento };
      if (r.tipo === "fallo") this.error = { codigo: r.codigo };
      return false;
    }
    /* eslint-disable svelte/prefer-svelte-reactivity -- índices locales de un solo uso */
    const sinForma = new Set(r.sinForma);
    const guardado = new Set((this.complemento?.elementos ?? []).filter((e) => e.x !== undefined || e.ancho !== undefined).map((e) => e.id));
    /* eslint-enable svelte/prefer-svelte-reactivity */
    const cambios: Cambios = geometrias.flatMap((g): Cambios => {
      if (!sinForma.has(g.elementoId)) return guardado.has(g.elementoId) ? [{ tipo: "quitar-geometria", elementoId: g.elementoId }] : [];
      const posicion = { tipo: "posicion" as const, elementoId: g.elementoId, x: g.x, y: g.y };
      return operacion === "mover" ? [posicion] : [posicion, { tipo: "tamano", elementoId: g.elementoId, ancho: g.ancho, alto: g.alto }];
    });
    const complemento = cambios.length > 0 && (await this.#aplicar(cambios, operacion, escena));
    const paso: Paso = { operacionId: r.operacionId, operacion, geometrias, complemento };
    if (rehecho) this.#hechos.push(paso);
    else this.#anotar(paso);
    return true;
  }

  #redimensionarEnComplemento(rs: Redimension[], escena: EscenaDTO | null): Promise<boolean> {
    const cajas = escena ? this.cajas(escena) : undefined;
    const cambios = rs.flatMap((r) => {
      const c = cajas?.get(r.id);
      const tamano = { tipo: "tamano" as const, elementoId: r.id, ancho: r.ancho, alto: r.alto };
      return c && c.x === r.x && c.y === r.y ? [tamano] : [{ tipo: "posicion" as const, elementoId: r.id, x: r.x, y: r.y }, tamano];
    });
    this.#adelantar(cambios.map(({ elementoId, tipo: _, ...g }) => ({ id: elementoId, ...g })));
    return this.aplicar(cambios, "redimensionar", escena);
  }

  fijar(ids: readonly string[], fijado: boolean, escena: EscenaDTO | null): Promise<boolean> {
    return this.aplicar(
      ids.map((id) => ({ tipo: "fijado" as const, elementoId: id, fijado })),
      fijado ? "fijar" : "soltar",
      escena,
    );
  }

  quitarAjuste(elementoId: string, propiedad: string, escena: EscenaDTO | null): Promise<boolean> {
    return this.#operar(escena, () => this.puertos.quitarAjuste(this.documentoId, elementoId, propiedad));
  }

  async deshacer(escena: EscenaDTO | null): Promise<boolean> {
    const paso = this.#hechos.pop();
    let ok: boolean;
    if (paso && paso !== "complemento") {
      ok = Boolean(await this.escritor?.deshacer(paso.operacionId));
      if (ok && paso.complemento) ok = await this.#operar(escena, () => this.puertos.deshacer(this.documentoId));
    } else ok = await this.#operar(escena, () => this.puertos.deshacer(this.documentoId));
    if (paso) (ok ? this.#deshechos : this.#hechos).push(paso);
    return ok;
  }

  async rehacer(escena: EscenaDTO | null): Promise<boolean> {
    const paso = this.#deshechos.pop();
    if (paso && paso !== "complemento") {
      // La fuente no tiene «rehacer» desde el lienzo: se vuelve a escribir lo mismo.
      return escena && this.escritor ? this.#enFuente(paso.operacion, paso.geometrias, escena, true) : false;
    }
    const ok = await this.#operar(escena, () => this.puertos.rehacer(this.documentoId));
    if (paso) (ok ? this.#hechos : this.#deshechos).push(paso);
    return ok;
  }

  #operar(escena: EscenaDTO | null, f: () => Promise<unknown>): Promise<boolean> {
    return this.#encolar(async () => {
      const ok = await this.#intentar(async () => {
        await f();
      });
      this.#contestados++;
      await this.cargar(escena, !ok);
      return ok;
    });
  }

  /** Reorganiza: calcula en Go y aplica al momento (UI-DEC-011 B). */
  reorganizar(s: Pick<SolicitudDistribucionDTO, "modo" | "alcance">, revision: number, escena: EscenaDTO | null): Promise<boolean> {
    return this.#encolar(() => this.#reorganizar(s, revision, escena));
  }

  async #reorganizar(
    s: Pick<SolicitudDistribucionDTO, "modo" | "alcance">,
    revision: number,
    escena: EscenaDTO | null,
  ): Promise<boolean> {
    this.reorganizacion = "calculando";
    let resultado: ResultadoDistribucionDTO | null = null;
    const ok = await this.#intentar(async () => {
      const sel = this.seleccion.ids;
      const { operacionId } = await this.puertos.distribuir({
        documentoId: this.documentoId,
        revision,
        modo: s.modo,
        alcance: s.alcance,
        ...(s.alcance === "seleccion" ? { seleccion: [...sel] } : {}),
        fijados: [...this.fijados],
      });
      this.#operacion = operacionId;
      for (let i = 0; i < 600; i++) {
        resultado = await this.puertos.resultadoDistribucion(operacionId);
        if (resultado.terminada) break;
        await new Promise((r) => setTimeout(r, 100));
      }
      if (!resultado?.terminada || resultado.estado !== "terminada") {
        throw new FalloDominio({ codigo: resultado?.codigo ?? "REN-MOTOR-FALLO" });
      }
      await this.puertos.aplicarDistribucion(operacionId);
    });
    this.#operacion = null;
    this.#contestados++;
    this.reorganizacion = ok ? "aplicada" : "fallida";
    if (ok) {
      this.aplicadas++;
      this.#anotar("complemento");
    }
    await this.cargar(escena, !ok);
    return ok;
  }

  async cancelarReorganizacion(): Promise<void> {
    const op = this.#operacion;
    if (op) await this.puertos.cancelarDistribucion(op).catch(() => {});
    this.reorganizacion = "cancelada";
  }

  /** Límites de lo que se ve, para encuadrar. */
  limites(escena: EscenaDTO) {
    return limitesDe([...this.cajas(escena).values()]);
  }
}
