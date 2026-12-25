<script lang="ts">
  // 005 · Nodo genérico del motor de grafos: título, líneas de detalle según el
  // nivel por zoom, alfiler de fijado y estilo resuelto de Go.
  import { Handle, NodeResizer, Position, useViewport, type NodeProps } from "@xyflow/svelte";
  import { Icon } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { TAMANO_MINIMO, type Redimension } from "./geometria";
  import { describir, nivelPorZoom, type FormaNodo, type Lenguaje } from "./extensiones";
  import { getContext } from "svelte";
  import { CONTEXTO_NIVEL, type DecoracionNodo, type ElementoEscena, type EstiloElemento, type NivelCompartido } from "./motor";

  interface Datos extends Record<string, unknown> {
    elemento: ElementoEscena;
    hijos: readonly ElementoEscena[];
    decoracion: DecoracionNodo | undefined;
    estilo: EstiloElemento;
    fijado: boolean;
    contenedor: boolean;
    forma?: FormaNodo | undefined;
    lenguaje: Lenguaje | undefined;
    /** 010 RF-116 · Las asas mantienen la proporción. */
    proporcional?: boolean | undefined;
    /** Elementos seleccionados de los que se dibujan dentro del nodo. */
    marcadas?: readonly string[] | undefined;
    /** 010 RF-116 · Sin él, el nodo no se puede redimensionar. */
    alRedimensionar?: ((r: Redimension) => void) | undefined;
  }
  let { id, data, selected = false, width, height }: NodeProps = $props();
  const d = $derived(data as Datos);
  const t = usarTraductor().t;
  const vp = useViewport();
  // El motor de grafos comparte el nivel: leer el zoom aquí haría que cada paso de rueda recorriera todos los nodos.
  const compartido = getContext<NivelCompartido | undefined>(CONTEXTO_NIVEL);
  const nivel = $derived(d.decoracion?.nivel ?? compartido?.valor ?? nivelPorZoom(d.lenguaje, vp.current.zoom));
  const descripcion = $derived(describir(d.lenguaje, d.elemento, d.hijos, { nivel, extra: d.decoracion?.extra }));
  const lineas = $derived(descripcion.lineas ?? []);
  const previa = $derived(Boolean(d.decoracion?.previsualizacion));
  const indicador = $derived(d.decoracion?.indicador);
  const nombre = $derived.by(() => {
    const base = d.fijado ? t("lienzo.fijadoNombre", { nombre: descripcion.titulo }) : descripcion.titulo;
    return previa ? t("lienzo.previsualizacionNombre", { nombre: base }) : base;
  });
</script>

