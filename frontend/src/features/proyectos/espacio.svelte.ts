// Estado del espacio de trabajo (002): proyectos abiertos, pestañas de
// documentos, guardado, cierre agrupado, conflictos y avisos. Go es el dueño
// de la fuente (R-006); aquí se guarda la copia de la vista y su revisión.
import { FalloDominio } from "../../shared/puertos";
import type { PuertosEspacio } from "../../shared/puertos-espacio";
import type { CopiaNube, CopiaOmitidos, FalloCopia,
  AccionConflicto,
  Cambio,
  DecisionCierre,
  DocumentoDTO,
  EstadoAlmacen,
  Incorporado,
  InventarioDTO,
  ProyectoDTO,
  RecienteDTO,
  RefDocumento,
  ResultadoCierreDTO,
  ResultadoGuardadoDTO,
  VistaSesion,
} from "../../shared/contratos-espacio";
import { vistaSesion } from "../../shared/contratos-espacio";

export interface DocumentoAbierto extends DocumentoDTO {
  /** Código del último fallo al guardar, hasta el siguiente intento. */
  error?: string | undefined;
}

const esAlta = (c: number) => c >= 0xd800 && c <= 0xdbff;
const esBaja = (c: number) => c >= 0xdc00 && c <= 0xdfff;

/** Reduce el paso de `antes` a `despues` a un solo reemplazo en unidades UTF-16, sin partir pares sustitutos. */
export function cambioMinimo(antes: string, despues: string): Cambio | null {
  if (antes === despues) return null;
  let i = 0;
  const max = Math.min(antes.length, despues.length);
  while (i < max && antes.charCodeAt(i) === despues.charCodeAt(i)) i++;
  if (i > 0 && esAlta(antes.charCodeAt(i - 1))) i--;
  let fa = antes.length;
  let fd = despues.length;
  while (fa > i && fd > i && antes.charCodeAt(fa - 1) === despues.charCodeAt(fd - 1)) {
    fa--;
    fd--;
  }
  if (fa < antes.length && esBaja(antes.charCodeAt(fa))) {
    fa++;
    fd++;
  }
  return { desde: i, hasta: fa, texto: despues.slice(i, fd) };
}

/** Aviso de RF-015a: el proyecto que se intenta abrir ya está abierto desde otra ruta. */
export interface DuplicadoPendiente {
  /** Ruta que se intentaba abrir. */
  ruta: string;
  paquete: boolean;
  nombre: string;
  /** Ruta con la que el proyecto ya está abierto. */
  abierto: string;
}

/** Carpeta sin manifiesto que se ofrece convertir (RF-020b). */
export interface ConversionCarpeta {
  ruta: string;
  inventario: InventarioDTO;
}

const EXTENSIONES: Record<string, string[]> = {
  dbml: [".dbml"],
  mermaid: [".mmd", ".mermaid"],
  plantuml: [".puml", ".plantuml"],
  diagrams: [".seq"],
  bpmn: [".bpmn"],
};

/** Ruta relativa que se propone al añadir un documento: su nombre con la extensión de su tipo. */
export function rutaPropuesta(d: { nombre: string; tipo: string }): string {
  const ext = EXTENSIONES[d.tipo] ?? [];
  return ext.some((x) => d.nombre.toLowerCase().endsWith(x)) ? d.nombre : d.nombre + (ext[0] ?? "");
}

function codigo(e: unknown): string {
  return e instanceof FalloDominio ? e.codigo : "APP-ERROR";
}

