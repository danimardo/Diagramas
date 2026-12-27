// Dobles programables de 004 para la interfaz aislada y las pruebas de
// componente (TESTING.md): un «Go» en memoria con la regla de revisión de
// AplicarCambios (revisión base exacta o DOC-REVISION-OBSOLETA), deshacer por
// grupo y respuestas que se pueden retener, más búsqueda, reglas y correcciones
// configurables. Solo existen en la entrada de pruebas.
import type { Cambio, DocumentoDTO, EstadoEvento, RevisionDTO, RevisionEvento, SolicitudCambios } from "../shared/contratos-espacio";
import type { ConsultaBusquedaDTO, Correccion, ReglaCalidad, ResultadoBusqueda } from "../shared/contratos-editor";
import { FalloDominio } from "../shared/puertos";
import type { PuertosEditor } from "../shared/puertos-editor";
import type { PuertosEspacio } from "../shared/puertos-espacio";

export interface PeticionAplicar {
  revisionBase: number;
  cambios: Cambio[];
  grupo: string;
}

export interface DoblesEditor {
  espacio: PuertosEspacio;
  editor: PuertosEditor;
  /** Estado del «Go» simulado. */
  servidor: {
    texto: string;
    revision: number;
    peticiones: PeticionAplicar[];
    /** Texto que había en cada guardado. */
    guardados: string[];
    /** Mientras es true, las respuestas de AplicarCambios quedan retenidas. */
    retener: boolean;
    /** Libera las respuestas retenidas, en orden. */
    liberar(): void;
    /** Otra vista edita el documento: cambia el texto y avisa. */
    externo(desde: number, hasta: number, texto: string): void;
    /** La próxima petición falla con este código. */
    fallar(codigo: string | null): void;
  };
  correcciones: { propuestas: Correccion[]; aplicadas: string[][]; fallo: string | null };
  busqueda: { consultas: ConsultaBusquedaDTO[]; resultado: ResultadoBusqueda; retener: boolean; canceladas: string[]; liberar(): void };
  reglas: { lista: ReglaCalidad[]; activadas: [string, boolean][] };
  /** Avisos que el editor pidió a la interfaz. */
  documento(): DocumentoDTO;
}

const noUsado = () => Promise.reject(new Error("puerto no usado por esta prueba"));

