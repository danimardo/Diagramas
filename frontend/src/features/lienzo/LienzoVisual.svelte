<script lang="ts">
  // 005 · Lienzo con barra del documento: reorganizar, alinear y distribuir,
  // cuadrícula, minimapa, fijar y formato (UI-DEC-011, UI-SPEC T1 y T3). Dibuja
  // con el motor que registra `motores.ts`.
  import { onMount, untrack } from "svelte";
  import { Button } from "../../design-system";
  import type { EscenaDTO } from "../../shared/contratos-escena";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { ControlesLienzo } from "./controles.svelte";
  import type { EstadoLienzo } from "./estado.svelte";
  import type { EscritorGeometria } from "./geometria-fuente";
  import { alinear, distribuirUniforme, PASO_CUADRICULA, type EjeDistribucion, type ModoAlineacion } from "./geometria";
  import type { Lenguaje } from "./extensiones";
  import { espacioEsMano } from "./mano";
  import MenuBarra from "./MenuBarra.svelte";
  import type { Decoraciones } from "./motor";
  import { disponerSecuencia, lenguajeDeDibujo } from "./secuencia";
  import { motorPara } from "./motores";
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

  const motor = $derived(motorPara(lenguajeDeDibujo(lenguaje, escena)));
  const obsoleta = $derived(escena.estado === "obsoleta");
  const editable = $derived(!soloLectura && !obsoleta);
  const motivo = $derived(soloLectura ? t("lienzo.motivo.soloLectura") : obsoleta ? t("lienzo.motivo.obsoleta") : "");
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
  let portapapeles = $state<Record<string, string> | null>(null);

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

  // Las columnas se dibujan dentro de su tabla: no se alinean, fijan ni estilan (006 RF-055h).
  const columnas = $derived(new Set(escena.elementos.filter((e) => e.tipo === "columna").map((e) => e.id)));
  const seleccionados = $derived(estado.seleccion.ids.filter((id) => cajas.has(id) && !columnas.has(id)));
  const nSel = $derived(seleccionados.length);
  const cajasSel = $derived(seleccionados.map((id) => cajas.get(id)!).filter((c) => !estado.fijados.has(c.id)));

  const opcionesReorganizar = $derived([
    { id: "automatica:todo", texto: t("lienzo.reorg.automaticaTodo") },
    { id: "automatica:seleccion", texto: t("lienzo.reorg.automaticaSel"), deshabilitada: nSel === 0, motivo: t("lienzo.motivo.sinSeleccion") },
    { id: "inteligente:todo", texto: t("lienzo.reorg.inteligenteTodo") },
    { id: "inteligente:seleccion", texto: t("lienzo.reorg.inteligenteSel"), deshabilitada: nSel === 0, motivo: t("lienzo.motivo.sinSeleccion") },
  ]);
  const ALINEAR: ModoAlineacion[] = ["izquierda", "centro-h", "derecha", "arriba", "centro-v", "abajo"];
  const opcionesAlinear = $derived([
    ...ALINEAR.map((m) => ({ id: `alinear:${m}`, texto: t(`lienzo.alinear.${m}` as ClaveTexto), deshabilitada: cajasSel.length < 2, motivo: t("lienzo.motivo.variosElementos") })),
    { id: "distribuir:horizontal", texto: t("lienzo.distribuir.horizontal"), deshabilitada: cajasSel.length < 3, motivo: t("lienzo.motivo.tresElementos") },
    { id: "distribuir:vertical", texto: t("lienzo.distribuir.vertical"), deshabilitada: cajasSel.length < 3, motivo: t("lienzo.motivo.tresElementos") },
  ]);

  async function reorganizar(id: string) {
    const [modo, alcance] = id.split(":") as ["automatica" | "inteligente", "todo" | "seleccion"];
    await estado.reorganizar({ modo, alcance }, escena.revision, escena);
  }
  async function alineacion(id: string) {
    const [tipo, arg] = id.split(":") as [string, string];
    const movs = tipo === "alinear" ? alinear(cajasSel, arg as ModoAlineacion) : distribuirUniforme(cajasSel, arg as EjeDistribucion);
    if (movs.length > 0) await estado.mover(movs, escena);
  }
  async function alElegir(id: string) {
    if (id.startsWith("alinear:") || id.startsWith("distribuir:")) await alineacion(id);
    else await reorganizar(id);
  }

  const todosFijados = $derived(seleccionados.length > 0 && seleccionados.every((id) => estado.fijados.has(id)));
  async function alternarFijado() {
    await estado.fijar(seleccionados, !todosFijados, escena);
  }
  async function restablecerFormato() {
    await estado.aplicar(
      seleccionados.map((id) => ({ tipo: "restablecer" as const, elementoId: id })),
      "restablecer",
      escena,
    );
  }
  function copiarFormato() {
    const id = seleccionados[0];
    const el = estado.complemento?.elementos.find((e) => e.id === id);
    portapapeles = el ? { ...el.ajustes } : {};
  }
  async function pegarFormato() {
    if (!portapapeles) return;
    const cambios = seleccionados.flatMap((id) => Object.entries(portapapeles!).map(([propiedad, valor]) => ({ tipo: "ajuste" as const, elementoId: id, propiedad, valor })));
    await estado.aplicar(cambios, "pegar-formato", escena);
  }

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

  function alTeclear(e: KeyboardEvent) {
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
      copiarFormato();
    } else if (e.ctrlKey && e.altKey && k === "v" && editable) {
      e.preventDefault();
      void pegarFormato();
    }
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
  const calculando = $derived(estado.reorganizacion === "calculando");
