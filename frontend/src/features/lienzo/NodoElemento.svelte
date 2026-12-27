<script lang="ts">
  // 005 · Nodo genérico del motor de grafos: título, líneas de detalle según el
  // nivel por zoom, alfiler de fijado y estilo resuelto de Go.
  import { Handle, NodeResizer, Position, useViewport, type NodeProps } from "@xyflow/svelte";
  import { Icon } from "../../design-system";
  import Mascara from "../../design-system/icons/Mascara.svelte";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { colorCss, describirCampo, ICONO_FAMILIA, MARCAS } from "./campo";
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
  const tarjeta = $derived(Boolean(descripcion.tarjeta));
  // 006 RF-054e · El ajuste manual o la regla mandan sobre el color que trae la escena.
  const color = $derived(d.estilo.acento ?? colorCss(d.elemento.color, d.elemento.colorOscuro));
  const zona = $derived(d.contenedor && color !== undefined);
  const campos = $derived(descripcion.campos ?? []);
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

{#if tarjeta && previa}<div class="nodo__aviso" data-etiqueta="previsualizacion">{t("lienzo.previsualizacion")}</div>{/if}
<div
  class="nodo"
  class:nodo--sel={selected}
  class:nodo--tarjeta={tarjeta}
  class:nodo--crece={tarjeta && nivel === "detallado"}
  class:nodo--contenedor={d.contenedor}
  class:nodo--zona={zona}
  class:nodo--previa={previa}
  class:nodo--resaltado={d.decoracion?.resaltado}
  data-resaltado={d.decoracion?.resaltado ? "1" : undefined}
  class:nodo--circulo={d.forma === "circulo"}
  class:nodo--redondeada={d.forma === "redondeada"}
  data-forma={d.forma}
  data-previsualizacion={previa ? "1" : undefined}
  data-nivel={nivel}
  data-fijado={d.fijado ? "1" : undefined}
  data-color={tarjeta || zona ? (d.estilo.acento ?? d.elemento.color) : undefined}
  aria-label={nombre}
  style:--acento={color}
  style:--cabecera={d.estilo.rellenoPropio}
  style:background={d.contenedor ? undefined : d.estilo.relleno}
  style:border-color={d.contenedor || tarjeta ? undefined : d.estilo.borde}
  style:--borde={tarjeta ? d.estilo.borde : undefined}
  style:--contenedor-borde={d.contenedor ? d.estilo.borde : undefined}
  style:border-width={d.estilo.grosor && !tarjeta ? `${d.estilo.grosor}px` : undefined}
  style:color={d.estilo.texto}
>
  <!-- Todos «source»: en modo Loose una relación puede llegar a cualquiera de ellos. -->
  <Handle id="izquierda" type="source" position={Position.Left} isConnectable={false} />
  <Handle id="arriba" type="source" position={Position.Top} isConnectable={false} />
  {#if d.forma === "rombo"}
    <svg class="nodo__rombo" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><polygon points="50,1 99,50 50,99 1,50" vector-effect="non-scaling-stroke" /></svg>
  {/if}
  <div class="nodo__cab">
    {#if zona}<span class="nodo__capas"><Mascara name="layers" /></span>{/if}
    {#if tarjeta && descripcion.icono}<span class="nodo__simbolo"><Mascara name={descripcion.icono} /></span><span class="nodo__solo-texto">{descripcion.subtitulo}</span>{/if}
    <span class="nodo__titulo" title={tarjeta || zona ? descripcion.titulo : undefined}>{descripcion.titulo}</span>
    {#if d.fijado}<span class="nodo__alfiler" title={t("lienzo.fijado")}><Icon name="lock" /></span>{/if}
    {#if d.decoracion?.nivelFijado}<span class="nodo__candado" data-candado="nivel" title={t("lienzo.nivelFijado")}><Icon name="lock" /><span class="nodo__solo-texto">{t("lienzo.nivelFijado")}</span></span>{/if}
  </div>
  {#if previa && !tarjeta}<div class="nodo__etiqueta" data-etiqueta="previsualizacion">{t("lienzo.previsualizacion")}</div>{/if}
  <!-- La fila se selecciona con el ratón (lo atiende el motor); con teclado, desde la vista estructurada. -->
  {#if tarjeta}
    <div role="list">
      {#each campos as c (c.id)}
        {@const texto = describirCampo(c, t)}
        {@const elegible = c.elegible !== false}
        <div role="listitem" class="nodo__campo" class:nodo__linea--elegible={elegible} class:nodo__campo--pk={c.pk} data-columna={elegible ? c.id : undefined} data-familia={c.familia} aria-label={texto} title={texto} aria-current={d.marcadas?.includes(c.id) ? "true" : undefined}>
          {#if !c.sinIcono}<span class="nodo__icono" data-familia={c.familia} aria-hidden="true"><Mascara name={ICONO_FAMILIA[c.familia]} /></span>{/if}
          <span class="nodo__nombre" aria-hidden="true">{c.nombre}</span>
          {#if c.extra}<span class="nodo__extra" aria-hidden="true">{c.extra}</span>{/if}
          {#each MARCAS as m (m.marca)}
            {#if c[m.marca]}<span class="nodo__marca" data-marca={m.marca} aria-hidden="true"><Mascara name={m.icono} /></span>{/if}
          {/each}
          {#if c.tipo}<span class="nodo__tipo" aria-hidden="true"><span class="nodo__tipo-nombre">{c.tipo}</span>{c.nulable ? "?" : ""}</span>{/if}
        </div>
      {/each}
    </div>
    {#each descripcion.lineas ?? [] as l, i (i)}<div class="nodo__linea">{l}</div>{/each}
    {#if nivel === "detallado" && descripcion.subtitulo && !descripcion.icono}<div class="nodo__sub">{descripcion.subtitulo}</div>{/if}
  {:else}
    {#if nivel !== "esquematico" && descripcion.subtitulo}<div class="nodo__sub">{descripcion.subtitulo}</div>{/if}
    {#each lineas as l, i (i)}
      {@const elemento = descripcion.ids?.[i]}
      <div class="nodo__linea" class:nodo__linea--elegible={elemento !== undefined} data-columna={elemento} aria-current={elemento !== undefined && d.marcadas?.includes(elemento) ? "true" : undefined}>{l}</div>
    {/each}
  {/if}
  {#if indicador && !tarjeta}
    <button type="button" class="nodo__indicador nodrag nopan" aria-label={indicador.nombre} data-indicador="relacionadas" onclick={(e) => { e.stopPropagation(); indicador.alActivar(); }}>{indicador.texto}</button>
  {/if}
  <Handle id="derecha" type="source" position={Position.Right} isConnectable={false} />
  <Handle id="abajo" type="source" position={Position.Bottom} isConnectable={false} />
</div>
<!-- La tarjeta recorta lo que no cabe en su geometría: el indicador va debajo de ella. -->
{#if indicador && tarjeta}
  <button type="button" class="nodo__indicador nodo__indicador--fuera nodrag nopan" aria-label={indicador.nombre} data-indicador="relacionadas" onclick={(e) => { e.stopPropagation(); indicador.alActivar(); }}>{indicador.texto}</button>
{/if}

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
  /* 006 RF-054b · Tarjeta de tabla. La cabecera (con el borde) mide 32 unidades y cada
     fila 24: la geometría que calcula Go. Son unidades de la escena, así que van en px
     y no crecen con el tamaño de la interfaz; para eso está el zoom. */
  .nodo--tarjeta {
    border: 1px solid var(--borde, var(--border));
    border-top: var(--scene-accent) solid var(--acento, var(--border-strong));
    border-radius: var(--radius-md);
    font-size: var(--scene-text);
    line-height: var(--scene-leading);
  }
  .nodo--tarjeta.nodo--sel {
    outline: var(--focus-width) solid var(--focus);
  }
  .nodo--tarjeta.nodo--previa {
    border-style: dashed;
  }
  .nodo--crece {
    height: auto;
    min-height: 100%;
  }
  .nodo--tarjeta .nodo__cab {
    position: relative;
    box-sizing: border-box;
    height: var(--scene-header);
    padding-block: 0;
    align-items: center;
    justify-content: center;
    background: var(--cabecera, color-mix(in srgb, var(--acento, var(--border-strong)) 15%, var(--surface-raised)));
  }
  .nodo--tarjeta .nodo__titulo {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .nodo--tarjeta :is(.nodo__alfiler, .nodo__candado) {
    flex: none;
  }
  .nodo__campo {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--space-1);
    height: var(--scene-row);
    padding: 0 var(--space-2);
    border-top: 1px solid var(--border-subtle, var(--border));
    white-space: nowrap;
  }
  .nodo__campo[aria-current="true"] {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: calc(-1 * var(--focus-width));
    background: var(--surface-sunken);
    font-weight: 600;
  }
  .nodo__campo--pk .nodo__nombre {
    font-weight: 600;
  }
  .nodo__icono {
    display: inline-flex;
    flex: none;
    padding: 1px;
    margin-inline-end: var(--space-1);
    border-radius: var(--radius-xs);
    color: var(--text-secondary);
    background: color-mix(in srgb, currentColor 13%, transparent);
  }
  .nodo__icono[data-familia="numero"] { color: var(--cat-0); }
  .nodo__icono[data-familia="texto"] { color: var(--cat-1); }
  .nodo__icono[data-familia="fecha"] { color: var(--cat-4); }
  .nodo__icono[data-familia="logico"] { color: var(--cat-2); }
  .nodo__icono[data-familia="enumeracion"] { color: var(--cat-6); }
  .nodo__icono[data-familia="json"] { color: var(--cat-5); }
  .nodo__icono[data-familia="binario"] { color: var(--cat-7); }
  .nodo__icono[data-familia="identificador"] { color: var(--cat-3); }
  .nodo__nombre {
    flex: 1 1 auto;
    min-width: 4ch;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .nodo__extra {
    flex: 0 100 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    color: var(--text-secondary);
    font-style: italic;
  }
  .nodo__marca {
    display: inline-flex;
    flex: none;
  }
  .nodo__marca[data-marca="pk"] { color: var(--status-warning); }
  .nodo__marca[data-marca="fk"] { color: var(--cat-0); }
  .nodo__marca[data-marca="unico"] { color: var(--cat-4); }
  .nodo__marca[data-marca="indice"] { color: var(--cat-6); }
  .nodo__tipo {
    display: flex;
    flex: 0 1 auto;
    min-width: 0;
    max-width: 55%;
    margin-inline-start: var(--space-1);
    color: var(--text-secondary);
    font-size: var(--scene-text-sm);
  }
  .nodo__tipo-nombre {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  /* Zona de un TableGroup: fondo suave, borde y nombre de su color. */
  .nodo--zona {
    border: 1px solid color-mix(in srgb, var(--acento) 45%, transparent);
    background-image: none;
    background-color: color-mix(in srgb, var(--acento) 7%, transparent);
    border-radius: var(--radius-md);
  }
  .nodo--zona .nodo__cab {
    justify-content: flex-start;
    align-items: center;
    color: var(--acento);
  }
  .nodo__capas {
    display: inline-flex;
  }
  .nodo__simbolo {
    display: inline-flex;
    flex: none;
    color: var(--acento, var(--text-secondary));
  }
  .nodo__aviso {
    position: absolute;
    bottom: 100%;
    left: 0;
    font-style: italic;
    color: var(--text-secondary);
    font-size: var(--text-caption-size);
  }
  .nodo__indicador--fuera {
    position: absolute;
    top: 100%;
    right: 0;
    margin: var(--space-1) 0 0;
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
