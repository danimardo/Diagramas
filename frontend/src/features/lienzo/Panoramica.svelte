<script lang="ts">
  // 017 · Vista panorámica de un grafo grande (RNF-072): cajas y relaciones en un
  // solo lienzo mientras el zoom no permite leer nada. El nombre accesible resume
  // el contenido y remite a la vista estructurada; no hay nodos enfocables.
  import { useViewport } from "@xyflow/svelte";
  import { onMount } from "svelte";
  import { dibujarPanoramica, elementoEn, type ColoresPanoramica, type NodoPanoramico } from "./panoramica";

  interface Props {
    nodos: readonly NodoPanoramico[];
    /** `x1,y1,x2,y2` consecutivos de cada relación. */
    segmentos: readonly number[];
    seleccionados: ReadonlySet<string>;
    nombre: string;
    indicador: string;
  }
  let { nodos, segmentos, seleccionados, nombre, indicador }: Props = $props();

  const vp = useViewport();
  let lienzo: HTMLCanvasElement;
  let raiz: HTMLDivElement;
  let ancho = $state(0);
  let alto = $state(0);
  let colores = $state<ColoresPanoramica>({ relleno: "", borde: "", relacion: "", seleccion: "" });
  let pendiente = 0;
  /** El lienzo no entiende variables CSS ni `light-dark()`: se resuelven al leer el tema. */
  let resolver = $state<(c: string) => string>((c) => c);

  /** Colores del tema vigente: los tokens son los únicos valores de color permitidos. */
  function leerColores() {
    const e = getComputedStyle(lienzo);
    const v = (n: string) => e.getPropertyValue(n).trim();
    const oscuro = document.documentElement.dataset.theme === "dark";
    // eslint-disable-next-line svelte/prefer-svelte-reactivity -- caché de este tema, no se dibuja
    const vistos = new Map<string, string>();
    resolver = (c) => {
      let r = vistos.get(c);
      if (r === undefined) {
        const variable = /^var\((--[\w-]+)\)$/.exec(c)?.[1];
        const porTema = /^light-dark\((#\w+), (#\w+)\)$/.exec(c);
        r = variable ? v(variable) : porTema ? porTema[oscuro ? 2 : 1]! : c;
        vistos.set(c, r);
      }
      return r;
    };
    colores = { relleno: v("--surface-raised"), borde: v("--border-strong"), relacion: v("--text-secondary"), seleccion: v("--focus") };
  }

  onMount(() => {
    leerColores();
    const obs = new ResizeObserver(([e]) => {
      ancho = Math.round(e?.contentRect.width ?? 0);
      alto = Math.round(e?.contentRect.height ?? 0);
    });
    obs.observe(lienzo);
    // El cambio de tema altera los atributos de la raíz.
    const tema = new MutationObserver(leerColores);
    tema.observe(document.documentElement, { attributes: true });
    return () => {
      obs.disconnect();
      tema.disconnect();
      cancelAnimationFrame(pendiente);
    };
  });

  // Un dibujo por cuadro como máximo, aunque lleguen varios cambios.
  $effect(() => {
    const v = vp.current;
    const res = resolver;
    const [n, s, sel, c, w, h] = [nodos.map((x) => (x.color ? { ...x, color: res(x.color) } : x)), segmentos, seleccionados, colores, ancho, alto];
    if (!w || !h) return;
    cancelAnimationFrame(pendiente);
    pendiente = requestAnimationFrame(() => {
      const dpr = window.devicePixelRatio || 1;
      if (lienzo.width !== Math.round(w * dpr) || lienzo.height !== Math.round(h * dpr)) {
        lienzo.width = Math.round(w * dpr);
        lienzo.height = Math.round(h * dpr);
      }
      const ctx = lienzo.getContext("2d");
      if (ctx) dibujarPanoramica(ctx, { ancho: w, alto: h, dpr }, v, n, s, sel, c);
      // Lo usa la medida de apertura (017): el primer dibujo de la panorámica.
      raiz.dataset.listo = "1";
    });
  });

  /** Elemento bajo un punto de la pantalla, para elegirlo con un clic. */
  export function bajo(clientX: number, clientY: number): string | undefined {
    const r = lienzo.getBoundingClientRect();
    return elementoEn(nodos, vp.current, clientX - r.left, clientY - r.top);
  }
</script>

<div bind:this={raiz} class="panoramica" role="img" aria-label={nombre} data-panoramica="1">
  <canvas bind:this={lienzo} aria-hidden="true"></canvas>
</div>
<p class="panoramica__indicador" role="status">{indicador}</p>

<style>
  .panoramica {
    position: absolute;
    inset: 0;
    pointer-events: none;
  }
  canvas {
    display: block;
    width: 100%;
    height: 100%;
  }
  .panoramica__indicador {
    position: absolute;
    left: var(--space-3);
    bottom: var(--space-3);
    margin: 0;
    padding: var(--space-1) var(--space-2);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--surface-sunken);
    color: var(--text-primary);
    font-size: var(--text-body-sm-size);
    pointer-events: none;
  }
</style>
