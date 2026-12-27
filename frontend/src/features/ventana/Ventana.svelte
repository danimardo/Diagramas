<script lang="ts">
  // Ventana base (T038): regiones del contrato visual (docs/ui/arquitectura-visual.md),
  // estado vacío UI-EST-002, banda de avisos e indicador de depuración (LOG-002).
  import { onDestroy, onMount, tick, untrack } from "svelte";
  import { Alert, Button, Dialog, Icon, type NombreIcono, Tooltip } from "../../design-system";
  import { usarGestorFoco } from "../../shared/focus";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { EstadoVentana } from "../../shared/estado.svelte";
  import Preferencias from "../preferencias/Preferencias.svelte";
  import DefinicionesConservadas from "../ingenieria-inversa/DefinicionesConservadas.svelte";
  import type { DocumentoDTO, DocumentoProyectoDTO, ProyectoDTO, RecienteDTO, TipoDocumento } from "../../shared/contratos-espacio";
  import ArchivosOmitidos from "../proyectos/ArchivosOmitidos.svelte";
  import Acceso from "../proyectos/Acceso.svelte";
  import Inicio from "../proyectos/Inicio.svelte";
  import DialogoRuta from "../proyectos/DialogoRuta.svelte";
  import AvisoDuplicado from "../proyectos/AvisoDuplicado.svelte";
  import Explorador from "../proyectos/Explorador.svelte";
  import { EstadoVistasExplorador } from "../proyectos/vistas-explorador.svelte";
  import type { GestionVistas } from "../proyectos/gestion-vistas";
  import NuevoDocumento from "../proyectos/NuevoDocumento.svelte";
  import NuevoProyecto from "../proyectos/NuevoProyecto.svelte";
  import ConvertirCarpeta from "../proyectos/ConvertirCarpeta.svelte";
  import AnadirAProyecto from "../proyectos/AnadirAProyecto.svelte";
  import Propiedades from "../proyectos/Propiedades.svelte";
  import Editor from "../editor/Editor.svelte";
  import Buscar from "../buscar/Buscar.svelte";
  import { elementoEnRango } from "../buscar/elementoEnRango";
  import { Busqueda } from "../buscar/estadoBusqueda.svelte";
  import { EstadoReglas } from "../editor/reglas.svelte";
  import { usarPuertosEditor } from "../../shared/puertos-editor";
  import type { Coincidencia, GrupoBusqueda } from "../../shared/contratos-editor";
  import type { DocumentoAbierto, Espacio } from "../proyectos/espacio.svelte";
  import BandaConflicto from "../guardado/BandaConflicto.svelte";
  import Cierre from "../guardado/Cierre.svelte";
  import { marcaDe } from "../guardado/marca";
  import Recuperacion from "../recuperacion/Recuperacion.svelte";
  import Lienzo from "../escena/Lienzo.svelte";
  import LienzoVisual from "../lienzo/LienzoVisual.svelte";
  import { ControlesLienzo } from "../lienzo/controles.svelte";
  import { GestorLienzo } from "../lienzo/gestor.svelte";
  import { destinosConversionDeTipo, textoErrorConversion } from "../conversion/textos";
  import Inspector from "../inspector/Inspector.svelte";
  import Estructura from "../estructura/Estructura.svelte";
  import AreaDividida from "../paneles/AreaDividida.svelte";
  import Cinta from "../cinta/Cinta.svelte";
  import type { EnlaceLienzo } from "../paneles/enlace.svelte";
  import { ANCHO_MINIMO, Disposicion, leerElegida, leerGuardadas } from "../paneles/disposicion.svelte";
  import { usarPuertosLienzo } from "../../shared/puertos-lienzo";
  import { usarPuertosModelo } from "../../shared/puertos-modelo";
  import { usarPuertosEdicion } from "../../shared/puertos-edicion";
  import { usarPuertosConversion } from "../../shared/puertos-conversion";
  import { EstadoConversion } from "../conversion/conversion.svelte";
  import RevisionConversion from "../conversion/RevisionConversion.svelte";
  import { EstadoEdicion } from "../edicion/edicion.svelte";
  import InspectorEdicion from "../edicion/InspectorEdicion.svelte";
  import DialogoDiferencias from "../edicion/DialogoDiferencias.svelte";
  import { EstadoHistorial } from "../historial/historial.svelte";
  import PanelHistorial from "../historial/PanelHistorial.svelte";
  import { GestorDbml } from "../dbml/gestor.svelte";
  import LienzoDbml from "../dbml/LienzoDbml.svelte";
  import InspectorDbml from "../dbml/InspectorDbml.svelte";
  import InspectorBpmn from "../bpmn/InspectorBpmn.svelte";
  import EtiquetaFamilia from "../mermaid/EtiquetaFamilia.svelte";
  import { registrarBpmn } from "../bpmn/registro";
  import PanelEscena from "../escena/PanelEscena.svelte";
  import type { EstadoEscena } from "../escena/escena.svelte";
  import type { SolicitudEscenaDTO } from "../../shared/contratos-escena";
  import type { PuertosMenu } from "../../shared/puertos-menu";
  import { accionesHabilitadas, conectarMenu, ejecutarAccionMenu, esCampoDeTexto, type MenuConectado } from "./menu";
  import AcercaDe from "./AcercaDe.svelte";
  import type { PuertosDistribucion } from "../../shared/puertos-distribucion";
  import Diagnostico from "../acerca/Diagnostico.svelte";
  import BandaPolitica from "../politica/BandaPolitica.svelte";
  import AvisosActualizacion from "../actualizacion/AvisosActualizacion.svelte";
  import IndicadorActualizacion from "../actualizacion/IndicadorActualizacion.svelte";
  import { EstadoDistribucion } from "../actualizacion/distribucion.svelte";
  import type { PuertosIntercambio } from "../../shared/puertos-intercambio";
  import Exportar from "../exportacion/Exportar.svelte";
  import IndicadorRendimiento from "../rendimiento/Indicador.svelte";
  import type { GestorRendimiento } from "../rendimiento/rendimiento.svelte";
  import Publicar from "../exportacion/Publicar.svelte";
  import PaletaOrdenes from "./PaletaOrdenes.svelte";
  import Revision from "../importacion/Revision.svelte";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";
  import type { PuertosConexiones } from "../../shared/puertos-conexiones";
  import type { PuertosMigraciones } from "../../shared/puertos-migraciones";
  import PantallaMigracion from "../migraciones/PantallaMigracion.svelte";
  import type { PuertosIngenieria } from "../../shared/puertos-ingenieria";
  import PanelConexiones from "../conexiones/PanelConexiones.svelte";
  import IndicadorEntorno from "../conexiones/IndicadorEntorno.svelte";
  import AvisoProduccion from "../conexiones/AvisoProduccion.svelte";
  import { GuardaProduccion } from "../conexiones/guarda.svelte";
  import { EstadoConexiones } from "../conexiones/estado.svelte";
  import CentroAvisos from "../avisos/CentroAvisos.svelte";
  import Comparacion from "../ingenieria-inversa/Comparacion.svelte";
  import { IndicadorAvisos } from "../ingenieria-inversa/indicador.svelte";

  interface Props {
    estado: EstadoVentana;
    espacio: Espacio;
    escena: EstadoEscena;
    /** Barra de menú nativa (001 T053); ausente sin menú nativo. */
    puertosMenu?: PuertosMenu | undefined;
    /** 016 · Acerca de, diagnóstico, política y actualizaciones; ausente en el arnés aislado. */
    puertosDistribucion?: PuertosDistribucion | undefined;
    /** 011 · Exportar, publicar e importar; ausente en el arnés aislado. */
    puertosIntercambio?: PuertosIntercambio | undefined;
    /** 017 · Modo de rendimiento por documento; ausente en el arnés aislado. */
    rendimiento?: GestorRendimiento | undefined;
    /** 005 · El lienzo en otra ventana; ausente en el arnés aislado. */
    enlace?: EnlaceLienzo | undefined;
    alCambiarRendimiento?: ((activo: boolean) => void) | undefined;
    /** 013 · Conexiones, credenciales y autorización de producción; ausente en el arnés aislado. */
    puertosConexiones?: PuertosConexiones | undefined;
    /** 015 · Comparación y migraciones; ausente en el arnés aislado. */
    puertosMigraciones?: PuertosMigraciones | undefined;
    /** 014 · Importación, comparación, programación y avisos; ausente en el arnés aislado. */
    puertosIngenieria?: PuertosIngenieria | undefined;
  }

  let { estado, espacio, escena, puertosMenu, puertosDistribucion, puertosIntercambio, rendimiento, enlace, alCambiarRendimiento, puertosConexiones, puertosIngenieria, puertosMigraciones }: Props = $props();

  // 013 y 014: los puertos no cambian durante la vida de la ventana.
  const conexiones = (() => (puertosConexiones ? new EstadoConexiones(puertosConexiones) : null))();
  const indicadorAvisos = (() => (puertosIngenieria ? new IndicadorAvisos(puertosIngenieria) : null))();
  onMount(() => indicadorAvisos?.conectar());

  // 016 · Estado de la política y del actualizador (los puertos no cambian).
  const distribucion = (() => (puertosDistribucion ? new EstadoDistribucion(puertosDistribucion) : null))();
  onMount(() => distribucion?.conectar());
  let pedirDiagnostico = $state(false);
  const hayAvisos016 = $derived(
    Boolean(distribucion && (distribucion.restringido || (distribucion.politica?.avisos.length ?? 0) > 0 || distribucion.actualizacion?.estado === "fallo")),
  );

  // Pestañas de la ventana: documentos y pantallas (Inicio, Recuperación,
  // Propiedades, Preferencias). La clave «doc:<id>» enlaza con el espacio.
  type Pantalla = "bienvenida" | "recuperacion" | "preferencias" | "conversion" | "migracion" | "publicacion" | `propiedades:${string}`;
  let pantallas = $state<Pantalla[]>(["bienvenida"]);
  let pestanaActiva = $state<string>("bienvenida");
  const claveDoc = (id: string) => `doc:${id}`;
  // 016 · Por debajo de la mínima los documentos se ven en solo lectura, con su
  // motivo (RF-130). Es solo presentación: Go rechaza la edición y sigue
  // permitiendo guardar lo ya editado (RF-ACL-073).
  // Derivado aparte: cada trabajo emite politica:estado y el documento activo
  // solo debe cambiar cuando cambia el modo.
  const restringido = $derived(Boolean(distribucion?.restringido));
  const conPolitica = (d: DocumentoAbierto): DocumentoAbierto => (restringido && !d.soloLectura ? { ...d, soloLectura: true, motivo: "politica" } : d);
  const docActivo = $derived.by(() => {
    const d = pestanaActiva.startsWith("doc:") ? espacio.documento(pestanaActiva.slice(4)) : undefined;
    return d && conPolitica(d);
  });
  const proyectoActivo = $derived(docActivo ? espacio.proyecto(docActivo.proyectoId) : undefined);

  const idsPestanas = $derived([...pantallas.map((p) => `pestana-${p.replace(":", "-")}`), ...espacio.documentos.map((d) => `pestana-doc-${d.id}`)].join(" "));

  // 003 · Escena del documento activo. El lenguaje sale del tipo del documento
  // (decidido por delegación: plantuml y diagrams se dibujan como secuencias). Se pide una
  // escena tras una pausa en la edición; la nueva solicitud cancela la anterior.
  const LENGUAJE_ESCENA: Record<string, SolicitudEscenaDTO["lenguaje"]> = { dbml: "dbml", mermaid: "mermaid", plantuml: "secuencias", diagrams: "secuencias", bpmn: "bpmn" };
  const PAUSA_ESCENA_MS = 300;
  const lenguajeActivo = $derived(docActivo ? LENGUAJE_ESCENA[docActivo.tipo] : undefined);
  const vistaEscena = $derived(docActivo ? escena.de(docActivo.id) : undefined);
  $effect(() => {
    const d = docActivo;
    const lenguaje = lenguajeActivo;
    if (!d || !lenguaje) return;
    const documentoId = d.id;
    const revision = d.revision;
    const h = setTimeout(() => {
      pedidas[documentoId] = revision;
      void escena.solicitar({ documentoId, revision, lenguaje });
    }, PAUSA_ESCENA_MS);
    return () => clearTimeout(h);
  });
  const hayLienzo = $derived(Boolean(vistaEscena && (vistaEscena.escena || vistaEscena.progreso || vistaEscena.demasiadoGrande)));
  const hayPanelEscena = $derived(Boolean(vistaEscena && (vistaEscena.actividad !== "inactiva" || vistaEscena.diagnosticos.length > 0 || vistaEscena.fallo)));

  // 005 · Lienzo visual (complemento, reorganización, inspector, estructura y
  // paneles). Sin puertos de 005 (arnés aislado) se conserva el listado de 003.
  const puertosLienzo = usarPuertosLienzo();
  const gestorLienzo = puertosLienzo ? new GestorLienzo(puertosLienzo) : null;
  const estadoLienzo = $derived(docActivo && gestorLienzo ? gestorLienzo.de(docActivo.id) : undefined);
  // 017 · El modo lo decide Go; la ventana lo consulta al activar el documento
  // y al llegar una escena, y pasa los paneles a opacos mientras dure.
  const modoActivo = $derived(rendimiento?.de(docActivo?.id) ?? { activo: false });
  $effect(() => {
    const id = docActivo?.id;
    if (id && vistaEscena?.escena) untrack(() => void rendimiento?.consultar(id));
  });
  $effect(() => alCambiarRendimiento?.(modoActivo.activo));
  // 006 · Vista ER de los documentos DBML (niveles, exploración y vistas guardadas).
  const puertosModeloBase = usarPuertosModelo();
  // 002 T044 · Las vistas guardadas se muestran bajo su modelo en el explorador: se leen al expandir
  // y se actualizan cuando se crea una.
  const vistasExplorador = puertosModeloBase ? new EstadoVistasExplorador((id) => puertosModeloBase.vistasGuardadas(id)) : undefined;
  const puertosModelo = puertosModeloBase
    ? {
        ...puertosModeloBase,
        guardarVista: async (v: Parameters<typeof puertosModeloBase.guardarVista>[0]) => {
          const r = await puertosModeloBase.guardarVista(v);
          void vistasExplorador?.cambio(v.documentoId);
          return r;
        },
      }
    : undefined;
  let vistaPendiente = $state<{ documentoId: string; vistaId: string } | null>(null);
  async function abrirVistaGuardada(proyectoId: string, documentoId: string, vistaId: string) {
    vistaPendiente = { documentoId, vistaId };
    await espacio.abrirDocumento({ proyectoId, documentoId });
  }
  const gestorDbml = puertosModelo ? new GestorDbml(puertosModelo, (() => puertosIngenieria?.inversa)()) : null;
  const estadoDbml = $derived(docActivo && lenguajeActivo === "dbml" && gestorDbml && estadoLienzo ? gestorDbml.de(docActivo.id, estadoLienzo.seleccion) : undefined);
  // El detalle de las columnas lo necesita el inspector también con el lienzo en otra ventana (006 RF-055h).
  $effect(() => {
    const d = estadoDbml;
    const e = vistaEscena?.escena;
    if (!d || !e) return;
    // Tras los efectos del lienzo, que ya lo carga cuando está montado.
    void tick().then(() => {
      if (d.revision !== e.revision) void d.cargar(e);
    });
  });
  // 014 RF-061c · Renombrar y borrar desde el explorador: se actualizan el árbol y, si el
  // modelo ya tiene vista ER, su selector.
  async function vistaModificada(documentoId: string, vistaId: string, borrada: boolean) {
    await Promise.all([vistasExplorador?.cambio(documentoId), gestorDbml?.existente(documentoId)?.vistaModificada(vistaId, borrada)]);
  }
  // La ventana del lienzo también guarda vistas: su aviso actualiza el árbol y el selector de esta.
  untrack(() => enlace?.vincularModelos((documentoId) => ({ vistaModificada: (vistaId, borrada) => vistaModificada(documentoId, vistaId, borrada) })));
  const gestionVistas: GestionVistas | undefined = puertosModeloBase
    ? {
        renombrar: async (documentoId, vistaId, nombre) => {
          await puertosModeloBase.renombrarVista(documentoId, vistaId, nombre);
          await vistaModificada(documentoId, vistaId, false);
        },
        borrar: async (documentoId, vistaId) => {
          await puertosModeloBase.borrarVista(documentoId, vistaId);
          await vistaModificada(documentoId, vistaId, true);
        },
      }
    : undefined;
  // La vista elegida en el explorador se aplica cuando el modelo ya cargó sus vistas.
  $effect(() => {
    const p = vistaPendiente;
    if (!p) return;
    if (docActivo && docActivo.id !== p.documentoId) {
      vistaPendiente = null;
      return;
    }
    const e = estadoDbml;
    if (e && e.documentoId === p.documentoId && e.vistas.some((v) => v.id === p.vistaId)) {
      vistaPendiente = null;
      untrack(() => void e.abrirVista(p.vistaId));
    }
  });
  // 007 · Conversión de secuencias entre sintaxis (UI-SCR-019).
  const puertosConversion = usarPuertosConversion();
  const conversion = puertosConversion ? new EstadoConversion(puertosConversion) : null;
  let avisoConversion = $state("");
  // Avisos de paquetes con cambios sin empaquetar ya cerrados.
  let paquetesVistos = $state<string[]>([]);
  const destinosConversion = $derived(destinosConversionDeTipo(docActivo?.tipo));
  const conErrores = $derived(Boolean(vistaEscena?.diagnosticos.some((d) => d.gravedad === "error")));
  const opcionesConversion = $derived(
    destinosConversion.map((d) => ({ id: d, texto: t(`conversion.destino.${d}` as ClaveTexto), deshabilitada: conErrores, motivo: t("conversion.motivo.errores") })),
  );
  async function convertir(destino: string) {
    const d = docActivo;
    if (!d || !conversion) return;
    avisoConversion = "";
    await espacio.vaciar(d.id);
    const actual = espacio.documento(d.id) ?? d;
    const r = await conversion.iniciar({ id: actual.id, nombre: espacio.etiqueta(actual), revision: actual.revision, texto: actual.texto }, destino);
    if (r.tipo === "creado") {
      espacio.incorporarDocumento(r.documento);
      avisoConversion = t("conversion.creado", { nombre: espacio.etiqueta(r.documento) });
    } else if (r.tipo === "revision") mostrar("conversion");
  }
  function cerrarConversion() {
    conversion?.cancelar();
    quitarPantalla("conversion");
  }
  function conversionCreada(documento: DocumentoDTO) {
    quitarPantalla("conversion");
    espacio.incorporarDocumento(documento);
    avisoConversion = t("conversion.creado", { nombre: espacio.etiqueta(documento) });
  }

  // 010 · Edición bidireccional: renombrado, operaciones con su motivo, revisión
  // de diferencias (UI-SCR-008) y pestaña Historial del panel inferior (UI-SCR-020).
  const puertosEdicion = usarPuertosEdicion();
  const edicion = puertosEdicion ? new EstadoEdicion(puertosEdicion) : null;
  const historial = puertosEdicion ? new EstadoHistorial(puertosEdicion) : null;
  let historialAbierto = $state(false);
  let pestanaInferior = $state<"problemas" | "historial">("problemas");
  const hayHistorial = $derived(Boolean(historial && docActivo && historialAbierto));
  const panelInferiorVisible = $derived(hayPanelEscena || hayHistorial);
  const pestanaInferiorActiva = $derived(hayHistorial && (pestanaInferior === "historial" || !hayPanelEscena) ? "historial" : "problemas");
  function alternarHistorial() {
    historialAbierto = !historialAbierto;
    if (historialAbierto) pestanaInferior = "historial";
  }
  /** Nombre visible de un documento, abierto o solo conocido por su proyecto. */
  function nombreDocumento(id: string): string {
    const d = espacio.documento(id);
    if (d) return espacio.etiqueta(d);
    for (const pr of espacio.proyectos) {
      const x = pr.documentos.find((y) => y.id === id);
      if (x) return x.ruta.split("/").pop() ?? x.ruta;
    }
    return id;
  }
  // RF-152 · Mano, cuadrícula, minimapa, ajuste y plegado: de la ventana, no del documento.
  const controles = new ControlesLienzo();
  const CLAVE_PANELES = "diagramas.paneles.v1";
  const panelesGuardados = (() => { try { return localStorage.getItem(CLAVE_PANELES); } catch { return null; } })();
  const disposicion = new Disposicion(leerGuardadas(panelesGuardados), leerElegida(panelesGuardados));
  // El lienzo en otra ventana (RF-017): la distribución pide abrirla o cerrarla
  // y Go avisa cuando la persona la cierra con su propio botón.
  const enlazado = $derived(enlace?.estado);
  const hayVentanas = $derived(Boolean(enlazado?.disponible));
  const abiertaFuera = $derived(Boolean(enlazado?.abierta));
  const lienzoFuera = $derived(disposicion.externas.includes("lienzo"));
  let recibida = false; // el primer estado de Go manda sobre la distribución inicial
  $effect(() => {
    if (!hayVentanas) return;
    const abierta = abiertaFuera;
    untrack(() => {
      recibida = true;
      if (abierta) disposicion.sacarAVentana("lienzo");
      else disposicion.traerDeVentana("lienzo");
    });
  });
  $effect(() => {
    const fuera = lienzoFuera;
    if (!recibida || !enlace) return;
    untrack(() => {
      if (fuera === enlace.estado.abierta) return;
      if (!fuera) void enlace.cerrar();
      else void enlace.abrir(t("paneles.ventanaTitulo")).then((ok) => ok || disposicion.traerDeVentana("lienzo"));
    });
  });
  $effect(() => {
    const id = docActivo?.id ?? "";
    if (hayVentanas) untrack(() => void enlace?.anunciarDocumento(id));
  });
  $effect(() => {
    const l = estadoLienzo ?? null;
    untrack(() => enlace?.vincular(l));
  });
  // Con el lienzo fuera nadie carga aquí el complemento que usa el inspector.
  $effect(() => {
    const e = vistaEscena?.escena;
    const l = estadoLienzo;
    if (lienzoFuera && e && l) untrack(() => void l.cargar(e));
  });

  // Las distribuciones con nombre y la elegida (RF-150) duran entre sesiones.
  $effect(() => {
    const texto = disposicion.serializar();
    try {
      localStorage.setItem(CLAVE_PANELES, texto);
    } catch {
      /* sin almacenamiento local: las distribuciones duran la sesión */
    }
  });
  // RF-150 · Sin elección propia, una ventana más estrecha que la mínima usa pestañas.
  onMount(() => {
    const mq = window.matchMedia(`(max-width: ${ANCHO_MINIMO - 0.02}px)`);
    const actualizar = () => disposicion.fijarAncho(mq.matches ? 0 : ANCHO_MINIMO);
    actualizar();
    mq.addEventListener("change", actualizar);
    return () => mq.removeEventListener("change", actualizar);
  });

  // 004 · Editor del documento activo, reglas desactivadas y revisión de la que
  // salen los diagnósticos que se muestran (para trasladarlos al texto actual).
  const puertosEditor = usarPuertosEditor();
  const reglas = new EstadoReglas(puertosEditor);
  const busqueda = new Busqueda(puertosEditor);
  let editor = $state<Editor | undefined>();
  let buscar = $state<Buscar | undefined>();
  const pedidas = $state<Record<string, number>>({});
  const inactivas = $derived(lenguajeActivo ? reglas.inactivas(lenguajeActivo) : undefined);
  $effect(() => {
    if (lenguajeActivo) void reglas.cargar(lenguajeActivo);
  });
  onDestroy(() => busqueda.cerrar());

  // «Ir al primer error» y los resultados del panel: el editor traslada el rango
  // de la revisión de la escena al texto que se ve ahora.
  function irARango(rango: { desde: number; hasta: number }) {
    if (!docActivo) return;
    if (editor) editor.irA(rango, pedidas[docActivo.id] ?? null);
    else {
      espacio.recordarSeleccion(docActivo.id, rango.desde, rango.hasta);
      foco.enfocarRegion("documento");
    }
  }

  function nombreDeGrupo(g: GrupoBusqueda): string {
    return g.nombreProyecto ? `${g.nombreDocumento} — ${g.nombreProyecto}` : g.nombreDocumento;
  }

  /** 017 · El lienzo muestra el elemento del resultado aunque no esté dibujado (UI-TEST-052). */
  function revelarEnLienzo(r: { desde: number; hasta: number }) {
    const e = vistaEscena?.escena;
    if (!e || !estadoLienzo || pedidas[e.documentoId] !== e.revision) return;
    const id = elementoEnRango(e, r);
    if (!id) return;
    estadoLienzo.seleccion.fijar([id]);
    estadoLienzo.seleccion.pedirRevelar(id);
  }

  /** Abre el documento del resultado y coloca la selección en la coincidencia. */
  function irAResultado(g: GrupoBusqueda, c: Coincidencia) {
    const activo = docActivo?.id === g.documentoId;
    espacio.recordarSeleccion(g.documentoId, c.rango.desde, c.rango.hasta);
    if (activo) {
      editor?.irA(c.rango);
      revelarEnLienzo(c.rango);
    }
    else if (espacio.documento(g.documentoId)) {
      espacio.activo = g.documentoId;
      pestanaActiva = claveDoc(g.documentoId);
    } else void espacio.abrirDocumento({ proyectoId: g.proyecto, documentoId: g.documentoId });
  }

  async function abrirBusqueda() {
    const d = docActivo;
    const sel = d ? espacio.seleccion(d.id) : undefined;
    const texto = d && sel && sel.hasta > sel.desde && sel.hasta - sel.desde <= 200 ? d.texto.slice(sel.desde, sel.hasta) : undefined;
    actividad = "buscar";
    lateralAbierto = true;
    await tick();
    buscar?.enfocar(texto);
  }

  function mostrar(p: Pantalla) {
    if (!pantallas.includes(p)) pantallas = p === "bienvenida" ? [p, ...pantallas] : [...pantallas, p];
    pestanaActiva = p;
    espacio.intervenir();
  }
  function quitarPantalla(p: Pantalla) {
    pantallas = pantallas.filter((x) => x !== p);
    if (pestanaActiva !== p) return;
    pestanaActiva = espacio.activo ? claveDoc(espacio.activo) : (pantallas.at(-1) ?? "");
    // Un documento que llegó tarde puede ser la única pestaña que queda.
    const ultimo = espacio.documentos.at(-1);
    if (!pestanaActiva && ultimo) espacio.activo = ultimo.id;
  }
  $effect(() => {
    // Un documento abierto o creado pasa a ser la pestaña activa, también si
    // ya era el activo y la ventana mostraba una pantalla.
    void espacio.activaciones;
    const id = espacio.activo;
    // Sin seguir la lista: un documento que se añade sin mostrarse no cambia la vista.
    if (id && untrack(() => espacio.documento(id))) pestanaActiva = claveDoc(id);
  });

  // Diálogos de 002.
  let pedirNuevo = $state(false);
  let tipoNuevo = $state<TipoDocumento | undefined>();
  function pedirDocumento(tipo?: TipoDocumento) {
    tipoNuevo = tipo;
    pedirNuevo = true;
  }
  // RF-020a y RF-020c.
  let pedirNuevoProyecto = $state(false);
  let pedirAnadir = $state(false);
  const hayAbierto = $derived(espacio.documentos.length > 0 || espacio.proyectos.length > 0);
  const haySueltos = $derived(espacio.documentos.some((d) => !d.proyectoId));
  /** El proyecto recién creado se enseña en el explorador. */
  function mostrarExplorador() {
    actividad = "explorador";
    lateralAbierto = true;
  }
  let pedirArchivo = $state(false);
  let pedirCarpeta = $state(false);
  let pedirDestino = $state(false);
  let relocalizando = $state<{ tipo: "reciente"; r: RecienteDTO } | { tipo: "documento"; d: DocumentoProyectoDTO } | null>(null);
  let pedirRelocalizar = $state(false);
  let accesoDe = $state<ProyectoDTO | null>(null);
  let pedirAcceso = $state(false);
  let cierreDe = $state<string[]>([]);
  let pedirCierre = $state(false);
  const cierreConCambios = $derived(espacio.conCambios(cierreDe));

  async function abrirRuta(ruta: string) {
    if (/\.diagramas$/i.test(ruta)) await espacio.abrirPaquete(ruta);
    else await espacio.abrirDocumento({ rutaLocal: ruta });
  }

  // RF-007a: «Cerrar todo» sigue con los proyectos cuando no quedan documentos.
  let cerrandoTodo = false;
  async function cerrarDocumentos(ids: string[], todo = false) {
    cierreDe = ids;
    cerrandoTodo = todo;
    // Lo último que se ha escrito también cuenta como cambio.
    await Promise.all(ids.map((id) => espacio.vaciar(id)));
    if (espacio.conCambios(ids).length > 0) pedirCierre = true;
    else void espacio.cerrar(ids, "descartar").then(alCerrar);
  }

  function alCerrar() {
    if (cerrandoVentana) {
      cerrandoVentana = false;
      void espacio.salir();
      return;
    }
    if (espacio.documentos.length > 0) {
      if (espacio.activo) pestanaActiva = claveDoc(espacio.activo);
      return;
    }
    mostrar("bienvenida"); // RF-006a
    if (cerrandoTodo) void cerrarProyectos();
  }

  function cerrarTodo() {
    if (espacio.documentos.length > 0) void cerrarDocumentos(espacio.documentos.map((d) => d.id), true);
    else {
      mostrar("bienvenida");
      void cerrarProyectos();
    }
  }
  async function cerrarProyectos() {
    await espacio.cerrarProyectos();
    if (espacio.proyectos.length > 0) return;
    // Estas pantallas trabajan sobre un proyecto o un documento que ya no está.
    if (pantallas.includes("conversion")) cerrarConversion();
    pantallas = pantallas.filter((x) => x !== "migracion" && x !== "publicacion" && !x.startsWith("propiedades:"));
  }

  // Cerrar la ventana con cambios (RF-007): Go cancela el cierre y pide el
  // diálogo agrupado con todos los documentos; al resolverlo se sale.
  let cerrandoVentana = false;
  function preguntarAlCerrar() {
    cerrandoVentana = true;
    espacio.iniciarCierreVentana();
    void cerrarDocumentos(espacio.documentos.map((d) => d.id));
  }
  $effect(() => {
    if (espacio.cierreVentanaPedido === 0) return;
    untrack(() => {
      if (estado.preferencias.cierre === "silencioso") {
        // Si no se puede proteger todo, se pregunta como siempre (RF-008).
        void espacio.cerrarEnSilencio().then((ok) => ok || preguntarAlCerrar());
      } else preguntarAlCerrar();
    });
  });
  $effect(() => {
    // Cancelar el diálogo deja la ventana abierta y reanuda la sesión.
    if (!pedirCierre && cerrandoVentana) {
      cerrandoVentana = false;
      espacio.cancelarCierreVentana();
    }
  });

  async function relocalizar(ruta: string) {
    const r = relocalizando;
    if (!r) return;
    if (r.tipo === "documento") await espacio.relocalizar(r.d.id, ruta);
    else {
      await espacio.quitarReciente(r.r.clave);
      if (r.r.tipo === "documento") await espacio.abrirDocumento({ rutaLocal: ruta });
      else if (/\.diagramas$/i.test(ruta)) await espacio.abrirPaquete(ruta);
      else await espacio.abrirCarpeta(ruta);
      await espacio.cargarRecientes();
    }
  }
  const i18n = usarTraductor();
  const t = i18n.t;
  // 008 · Tipos de BPMN en el lienzo; el subtítulo lee el idioma activo al dibujar.
  registrarBpmn((clave) => t(clave as ClaveTexto));
  const foco = usarGestorFoco();
  const ocultas = $derived<("codigo" | "lienzo")[]>(hayLienzo ? [] : ["lienzo"]);
  const NOMBRES_VISTAS = $derived({ codigo: t("paneles.vista.codigo"), lienzo: t("paneles.vista.lienzo") });

  type Actividad = "explorador" | "buscar" | "estructura" | "conexiones" | "cambios";
  const ACTIVIDADES: ReadonlyArray<{ id: Actividad; icono: NombreIcono; texto: ClaveTexto; ayuda: ClaveTexto }> = [
    { id: "explorador", icono: "files", texto: "actividad.explorador", ayuda: "tip.explorador" },
    { id: "buscar", icono: "search", texto: "actividad.buscar", ayuda: "tip.buscar" },
    { id: "estructura", icono: "list-tree", texto: "actividad.estructura", ayuda: "tip.estructura" },
    { id: "conexiones", icono: "database", texto: "actividad.conexiones", ayuda: "tip.conexiones" },
    { id: "cambios", icono: "git-compare", texto: "actividad.cambios", ayuda: "tip.cambios" },
  ];

  // Por debajo de 1280 px el inspector y el panel lateral se pliegan (UI-DEC-003).
  const ANCHO_PLEGADO = 1280;
  let estrecha = $state(false);
  let actividad = $state<Actividad>("explorador");
  let lateralAbierto = $state(true);
  const preferenciasAbierta = $derived(pantallas.includes("preferencias"));
  let devolverFoco: (() => void) | null = null;

  // En 001 no hay selección: el inspector existe plegado hasta que una vista lo use.
  let inspectorAbierto = $state(false);
  const lateralVisible = $derived(lateralAbierto);
  const inspectorVisible = $derived((inspectorAbierto || (estadoLienzo?.seleccion.tamano ?? 0) > 0) && !estrecha);

  function elegirActividad(id: Actividad) {
    if (actividad === id && lateralVisible) {
      lateralAbierto = false;
      return;
    }
    actividad = id;
    lateralAbierto = true;
  }

  // 002 T086 · El aviso de límite del historial enlaza con Almacenamiento.
  let categoriaPreferencias = $state<"almacenamiento" | undefined>();
  function irAAlmacenamiento() {
    categoriaPreferencias = "almacenamiento";
    abrirPreferencias();
  }

  function abrirPreferencias() {
    if (!preferenciasAbierta) devolverFoco = foco.recordarOrigen();
    mostrar("preferencias");
  }

  function cerrarPreferencias() {
    quitarPantalla("preferencias");
    const devolver = devolverFoco;
    devolverFoco = null;
    queueMicrotask(() => (devolver ? devolver() : foco.enfocarRegion("actividades")));
  }

  // Acciones comunes a los atajos y a la barra de menú nativa (001 T053).
  let pedirAcerca = $state(false);
  // 011 · Intercambio: Exportar (Ctrl+E), Publicar documentación e Importar.
  let pedirExportar = $state(false);
  // Publicación es una pestaña (UI-SCR-021): recuerda el proyecto con el que se abrió.
  let proyectoPublicacion = $state("");
  let pedirImportar = $state(false);
  const proyectoPublicable = $derived(proyectoActivo ?? espacio.proyectos[0]);
  const proyectoConexiones = $derived(proyectoPublicable?.id ?? "");
  const avisosPendientes = $derived(indicadorAvisos?.total(proyectoConexiones) ?? 0);
  $effect(() => {
    const id = proyectoConexiones;
    if (indicadorAvisos && id) void indicadorAvisos.leer(id);
  });
  function abrirPublicacion() {
    proyectoPublicacion = proyectoPublicable?.id ?? "";
    mostrar("publicacion");
  }
  // «Ver comparación» de un aviso: la comparación es del documento DBML activo.
  let pedirComparacion = $state(false);
  // Pulsar la notificación del sistema hace lo mismo (UI-DEC-028).
  onMount(() => puertosIngenieria?.avisos.alAbrirComparacion(() => (pedirComparacion = true)));
  // El gráfico del documento activo no está disponible si no hay escena
  // vigente o esta trae errores (RF-053).
  const motivoSinGrafico = $derived.by(() => {
    if (!docActivo || !lenguajeActivo) return null;
    const v = vistaEscena;
    // Hasta que el dibujo termina (o falla) no se sabe si hay gráfico.
    if (!v || v.actividad === "en-curso" || v.actividad === "inactiva") return null;
    const error = v.diagnosticos.find((x) => x.gravedad === "error");
    if (error) return error.codigo;
    if (!v.escena || v.obsoleta) return v.fallo ?? "EXP-ESCENA-NO-DISPONIBLE";
    return null;
  });
  // RF-020: un documento sin ruta pide la ubicación en su primer guardado.
  async function guardarActivo(id: string) {
    const r = await espacio.guardar(id);
    if (r?.codigo === "DOC-RUTA-NO-VALIDA" && docActivo?.id === id) pedirDestino = true;
  }

  const accionesMenu = {
    nuevo: () => pedirDocumento(),
    nuevoProyecto: () => (pedirNuevoProyecto = true),
    anadirAProyecto: () => {
      if (haySueltos) pedirAnadir = true;
    },
    abrir: () => (pedirArchivo = true),
    guardar: () => {
      if (docActivo) void guardarActivo(docActivo.id);
    },
    guardarComo: () => {
      if (docActivo) pedirDestino = true;
    },
    guardarProyecto: () => {
      if (proyectoActivo) void espacio.guardarProyecto(proyectoActivo.id);
    },
    guardarVentana: () => void espacio.guardarVentana(),
    guardarTodo: () => void espacio.guardarTodo(),
    cerrar: () => {
      if (docActivo) void cerrarDocumentos([docActivo.id]);
    },
    cerrarTodo,
    inicio: () => mostrar("bienvenida"),
    renombrar: () => {
      if (puedeRenombrar) edicion?.pedirRenombrar();
    },
    historial: () => {
      if (!historialAbierto) alternarHistorial();
    },
    comparar: () => {
      if (puertosMigraciones && proyectoConexiones) void abrirMigracion();
    },
    preferencias: () => abrirPreferencias(),
    diagnostico: () => {
      if (puertosDistribucion) pedirDiagnostico = true;
    },
    acercaDe: () => (pedirAcerca = true),
  };
  // 002 T048 · Paleta de órdenes: las del menú, con el motivo cuando no proceden.
  let pedirPaleta = $state(false);
  function abrirPaleta() {
    if (!document.querySelector('[aria-modal="true"]')) pedirPaleta = true;
  }
  const motivosOrdenes = $derived.by(() => {
    const si = (procede: boolean, motivo: ClaveTexto) => (procede ? undefined : t(motivo));
    const conDocumento = si(Boolean(docActivo), "paleta.motivo.documento");
    return {
      guardar: conDocumento,
      "guardar-como": conDocumento,
      "guardar-proyecto": si(Boolean(proyectoActivo), "paleta.motivo.documentoProyecto"),
      "guardar-ventana": si(espacio.documentos.length > 0, "paleta.motivo.sinDocumentos"),
      "anadir-a-proyecto": si(haySueltos, "paleta.motivo.sinSueltos"),
      cerrar: conDocumento,
      "cerrar-todo": si(hayAbierto, "paleta.motivo.nadaAbierto"),
      renombrar: si(puedeRenombrar, "paleta.motivo.renombrar"),
      historial: si(Boolean(historial && docActivo), "paleta.motivo.documento"),
      comparar: si(Boolean(puertosMigraciones && proyectoConexiones), "paleta.motivo.proyecto"),
      diagnostico: si(Boolean(puertosDistribucion), "paleta.motivo.noDisponible"),
      salir: si(Boolean(puertosMenu?.salir), "paleta.motivo.noDisponible"),
    };
  });
  function elegirOrden(accion: string) {
    // «Salir» lo resuelve Go, como en el menú nativo (RF-007).
    if (accion === "salir") void puertosMenu?.salir?.().catch(() => {});
    else ejecutarAccionMenu(accion, accionesMenu);
  }
  // 001 T054 · Renombrar necesita un único elemento seleccionado (como F2), Historial un documento
  // y Comparar y migrar un proyecto con modelos.
  const puedeRenombrar = $derived(Boolean(edicion && docActivo && (estadoLienzo?.seleccion.tamano ?? 0) === 1));

  function alTeclear(e: KeyboardEvent) {
    // F2 sobre el elemento seleccionado del lienzo abre el renombrado en línea (UI-SCR-008, T2).
    // Dentro de un campo de texto la tecla no se toma (001 T054). El menú nativo no registra F2: solo la atiende esta ventana.
    if (e.key === "F2" && !e.ctrlKey && !e.altKey && !e.shiftKey && puedeRenombrar && !esCampoDeTexto(e.target)) {
      e.preventDefault();
      edicion?.pedirRenombrar();
      return;
    }
    if (!e.ctrlKey || e.altKey) return;
    const k = e.key.toLowerCase();
    if (!e.shiftKey && e.key === ",") {
      e.preventDefault();
      accionesMenu.preferencias();
    } else if (e.shiftKey && k === "p") {
      e.preventDefault();
      abrirPaleta();
    } else if (e.shiftKey && k === "f") {
      e.preventDefault();
      void abrirBusqueda();
    } else if (!e.shiftKey && k === "e" && puertosIntercambio) {
      e.preventDefault();
      pedirExportar = true;
    } else if (!e.shiftKey && k === "n") {
      e.preventDefault();
      accionesMenu.nuevo();
    } else if (e.shiftKey && k === "s") {
      // RF-013: Guardar todo. Guardar como no tiene atajo.
      e.preventDefault();
      accionesMenu.guardarTodo();
    } else if (k === "s" && docActivo) {
      e.preventDefault();
      accionesMenu.guardar();
    } else if (!e.shiftKey && k === "w" && docActivo) {
      e.preventDefault();
      accionesMenu.cerrar();
    }
  }

  function region(node: HTMLElement, p: { id: string; orden: number }) {
    return { destroy: foco.registrarRegion(p.id, node, p.orden) };
  }

  const hayAvisos002 = $derived(
    espacio.almacen === "degradado" ||
      espacio.historialProtegido ||
      espacio.fallosCopia.length > 0 ||
      espacio.omitidosCopia.length > 0 ||
      espacio.avisosNube.length > 0 ||
      espacio.recuperacionPendiente.length > 0 ||
      docActivo?.estado === "en-conflicto" ||
      Boolean(docActivo?.error) ||
      Boolean(proyectoActivo?.ajeno) ||
      espacio.avisoApertura > 0 ||
      Boolean(espacio.ultimoError) ||
      espacio.proyectos.some((p) => p.pendiente && !paquetesVistos.includes(p.pendiente.carpeta)),
  );

  // 015: la comparación trabaja sobre los modelos DBML del proyecto activo.
  const puertosEspacio = usarPuertosEspacio();
  let proyectoMigracion = $state("");
  let revisionModelos = $state(0);
  $effect(() =>
    puertosEspacio.eventos.alRevision((e) => {
      if (modelosMigracion.some((m) => m.id === e.documentoId)) revisionModelos++;
    }),
  );
  const modelosMigracion = $derived((espacio.proyecto(proyectoMigracion)?.documentos ?? []).filter((d) => d.tipo === "dbml").map((d) => ({ id: d.id, nombre: d.ruta })));
  /** Aviso antes de que la pantalla de migración lea una conexión (CA-CONEX-05). */
  const guardaProduccion = new GuardaProduccion();
  async function antesDeConectar(conexionId: string): Promise<boolean> {
    const c = conexiones?.conexion(conexionId);
    return c ? guardaProduccion.pedir(c, conexiones?.categoria(c.categoriaId)) : true;
  }

  async function abrirMigracion() {
    if (conexiones && proyectoConexiones) await conexiones.cargar(proyectoConexiones);
    proyectoMigracion = proyectoConexiones;
    mostrar("migracion");
  }

  function tituloPantalla(p: Pantalla): string {
    if (p === "migracion") return t("cmpr.pantalla");
    if (p === "publicacion") {
      const nombre = espacio.proyecto(proyectoPublicacion)?.nombre;
      return nombre ? t("ix.publicar.pestana", { nombre }) : t("ix.publicar.pestanaSinProyecto");
    }
    if (p === "preferencias") return t("pref.titulo");
    if (p === "bienvenida") return t("bienvenida.titulo");
    if (p === "recuperacion") return t("recuperacion.titulo");
    if (p === "conversion") return conversion?.revision ? t("conversion.titulo", { origen: conversion.revision.origen.nombre, destino: t(`conversion.destino.${conversion.revision.destino}` as ClaveTexto) }) : t("conversion.menu");
    return t("propiedades.titulo", { nombre: espacio.proyecto(p.slice(12))?.nombre ?? "" });
  }

  function motivoClave(m?: string): ClaveTexto {
    if (m === "politica") return "politica.motivo";
    return m === "proyecto-ajeno" || m === "formato-posterior" || m === "recuperacion" || m === "copia-duplicada" ? (`motivo.${m}` as ClaveTexto) : "motivo.otro";
  }

  // La barra nativa recibe las etiquetas del idioma actual y se rehace al cambiarlo.
  let menu = $state<MenuConectado>();
  $effect(() => {
    if (!puertosMenu) return;
    const m = untrack(() => conectarMenu(puertosMenu, i18n, (a) => ejecutarAccionMenu(a, accionesMenu)));
    menu = m;
    return () => {
      m.liberar();
      menu = undefined;
    };
  });
  $effect(() => {
    void i18n.idioma;
    void menu?.sincronizar();
  });
  const habilitadasMenu = $derived(
    accionesHabilitadas({
      renombrar: puedeRenombrar,
      historial: Boolean(historial && docActivo),
      comparar: Boolean(puertosMigraciones && proyectoConexiones),
      guardarComo: Boolean(docActivo),
      guardarProyecto: Boolean(proyectoActivo),
      guardarVentana: espacio.documentos.length > 0,
      anadirAProyecto: haySueltos,
      cerrar: Boolean(docActivo),
      cerrarTodo: hayAbierto,
    }),
  );
  $effect(() => {
    const m = menu;
    const acciones = habilitadasMenu;
    // Tras (re)conectar, y cada vez que cambia lo que procede, Go recibe el conjunto completo.
    void m?.fijarHabilitadas(acciones);
  });

  onMount(() => {
    const mq = window.matchMedia(`(max-width: ${ANCHO_PLEGADO - 0.02}px)`);
    const actualizar = () => {
      estrecha = mq.matches;
      if (estrecha) lateralAbierto = false;
    };
    actualizar();
    mq.addEventListener("change", actualizar);
    foco.enfocarRegion("actividades");
    return () => mq.removeEventListener("change", actualizar);
  });
