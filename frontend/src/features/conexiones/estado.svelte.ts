// Estado de las conexiones (013 T020): biblioteca, categorías, entorno activo,
// estado de la última lectura por clase de fallo (RF-123) y avisos de
// credenciales que faltan (RF-CRED-06). No guarda credenciales.
import type { Autorizacion, Categoria, Conexion, EstadoEvento, Lectura } from "../../shared/contratos-conexiones";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosConexiones } from "../../shared/puertos-conexiones";

/** Reintento pendiente de un fallo transitorio (RF-CRED-03). */
export interface Reintento {
  intento: number;
  intentos: number;
  proximo: string;
}

export type EstadoLectura =
  | { tipo: "sin-comprobar" }
  | { tipo: "correcta" }
  | { tipo: "fallo"; clase: string; reintento?: Reintento }
  | { tipo: "sin-credenciales" };

/** Clases de RF-123 con texto propio; el resto cae en «desconocido». */
export const CLASES_FALLO = ["conectividad", "tiempo-de-espera", "credenciales-rechazadas", "cuenta-bloqueada", "tls", "controlador", "version-no-admitida", "permisos", "desconocido"] as const;

/** Las claves de iconos de 013 («codigo», «alerta»…) se resuelven a iconos del sistema de diseño. */
export function iconoDeCategoria(icono: string | undefined): "keyboard" | "scale" | "clock" | "triangle-alert" | "info" {
  switch (icono) {
    case "codigo":
      return "keyboard";
    case "matraz":
      return "scale";
    case "reloj":
      return "clock";
    case "alerta":
      return "triangle-alert";
    default:
      return "info";
  }
}

/** Un color de categoría solo se aplica si es un hexadecimal válido; nunca va solo. */
export function colorSeguro(color: string | undefined): string | undefined {
  return color && /^#[0-9a-fA-F]{6}$/.test(color) ? color : undefined;
}

export function codigoDe(e: unknown): string {
  return e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
}

export class EstadoConexiones {
  conexiones = $state<Conexion[]>([]);
  categorias = $state<Categoria[]>([]);
  /** Conexión activa: la que muestra la barra de estado (RF-CONEX-02). */
  activaId = $state<string | null>(null);
  lecturas = $state<Record<string, EstadoLectura>>({});
  /** Autorización de producción por conexión, solo con un proyecto abierto (UI-DEC-017). */
  autorizaciones = $state<Record<string, Autorizacion>>({});
  /** Conexiones con una lectura de catálogo en curso (RF-CRED-05). */
  enCurso = $state<Record<string, boolean>>({});
  error = $state<string | null>(null);
  cargado = $state(false);
  #proyectoId = "";
  #liberar: (() => void)[] = [];

  constructor(readonly puertos: PuertosConexiones) {}

  get proyectoId(): string {
    return this.#proyectoId;
  }

  categoria(id: string): Categoria | undefined {
    return this.categorias.find((c) => c.id === id);
  }

  conexion(id: string | null): Conexion | undefined {
    return id ? this.conexiones.find((c) => c.id === id) : undefined;
  }

  get activa(): Conexion | undefined {
    return this.conexion(this.activaId);
  }

  get categoriaActiva(): Categoria | undefined {
    const a = this.activa;
    return a ? this.categoria(a.categoriaId) : undefined;
  }

  esProduccion(c: Conexion): boolean {
    return this.categoria(c.categoriaId)?.clase === "produccion";
  }

  async cargar(proyectoId: string): Promise<void> {
    this.#proyectoId = proyectoId;
    try {
      const [cs, cats] = await Promise.all([this.puertos.listar("", proyectoId), this.puertos.categorias()]);
      this.conexiones = cs;
      this.categorias = cats;
      if (this.activaId && !cs.some((c) => c.id === this.activaId)) this.activaId = null;
      this.error = null;
      await this.cargarAutorizaciones();
      await this.refrescar();
    } catch (e) {
      this.error = codigoDe(e);
    } finally {
      this.cargado = true;
    }
  }

