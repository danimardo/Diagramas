<script lang="ts">
  // 005 · Parte del motor de grafos que necesita el contexto de @xyflow/svelte:
  // minimapa operable con flechas (PAR-015) y centrado en el elemento pedido.
  import { getViewportForBounds, MiniMap, useSvelteFlow } from "@xyflow/svelte";
  import { onMount, untrack } from "svelte";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { mismaVista, seVeBastante, type Tamano } from "./encuadre";
  import type { Caja, Limites } from "./geometria";
  import type { Seleccion } from "./seleccion.svelte";
  import { usarMemoriaVistas, type VistaLienzo } from "./vista";

  interface Props {
    documentoId: string;
    seleccion: Seleccion;
    /** Caja del nodo que dibuja un elemento, esté o no cargado (017). */
    cajaDe: (id: string) => Caja | undefined;
    minimapa: boolean;
    movimientoReducido: boolean;
    /** Tamaño actual del lienzo: cambia cuando llega tarde una barra o un panel, o al redimensionar. */
    medida: Tamano;
    zoomMinimo: number;
    zoomMaximo: number;
    /** Cada valor nuevo (> 0) pide encuadrar `limitesTodo()`: sin nodos montados @xyflow no puede hacerlo por su cuenta. */
    encuadre: number;
    /** Cada valor nuevo es la orden «Ajustar a la ventana» (RF-137). */
    ajuste: number;
    /** Vista guardada con la que se montó el motor. */
    guardada: VistaLienzo | undefined;
    limitesTodo: () => Limites;
    cajasNodos: () => Caja[];
    tamano: () => Tamano;
    /** Contenedor del motor, para saber cuándo actúa la persona. */
    raiz: () => HTMLElement;
  }
  let { documentoId, seleccion, cajaDe, minimapa, movimientoReducido, medida, zoomMinimo, zoomMaximo, encuadre, ajuste, guardada, limitesTodo, cajasNodos, tamano, raiz }: Props = $props();
  const t = usarTraductor().t;
  const flujo = useSvelteFlow();
  const duracion = $derived(movimientoReducido ? 0 : 200);

  // Con las flechas, el minimapa desplaza la vista una décima del área visible.
  function alTeclear(e: KeyboardEvent) {
    const paso = e.shiftKey ? 0.5 : 0.1;
    const dx = e.key === "ArrowLeft" ? -1 : e.key === "ArrowRight" ? 1 : 0;
    const dy = e.key === "ArrowUp" ? -1 : e.key === "ArrowDown" ? 1 : 0;
    if (!dx && !dy) return;
    e.preventDefault();
    const v = flujo.getViewport();
    const caja = (e.currentTarget as HTMLElement).closest(".svelte-flow")?.getBoundingClientRect();
    const w = caja?.width ?? 800;
    const h = caja?.height ?? 600;
    void flujo.setViewport({ x: v.x - dx * w * paso, y: v.y - dy * h * paso, zoom: v.zoom }, { duration: duracion });
  }

  /** Repite `paso` en cada cuadro hasta que devuelva true; el lienzo puede no tener medidas todavía. */
  function cuandoSePueda(paso: () => boolean | Promise<boolean>): () => void {
    let h = 0;
    let intentos = 0;
    let vivo = true;
    const intentar = async () => {
      if (!(await paso()) && vivo && intentos++ < 120) h = requestAnimationFrame(() => void intentar());
    };
    h = requestAnimationFrame(() => void intentar());
    return () => {
      vivo = false;
      cancelAnimationFrame(h);
    };
  }

  // RF-135 · La vista encuadrada lo sigue estando mientras la persona no la mueva.
  let encuadrada: VistaLienzo | undefined;
  let animando = false;
  /** Cada acción de la persona caduca los encuadres ya pedidos y no aplicados. */
  let turno = 0;
  function soltar() {
    turno++;
    animando = false;
  }
  const TECLAS_DE_VISTA = /^(Arrow|Page|Home$|End$|[+=-]$)/;
  function alActuar(e: Event) {
    const destino = e.target as Element;
    if (!raiz()?.contains(destino) || !destino.closest(".svelte-flow")) return;
    if (e instanceof KeyboardEvent && !TECLAS_DE_VISTA.test(e.key)) return;
    soltar();
  }

  /** Todo el diagrama a la vista y centrado, también lo que no está montado (017). */
  function encajar(duration: number): () => void {
    const pedido = turno;
    return cuandoSePueda(async () => {
      if (pedido !== turno) return true;
      const l = limitesTodo();
      const tam = tamano();
      if (l.ancho <= 0 || l.alto <= 0 || tam.ancho <= 0 || tam.alto <= 0) return false;
      // El margen es un porcentaje: un número, en @xyflow 2.1, son píxeles.
      const v = getViewportForBounds({ x: l.x, y: l.y, width: l.ancho, height: l.alto }, tam.ancho, tam.alto, zoomMinimo, zoomMaximo, "5%");
      encuadrada = v;
      animando = duration > 0;
      const puesta = await flujo.setViewport(v, { duration });
      if (encuadrada === v) animando = false;
      // Con animación, false es que otro movimiento la interrumpió: repetirla lo desharía.
      return puesta || duration > 0;
    });
  }

  // El lienzo puede tomar su tamaño definitivo después de encuadrar.
  $effect(() => {
    void [medida.ancho, medida.alto];
    return untrack(() => (encuadrada && (animando || mismaVista(flujo.getViewport(), encuadrada)) ? encajar(0) : undefined));
  });

  /** RF-135 · Una vista repuesta que muestra menos del 10 % de los elementos se cambia por el diagrama entero. */
  function revisar(v: VistaLienzo): () => void {
    let parar = () => {};
    const pedido = turno;
    const dejar = cuandoSePueda(() => {
      if (pedido !== turno) return true;
      const tam = tamano();
      if (tam.ancho <= 0 || tam.alto <= 0) return false;
      if (!seVeBastante(cajasNodos(), v, tam)) parar = encajar(0);
      return true;
    });
    return () => {
      dejar();
      parar();
    };
  }
  onMount(() => (guardada ? revisar(guardada) : encajar(0)));

  // Al cambiar de documento, el mismo lienzo vuelve a la vista que tenía el nuevo (002 RF-006).
  const vistas = usarMemoriaVistas();
  let visto = untrack(() => documentoId);
  $effect(() => {
    const id = documentoId;
    if (id === visto) return;
    visto = id;
    return untrack(() => {
      const v = vistas?.vistaLienzo(id);
      encuadrada = undefined;
      if (!v) return encajar(0);
      void flujo.setViewport(v, { duration: 0 });
      return revisar(v);
    });
  });

  // Encuadre del modelo entero de la panorámica (017).
  $effect(() => {
    if (encuadre === 0) return;
    return untrack(() => encajar(0));
  });

  let ajusteVisto = untrack(() => ajuste);
  $effect(() => {
    if (ajuste === ajusteVisto) return;
    ajusteVisto = ajuste;
    return untrack(() => encajar(duracion));
  });

  // Centrar el elemento que la vista estructurada pide mostrar (RF-105).
  $effect(() => {
    const r = seleccion.revelar;
    if (!r) return;
    untrack(() => {
      const c = cajaDe(r.id);
      // Sin zoom, @xyflow salta al máximo: se conserva el actual si se lee bien.
      if (!c) return;
      // Ir a un elemento es mover la vista: deja de estar encuadrada (RF-135),
      // o el cambio de tamaño del lienzo desharía el acercamiento.
      encuadrada = undefined;
      soltar();
      void flujo.setCenter(c.x + c.ancho / 2, c.y + c.alto / 2, { duration: duracion, zoom: Math.max(flujo.getViewport().zoom, 0.5) });
    });
  });
</script>

<svelte:window onwheelcapture={alActuar} onpointerdowncapture={alActuar} onkeydowncapture={alActuar} />

{#if minimapa}
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <div class="minimapa" role="group" aria-label={`${t("lienzo.minimapa")} · ${t("lienzo.minimapa.ayuda")}`} tabindex="0" onkeydown={alTeclear} data-testid="minimapa">
    <MiniMap pannable zoomable ariaLabel={null} />
  </div>
{/if}

<style>
  .minimapa {
    position: absolute;
    right: var(--space-3);
    bottom: var(--space-3);
    z-index: 5;
    border-radius: var(--radius-sm);
  }
  .minimapa:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: var(--focus-offset);
  }
  .minimapa :global(.svelte-flow__minimap) {
    position: static;
    margin: 0;
  }
</style>
