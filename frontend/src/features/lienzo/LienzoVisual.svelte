<script lang="ts">
  // 005 · Lienzo del diagrama: atajos, avisos de estado y el motor que registra
  // `motores.ts`. Sus controles están en la cinta (features/cinta, RF-152).
  import { onMount, untrack } from "svelte";
  import type { EscenaDTO } from "../../shared/contratos-escena";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { ControlesLienzo } from "./controles.svelte";
  import type { EstadoLienzo } from "./estado.svelte";
  import type { EscritorGeometria } from "./geometria-fuente";
  import { AccionesLienzo } from "./acciones.svelte";
  import { PASO_CUADRICULA } from "./geometria";
  import type { Lenguaje } from "./extensiones";
  import { espacioEsMano } from "./mano";
  import type { Decoraciones } from "./motor";
  import { disponerSecuencia } from "./secuencia";
  import { MedidorFps } from "../rendimiento/medidor";
  import { usarRendimiento } from "../rendimiento/rendimiento.svelte";

  interface Props {
    estado: EstadoLienzo;
    escena: EscenaDTO;
    lenguaje: Lenguaje | undefined;
    /** Sin permiso de escritura (RF-ACL): se puede mirar y seleccionar, no mover. */
    soloLectura?: boolean;
    /** Adornos de los nodos que aporta una funcionalidad (006). */
    decoraciones?: Decoraciones | undefined;
    /** 010 T023 · Con ella, en BPMN la geometría con DI se escribe en el archivo. */
    edicion?: { escritorDe(documentoId: string, titulo: string): EscritorGeometria } | null | undefined;
    /** RF-152 · Mano, cuadrícula, minimapa y ajuste, compartidos con la cinta. */
    controles?: ControlesLienzo | undefined;
  }
  let { estado, escena, lenguaje, soloLectura = false, decoraciones, edicion, controles = new ControlesLienzo() }: Props = $props();
  const i18n = usarTraductor();
  const t = i18n.t;

  const acciones = new AccionesLienzo(() => ({ estado, escena, lenguaje, soloLectura, controles, t }));
  const motor = $derived(acciones.motor);
  const editable = $derived(acciones.editable);
  const motivo = $derived(acciones.motivo);
  const cajas = $derived(estado.cajas(escena));
  // 010 T022 · En una secuencia, la separación y la anchura guardadas recolocan la escena entera.
  const ajustes = $derived(new Map((estado.complemento?.elementos ?? []).map((e) => [e.id, { x: e.x, ancho: e.ancho }])));
  const dibujo = $derived(motor.id === "konva" ? disponerSecuencia(escena, cajas, ajustes) : { escena, cajas });
  // RF-116: las matrices de DBML y BPMN lo admiten; Mermaid calcula la distribución.
  const redimensionable = $derived(lenguaje === "dbml" || lenguaje === "bpmn");

  $effect(() => {
    estado.escritor = lenguaje === "bpmn" && edicion ? edicion.escritorDe(estado.documentoId, t("edicion.geometria.titulo")) : undefined;
  });

  let movimientoReducido = $state(false);
  let zona = $state<HTMLDivElement>();
  let punteroEncima = false;
  let focoPorPuntero = false;
  let aviso = $state("");

  onMount(() => {
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const act = () => (movimientoReducido = mq.matches || document.documentElement.dataset.motion === "off");
    act();
    mq.addEventListener("change", act);
    const obs = new MutationObserver(act);
    obs.observe(document.documentElement, { attributes: true, attributeFilter: ["data-motion"] });
    return () => {
      mq.removeEventListener("change", act);
      obs.disconnect();
    };
  });

  $effect(() => {
    const e = escena;
    untrack(() => void estado.cargar(e));
  });

  // Confirmación transitoria de la reorganización (UI-REG-013).
  $effect(() => {
    if (estado.aplicadas === 0) return;
    aviso = t("lienzo.reorganizado");
    const h = setTimeout(() => (aviso = ""), 6000);
    return () => clearTimeout(h);
  });

  function alPulsarEspacio(e: KeyboardEvent) {
    if (e.key === "Tab") focoPorPuntero = false;
    if (e.code !== "Space" || e.ctrlKey || e.altKey || e.metaKey || !zona) return;
    if (!controles.espacio && !espacioEsMano(e.target, { lienzo: zona, punteroEncima, focoPorPuntero })) return;
    e.preventDefault(); // ni desplaza la página ni activa el botón que quedara enfocado
    controles.espacio = true;
  }
  function alSoltarEspacio(e: KeyboardEvent) {
    if (e.code !== "Space" || !controles.espacio) return;
    e.preventDefault();
    controles.espacio = false;
  }
  /**
   * Arrastrar no mueve el foco: tras el gesto, si sigue fuera del lienzo (el
   * editor), se trae aquí, o Espacio y los atajos actuarían allí.
   */
  function enfocar() {
    if (zona && !zona.contains(document.activeElement)) zona.focus({ preventScroll: true });
  }

  // 017 · Muestras de FPS mientras se navega por el lienzo (RNF-072).
  const rendimiento = usarRendimiento();
  const medidor = rendimiento ? new MedidorFps((m) => void rendimiento.enviar(escena.documentoId, m)) : undefined;
  onMount(() => () => medidor?.parar());
  function medirFluidez(nodo: HTMLElement) {
    if (!medidor) return;
    const gesto = () => medidor.actividad();
    const arrastre = (e: PointerEvent) => {
      if (e.buttons !== 0) medidor.actividad();
    };
    nodo.addEventListener("wheel", gesto, { passive: true, capture: true });
    nodo.addEventListener("pointermove", arrastre, { passive: true, capture: true });
    return {
      destroy() {
        nodo.removeEventListener("wheel", gesto, { capture: true });
        nodo.removeEventListener("pointermove", arrastre, { capture: true });
      },
    };
  }

  const Motor = $derived(motor.componente);
  /** El botón central desplaza el lienzo; sin esto, el navegador activa además su desplazamiento automático y se traga la tecla siguiente. */
  function sinDesplazamientoAutomatico(nodo: HTMLElement) {
    const evitar = (e: MouseEvent) => {
      if (e.button === 1) e.preventDefault();
    };
    nodo.addEventListener("mousedown", evitar, true);
    return { destroy: () => nodo.removeEventListener("mousedown", evitar, true) };
  }
  const calculando = $derived(acciones.calculando);