{#if d.alRedimensionar && selected}
  <!-- Un nodo que ya es menor que el mínimo no salta de tamaño al tocar un asa. -->
  <NodeResizer
    minWidth={Math.min(TAMANO_MINIMO, width ?? TAMANO_MINIMO)}
    minHeight={Math.min(TAMANO_MINIMO, height ?? TAMANO_MINIMO)}
    keepAspectRatio={d.proporcional ?? false}
    handleClass="nodo__asa"
    color="var(--focus)"
    onResizeEnd={(_, p) => d.alRedimensionar?.({ id, x: p.x, y: p.y, ancho: p.width, alto: p.height })}
  />
{/if}

<div
  class="nodo"
  class:nodo--sel={selected}
  class:nodo--contenedor={d.contenedor}
  class:nodo--previa={previa}
  class:nodo--resaltado={d.decoracion?.resaltado}
  data-resaltado={d.decoracion?.resaltado ? "1" : undefined}
  class:nodo--circulo={d.forma === "circulo"}
  class:nodo--redondeada={d.forma === "redondeada"}
  data-forma={d.forma}
  data-previsualizacion={previa ? "1" : undefined}
  data-nivel={nivel}
  data-fijado={d.fijado ? "1" : undefined}
  aria-label={nombre}
  style:background={d.contenedor ? undefined : d.estilo.relleno}
  style:border-color={d.contenedor ? undefined : d.estilo.borde}
  style:--contenedor-borde={d.contenedor ? d.estilo.borde : undefined}
  style:border-width={d.estilo.grosor ? `${d.estilo.grosor}px` : undefined}
  style:color={d.estilo.texto}
>
  <!-- Todos «source»: en modo Loose una relación puede llegar a cualquiera de ellos. -->
  <Handle id="izquierda" type="source" position={Position.Left} isConnectable={false} />
  <Handle id="arriba" type="source" position={Position.Top} isConnectable={false} />
  {#if d.forma === "rombo"}
    <svg class="nodo__rombo" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><polygon points="50,1 99,50 50,99 1,50" vector-effect="non-scaling-stroke" /></svg>
  {/if}
  <div class="nodo__cab">
    <span class="nodo__titulo">{descripcion.titulo}</span>
    {#if d.fijado}<span class="nodo__alfiler" title={t("lienzo.fijado")}><Icon name="lock" /></span>{/if}
    {#if d.decoracion?.nivelFijado}<span class="nodo__candado" data-candado="nivel" title={t("lienzo.nivelFijado")}><Icon name="lock" /><span class="nodo__solo-texto">{t("lienzo.nivelFijado")}</span></span>{/if}
  </div>
  {#if previa}<div class="nodo__etiqueta" data-etiqueta="previsualizacion">{t("lienzo.previsualizacion")}</div>{/if}
  {#if nivel !== "esquematico" && descripcion.subtitulo}<div class="nodo__sub">{descripcion.subtitulo}</div>{/if}
  <!-- La fila se selecciona con el ratón (lo atiende el motor); con teclado, desde la vista estructurada. -->
  {#each lineas as l, i (i)}
    {@const elemento = descripcion.ids?.[i]}
    <div class="nodo__linea" class:nodo__linea--elegible={elemento !== undefined} data-columna={elemento} aria-current={elemento !== undefined && d.marcadas?.includes(elemento) ? "true" : undefined}>{l}</div>
  {/each}
  {#if indicador}
    <button type="button" class="nodo__indicador nodrag nopan" aria-label={indicador.nombre} data-indicador="relacionadas" onclick={(e) => { e.stopPropagation(); indicador.alActivar(); }}>{indicador.texto}</button>
  {/if}
  <Handle id="derecha" type="source" position={Position.Right} isConnectable={false} />
  <Handle id="abajo" type="source" position={Position.Bottom} isConnectable={false} />
</div>

<style>
  .nodo {
    box-sizing: border-box;
    width: 100%;
    height: 100%;
    overflow: hidden;
    background: var(--surface-raised);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    font-size: var(--text-body-sm-size);
    color: var(--text-primary);
  }
  .nodo--circulo {
    border-radius: 50%;
    text-align: center;
  }
  .nodo--redondeada {
    border-radius: var(--radius-lg);
  }
  .nodo[data-forma="rombo"] {
    position: relative;
    isolation: isolate;
    border-color: transparent;
    background: transparent !important;
    text-align: center;
  }
  .nodo__rombo {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    fill: var(--surface-raised);
    stroke: var(--border);
    stroke-width: 1px;
    z-index: -1;
  }
  /* Contorno discontinuo con degradados: `border-style: dashed` en un carril de miles de píxeles traza miles de guiones por cuadro (017). */
  .nodo--contenedor {
    --guion: repeating-linear-gradient(90deg, var(--contenedor-borde, var(--border)) 0 var(--space-2), transparent var(--space-2) calc(var(--space-2) + var(--space-1)));
    --guion-v: repeating-linear-gradient(0deg, var(--contenedor-borde, var(--border)) 0 var(--space-2), transparent var(--space-2) calc(var(--space-2) + var(--space-1)));
    border-color: transparent;
    background-color: transparent;
    background-image: var(--guion), var(--guion), var(--guion-v), var(--guion-v);
    background-size: 100% 1px, 100% 1px, 1px 100%, 1px 100%;
    background-position: 0 0, 0 100%, 0 0, 100% 0;
    background-repeat: no-repeat;
    background-origin: border-box;
  }
  .nodo--resaltado {
    outline: var(--focus-width) double var(--status-warning);
    outline-offset: var(--focus-offset);
  }
  .nodo--previa {
    border-style: dashed;
    border-width: var(--focus-width);
    opacity: 0.7;
  }
  .nodo__etiqueta {
    padding: 0 var(--space-2);
    font-style: italic;
    color: var(--text-secondary);
  }
  .nodo__candado {
    display: inline-flex;
  }
  .nodo__solo-texto {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
  .nodo__indicador {
    margin: var(--space-1) var(--space-2);
    padding: 0 var(--space-2);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--surface-sunken);
    color: var(--text-primary);
    font: inherit;
    cursor: pointer;
  }
  .nodo__indicador:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: var(--focus-offset);
  }
  .nodo--sel {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: 1px;
  }
  .nodo__cab {
    display: flex;
    justify-content: space-between;
    gap: var(--space-2);
    padding: var(--space-1) var(--space-2);
    font-weight: 600;
  }
  .nodo__sub,
  .nodo__linea {
    padding: 0 var(--space-2);
    color: var(--text-secondary);
  }
  .nodo__linea--elegible {
    cursor: pointer;
  }
  .nodo__linea[aria-current="true"] {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: calc(-1 * var(--focus-width));
    background: var(--surface-sunken);
    color: var(--text-primary);
    font-weight: 600;
  }
  .nodo__alfiler {
    display: inline-flex;
  }
  :global(.svelte-flow__resize-control.handle.nodo__asa) {
    width: var(--space-3);
    height: var(--space-3);
  }
  /* El objetivo del puntero mide 24×24 px (WCAG 2.5.8) y crece solo hacia fuera del
     nodo: por dentro, arrastrar junto a una esquina sigue moviendo. */
  :global(.svelte-flow__resize-control.handle.nodo__asa::after) {
    content: "";
    position: absolute;
    inset: 0;
  }
  :global(.svelte-flow__resize-control.handle.nodo__asa.top::after) {
    top: calc(-1 * var(--space-3));
  }
  :global(.svelte-flow__resize-control.handle.nodo__asa.bottom::after) {
    bottom: calc(-1 * var(--space-3));
  }
  :global(.svelte-flow__resize-control.handle.nodo__asa.left::after) {
    left: calc(-1 * var(--space-3));
  }
  :global(.svelte-flow__resize-control.handle.nodo__asa.right::after) {
    right: calc(-1 * var(--space-3));
  }
  :global(.svelte-flow__handle) {
    opacity: 0;
    pointer-events: none;
  }
</style>
