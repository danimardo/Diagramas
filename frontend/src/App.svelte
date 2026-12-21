<script lang="ts">
  // Raíz de la ventana: fija los puertos, la i18n y el foco, carga el estado y
  // aplica tema, efectos e idioma a <html> (RF-069, RF-092, RF-093, RF-094).
  import { onMount } from "svelte";
  import Ventana from "./features/ventana/Ventana.svelte";
  import { aplicarAtributos } from "./shared/apariencia";
  import { crearEstado } from "./shared/estado.svelte";
  import { crearGestorFoco, fijarGestorFoco } from "./shared/focus";
  import { crearTraductor, fijarTraductor } from "./shared/i18n/index.svelte";
  import { fijarPuertos, type Puertos } from "./shared/puertos";
  import { fijarPuertosEspacio, type PuertosEspacio } from "./shared/puertos-espacio";
  import { crearEspacio } from "./features/proyectos/espacio.svelte";
  import { fijarPuertosEscena, type PuertosEscena } from "./shared/puertos-escena";
  import { fijarPuertosEditor, type PuertosEditor } from "./shared/puertos-editor";
  import { fijarPuertosLienzo, type PuertosLienzo } from "./shared/puertos-lienzo";
  import { fijarPuertosMermaid, type PuertosMermaid } from "./shared/puertos-mermaid";
  import { fijarPuertosModelo, type PuertosModelo } from "./shared/puertos-modelo";
  import { EstadoEscena } from "./features/escena/escena.svelte";
  import type { PuertosMenu } from "./shared/puertos-menu";
  import type { PuertosDistribucion } from "./shared/puertos-distribucion";
  import type { PuertosIntercambio } from "./shared/puertos-intercambio";
  import type { PuertosConexiones } from "./shared/puertos-conexiones";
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
    /** 009 · Familia del documento Mermaid; ausente en el arnés aislado. */
    puertosMermaid?: PuertosMermaid | undefined;
    /** Barra de menú nativa (001 T053); ausente en la server build y en el arnés aislado. */
    puertosMenu?: PuertosMenu | undefined;
    /** 016 · Acerca de, diagnóstico, política y actualizaciones. */
    puertosDistribucion?: PuertosDistribucion | undefined;
    /** 011 · Exportar, publicar e importar. */
    puertosIntercambio?: PuertosIntercambio | undefined;
    /** 013 · Conexiones; ausente en el arnés aislado. */
    puertosConexiones?: PuertosConexiones | undefined;
    /** 014 · Ingeniería inversa y avisos; ausente en el arnés aislado. */
    puertosIngenieria?: PuertosIngenieria | undefined;
  }

  let { puertos, puertosEspacio, puertosEscena, puertosMenu, puertosEditor, puertosDistribucion, puertosLienzo, puertosModelo, puertosMermaid, puertosIntercambio, puertosConexiones, puertosIngenieria }: Props = $props();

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
  const pmm = (() => puertosMermaid)();
  if (pmm) fijarPuertosMermaid(pmm);
  const espacio = crearEspacio(pe);
  const escena = new EstadoEscena(pesc);
  const estado = crearEstado(p);
  const i18n = crearTraductor("es");
  fijarTraductor(i18n);
  const foco = crearGestorFoco(document);
  fijarGestorFoco(foco);

  $effect(() => {
    i18n.fijar(estado.idioma);
    document.documentElement.lang = estado.idioma;
  });

  $effect(() => {
    aplicarAtributos(document.documentElement, estado.atributos);
  });

  onMount(() => {
    foco.conectar();
    const liberar = [
      espacio.conectar(),
      p.sistema.alCambiarApariencia(() => void estado.refrescarSistema()),
      p.sistema.alCambiarRegistro((e) => estado.fijarRegistro(e)),
    ];
    const alError = (e: ErrorEvent | PromiseRejectionEvent) => {
      const codigo = "reason" in e ? "promesa-rechazada" : "error";
      void p.registro.registrar("FRT-ERROR-NO-CONTROLADO", { componente: "ventana", codigo }).catch(() => {});
    };
    window.addEventListener("error", alError);
    window.addEventListener("unhandledrejection", alError);
    void estado.cargar();
    void espacio.comprobarRecuperacion();
    void espacio.restaurarSesion();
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
  <Ventana {estado} {espacio} {escena} {puertosMenu} {puertosDistribucion} {puertosIntercambio} {puertosConexiones} {puertosIngenieria} />
{/if}