</script>

<svelte:window onkeydowncapture={alPulsarEspacio} onkeyup={alSoltarEspacio} onblur={() => (controles.espacio = false)} onpointerdowncapture={() => (focoPorPuntero = true)} />

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div class="visual" role="group" aria-label={t("lienzo.region")} onkeydown={alTeclear} data-motor-id={motor.id}>
  <div class="visual__barra" role="toolbar" aria-label={t("lienzo.barra")}>
    <MenuBarra id="lienzo-reorganizar" etiqueta={t("lienzo.reorganizar")} opciones={opcionesReorganizar} deshabilitado={!editable || calculando} onElegir={(o) => void alElegir(o)} />
    <MenuBarra id="lienzo-alinear" etiqueta={t("lienzo.alinearDistribuir")} opciones={opcionesAlinear} deshabilitado={!editable || !motor.admiteMover || nSel < 2} onElegir={(o) => void alElegir(o)} />
    <Button variant="secondary" size="sm" aria-pressed={todosFijados} disabled={!editable || nSel === 0} onclick={() => void alternarFijado()}>
      {todosFijados ? t("lienzo.soltar") : t("lienzo.fijar")}
    </Button>
    <Button variant="secondary" size="sm" disabled={!editable || nSel === 0} onclick={() => void restablecerFormato()}>{t("lienzo.restablecerFormato")}</Button>
    <Button variant="secondary" size="sm" aria-pressed={controles.cuadricula} onclick={() => (controles.cuadricula = !controles.cuadricula)}>{t("lienzo.cuadricula")}</Button>
    <Button variant="secondary" size="sm" aria-pressed={controles.minimapa} onclick={() => (controles.minimapa = !controles.minimapa)}>{t("lienzo.minimapa")}</Button>
    <!-- La marca y el borde doble muestran el estado sin depender del color. -->
    <Button variant="secondary" size="sm" aria-pressed={controles.mano} title={t("lienzo.mano.ayuda")} style={controles.mano ? "border-style:double;border-width:3px" : ""} onclick={() => controles.alternarMano()}>
      {#if controles.mano}<span aria-hidden="true">✓ </span>{/if}{t("lienzo.mano")}
    </Button>
    <Button variant="secondary" size="sm" title={`${t("lienzo.ajustarVentana")} (Ctrl+0)`} aria-keyshortcuts="Control+0" onclick={() => controles.ajuste++}>{t("lienzo.ajustarVentana")}</Button>
    {#if calculando}
      <Button variant="secondary" size="sm" onclick={() => void estado.cancelarReorganizacion()}>{t("lienzo.cancelarReorganizacion")}</Button>
    {/if}
    {#if !editable && motivo}<span class="visual__motivo">{motivo}</span>{/if}
  </div>

  <div class="visual__estado" role="status">
    {#if calculando}<span data-estado="reorganizando">{t("lienzo.reorganizando")}</span>
    {:else if aviso}<span data-estado="UI-REG-013">{aviso}</span>
    {:else if estado.error}<span data-estado="error" data-codigo={estado.error.codigo}>{t("lienzo.error", { codigo: estado.error.codigo })}</span>{/if}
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
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }
  .visual__barra {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-1) var(--space-2);
    border-bottom: 1px solid var(--border);
  }
  .visual__motivo {
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .visual__estado {
    min-height: var(--space-6);
    padding: 0 var(--space-3);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .visual__motor {
    flex: 1;
    min-height: 0;
    position: relative;
  }
</style>
