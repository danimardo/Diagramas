<script lang="ts">
  // Raíz de la ventana: fija los puertos, la i18n y el foco, carga el estado y
  // aplica tema, efectos e idioma a <html> (RF-069, RF-092, RF-093, RF-094).
  import { onMount } from "svelte";
  import { fijarAyudasSistema } from "./design-system";
  import Ventana from "./features/ventana/Ventana.svelte";
  import { aplicarAtributos, conEfectosReducidos } from "./shared/apariencia";
  import { crearEstado } from "./shared/estado.svelte";
  import { crearGestorFoco, fijarGestorFoco } from "./shared/focus";
  import { crearTraductor, fijarTraductor } from "./shared/i18n/index.svelte";
  import { fijarPuertos, type Puertos } from "./shared/puertos";
  import { fijarPuertosEspacio, type PuertosEspacio } from "./shared/puertos-espacio";
  import { crearEspacio } from "./features/proyectos/espacio.svelte";
  import { fijarMemoriaVistas } from "./features/lienzo/vista";
  import { fijarPuertosEscena, type PuertosEscena } from "./shared/puertos-escena";
  import { fijarPuertosEditor, type PuertosEditor } from "./shared/puertos-editor";
  import { fijarPuertosLienzo, type PuertosLienzo } from "./shared/puertos-lienzo";
  import { fijarPuertosMermaid, type PuertosMermaid } from "./shared/puertos-mermaid";
  import { fijarPuertosModelo, type PuertosModelo } from "./shared/puertos-modelo";
  import { fijarPuertosEdicion, type PuertosEdicion } from "./shared/puertos-edicion";
  import { fijarPuertosConversion, type PuertosConversion } from "./shared/puertos-conversion";
  import { EstadoEscena } from "./features/escena/escena.svelte";
  import type { PuertosMenu } from "./shared/puertos-menu";
  import type { PuertosDistribucion } from "./shared/puertos-distribucion";
  import type { PuertosIntercambio } from "./shared/puertos-intercambio";
  import type { PuertosRendimiento } from "./shared/puertos-rendimiento";
  import type { PuertosVentanaLienzo } from "./shared/puertos-ventana-lienzo";
  import { EnlaceLienzo } from "./features/paneles/enlace.svelte";
  import { fijarRendimiento, GestorRendimiento } from "./features/rendimiento/rendimiento.svelte";
  import type { PuertosConexiones } from "./shared/puertos-conexiones";
  import type { PuertosMigraciones } from "./shared/puertos-migraciones";
  import type { PuertosIngenieria } from "./shared/puertos-ingenieria";

  interface Props {
    puertos: Puertos;
    puertosEspacio: PuertosEspacio;
    puertosEscena: PuertosEscena;
    puertosEditor: PuertosEditor;
    /** 005 · Complemento visual y distribución; ausente en el arnés aislado (el lienzo cae al listado de 003). */
    puertosLienzo?: PuertosLienzo | undefined;
    /** 006 · Sugerencias, exploración y vistas guardadas del modelo DBML; ausente en el arnés aislado. */
    puertosModelo?: PuertosModelo | undefined;
    /** 010 · Edición bidireccional e historial compartido; ausente en el arnés aislado. */
    puertosEdicion?: PuertosEdicion | undefined;
    /** 007 · Conversión de secuencias; ausente en el arnés aislado. */
    puertosConversion?: PuertosConversion | undefined;
    /** 009 · Familia del documento Mermaid; ausente en el arnés aislado. */
    puertosMermaid?: PuertosMermaid | undefined;
    /** Barra de menú nativa (001 T053); ausente en la server build y en el arnés aislado. */
    puertosMenu?: PuertosMenu | undefined;
    /** 016 · Acerca de, diagnóstico, política y actualizaciones. */
    puertosDistribucion?: PuertosDistribucion | undefined;
    /** 011 · Exportar, publicar e importar. */
    puertosIntercambio?: PuertosIntercambio | undefined;
    /** 017 · Modo de rendimiento; ausente en el arnés aislado. */
    puertosRendimiento?: PuertosRendimiento | undefined;
    /** 005 · El lienzo en otra ventana; ausente en el arnés aislado. */
    puertosVentanaLienzo?: PuertosVentanaLienzo | undefined;
    /** 013 · Conexiones; ausente en el arnés aislado. */
    puertosConexiones?: PuertosConexiones | undefined;
    /** 014 · Ingeniería inversa y avisos; ausente en el arnés aislado. */
    puertosIngenieria?: PuertosIngenieria | undefined;
    /** 015 · Comparación y migraciones; ausente en el arnés aislado. */
    puertosMigraciones?: PuertosMigraciones | undefined;
  }

  let { puertos, puertosEspacio, puertosEscena, puertosMenu, puertosEditor, puertosDistribucion, puertosLienzo, puertosModelo, puertosEdicion, puertosConversion, puertosMermaid, puertosIntercambio, puertosRendimiento, puertosVentanaLienzo, puertosConexiones, puertosIngenieria, puertosMigraciones }: Props = $props();

  // Los puertos se fijan una vez al montar; no cambian durante la vida de la ventana.
  const p = (() => puertos)();
  fijarPuertos(p);
  const pe = (() => puertosEspacio)();
  fijarPuertosEspacio(pe);
  const pesc = (() => puertosEscena)();
  fijarPuertosEscena(pesc);
  fijarPuertosEditor((() => puertosEditor)());
  const pl = (() => puertosLienzo)();
  if (pl) fijarPuertosLienzo(pl);
  const pm = (() => puertosModelo)();
  if (pm) fijarPuertosModelo(pm);
  const ped = (() => puertosEdicion)();
  if (ped) fijarPuertosEdicion(ped);
  const pcv = (() => puertosConversion)();
  if (pcv) fijarPuertosConversion(pcv);
  const pmm = (() => puertosMermaid)();
  if (pmm) fijarPuertosMermaid(pmm);
  const pren = (() => puertosRendimiento)();
  const rendimiento = pren ? new GestorRendimiento(pren) : undefined;
  if (rendimiento) fijarRendimiento(rendimiento);
  const pvl = (() => puertosVentanaLienzo)();
  const enlace = pvl ? new EnlaceLienzo(pvl, "principal") : undefined;
  /** Documento cuyo lienzo está a la vista: su modo decide los efectos de la ventana. */
  let enRendimiento = $state(false);
  const espacio = crearEspacio(pe);
  fijarMemoriaVistas(espacio);
  const escena = new EstadoEscena(pesc);
  const estado = crearEstado(p);
  const i18n = crearTraductor("es");
  fijarTraductor(i18n);
  fijarAyudasSistema(() => ({ cerrarDialogo: i18n.t("tip.cerrarDialogo"), cerrarAviso: i18n.t("tip.cerrarAviso") }));
  const foco = crearGestorFoco(document);
  fijarGestorFoco(foco);

  $effect(() => {
    i18n.fijar(estado.idioma);
    document.documentElement.lang = estado.idioma;
  });

  $effect(() => {
    aplicarAtributos(document.documentElement, conEfectosReducidos(estado.atributos, enRendimiento));
  });

  onMount(() => {
    foco.conectar();
    const liberar = [
      espacio.conectar(),
      rendimiento?.conectar() ?? (() => {}),
      enlace?.conectar() ?? (() => {}),
      p.sistema.alCambiarApariencia(() => void estado.refrescarSistema()),
      p.sistema.alCambiarRegistro((e) => estado.fijarRegistro(e)),
    ];
    const alError = (e: ErrorEvent | PromiseRejectionEvent) => {
      const codigo = "reason" in e ? "promesa-rechazada" : "error";
      void p.registro.registrar("FRT-ERROR-NO-CONTROLADO", { componente: "ventana", codigo }).catch(() => {});
    };
    window.addEventListener("error", alError);
    window.addEventListener("unhandledrejection", alError);
    // El arranque (RF-006) depende de las preferencias: se restaura al tenerlas.
    void estado.cargar().then(() => espacio.restaurarSesion({ inicio: estado.preferencias.inicio }));
    void espacio.comprobarRecuperacion();
    return () => {
      liberar.forEach((f) => f());
      window.removeEventListener("error", alError);
      window.removeEventListener("unhandledrejection", alError);
      foco.desconectar();
      escena.cerrar();
    };
  });
</script>

{#if estado.cargado}
  <Ventana {estado} {espacio} {escena} {puertosMenu} {puertosDistribucion} {puertosIntercambio} {puertosConexiones} {puertosIngenieria} {puertosMigraciones} {rendimiento} {enlace} alCambiarRendimiento={(a) => (enRendimiento = a)} />
{/if}