</script>

<svelte:window onkeydown={alTeclear} />

<div
  class="ds-workbench"
  class:ds-workbench--sin-lateral={!lateralVisible}
  class:ds-workbench--sin-inspector={!inspectorVisible}
  class:ds-workbench--sin-inferior={!panelInferiorVisible}
  data-region-contrato="ventana"
>
  <nav class="ds-workbench__actividades ds-glass-inline" aria-label={t("region.actividades")} use:region={{ id: "actividades", orden: 1 }} data-region="UI-REG-002">
    <div class="ds-activitybar">
      {#each ACTIVIDADES as a (a.id)}
        <Tooltip nombre={t(a.texto)} frase={t(a.ayuda)} lado="derecha">
          {#snippet children(globo)}
            <button
              type="button"
              class="ds-activitybar__boton"
              aria-pressed={lateralVisible && actividad === a.id}
              aria-label={t(a.texto)}
              {...globo}
              onclick={() => elegirActividad(a.id)}
            >
              <Icon name={a.icono} />
              {#if a.id === "cambios" && avisosPendientes > 0}<span class="ds-activitybar__insignia" data-indicador="avisos">{avisosPendientes}</span>{/if}
            </button>
          {/snippet}
        </Tooltip>
      {/each}
      <div class="ds-activitybar__fin">
        {#if puertosIntercambio}
          <Tooltip nombre={t("ix.exportar.titulo")} atajo="Ctrl+E" frase={t("tip.exportar")} lado="derecha">
            {#snippet children(globo)}
              <button type="button" class="ds-activitybar__boton" aria-pressed={pedirExportar} aria-label={t("ix.exportar.titulo")} {...globo} aria-keyshortcuts="Control+E" onclick={() => (pedirExportar = true)}>
                <Icon name="upload" />
              </button>
            {/snippet}
          </Tooltip>
          <Tooltip nombre={t("ix.importar.titulo")} frase={t("tip.importar")} lado="derecha">
            {#snippet children(globo)}
              <button type="button" class="ds-activitybar__boton" aria-pressed={pedirImportar} aria-label={t("ix.importar.titulo")} {...globo} onclick={() => (pedirImportar = true)}>
                <Icon name="download" />
              </button>
            {/snippet}
          </Tooltip>
        {/if}
        <Tooltip nombre={t("menu.ayuda.acercaDe")} frase={t("tip.ayuda")} lado="derecha">
          {#snippet children(globo)}
            <button type="button" class="ds-activitybar__boton" aria-pressed={pedirAcerca} aria-label={t("actividad.ayuda")} {...globo} onclick={accionesMenu.acercaDe}>
              <Icon name="circle-help" />
            </button>
          {/snippet}
        </Tooltip>
        <Tooltip nombre={t("actividad.preferencias")} atajo="Ctrl+," frase={t("tip.preferencias")} lado="derecha">
          {#snippet children(globo)}
            <button type="button" class="ds-activitybar__boton" aria-pressed={preferenciasAbierta} aria-label={t("actividad.preferencias")} {...globo} aria-keyshortcuts="Control+Comma" onclick={abrirPreferencias}>
              <Icon name="settings" />
            </button>
          {/snippet}
        </Tooltip>
      </div>
    </div>
  </nav>

  <aside
    class="ds-workbench__lateral ds-glass-inline"
    aria-label={t("region.panelLateral")}
    hidden={!lateralVisible}
    use:region={{ id: "lateral", orden: 2 }}
    data-region="UI-REG-003"
  >
    <div class="panel">
      <h2 class="panel__titulo">{t(ACTIVIDADES.find((a) => a.id === actividad)!.texto)}</h2>
      {#if actividad === "explorador"}
        <Explorador
          {espacio}
          vistas={vistasExplorador}
          gestion={gestionVistas}
          onNuevoProyecto={accionesMenu.nuevoProyecto}
          onAnadir={accionesMenu.anadirAProyecto}
          onAbrirVista={(proyectoId, documentoId, vistaId) => void abrirVistaGuardada(proyectoId, documentoId, vistaId)}
          onAbrir={(proyectoId, documentoId) => espacio.abrirDocumento({ proyectoId, documentoId })}
          onAcceso={(p) => {
            accesoDe = p;
            pedirAcceso = true;
          }}
          onPropiedades={(p) => mostrar(`propiedades:${p.id}`)}
          onRelocalizar={(d) => {
            relocalizando = { tipo: "documento", d };
            pedirRelocalizar = true;
          }}
        />
      {:else if actividad === "buscar"}
        <Buscar bind:this={buscar} {busqueda} documentoId={docActivo?.id} nombreDe={nombreDeGrupo} onIr={irAResultado} />
      {:else if actividad === "estructura" && estadoLienzo}
        <Estructura escena={vistaEscena?.escena ?? null} seleccion={estadoLienzo.seleccion} lenguaje={lenguajeActivo} estilos={estadoLienzo.estilos} />
      {:else if actividad === "conexiones" && conexiones && puertosConexiones}
        <PanelConexiones
          estado={conexiones}
          puertos={puertosConexiones}
          ingenieria={puertosIngenieria}
          proyectoId={proyectoConexiones}
          restringido={Boolean(distribucion?.restringido)}
          onImportado={(r) => void espacio.abrirDocumento({ documentoId: r.documento.id })}
        />
      {:else if actividad === "cambios" && puertosIngenieria}
        {#if docActivo && docActivo.tipo === "dbml"}
          <DefinicionesConservadas puertos={puertosIngenieria} documentoId={docActivo.id} />
        {/if}
        {#if proyectoConexiones}
          {#if puertosMigraciones}
            <Button variant="secondary" onclick={() => void abrirMigracion()}>{t("cmpr.pantalla")}</Button>
          {/if}
          <CentroAvisos puertos={puertosIngenieria} proyectoId={proyectoConexiones} onVerComparacion={() => (pedirComparacion = true)} />
        {:else}
          <p class="panel__texto">{t("av.panel.sinProyecto")}</p>
        {/if}
      {:else}
        <p class="panel__texto">{t("panel.noDisponible")}</p>
      {/if}
    </div>
  </aside>

  <div
    class="ds-workbench__avisos"
    data-region="UI-REG-011"
    role="region"
    aria-label={t("region.avisos")}
    hidden={!estado.ilegibles && estado.registro !== "suspendido" && !hayAvisos002 && !hayAvisos016}
  >
    {#if distribucion}
      <BandaPolitica estado={distribucion} />
      <AvisosActualizacion estado={distribucion} />
    {/if}
    <!-- Prioridad: almacén > recuperación > conflicto > fallo al guardar > ajeno (ui-spec 002). -->
    {#if espacio.almacen === "degradado"}
      <Alert tone="danger" title={t("almacen.titulo")}>{t("almacen.texto")}</Alert>
    {/if}
    {#if espacio.historialProtegido}
      <Alert tone="warning" title={t("historial.limite.titulo")}>
        <p class="aviso__texto">{t("historial.limite.texto")}</p>
        <Button variant="secondary" size="sm" onclick={irAAlmacenamiento}>{t("alm.ir")}</Button>
      </Alert>
    {/if}
    {#each espacio.fallosCopia as f (f.proyectoId)}
      <Alert tone="warning" title={t("copia.fallo.titulo", { nombre: f.nombre })}>
        {#if f.codigo === "COP-DESTINO-NO-VALIDO"}{t("copia.fallo.destino")}
        {:else if f.codigo === "COP-ORIGEN-NO-DISPONIBLE"}{t("copia.fallo.origen")}
        {:else if f.codigo === "COP-CLAVE-NO-DISPONIBLE"}{t("copia.fallo.clave")}
        {:else}{t("copia.fallo.otro", { codigo: f.codigo })}{/if}
      </Alert>
    {/each}
    {#each espacio.omitidosCopia as o (o.proyectoId)}
      <Alert tone="warning" title={t("copia.omitidos.titulo", { nombre: o.nombre })}>
        <ArchivosOmitidos archivos={o.archivos} />
      </Alert>
    {/each}
    {#each espacio.avisosNube as a (a.proyectoId)}
      <Alert tone="warning" title={t("copia.nube.titulo", { nombre: a.nombre })}>
        <p class="aviso__texto">{t("copia.nube.texto")}</p>
        <Button
          variant="secondary"
          size="sm"
          onclick={() => {
            mostrar(`propiedades:${a.proyectoId}`);
            void espacio.atenderAvisoNube(a.proyectoId);
          }}>{t("copia.nube.revisar")}</Button
        >
        <Button variant="ghost" size="sm" onclick={() => void espacio.atenderAvisoNube(a.proyectoId)}>{t("copia.nube.entendido")}</Button>
      </Alert>
    {/each}
    {#if espacio.recuperacionPendiente.length > 0}
      <Alert tone="warning" title={t("recuperacion.titulo")}>
        <p class="aviso__texto">{t("recuperacion.aviso", { n: espacio.recuperacionPendiente.length })}</p>
        <Button variant="secondary" size="sm" onclick={() => mostrar("recuperacion")}>{t("recuperacion.abrir")}</Button>
      </Alert>
    {/if}
    {#if docActivo?.estado === "en-conflicto"}
      <BandaConflicto {espacio} documento={docActivo} onGuardarComo={() => (pedirDestino = true)} />
    {:else if docActivo?.error === "DOC-CARACTER-NO-ADMITIDO"}
      <Alert tone="danger" title={t("guardado.caracter.titulo", { nombre: docActivo.nombre })}>
        <p class="aviso__texto">{t("guardado.caracter.texto")}</p>
        <Button variant="secondary" size="sm" onclick={() => docActivo && espacio.pasarAUTF8(docActivo.id)}>{t("guardado.caracter.utf8")}</Button>
      </Alert>
    {:else if docActivo?.error}
      <Alert tone="danger" title={t("guardado.error", { nombre: docActivo.nombre, codigo: docActivo.error })}>
        <Button variant="secondary" size="sm" onclick={() => docActivo && void guardarActivo(docActivo.id)}>{t("guardado.reintentar")}</Button>
      </Alert>
    {/if}
    {#if proyectoActivo?.ajeno}
      <Alert tone="info" title={t("ajeno.titulo")}>
        <p class="aviso__texto">{t("ajeno.texto")}</p>
        <Button
          variant="secondary"
          size="sm"
          onclick={() => {
            accesoDe = proyectoActivo ?? null;
            pedirAcceso = true;
          }}>{t("explorador.acceso")}</Button
        >
      </Alert>
    {/if}
    {#each espacio.proyectos as p (p.id)}
      {#if p.pendiente && !paquetesVistos.includes(p.pendiente.carpeta)}
        {@const carpeta = p.pendiente.carpeta}
        <Alert tone="warning" title={t(`paquete.${p.pendiente.tipo}.titulo`, { nombre: p.nombre })} dismissible closeLabel={t("aviso.cerrar")} onDismiss={() => paquetesVistos.push(carpeta)}>
          {t(`paquete.${p.pendiente.tipo}.texto`, { carpeta })}
        </Alert>
      {/if}
    {/each}
    {#if espacio.avisoApertura > 0}
      <Alert tone="warning">{t("apertura.fallidas", { n: espacio.avisoApertura })}</Alert>
    {/if}
    {#if espacio.ultimoError}
      <Alert tone="danger">{t("operacion.error", { codigo: espacio.ultimoError })}</Alert>
    {/if}
    {#if estado.ilegibles}
      <Alert tone="warning" title={t("aviso.ilegibles.titulo")}>
        <p class="aviso__texto">{t("aviso.ilegibles.texto")}</p>
        <Button variant="secondary" size="sm" onclick={() => estado.restablecer()}>{t("aviso.ilegibles.accion")}</Button>
      </Alert>
    {/if}
    {#if estado.registro === "suspendido"}
      <Alert tone="warning" title={t("aviso.registro.titulo")}>{t("aviso.registro.texto")}</Alert>
    {/if}
  </div>

  <div class="ds-workbench__pestanas ds-glass-inline" data-region="UI-REG-004" hidden={pantallas.length === 0 && espacio.documentos.length === 0} use:region={{ id: "pestanas", orden: 3 }}>
    <!-- Los botones de cerrar no pueden ser hijos de la lista (WCAG 1.3.1): la
         lista solo posee las pestañas. -->
    <div role="tablist" aria-label={t("region.pestanas")} aria-owns={idsPestanas}></div>
    <div class="ds-doctabs">
      {#each pantallas as p (p)}
        {@const nombre = tituloPantalla(p)}
        <div class="ds-doctab" role="presentation">
          <button type="button" class="ds-doctab__nombre" role="tab" id={`pestana-${p.replace(":", "-")}`} aria-selected={pestanaActiva === p} aria-controls="documento" onclick={() => mostrar(p)}>
            {nombre}
          </button>
          <Tooltip nombre={t("pestana.cerrar", { nombre })}>
            {#snippet children(globo)}
              <button type="button" class="ds-doctab__cerrar" aria-label={t("pestana.cerrar", { nombre })} {...globo} onclick={() => (p === "preferencias" ? cerrarPreferencias() : p === "conversion" ? cerrarConversion() : quitarPantalla(p))}>
                <Icon name="x" />
              </button>
            {/snippet}
          </Tooltip>
        </div>
      {/each}
      {#each espacio.documentos as d (d.id)}
        {@const marca = marcaDe(conPolitica(d))}
        {@const nombre = espacio.etiqueta(d)}
        <div class="ds-doctab" role="presentation" data-estado-documento={d.estado}>
          <button
            type="button"
            class="ds-doctab__nombre"
            role="tab"
            id={`pestana-doc-${d.id}`}
            aria-selected={pestanaActiva === claveDoc(d.id)}
            aria-controls="documento"
            title={nombre}
            aria-label={marca.texto ? `${nombre}, ${t(marca.texto)}` : nombre}
            onclick={() => {
              espacio.activo = d.id;
              pestanaActiva = claveDoc(d.id);
            }}
          >
            {#if marca.icono}<Icon name={marca.icono} />{/if}
            {nombre}{#if marca.punto}<span class="pestana__punto" aria-hidden="true"> ●</span>{/if}
          </button>
          <Tooltip nombre={t("pestana.cerrar", { nombre })} frase={t("tip.pestanaCerrar")}>
            {#snippet children(globo)}
              <button type="button" class="ds-doctab__cerrar" aria-label={t("pestana.cerrar", { nombre })} {...globo} onclick={() => void cerrarDocumentos([d.id])}>
                <Icon name="x" />
              </button>
            {/snippet}
          </Tooltip>
        </div>
      {/each}
    </div>
  </div>

  <main
    id="documento"
    class="ds-workbench__documento"
    aria-label={t("region.documento")}
    use:region={{ id: "documento", orden: 4 }}
    data-region="UI-REG-006"
    role={pestanaActiva ? "tabpanel" : undefined}
    aria-labelledby={pestanaActiva ? `pestana-${pestanaActiva.replace(":", "-")}` : undefined}
  >
    {#if puertosMigraciones && proyectoMigracion && pantallas.includes("migracion")}
      <!-- 015 · Conserva la comparación y el cálculo mientras se edita en otra pestaña (RF-063o). -->
      <div class="doc__pantalla" hidden={pestanaActiva !== "migracion"}>
        {#key proyectoMigracion}
          <PantallaMigracion
            puertos={puertosMigraciones}
            proyectoId={proyectoMigracion}
            documentos={modelosMigracion}
            documentoInicial={espacio.activo ?? undefined}
            conexiones={(conexiones?.conexiones ?? []).flatMap((c) => (c.id ? [{ id: c.id, nombre: c.nombre, motor: c.motor }] : []))}
            restringido={Boolean(distribucion?.restringido)}
            dialogos={puertosEspacio.dialogos}
            {revisionModelos}
            listarVistas={puertosModeloBase ? (id) => puertosModeloBase.vistasGuardadas(id) : undefined}
            {antesDeConectar}
          />
        {/key}
      </div>
    {/if}
    {#if puertosIntercambio && pantallas.includes("publicacion")}
      <!-- 011 · Conserva la selección y las opciones al cambiar de pestaña. -->
      <div class="doc__pantalla" hidden={pestanaActiva !== "publicacion"}>
        {#key proyectoPublicacion}
          <Publicar
            activa={pestanaActiva === "publicacion"}
            puertos={puertosIntercambio}
            proyecto={espacio.proyecto(proyectoPublicacion)}
            onCerrar={() => quitarPantalla("publicacion")}
          />
        {/key}
      </div>
    {/if}
    {#if pestanaActiva === "preferencias"}
      <Preferencias {estado} {estrecha} {reglas} almacenDegradado={espacio.almacen === "degradado"} bind:irA={categoriaPreferencias} />
    {:else if pestanaActiva === "bienvenida"}
      <Inicio
        {espacio}
        onNuevo={pedirDocumento}
        onNuevoProyecto={accionesMenu.nuevoProyecto}
        onAbrirArchivo={() => (pedirArchivo = true)}
        onAbrirCarpeta={() => (pedirCarpeta = true)}
        onRelocalizar={(r) => {
          relocalizando = { tipo: "reciente", r };
          pedirRelocalizar = true;
        }}
      />
    {:else if pestanaActiva === "recuperacion"}
      <Recuperacion {espacio} />
    {:else if pestanaActiva === "conversion" && conversion}
      <RevisionConversion estado={conversion} onCreado={conversionCreada} onCancelar={cerrarConversion} />
    {:else if pestanaActiva === "migracion"}
      <!-- Se monta arriba y sigue viva al cambiar de pestaña. -->
    {:else if pestanaActiva === "publicacion"}
      <!-- Ídem. -->
    {:else if pestanaActiva.startsWith("propiedades:") && espacio.proyecto(pestanaActiva.slice(12))}
      <Propiedades proyecto={espacio.proyecto(pestanaActiva.slice(12))!} onConvertir={(destino, definiciones) => espacio.convertir(pestanaActiva.slice(12), destino, definiciones)} />
    {:else if docActivo}
      {#snippet vistaCodigo()}
        {#key docActivo!.id}
          <Editor
            bind:this={editor}
            {espacio}
            documento={docActivo!}
            diagnosticos={vistaEscena?.diagnosticos ?? []}
            revisionDiagnosticos={pedidas[docActivo!.id] ?? null}
            {inactivas}
          />
        {/key}
      {/snippet}
      {#snippet vistaLienzo()}
        {#if vistaEscena && hayLienzo}
          <Lienzo vista={vistaEscena} onIrAlError={irARango}>
            {#snippet escena(e)}
              {#if estadoLienzo && estadoDbml}
                <LienzoDbml dbml={estadoDbml} estado={estadoLienzo} escena={e} soloLectura={docActivo!.soloLectura} {controles} />
              {:else if estadoLienzo}
                <LienzoVisual estado={estadoLienzo} escena={e} lenguaje={lenguajeActivo} soloLectura={docActivo!.soloLectura} {edicion} {controles} />
              {/if}
            {/snippet}
          </Lienzo>
        {/if}
      {/snippet}
      {#if estadoLienzo}
        <!-- Flotante sobre el área: añadir una fila desplazaría el editor (004 conserva su tamaño).
             Con el lienzo en esa esquina ocupa una fila, para no tapar sus controles. -->
        <div class="doc doc--paneles">
          <Cinta
            {controles}
            {disposicion}
            lienzo={estadoLienzo && vistaEscena?.escena && disposicion.lienzoVisible
              ? { estado: estadoLienzo, escena: estadoDbml?.escenaVista ?? vistaEscena.escena, lenguaje: lenguajeActivo, soloLectura: docActivo!.soloLectura, dbml: estadoDbml }
              : undefined}
            onVentanaNueva={hayVentanas ? () => disposicion.sacarAVentana("lienzo") : undefined}
            falloVentana={enlace?.fallo ?? false}
            conversion={conversion && destinosConversion.length > 0
              ? {
                  opciones: opcionesConversion,
                  onElegir: (d) => void convertir(d as (typeof destinosConversion)[number]),
                  error: conversion.error && pestanaActiva !== "conversion" ? { codigo: conversion.error.codigo, texto: textoErrorConversion(t, conversion.error.codigo) } : undefined,
                  aviso: avisoConversion,
                }
              : undefined}
          >
            {#snippet final()}
              {#if lenguajeActivo === "mermaid"}
                <EtiquetaFamilia documentoId={docActivo!.id} revision={vistaEscena?.escena?.revision ?? null} diagnosticos={vistaEscena?.diagnosticos ?? []} />
              {/if}
            {/snippet}
          </Cinta>
          <div class="doc__area">
            {#if disposicion.maximizado}
              {@const maximo = disposicion.paneles.find((p) => p.id === disposicion.maximizado)}
              {#if maximo}<AreaDividida {disposicion} nodo={maximo} vistas={{ codigo: vistaCodigo, lienzo: vistaLienzo }} nombres={NOMBRES_VISTAS} {ocultas} onFuera={hayVentanas ? (v) => v === "lienzo" && disposicion.sacarAVentana(v) : undefined} />{/if}
            {:else}
              <AreaDividida {disposicion} nodo={disposicion.raiz} vistas={{ codigo: vistaCodigo, lienzo: vistaLienzo }} nombres={NOMBRES_VISTAS} {ocultas} onFuera={hayVentanas ? (v) => v === "lienzo" && disposicion.sacarAVentana(v) : undefined} />
            {/if}
          </div>
        </div>
      {:else}
        <div class="doc" class:doc--con-lienzo={hayLienzo}>
          {@render vistaCodigo()}
          {#if hayLienzo && vistaEscena}
            <div class="doc__lienzo" data-region="UI-REG-006-lienzo">
              <Lienzo vista={vistaEscena} onIrAlError={irARango} />
            </div>
          {/if}
        </div>
      {/if}
    {:else}
      <div class="ds-vacio" data-estado="UI-EST-002">
        <h1 class="vacio__titulo">{t("vacio.titulo")}</h1>
        <div class="ds-vacio__acciones">
          <Button variant="secondary" onclick={() => mostrar("bienvenida")}>{t("vacio.bienvenida")}</Button>
          <Button variant="secondary" onclick={() => (pedirArchivo = true)}>{t("vacio.abrir")}</Button>
          <Button variant="secondary" onclick={abrirPaleta}>{t("vacio.paleta")}</Button>
        </div>
        <p class="vacio__nota">{t("vacio.ayudaPaleta")}</p>
      </div>
    {/if}
  </main>

  <aside class="ds-workbench__inspector ds-glass-inline" aria-label={t("region.inspector")} hidden={!inspectorVisible} data-region="UI-REG-008">
    {#if estadoLienzo && vistaEscena?.escena}
      <Inspector estado={estadoLienzo} escena={vistaEscena.escena} soloLectura={docActivo?.soloLectura ?? false} />
      {#if edicion && docActivo}
        <InspectorEdicion estado={edicion} {estadoLienzo} escena={vistaEscena.escena} documentoId={docActivo.id} revision={docActivo.revision} soloLectura={docActivo.soloLectura} nombreDe={nombreDocumento} detalle={estadoDbml?.detalle} />
      {/if}
      {#if estadoDbml}<InspectorDbml dbml={estadoDbml} soloLectura={docActivo?.soloLectura ?? false} />{/if}
      {#if lenguajeActivo === "bpmn"}<InspectorBpmn escena={vistaEscena.escena} diagnosticos={vistaEscena.diagnosticos} seleccion={estadoLienzo.seleccion} />{/if}
    {:else}
      <p class="panel__texto">{t("inspector.vacio")}</p>
    {/if}
  </aside>

  <section class="ds-workbench__inferior ds-glass-inline" aria-label={t("region.panelInferior")} hidden={!panelInferiorVisible} data-region="UI-REG-009">
    {#if hayHistorial}
      <div class="inferior__pestanas" role="tablist" aria-label={t("inferior.pestanas")}>
        {#if hayPanelEscena}
          <button type="button" role="tab" id="inferior-problemas" aria-selected={pestanaInferiorActiva === "problemas"} aria-controls="inferior-contenido" onclick={() => (pestanaInferior = "problemas")}>{t("inferior.problemas")}</button>
        {/if}
        <button type="button" role="tab" id="inferior-historial" aria-selected={pestanaInferiorActiva === "historial"} aria-controls="inferior-contenido" onclick={() => (pestanaInferior = "historial")}>{t("historial.pestana")}</button>
      </div>
    {/if}
    {#if pestanaInferiorActiva === "historial" && historial && docActivo}
      <div id="inferior-contenido" role={hayHistorial ? "tabpanel" : undefined} aria-labelledby="inferior-historial" class="inferior__contenido">
        <PanelHistorial
          estado={historial}
          documentoId={docActivo.id}
          revision={docActivo.revision}
          soloLectura={docActivo.soloLectura}
          estadoDocumento={docActivo.estado}
          antesDeCrear={() => espacio.vaciar(docActivo.id)}
        />
      </div>
    {:else if hayPanelEscena && vistaEscena && docActivo}
      <div id="inferior-contenido" role={hayHistorial ? "tabpanel" : undefined} aria-labelledby="inferior-problemas" class="inferior__contenido">
        <PanelEscena vista={vistaEscena} documentoId={docActivo.id} lenguaje={lenguajeActivo} {inactivas} onCancelar={() => void escena.cancelar(docActivo.id)} onIrA={irARango} />
      </div>
    {:else}
      <p class="panel__texto">{t("inferior.vacio")}</p>
    {/if}
  </section>

  <footer class="ds-workbench__estado" aria-label={t("region.estado")} use:region={{ id: "estado", orden: 5 }} data-region="UI-REG-010">
    <div class="ds-workbench__estado-fin" role="status">
      {#if historial && docActivo}
        <Tooltip nombre={t("historial.region")} frase={t("tip.historial")}>
          {#snippet children(globo)}
            <button type="button" class="estado__historial" aria-pressed={historialAbierto} {...globo} onclick={alternarHistorial}>{t("historial.abrir")}</button>
          {/snippet}
        </Tooltip>
      {/if}
      {#if distribucion?.restringido}
        <span class="estado__indicador" data-indicador="restringido" title={t("politica.motivo")}><Icon name="lock" />{t("politica.restringido.titulo")}</span>
      {/if}
      {#if distribucion}
        <IndicadorActualizacion estado={distribucion} />
      {/if}
      <IndicadorRendimiento modo={modoActivo} />
      {#if docActivo?.soloLectura}
        <span class="estado__indicador" data-indicador="solo-lectura"><Icon name="lock" />{t("estado.soloLectura", { motivo: t(motivoClave(docActivo.motivo)) })}</span>
      {/if}
      {#if estado.registro === "suspendido"}
        <span class="estado__indicador"><Icon name="triangle-alert" />{t("estado.registroSuspendido")}</span>
      {/if}
      {#if conexiones}
        <IndicadorEntorno estado={conexiones} />
      {/if}
      {#if avisosPendientes > 0}
        <span class="estado__indicador" data-indicador="avisos-cambio"><Icon name="git-compare" />{t("av.indicador", { n: avisosPendientes })}</span>
      {/if}
      {#if estado.depuracion}
        <span class="estado__indicador" title={t("estado.depuracionAyuda")} data-indicador="depuracion">
          <Icon name="info" />{t("estado.depuracion")}
        </span>
      {/if}
    </div>
  </footer>
</div>

{#if edicion}
  <DialogoDiferencias estado={edicion} nombreDe={nombreDocumento} />
{/if}
<AvisoDuplicado duplicado={espacio.duplicado} onSoloLectura={() => void espacio.abrirEnSoloLectura()} onCancelar={() => espacio.cancelarDuplicado()} />
<AcercaDe
  bind:open={pedirAcerca}
  version={estado.app.version}
  puertos={puertosDistribucion}
  onDiagnostico={puertosDistribucion
    ? () => {
        pedirAcerca = false;
        pedirDiagnostico = true;
      }
    : undefined}
  onBuscarActualizaciones={distribucion?.actualizacion?.disponible ? () => distribucion.buscar() : undefined}
/>
{#if puertosDistribucion}
  <Diagnostico bind:open={pedirDiagnostico} puertos={puertosDistribucion.diagnostico} />
{/if}
<PaletaOrdenes bind:open={pedirPaleta} motivos={motivosOrdenes} onElegir={elegirOrden} />
{#if puertosIntercambio}
  <Exportar
    bind:open={pedirExportar}
    puertos={puertosIntercambio}
    documento={docActivo}
    {motivoSinGrafico}
    dibujoParcial={Boolean(vistaEscena?.escena && !vistaEscena.obsoleta)}
    onPublicar={() => {
      pedirExportar = false;
      abrirPublicacion();
    }}
  />
  <Revision
    bind:open={pedirImportar}
    puertos={puertosIntercambio.importacion}
    restringido={Boolean(distribucion?.restringido)}
    onCreado={(documentoId) => void espacio.abrirDocumento({ documentoId })}
  />
{/if}
{#if puertosIngenieria}
  <AvisoProduccion guarda={guardaProduccion} />

  <Dialog bind:open={pedirComparacion} title={t("cmp.titulo")} closeLabel={t("comun.cancelar")} size="lg">
    {#if docActivo && docActivo.tipo === "dbml"}
      <Comparacion puertos={puertosIngenieria} documentoId={docActivo.id} revision={docActivo.revision} />
    {:else}
      <p class="panel__texto">{t("av.comparacion.sinDocumento")}</p>
    {/if}
  </Dialog>
{/if}
<NuevoDocumento bind:open={pedirNuevo} tipo={tipoNuevo} onCrear={(tipo, conEjemplo) => espacio.nuevo(tipo, conEjemplo ? i18n.idioma : undefined)} />
<NuevoProyecto bind:open={pedirNuevoProyecto} {espacio} onCreado={mostrarExplorador} />
{#if espacio.conversion}
  <ConvertirCarpeta {espacio} conversion={espacio.conversion} onCreado={mostrarExplorador} />
{/if}
{#if pedirAnadir}
  <AnadirAProyecto {espacio} onCerrar={() => (pedirAnadir = false)} />
{/if}
<DialogoRuta bind:open={pedirArchivo} titulo={t("ruta.tituloArchivo")} modo="archivo" onAceptar={abrirRuta} />
<DialogoRuta bind:open={pedirCarpeta} titulo={t("ruta.tituloCarpeta")} modo="carpeta" onAceptar={(r) => espacio.abrirCarpeta(r)} />
<DialogoRuta
  bind:open={pedirDestino}
  titulo={t("ruta.tituloDestino")}
  modo="destino"
  nombre={docActivo?.nombre ?? ""}
  onAceptar={(r) => {
    if (!docActivo) return;
    if (docActivo.estado === "en-conflicto") void espacio.resolverConflicto(docActivo.id, "guardar-como", r);
    else void espacio.guardarComo(docActivo.id, r);
  }}
/>
<DialogoRuta bind:open={pedirRelocalizar} titulo={t("reciente.relocalizar")} modo={relocalizando?.tipo === "reciente" && relocalizando.r.tipo === "proyecto" ? "carpeta" : "archivo"} onAceptar={relocalizar} />
{#if accesoDe}
  <Acceso bind:open={pedirAcceso} proyecto={accesoDe} {espacio} />
{/if}
<Cierre bind:open={pedirCierre} {espacio} documentos={cierreConCambios} todos={cierreDe} onHecho={alCerrar} />

<style>
  .panel {
    padding: var(--space-3) var(--space-4);
  }
  .panel__titulo {
    margin: 0 0 var(--space-3);
    font-size: var(--text-overline-size);
    font-weight: var(--text-overline-weight);
    text-transform: uppercase;
    color: var(--text-secondary);
  }
  .doc__pantalla {
    height: 100%;
  }
  .doc__pantalla[hidden] {
    display: none;
  }
  .inferior__pestanas {
    display: flex;
    gap: var(--space-1);
    padding: var(--space-1) var(--space-2) 0;
  }
  .inferior__pestanas button,
  .estado__historial {
    padding: var(--space-1) var(--space-2);
    border: 0;
    border-bottom: var(--focus-width) solid transparent;
    background: transparent;
    color: var(--text-secondary);
    font: inherit;
    cursor: pointer;
  }
  .inferior__pestanas button[aria-selected="true"],
  .estado__historial[aria-pressed="true"] {
    color: var(--text-primary);
    border-bottom-color: var(--interactive-primary);
  }
  .inferior__pestanas button:focus-visible,
  .estado__historial:focus-visible {
    outline: var(--focus-width) solid var(--focus);
  }
  .inferior__contenido {
    block-size: 100%;
    min-block-size: 0;
  }
  .panel__texto {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .doc {
    display: grid;
    grid-template-rows: minmax(0, 1fr);
    height: 100%;
    min-height: 0;
  }
  .doc--con-lienzo {
    grid-template-rows: minmax(0, 1fr) minmax(0, 1fr);
  }
  .doc--paneles {
    position: relative;
    grid-template-rows: auto minmax(0, 1fr);
  }
  .doc__area {
    min-height: 0;
  }
  .doc__lienzo {
    min-height: 0;
    border-top: 1px solid var(--border);
  }
  .aviso__texto {
    margin: 0 0 var(--space-2);
  }
  .vacio__titulo {
    margin: 0;
    font-size: var(--text-h2-size);
    line-height: var(--text-h2-leading);
    font-weight: var(--text-h2-weight);
  }
  .vacio__nota {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .ds-activitybar__insignia {
    position: absolute;
    top: 0;
    right: 0;
    min-width: var(--space-4);
    padding: 0 var(--space-1);
    border-radius: var(--radius-sm);
    background: var(--surface-button-primary);
    color: var(--surface-raised);
    font-size: var(--text-overline-size);
    line-height: var(--text-body-sm-leading);
  }
  .estado__indicador {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
  }
</style>