  /** Lee la autorización de las conexiones de producción; sin proyecto no aplica. */
  async cargarAutorizaciones(): Promise<void> {
    const r: Record<string, Autorizacion> = {};
    if (this.#proyectoId) {
      await Promise.all(
        this.conexiones
          .filter((c) => c.id && this.esProduccion(c))
          .map(async (c) => {
            try {
              r[c.id!] = await this.puertos.autorizacion(this.#proyectoId, c.id!);
            } catch {
              /* sin lectura: la fila no muestra estado de autorización */
            }
          }),
      );
    }
    this.autorizaciones = r;
  }

  /** Aplica lo que Go sabe de cada conexión, también tras reabrir (suspensión). */
  async refrescar(): Promise<void> {
    const es = await this.puertos.estados(this.#proyectoId);
    for (const c of this.conexiones) {
      const id = c.id ?? "";
      const e = es.find((x) => x.conexionId === id);
      if (e) this.anotarEstado(e);
      else {
        delete this.enCurso[id];
        const l = this.lecturas[id];
        if (l?.tipo === "fallo" && l.reintento) this.lecturas[id] = { tipo: "fallo", clase: l.clase };
      }
    }
  }

  anotarEstado(e: EstadoEvento): void {
    if (e.enCurso) this.enCurso[e.conexionId] = true;
    else delete this.enCurso[e.conexionId];
    if (e.resultado === "exito") this.lecturas[e.conexionId] = { tipo: "correcta" };
    else if (e.resultado === "fallo") {
      const reintento = e.proximo && e.intento && e.intentos ? { reintento: { intento: e.intento, intentos: e.intentos, proximo: e.proximo } } : {};
      this.lecturas[e.conexionId] = { tipo: "fallo", clase: e.claseFallo ?? "desconocido", ...reintento };
    }
  }

  activar(id: string | null): void {
    this.activaId = id;
  }

  conectar(): () => void {
    this.#liberar.push(
      this.puertos.alEstado((e) => this.anotarEstado(e)),
      // Sin diálogo y sin mover el foco: solo se anota el estado (RF-CRED-06).
      this.puertos.alAviso((e) => {
        if (e.codigo === "CON-SIN-CREDENCIALES") this.lecturas[e.conexionId] = { tipo: "sin-credenciales" };
      }),
    );
    return () => {
      for (const l of this.#liberar.splice(0)) l();
    };
  }

  lectura(id: string): EstadoLectura {
    return this.lecturas[id] ?? { tipo: "sin-comprobar" };
  }

  /** Resultado de una prueba manual: refleja el mismo estado por clase que las lecturas. */
  anotarPrueba(id: string, error: unknown | null): void {
    if (error === null) {
      this.lecturas[id] = { tipo: "correcta" };
      return;
    }
    const cod = codigoDe(error);
    if (cod === "CON-CREDENCIALES-SUSPENDIDAS") this.lecturas[id] = { tipo: "fallo", clase: "credenciales-rechazadas" };
    else if (cod === "CON-PEDIR-CREDENCIALES" || cod === "CON-DESTINO-CAMBIADO") this.lecturas[id] = { tipo: "sin-credenciales" };
    else if (cod.startsWith("CON-")) this.lecturas[id] = { tipo: "fallo", clase: cod.slice(4).toLowerCase() };
  }

  /** Se dieron credenciales: el aviso de «faltan credenciales» deja de aplicar. */
  anotarCredenciales(id: string): void {
    if (this.lecturas[id]?.tipo === "sin-credenciales" || this.lecturas[id]?.tipo === "fallo") this.lecturas[id] = { tipo: "sin-comprobar" };
  }

  async actividad(id: string): Promise<Lectura[]> {
    return this.puertos.actividad(id);
  }
}