export function crearDoblesEditor(documentoId: string, texto: string, tipo = "dbml", soloLectura = false): DoblesEditor {
  let oyenteRevision: ((e: RevisionEvento) => void) | null = null;
  let oyenteEstado: ((e: EstadoEvento) => void) | null = null;
  let retenidas: (() => void)[] = [];
  let fallo: string | null = null;
  const pasos: string[] = []; // textos anteriores, para deshacer
  const gruposDePaso: string[] = [];
  const rehacerPila: string[] = [];

  const s: DoblesEditor["servidor"] = {
    texto,
    revision: 0,
    peticiones: [],
    guardados: [],
    retener: false,
    liberar() {
      const r = retenidas;
      retenidas = [];
      for (const f of r) f();
    },
    externo(desde, hasta, nuevo) {
      s.texto = s.texto.slice(0, desde) + nuevo + s.texto.slice(hasta);
      s.revision++;
      oyenteRevision?.({ documentoId, revision: s.revision, origen: "codigo" });
    },
    fallar(c) {
      fallo = c;
    },
  };

  const dto = (): DocumentoDTO => ({ id: documentoId, nombre: `doc.${tipo}`, tipo, revision: s.revision, texto: s.texto, estado: "modificado", soloLectura });

  const aplicarCambios = async (c: SolicitudCambios): Promise<RevisionDTO> => {
    s.peticiones.push({ revisionBase: c.revisionBase, cambios: c.cambios, grupo: c.grupo });
    if (s.retener) await new Promise<void>((r) => retenidas.push(r));
    if (fallo) {
      const f = fallo;
      fallo = null;
      throw new FalloDominio({ codigo: f });
    }
    if (c.revisionBase !== s.revision) throw new FalloDominio({ codigo: "DOC-REVISION-OBSOLETA" });
    let t = s.texto;
    for (const x of c.cambios) t = t.slice(0, x.desde) + x.texto + t.slice(x.hasta);
    if (gruposDePaso.at(-1) !== c.grupo) {
      pasos.push(s.texto);
      gruposDePaso.push(c.grupo);
    }
    rehacerPila.length = 0;
    s.texto = t;
    s.revision++;
    oyenteRevision?.({ documentoId, revision: s.revision, origen: c.origen });
    return { revision: s.revision };
  };

  const mover = async (rehacer: boolean): Promise<RevisionDTO> => {
    const previo = rehacer ? rehacerPila.pop() : pasos.pop();
    if (previo === undefined) return { revision: s.revision };
    if (rehacer) pasos.push(s.texto);
    else rehacerPila.push(s.texto);
    gruposDePaso.pop();
    s.texto = previo;
    s.revision++;
    oyenteRevision?.({ documentoId, revision: s.revision, origen: "codigo" });
    return { revision: s.revision };
  };

  const espacio = {
    documentos: {
      abrir: async () => dto(),
      nuevo: noUsado,
      aplicarCambios,
      deshacer: () => mover(false),
      pasarAUTF8: async () => ({ revision: 0 }),
      rehacer: () => mover(true),
      guardar: async (id: string) => {
        s.guardados.push(s.texto);
        return { documentoId: id, revision: s.revision, estado: "limpio" as const };
      },
      guardarComo: noUsado,
      guardarAlcance: async () => [],
      resolverConflicto: noUsado,
      cerrar: async (ids: string[]) => ({ cerrados: ids, abiertos: [] }),
    },
    proyectos: { abrirCarpeta: noUsado, abrirPaquete: noUsado, convertir: noUsado, recientes: async () => [], quitarReciente: async () => {}, cerrar: noUsado, acceso: noUsado, concederAcceso: noUsado, relocalizar: noUsado, etiquetar: noUsado, crear: noUsado, explorar: noUsado, crearDesdeCarpeta: noUsado, incorporar: noUsado },
    historial: { puntos: async () => [], crearPunto: noUsado, previsualizar: noUsado, restaurar: noUsado },
    recuperacion: { pendientes: async () => [], resolver: async () => {} },
    copias: { crear: noUsado, listar: async () => [], verificar: async () => {}, restaurar: noUsado },
    sesion: { guardar: async () => {}, cargar: async () => [], recuperarBorrador: noUsado, permitirCierre: async () => {} },
    eventos: {
      alRevision: (cb: (e: RevisionEvento) => void) => {
        oyenteRevision = cb;
        return () => {
          oyenteRevision = null;
        };
      },
      alEstado: (cb: (e: EstadoEvento) => void) => {
        oyenteEstado = cb;
        return () => {
          oyenteEstado = null;
        };
      },
      alAlmacen: () => () => {},
      alLimiteHistorial: () => () => {},
      alFalloCopia: () => () => {},
      alAvisoNube: () => () => {},
      alOmitidosCopia: () => () => {},
      alRecuperacion: () => () => {},
      alAbrir: () => () => {},
      alCerrarVentana: () => () => {},
    },
    dialogos: { elegirArchivo: async () => null, elegirCarpeta: async () => null, elegirDestino: async () => null },
  } as unknown as PuertosEspacio;
  void oyenteEstado;

  // ---- 004 ----
  let nBusqueda = 0;
  let retenidasBusqueda: (() => void)[] = [];
  const correcciones: DoblesEditor["correcciones"] = { propuestas: [], aplicadas: [], fallo: null };
  const busqueda: DoblesEditor["busqueda"] = {
    consultas: [],
    resultado: { operacionId: "", terminada: true, estado: "completo", grupos: [] },
    retener: false,
    canceladas: [],
    liberar() {
      const r = retenidasBusqueda;
      retenidasBusqueda = [];
      for (const f of r) f();
    },
  };
  const reglas: DoblesEditor["reglas"] = { lista: [], activadas: [] };

  const editor: PuertosEditor = {
    busqueda: {
      buscar: async (c) => {
        busqueda.consultas.push(c);
        nBusqueda++;
        return { operacionId: `bus-${nBusqueda}` };
      },
      resultado: async (op) => {
        if (busqueda.retener) await new Promise<void>((r) => retenidasBusqueda.push(r));
        return { ...busqueda.resultado, operacionId: op };
      },
      cancelar: async (op) => {
        busqueda.canceladas.push(op);
      },
      alProgreso: () => () => {},
    },
    reglas: {
      listar: async () => reglas.lista,
      activar: async (lenguaje, codigo, activa) => {
        reglas.activadas.push([codigo, activa]);
        const r = reglas.lista.find((x) => x.codigo === codigo) ?? { lenguaje, codigo, gravedadPorDefecto: "advertencia" as const, desactivable: true, activa };
        return { ...r, activa };
      },
    },
    correcciones: {
      proponer: async (_id, revision, codigos) => {
        if (correcciones.fallo) throw new FalloDominio({ codigo: correcciones.fallo });
        if (revision !== s.revision) throw new FalloDominio({ codigo: "DOC-REVISION-OBSOLETA" });
        return correcciones.propuestas.filter((c) => !codigos?.length || codigos.includes(c.diagnosticoCodigo)).map((c) => ({ ...c, revisionBase: revision }));
      },
      aplicar: async (_id, revision, ids) => {
        if (correcciones.fallo) throw new FalloDominio({ codigo: correcciones.fallo });
        if (revision !== s.revision) throw new FalloDominio({ codigo: "DOC-REVISION-OBSOLETA" });
        correcciones.aplicadas.push(ids);
        const elegidas = correcciones.propuestas.filter((c) => ids.includes(c.id));
        const cambios = elegidas.flatMap((c) => c.diferencias).sort((a, b) => b.desde - a.desde);
        let t = s.texto;
        for (const d of cambios) t = t.slice(0, d.desde) + d.despues + t.slice(d.hasta);
        pasos.push(s.texto);
        gruposDePaso.push(`correccion:${s.revision}`);
        s.texto = t;
        s.revision++;
        oyenteRevision?.({ documentoId, revision: s.revision, origen: "codigo" });
        return { revision: s.revision };
      },
    },
  };

  return { espacio, editor, servidor: s, correcciones, busqueda, reglas, documento: dto };
}