</script>

<svelte:window onkeydowncapture={alPulsarEspacio} onkeyup={alSoltarEspacio} onblur={() => (controles.espacio = false)} onpointerdowncapture={() => (focoPorPuntero = true)} />

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div class="visual" role="group" aria-label={t("lienzo.region")} onkeydown={(e) => acciones.teclear(e)} data-motor-id={motor.id}>
  <div class="visual__estado" role="status">
    {#if calculando}<span data-estado="reorganizando">{t("lienzo.reorganizando")}</span>
    {:else if aviso}<span data-estado="UI-REG-013">{aviso}</span>
    {:else if estado.error}<span data-estado="error" data-codigo={estado.error.codigo}>{t("lienzo.error", { codigo: estado.error.codigo })}</span>
    {:else if !editable && motivo}<span>{motivo}</span>{/if}
  </div>

  <div
    bind:this={zona}
    class="visual__motor"
    role="presentation"
    tabindex="-1"
    use:sinDesplazamientoAutomatico
    use:medirFluidez
    onpointerupcapture={enfocar}
    onpointerenter={() => (punteroEncima = true)}
    onpointerleave={() => (punteroEncima = false)}
    data-movimiento-reducido={movimientoReducido ? "1" : "0"}
    data-mano={controles.espacio ? "1" : "0"}
    data-arrastre={controles.arrastre}
  >
    <!-- El motor encuadra una sola vez, al montarse: con las posiciones guardadas, no con las de la escena. -->
    {#if estado.leido}
      <Motor
        {lenguaje}
        escena={dibujo.escena}
        cajas={dibujo.cajas}
        fijados={estado.fijados}
        estilos={estado.estilos}
        seleccion={estado.seleccion}
        cuadricula={controles.cuadricula ? PASO_CUADRICULA : null}
        minimapa={controles.minimapa}
        arrastre={controles.arrastre}
        ajuste={controles.ajuste}
        {movimientoReducido}
        {editable}
        {decoraciones}
        {redimensionable}
        onRedimensionar={(r) => void estado.redimensionar(r, escena)}
        onMover={(m) => void estado.mover(m, escena)}
      />
    {/if}
  </div>
</div>

<style>
  .visual {
    position: relative;
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }
  /* Encima del dibujo: ni le quita alto ni lo mueve al aparecer. */
  .visual__estado {
    position: absolute;
    inset: 0 auto auto 0;
    z-index: 5;
    pointer-events: none;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .visual__estado > span {
    display: block;
    margin: var(--space-2);
    padding: var(--space-1) var(--space-3);
    border-radius: var(--radius-sm);
    background: var(--surface-raised);
  }
  .visual__motor {
    flex: 1;
    min-height: 0;
    position: relative;
  }
</style>