export function crearEspacio(p: PuertosEspacio) {
  const proyectos = $state<ProyectoDTO[]>([]);
  let documentos = $state<DocumentoAbierto[]>([]);
  let activo = $state<string | null>(null);
  let recientes = $state<RecienteDTO[]>([]);
  let almacen = $state<EstadoAlmacen>("normal");
  let historialProtegido = $state(false);
  let recuperacionPendiente = $state<string[]>([]);
  let fallosCopia = $state<FalloCopia[]>([]);
  let avisosNube = $state<CopiaNube[]>([]);
  let omitidosCopia = $state<CopiaOmitidos[]>([]);
  let avisoApertura = $state(0);
  let ultimoError = $state<string | null>(null);

  // Agrupación de deshacer: una palabra o un tramo sin pausa es un paso.
  let grupo = 0;
  let ultimaEdicion = 0;
  // Cola por documento: los cambios salen en orden sobre la revisión vigente.
  // Mapa no reactivo a propósito: solo ordena las peticiones.
  // eslint-disable-next-line svelte/prefer-svelte-reactivity
  const colas = new Map<string, Promise<void>>();
  // Vaciadores de las vistas con edición propia (editor de 004): envían a Go lo que aún no ha confirmado.
  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- registro no reactivo
  const vaciadores = new Map<string, () => Promise<void>>();
  async function vaciar(id: string): Promise<void> {
    await vaciadores.get(id)?.();
    await colas.get(id);
  }
  // Selección por documento para recuperarla al volver a su pestaña (PAR-024).
  // eslint-disable-next-line svelte/prefer-svelte-reactivity
  const selecciones = new Map<string, { desde: number; hasta: number }>();
  // Zoom y desplazamiento del lienzo por documento (RF-006).
  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- lo lee el motor al montar; no es estado de la vista
  const lienzos = new Map<string, { x: number; y: number; zoom: number }>();

  // Veces que se ha pedido mostrar un documento, aunque ya fuera el activo: la
  // ventana puede estar en una pantalla (Bienvenida, Preferencias…).
  let activaciones = $state(0);
  // Cuenta lo que la persona elige: la restauración del arranque no se lo arrebata.
  let elecciones = 0;

  const buscar = (id: string) => documentos.find((d) => d.id === id);

  function activar(id: string | null) {
    activo = id;
    activaciones++;
  }

  // Origen de cada pestaña para reabrirla en la próxima sesión (PAR-028).
  // eslint-disable-next-line svelte/prefer-svelte-reactivity
  const rutasProyecto = new Map<string, { ruta: string; paquete: boolean; copia?: boolean }>();
  let duplicado = $state<DuplicadoPendiente | null>(null);
  let conversion = $state<ConversionCarpeta | null>(null);
  // eslint-disable-next-line svelte/prefer-svelte-reactivity
  const rutasDocumento = new Map<string, string>();
  // Idioma del ejemplo con el que empezó cada «Sin título» (RF-020d).
  // eslint-disable-next-line svelte/prefer-svelte-reactivity
  const ejemplos = new Map<string, string>();
  let restaurando = false;
  let temporizadorSesion: ReturnType<typeof setTimeout> | undefined;
  // Cierre de la ventana (RF-007): la sesión se fija con las pestañas que
  // había y olvida las descartadas, para reabrir lo que se protegió.
  let pestanasAlCerrar: DocumentoAbierto[] | null = null;
  // eslint-disable-next-line svelte/prefer-svelte-reactivity
  const descartadas = new Set<string>();
  let cierreVentanaPedido = $state(0);

  function vistaDe(d: DocumentoAbierto): string | null {
    let ref: VistaSesion["ref"];
    if (d.proyectoId) {
      const pr = rutasProyecto.get(d.proyectoId);
      if (!pr) return null;
      ref = { proyecto: pr, proyectoId: d.proyectoId, documentoId: d.id };
    } else {
      const ruta = rutasDocumento.get(d.id);
      const ejemplo = d.estado === "limpio" ? ejemplos.get(d.id) : undefined;
      ref = ruta ? { rutaLocal: ruta } : { sinTitulo: true, nombre: d.nombre, tipo: d.tipo, ...(ejemplo ? { ejemplo } : {}) };
    }
    const s = selecciones.get(d.id);
    const l = lienzos.get(d.id);
    return JSON.stringify({ ref, ...(s ? { seleccion: [s.desde, s.hasta] } : {}), ...(l ? { lienzo: l } : {}), ...(d.estado !== "limpio" ? { borrador: true } : {}) });
  }

  function guardarSesion(docs: DocumentoAbierto[]) {
    const pestanas = docs.flatMap((d) => {
      const vista = vistaDe(d);
      return vista ? [{ documentoId: d.id, vista, ...(d.id === activo ? { activa: true } : {}) }] : [];
    });
    return p.sesion.guardar(pestanas).catch(() => {});
  }

  /** Guarda la sesión 500 ms después del último cambio de pestañas o selección. */
  function programarSesion() {
    if (restaurando || pestanasAlCerrar) return;
    clearTimeout(temporizadorSesion);
    temporizadorSesion = setTimeout(() => {
      temporizadorSesion = undefined;
      void guardarSesion(documentos);
    }, 500);
  }

  async function crearDocumento(tipo: string, ejemplo?: string): Promise<DocumentoDTO> {
    const dto = await (ejemplo ? p.documentos.nuevo(tipo, ejemplo) : p.documentos.nuevo(tipo));
    if (ejemplo) ejemplos.set(dto.id, ejemplo);
    return dto;
  }

  async function reabrir(vista: VistaSesion, documentoId: string): Promise<DocumentoDTO> {
    const r = vista.ref;
    if ("sinTitulo" in r) {
      try {
        return await p.sesion.recuperarBorrador(documentoId, r.nombre, r.tipo);
      } catch (e) {
        // Sin cambios no hay borrador: se vuelve a crear como estaba.
        if (vista.borrador || codigo(e) !== "DOC-NO-ENCONTRADO") throw e;
        return crearDocumento(r.tipo, r.ejemplo);
      }
    }
    if ("rutaLocal" in r) {
      const dto = await p.documentos.abrir({ rutaLocal: r.rutaLocal });
      rutasDocumento.set(dto.id, r.rutaLocal);
      return dto;
    }
    if (!proyectos.some((x) => x.id === r.proyectoId)) {
      const { ruta, paquete, copia } = r.proyecto;
      const abrir = paquete ? p.proyectos.abrirPaquete : p.proyectos.abrirCarpeta;
      const pr = await (copia ? abrir(ruta, true) : abrir(ruta));
      incorporarProyecto(pr);
      rutasProyecto.set(pr.id, { ruta, paquete, ...(copia ? { copia: true } : {}) });
    }
    return p.documentos.abrir({ proyectoId: r.proyectoId, documentoId: r.documentoId });
  }

  function actualizar(id: string, cambios: Partial<DocumentoAbierto>) {
    const d = buscar(id);
    if (d) Object.assign(d, cambios);
  }

  /** Con cambios del archivo sin guardar, el texto está en su borrador (CA-007). */
  async function conBorrador(dto: DocumentoDTO): Promise<DocumentoDTO> {
    if (dto.estado !== "limpio") return dto;
    try {
      return await p.sesion.recuperarBorrador(dto.id, dto.nombre, dto.tipo);
    } catch {
      return dto;
    }
  }

  function incorporar(dto: DocumentoDTO, mostrar = true) {
    const d = buscar(dto.id);
    if (d) {
      Object.assign(d, dto, { error: undefined });
    } else {
      documentos.push({ ...dto });
    }
    if (mostrar) {
      elecciones++;
      activar(dto.id);
    }
    programarSesion();
  }

  function incorporarProyecto(pr: ProyectoDTO) {
    const i = proyectos.findIndex((x) => x.id === pr.id);
    if (i >= 0) proyectos[i] = pr;
    else proyectos.push(pr);
  }

  async function intentar<T>(f: () => Promise<T>): Promise<T | undefined> {
    try {
      ultimoError = null;
      return await f();
    } catch (e) {
      ultimoError = codigo(e);
      return undefined;
    }
  }

  async function abrirProyecto(ruta: string, paquete: boolean, copia: boolean): Promise<ProyectoDTO | undefined> {
    const abrir = paquete ? p.proyectos.abrirPaquete : p.proyectos.abrirCarpeta;
    try {
      ultimoError = null;
      const pr = await (copia ? abrir(ruta, true) : abrir(ruta));
      incorporarProyecto(pr);
      rutasProyecto.set(pr.id, { ruta, paquete, ...(pr.copia ? { copia: true } : {}) });
      void cargarRecientes();
      return pr;
    } catch (e) {
      if (e instanceof FalloDominio && e.codigo === "PRY-DUPLICADO" && !copia) {
        duplicado = { ruta, paquete, nombre: e.parametros?.nombre ?? "", abierto: e.parametros?.ruta ?? "" };
        return undefined;
      }
      if (!paquete && e instanceof FalloDominio && e.codigo === "PRY-MANIFIESTO-ILEGIBLE" && e.parametros?.motivo === "sin-manifiesto" && (await ofrecerConversion(ruta))) return undefined;
      ultimoError ??= codigo(e);
      return undefined;
    }
  }

  /** RF-020b: true si la carpeta tiene diagramas o hay un tope que informar. */
  async function ofrecerConversion(ruta: string): Promise<boolean> {
    try {
      const inventario = await p.proyectos.explorar(ruta);
      if (inventario.documentos.length === 0) return false;
      conversion = { ruta, inventario };
      return true;
    } catch (e) {
      if (codigo(e) !== "PRY-TOPE-SUPERADO") return false;
      ultimoError = codigo(e);
      return true;
    }
  }

  /** Un proyecto que la persona acaba de crear entra en la sesión y en recientes. */
  function incorporarNuevo(pr: ProyectoDTO, ruta: string) {
    incorporarProyecto(pr);
    rutasProyecto.set(pr.id, { ruta, paquete: false });
    void cargarRecientes();
  }

  async function cargarRecientes() {
    recientes = (await intentar(() => p.proyectos.recientes())) ?? recientes;
  }

  async function refrescar(id: string) {
    const dto = await p.documentos.abrir({ documentoId: id });
    const d = buscar(id);
    // Una lectura más antigua que lo que ya sabe el editor no retrocede el documento (004).
    if (d && dto.revision >= d.revision) Object.assign(d, dto);
  }

  async function enviar(id: string, texto: string) {
    const d = buscar(id);
    if (!d || d.soloLectura) return;
    const c = cambioMinimo(d.texto, texto);
    if (!c) return;
    const ahora = Date.now();
    if (ahora - ultimaEdicion > 1000 || /\s/.test(c.texto) || c.texto === "") grupo++;
    ultimaEdicion = ahora;
    const base = d.revision;
    d.texto = texto;
    try {
      const r = await p.documentos.aplicarCambios({ documentoId: id, revisionBase: base, cambios: [c], grupo: `${id}:${grupo}`, origen: "codigo" });
      actualizar(id, { revision: r.revision, estado: d.estado === "limpio" ? "modificado" : d.estado });
    } catch (e) {
      // Otra vista cambió el documento: se toma el texto vigente de Go (T032).
      if (codigo(e) === "DOC-REVISION-OBSOLETA") await refrescar(id);
      else {
        ultimoError = codigo(e);
        await refrescar(id).catch(() => {});
      }
    }
  }

  return {
    /** 011 RF-034: un rechazo llega a quien llama, que lo muestra. */
    async etiquetar(proyectoId: string, documentoId: string, etiquetas: string[]): Promise<void> {
      incorporarProyecto(await p.proyectos.etiquetar(proyectoId, documentoId, etiquetas));
    },
    get proyectos() {
      return proyectos;
    },
    get documentos() {
      return documentos;
    },
    get activo() {
      return activo;
    },
    set activo(id: string | null) {
      elecciones++;
      activar(id);
      programarSesion();
    },
    get activaciones() {
      return activaciones;
    },
    /** La persona ha elegido una pantalla mientras, quizá, aún se restaura la sesión. */
    intervenir() {
      elecciones++;
    },
    get recientes() {
      return recientes;
    },
    /** RF-082: proyectos cuya última copia automática está incompleta. */
    get omitidosCopia() {
      return omitidosCopia;
    },
    get fallosCopia() {
      return fallosCopia;
    },
    /** RF-081: proyectos cuyas copias van a OneDrive y aún no se ha atendido el aviso. */
    get avisosNube() {
      return avisosNube;
    },
    async atenderAvisoNube(proyectoId: string) {
      avisosNube = avisosNube.filter((a) => a.proyectoId !== proyectoId);
      // Si no se pudo guardar, Go lo repite.
      await p.copias.atenderAvisoNube(proyectoId).catch(() => {});
    },
    get historialProtegido() {
      return historialProtegido;
    },
    get almacen() {
      return almacen;
    },
    get recuperacionPendiente() {
      return recuperacionPendiente;
    },
    get avisoApertura() {
      return avisoApertura;
    },
    get ultimoError() {
      return ultimoError;
    },
    /** Cuenta las peticiones de cerrar la ventana con cambios. */
    get cierreVentanaPedido() {
      return cierreVentanaPedido;
    },
    documento: buscar,
    /** El editor (004) confirma el texto y la revisión que Go aceptó; la fuente sigue siendo de Go. */
    adoptar(id: string, texto: string, revision: number, propio = false) {
      const d = buscar(id);
      if (!d || revision < d.revision) return;
      d.texto = texto;
      d.revision = revision;
      if (propio && d.estado === "limpio") {
        d.estado = "modificado";
        programarSesion();
      }
    },
    /** La vista registra cómo enviar a Go sus cambios pendientes; guardar, cerrar y salir lo esperan. */
    registrarVaciado(id: string, vaciado: () => Promise<void>): () => void {
      vaciadores.set(id, vaciado);
      return () => {
        if (vaciadores.get(id) === vaciado) vaciadores.delete(id);
      };
    },
    /** Vuelve a leer el documento de Go (tras una corrección, por ejemplo). */
    recargar: (id: string) => refrescar(id).catch(() => {}),
    proyecto: (id?: string) => proyectos.find((x) => x.id === id),

    /** Suscribe los eventos de Go; devuelve la función que los libera. */
    conectar(): () => void {
      const liberar = [
        p.eventos.alEstado((e) => {
          const d = buscar(e.documentoId);
          const antes = d?.estado;
          actualizar(e.documentoId, { estado: e.estado, soloLectura: e.soloLectura, motivo: e.motivo });
          // La sesión recuerda qué pestañas tienen cambios, por si se interrumpe (RF-007).
          if (d && antes !== e.estado) programarSesion();
        }),
        p.eventos.alRevision((e) => {
          const d = buscar(e.documentoId);
          if (d && e.revision > d.revision) void refrescar(e.documentoId).catch(() => {});
        }),
        p.eventos.alAlmacen((e) => (almacen = e.estado)),
        p.eventos.alLimiteHistorial((e) => (historialProtegido = e.soloProtegidos)),
        p.eventos.alFalloCopia((e) => {
          // Go lo repite mientras dura: solo cambia si cambia el aviso.
          if (fallosCopia.some((f) => f.proyectoId === e.proyectoId && f.codigo === e.codigo)) return;
          const resto = fallosCopia.filter((f) => f.proyectoId !== e.proyectoId);
          fallosCopia = e.codigo ? [...resto, e] : resto;
        }),
        p.eventos.alAvisoNube((e) => {
          if (e.activo && avisosNube.some((a) => a.proyectoId === e.proyectoId)) return;
          const resto = avisosNube.filter((a) => a.proyectoId !== e.proyectoId);
          avisosNube = e.activo ? [...resto, e] : resto;
        }),
        p.eventos.alOmitidosCopia((e) => {
          // Go lo repite mientras dura: solo cambia si cambian los archivos.
          const previo = omitidosCopia.find((a) => a.proyectoId === e.proyectoId);
          if (previo && JSON.stringify(previo.archivos) === JSON.stringify(e.archivos)) return;
          const resto = omitidosCopia.filter((a) => a.proyectoId !== e.proyectoId);
          omitidosCopia = e.archivos.length ? [...resto, e] : resto;
        }),
        p.eventos.alRecuperacion((e) => (recuperacionPendiente = e.proyectos)),
        p.eventos.alCerrarVentana(() => cierreVentanaPedido++),
        p.eventos.alAbrir((e) => {
          e.proyectos.forEach(incorporarProyecto);
          avisoApertura = e.fallidas;
          for (const id of e.documentos) void p.documentos.abrir({ documentoId: id }).then((dto) => incorporar(dto), () => {});
        }),
      ];
      return () => liberar.forEach((f) => f());
    },

    cargarRecientes,
    /** RF-007b: retira los proyectos abiertos; el que Go rechace sigue abierto. */
    async cerrarProyectos() {
      for (const { id } of [...proyectos]) {
        try {
          await p.proyectos.cerrar(id);
        } catch (e) {
          ultimoError = codigo(e);
          continue;
        }
        proyectos.splice(proyectos.findIndex((x) => x.id === id), 1);
        rutasProyecto.delete(id);
        fallosCopia = fallosCopia.filter((x) => x.proyectoId !== id);
        avisosNube = avisosNube.filter((x) => x.proyectoId !== id);
        omitidosCopia = omitidosCopia.filter((x) => x.proyectoId !== id);
      }
    },
    async quitarReciente(clave: string) {
      await intentar(() => p.proyectos.quitarReciente(clave));
      recientes = recientes.filter((r) => r.clave !== clave);
    },
    async abrirCarpeta(ruta: string, copia = false) {
      return abrirProyecto(ruta, false, copia);
    },
    async abrirPaquete(ruta: string, copia = false) {
      return abrirProyecto(ruta, true, copia);
    },
    /** Aviso de proyecto duplicado pendiente de decidir (RF-015a). */
    get duplicado() {
      return duplicado;
    },
    /** «Cancelar»: no se abre nada más. */
    cancelarDuplicado() {
      duplicado = null;
    },
    /** «Abrir en solo lectura»: repite la apertura confirmando la copia aislada. */
    async abrirEnSoloLectura() {
      const d = duplicado;
      if (!d) return undefined;
      duplicado = null;
      return abrirProyecto(d.ruta, d.paquete, true);
    },
    /** Carpeta pendiente de decidir si se convierte en proyecto (RF-020b). */
    get conversion() {
      return conversion;
    },
    cancelarConversion() {
      conversion = null;
    },
    /** Los rechazos se propagan para que los muestre el diálogo. */
    async convertirCarpeta(nombre: string, concesion: { lectura: boolean; escritura: boolean }) {
      const c = conversion;
      if (!c) return;
      const pr = await p.proyectos.crearDesdeCarpeta(c.ruta, nombre, c.inventario.documentos.map((d) => d.ruta), concesion);
      conversion = null;
      incorporarNuevo(pr, c.ruta);
    },
    /** RF-020a. */
    async crearProyecto(ruta: string, nombre: string): Promise<ProyectoDTO> {
      const pr = await p.proyectos.crear(ruta, nombre);
      incorporarNuevo(pr, ruta);
      return pr;
    },
    /**
     * RF-020c: copia documentos sueltos en el proyecto. Go cierra los sueltos;
     * cada pestaña pasa a ser la del documento del proyecto, en su sitio.
     */
    async anadirAProyecto(proyectoId: string, pedidos: Incorporado[]) {
      await Promise.all(pedidos.map((x) => vaciar(x.documentoId)));
      const r = await p.proyectos.incorporar(proyectoId, pedidos);
      incorporarProyecto(r.proyecto);
      let mostrar: string | null = null;
      for (const { anterior, documento } of r.documentos) {
        const i = documentos.findIndex((d) => d.id === anterior);
        if (i >= 0) documentos[i] = { ...documento };
        else documentos.push({ ...documento });
        rutasDocumento.delete(anterior);
        const s = selecciones.get(anterior);
        if (s) selecciones.set(documento.id, s);
        const l = lienzos.get(anterior);
        if (l) lienzos.set(documento.id, l);
        if (mostrar === null || activo === anterior) mostrar = documento.id;
      }
      if (mostrar !== null) {
        elecciones++;
        activar(mostrar);
      }
      programarSesion();
      void cargarRecientes();
    },
    async abrirReciente(r: RecienteDTO) {
      if (r.tipo === "documento") return this.abrirDocumento({ rutaLocal: r.ruta });
      return /\.diagramas$/i.test(r.ruta) ? this.abrirPaquete(r.ruta) : this.abrirCarpeta(r.ruta);
    },
    async abrirDocumento(ref: RefDocumento) {
      // Si mientras se abre la persona elige otra cosa, el documento llega sin quitársela.
      const turno = ++elecciones;
      const dto = await intentar(() => p.documentos.abrir(ref));
      if (dto && ref.rutaLocal && !dto.proyectoId) {
        rutasDocumento.set(dto.id, ref.rutaLocal);
        void this.cargarRecientes();
      }
      if (dto) incorporar(dto, turno === elecciones);
      return dto;
    },
    /**
     * Convierte carpeta ↔ paquete (RF-096). Go rechaza la conversión con
     * cambios sin guardar y cierra los documentos; aquí se reabren en la
     * forma nueva para que no sigan apuntando a la anterior.
     */
    async convertir(proyectoId: string, destino: string, incluirDefiniciones = false) {
      const abiertos = documentos.filter((d) => d.proyectoId === proyectoId).map((d) => d.id);
      await Promise.all(abiertos.map(vaciar));
      const pr = await p.proyectos.convertir(proyectoId, destino, incluirDefiniciones);
      incorporarProyecto(pr);
      rutasProyecto.set(pr.id, { ruta: destino, paquete: pr.paquete });
      for (const id of abiertos) {
        try {
          const dto = await p.documentos.abrir({ proyectoId, documentoId: id });
          const d = buscar(id);
          if (d) Object.assign(d, dto, { error: undefined });
        } catch {
          documentos = documentos.filter((d) => d.id !== id);
          if (activo === id) activo = documentos.at(-1)?.id ?? null;
        }
      }
      programarSesion();
      void cargarRecientes();
    },
    /** Espera a que el editor envíe a Go sus cambios pendientes de un documento. */
    vaciar,
    /** Incorpora un documento que Go ya abrió (por ejemplo, el resultado de una conversión) y lo activa. */
    incorporarDocumento(dto: DocumentoDTO) {
      incorporar(dto);
    },
    /** `ejemplo`: idioma del ejemplo con el que empieza (RF-020d); sin él, en blanco. */
    async nuevo(tipo: string, ejemplo?: string) {
      const dto = await intentar(() => crearDocumento(tipo, ejemplo));
      if (dto) incorporar(dto);
      return dto;
    },
    /** Envía el texto nuevo de la vista como un cambio mínimo, en orden. */
    escribir(id: string, texto: string): Promise<void> {
      const previa = colas.get(id) ?? Promise.resolve();
      const siguiente = previa.then(() => enviar(id, texto));
      colas.set(id, siguiente);
      return siguiente;
    },
    async deshacer(id: string, rehacer = false) {
      const r = await intentar(() => (rehacer ? p.documentos.rehacer(id) : p.documentos.deshacer(id)));
      if (r) await refrescar(id);
    },
    /** Tras DOC-CARACTER-NO-ADMITIDO: declara UTF-8 y vuelve a guardar. */
    async pasarAUTF8(id: string): Promise<ResultadoGuardadoDTO | undefined> {
      await vaciar(id);
      if (!(await intentar(() => p.documentos.pasarAUTF8(id)))) return undefined;
      await refrescar(id);
      return this.guardar(id);
    },
    async guardar(id: string): Promise<ResultadoGuardadoDTO | undefined> {
      await vaciar(id);
      actualizar(id, { error: undefined });
      try {
        const r = await p.documentos.guardar(id);
        actualizar(id, { revision: r.revision, estado: r.estado || "limpio", error: undefined });
        return r;
      } catch (e) {
        const c = codigo(e);
        // RF-020: sin ruta no es un fallo; la ventana pide la ubicación.
        if (c === "DOC-RUTA-NO-VALIDA") return { documentoId: id, revision: buscar(id)?.revision ?? 0, estado: "", codigo: c };
        actualizar(id, { error: c });
        return undefined;
      }
    },
    async guardarComo(id: string, destino: string) {
      await vaciar(id);
      const r = await intentar(() => p.documentos.guardarComo(id, destino));
      if (r && !buscar(id)?.proyectoId) rutasDocumento.set(id, destino);
      if (r) {
        await refrescar(id);
        actualizar(id, { error: undefined });
      }
      programarSesion();
      return r;
    },
    guardarTodo() {
      return this.guardarAlcance("todo");
    },
    /** RF-019: el proyecto seleccionado. */
    guardarProyecto(proyectoId: string) {
      return this.guardarAlcance("proyecto", proyectoId);
    },
    /** RF-019: los documentos de esta ventana; la ventana solo la conoce la interfaz. */
    guardarVentana() {
      return this.guardarAlcance("ventana", undefined, documentos.map((d) => d.id));
    },
    async guardarAlcance(alcance: "todo" | "proyecto" | "ventana", id?: string, ids?: string[]) {
      await Promise.all([...vaciadores.keys()].map(vaciar));
      await Promise.all([...colas.values()]);
      const res = (await intentar(() => p.documentos.guardarAlcance(alcance, id, ids))) ?? [];
      for (const r of res) actualizar(r.documentoId, { ...(r.estado ? { estado: r.estado } : {}), error: r.codigo });
      return res;
    },
    async resolverConflicto(id: string, accion: AccionConflicto, destino?: string) {
      const dto = await intentar(() => p.documentos.resolverConflicto(id, accion, destino));
      if (dto) incorporar(dto);
      return dto;
    },
/** Reabre las pestañas de la sesión anterior; las que fallan cuentan en el aviso de apertura. */
    async restaurarSesion(opciones: { inicio?: "restaurar" | "bienvenida" } = {}) {
      // En Bienvenida solo se reabre lo que tiene cambios sin proteger de otro modo (CA-006).
      const enBienvenida = opciones.inicio === "bienvenida";
      const antes = elecciones;
      const sinElegir = () => elecciones === antes;
      const pestanas = await p.sesion.cargar().catch(() => []);
      let fallidas = 0;
      let activa: string | null = null;
      restaurando = true;
      try {
        for (const x of pestanas) {
          let vista: VistaSesion;
          try {
            vista = vistaSesion.parse(JSON.parse(x.vista));
          } catch {
            fallidas++;
            continue;
          }
          if (enBienvenida && !vista.borrador) continue;
          try {
            let dto = await reabrir(vista, x.documentoId);
            if (vista.borrador && !("sinTitulo" in vista.ref)) dto = await conBorrador(dto);
            if (vista.seleccion) selecciones.set(dto.id, { desde: vista.seleccion[0], hasta: vista.seleccion[1] });
            if (vista.lienzo) lienzos.set(dto.id, vista.lienzo);
            incorporar(dto, false);
            if (!enBienvenida && sinElegir()) activar(dto.id);
            if (x.activa && !enBienvenida) activa = dto.id;
          } catch {
            fallidas++;
          }
        }
      } finally {
        restaurando = false;
      }
      if (activa && sinElegir()) activar(activa);
      if (fallidas) avisoApertura = fallidas;
    },
    recordarSeleccion(id: string, desde: number, hasta: number) {
      selecciones.set(id, { desde, hasta });
      programarSesion();
    },
    seleccion(id: string) {
      return selecciones.get(id);
    },
    vistaLienzo(id: string) {
      return lienzos.get(id);
    },
    recordarLienzo(id: string, v: { x: number; y: number; zoom: number }) {
      if (![v.x, v.y, v.zoom].every(Number.isFinite) || v.zoom <= 0) return;
      lienzos.set(id, { x: v.x, y: v.y, zoom: v.zoom });
      // Mover la vista no aplaza un guardado ya pendiente, que la leerá al disparar:
      // si no, el encuadre y los desplazamientos retrasan la sesión sin límite.
      if (temporizadorSesion === undefined) programarSesion();
    },
    conCambios(ids: string[]) {
      return documentos.filter((d) => ids.includes(d.id) && d.estado !== "limpio");
    },
    /** Fija la sesión con las pestañas actuales mientras dura el cierre de la ventana. */
    iniciarCierreVentana() {
      clearTimeout(temporizadorSesion);
      temporizadorSesion = undefined;
      pestanasAlCerrar = [...documentos];
      descartadas.clear();
    },
    cancelarCierreVentana() {
      pestanasAlCerrar = null;
      programarSesion();
    },
    /** Guarda la sesión sin lo descartado y autoriza cerrar la ventana. */
    async salir() {
      await Promise.all([...vaciadores.keys()].map(vaciar));
      const docs = (pestanasAlCerrar ?? documentos).filter((d) => !descartadas.has(d.id));
      await guardarSesion(docs);
      await p.sesion.permitirCierre().catch(() => {});
    },
    /**
     * Cierre silencioso (RF-007): mantiene todo como borradores y autoriza
     * salir. Devuelve false, sin cerrar la ventana, si no hay protección
     * (RF-008) o algo no se pudo cerrar: entonces toca preguntar.
     */
    async cerrarEnSilencio(): Promise<boolean> {
      if (almacen === "degradado") return false;
      this.iniciarCierreVentana();
      const ids = documentos.map((d) => d.id);
      await this.cerrar(ids, "mantener-borradores");
      if (documentos.some((d) => ids.includes(d.id))) {
        this.cancelarCierreVentana();
        return false;
      }
      await this.salir();
      return true;
    },
    async cerrar(ids: string[], decision: DecisionCierre): Promise<ResultadoCierreDTO> {
      await Promise.all(ids.map(vaciar));
      if (pestanasAlCerrar && decision === "descartar") for (const d of this.conCambios(ids)) descartadas.add(d.id);
      const r = (await intentar(() => p.documentos.cerrar(ids, decision))) ?? { cerrados: [], abiertos: [] };
      documentos = documentos.filter((d) => !r.cerrados.includes(d.id));
      for (const x of r.abiertos) actualizar(x.documentoId, { error: x.codigo });
      if (activo && !documentos.some((d) => d.id === activo)) activo = documentos.at(-1)?.id ?? null;
      programarSesion();
      return r;
    },
    /** Nombre de la pestaña; con homónimos añade el proyecto (CA-015). */
    etiqueta(d: DocumentoAbierto): string {
      const homonimo = documentos.some((x) => x.id !== d.id && x.nombre === d.nombre);
      const pr = proyectos.find((x) => x.id === d.proyectoId);
      return homonimo && pr ? `${d.nombre} — ${pr.nombre}` : d.nombre;
    },
    async conceder(proyectoId: string, recurso: string, lectura: boolean, escritura: boolean) {
      const a = await intentar(() => p.proyectos.concederAcceso(proyectoId, recurso, lectura, escritura));
      if (a) {
        const pr = proyectos.find((x) => x.id === proyectoId);
        if (pr) pr.ajeno = a.ajeno;
        await Promise.all(documentos.filter((d) => d.proyectoId === proyectoId).map((d) => refrescar(d.id).catch(() => {})));
      }
      return a;
    },
    async relocalizar(documentoId: string, ruta: string) {
      const dto = await intentar(() => p.proyectos.relocalizar(documentoId, ruta));
      if (dto) incorporar(dto);
      return dto;
    },
    async comprobarRecuperacion() {
      const ps = (await intentar(() => p.recuperacion.pendientes())) ?? [];
      recuperacionPendiente = ps.map((x) => x.proyectoId).filter((x, i, a) => a.indexOf(x) === i);
      return ps;
    },
  };
}

export type Espacio = ReturnType<typeof crearEspacio>;
