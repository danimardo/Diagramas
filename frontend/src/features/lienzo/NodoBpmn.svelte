<script lang="ts">
  // 008 RF-113b a d · Nodo de BPMN: símbolos del estándar, rótulos fuera de
  // eventos y compuertas y bandas de participante y carril. La exportación
  // dibuja lo mismo (internal/export/bpmn.go).
  import { Handle, NodeResizer, Position, type NodeProps } from "@xyflow/svelte";
  import { Icon } from "../../design-system";
  import { ICONOS, type NombreIcono } from "../../design-system/icons/catalog";
  import Mascara from "../../design-system/icons/Mascara.svelte";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { CIRCULOS_COMPUERTA, MARCAS_COMPUERTA, PENTAGONO } from "./bpmn-simbolos";
  import { colorCss } from "./campo";
  import { CONTORNOS } from "./contornos";
  import { TAMANO_MINIMO, type Redimension } from "./geometria";
  import { describir } from "./extensiones";
  import type { ElementoEscena, EstiloElemento } from "./motor";

  interface Datos extends Record<string, unknown> {
    elemento: ElementoEscena;
    estilo: EstiloElemento;
    fijado: boolean;
    contenedor: boolean;
    forma?: string | undefined;
    nombre: string;
    proporcional?: boolean | undefined;
    alRedimensionar?: ((r: Redimension) => void) | undefined;
  }
  let { id, data, selected = false, width, height }: NodeProps = $props();
  const d = $derived(data as Datos);
  const t = usarTraductor().t;
  const e = $derived(d.elemento);
  const descripcion = $derived(describir("bpmn", e));
  const w = $derived(width ?? e.geometria.ancho);
  const h = $derived(height ?? e.geometria.alto);
  const color = $derived(d.estilo.acento ?? colorCss(e.color, e.colorOscuro));
  const relleno = $derived(d.estilo.rellenoPropio);
  // El tema también resuelve borde y texto: solo mandan los de la persona.
  const trazo = $derived(d.estilo.borde === d.estilo.acento ? d.estilo.borde : undefined);
  const textoPropio = $derived(d.estilo.texto === "var(--text-primary)" ? undefined : d.estilo.texto);
  const texto = $derived(textoPropio ?? d.estilo.tinta);

  const evento = $derived(e.tipo.startsWith("evento-"));
  const compuerta = $derived(e.tipo.startsWith("compuerta-"));
  const dato = $derived(e.tipo === "objeto-datos" || e.tipo === "almacen-datos");
  const fuera = $derived(evento || compuerta || dato);
  const anotacion = $derived(e.tipo === "anotacion");
  const actividad = $derived(!d.contenedor && !fuera && !anotacion);
  // El tema resuelve un grosor de 1: no sustituye a los del estándar.
  const grosor = $derived(d.estilo.grosor && d.estilo.grosor !== 1 ? d.estilo.grosor : undefined);
  const banda = $derived(d.contenedor && e.tipo !== "subproceso" && e.tipo !== "grupo" && !(e.tipo === "proceso" && !e.etiqueta));
  const marcador = $derived(evento && e.marcador ? (`bpmn-${e.marcador}` as NombreIcono) : undefined);
  const ladoMarcador = $derived(Math.min(w, h) * 0.55);
  // Límites del rótulo respecto al nodo, centrado como en el archivo.
  const rotulo = $derived.by(() => {
    const r = e.rotulo;
    if (!r) return undefined;
    const g = e.geometria;
    const dx = r.x + r.ancho / 2 - (g.x + g.ancho / 2);
    const dy = r.y - (g.y + g.alto / 2);
    const lado = r.x >= g.x + g.ancho ? "left" : r.x + r.ancho <= g.x ? "right" : "center";
    const ancho = Math.max(r.ancho, 24);
    return { x: w / 2 + dx - ancho / 2, y: h / 2 + dy, ancho, lado };
  });
  const p = (x: number, y: number) => `${(w * x) / 100},${(h * y) / 100}`;
  const esquina = $derived(Math.min(w, h) * 0.3);
</script>

{#if d.alRedimensionar && selected}
  <NodeResizer
    minWidth={Math.min(TAMANO_MINIMO, w)}
    minHeight={Math.min(TAMANO_MINIMO, h)}
    keepAspectRatio={d.proporcional ?? false}
    handleClass="nodo__asa"
    color="var(--focus)"
    onResizeEnd={(_, q) => d.alRedimensionar?.({ id, x: q.x, y: q.y, ancho: q.width, alto: q.height })}
  />
{/if}

<div
  class="nodo bpmn"
  class:nodo--sel={selected}
  class:bpmn--contenedor={d.contenedor}
  class:bpmn--vertical={e.vertical}
  class:bpmn--redondo={evento}
  class:bpmn--actividad={actividad}
  class:bpmn--llamada={e.tipo === "actividad-llamada"}
  class:bpmn--anotacion={anotacion}
  data-forma={d.forma}
  data-tipo={e.tipo}
  data-color={color ? e.color : undefined}
  aria-label={d.fijado ? t("lienzo.fijadoNombre", { nombre: d.nombre }) : d.nombre}
  title={d.nombre}
  style:--acento={color}
  style:--fondo={relleno}
  style:--trazo={trazo}
  style:color={texto}
  style:--grosor={grosor}
  style:border-width={grosor && (d.contenedor || actividad) ? `${grosor}px` : undefined}
>
  <Handle id="izquierda" type="source" position={Position.Left} isConnectable={false} />
  <Handle id="arriba" type="source" position={Position.Top} isConnectable={false} />
  {#if fuera}
    <svg class="bpmn__simbolo" width={w} height={h} viewBox="0 0 {w} {h}" aria-hidden="true">
      {#if evento}
        <ellipse class="bpmn__forma" class:bpmn__forma--inicio={e.tipo === "evento-inicio"} class:bpmn__forma--fin={e.tipo === "evento-fin"} cx={w / 2} cy={h / 2} rx={w / 2} ry={h / 2} />
        {#if e.tipo === "evento-intermedio" || e.tipo === "evento-borde"}
          <ellipse class="bpmn__aro" cx={w / 2} cy={h / 2} rx={w / 2 - 3} ry={h / 2 - 3} />
        {/if}
        {#if marcador && marcador in ICONOS}
          <g
            class="bpmn__marcador"
            data-marcador={e.marcador}
            data-lanza={e.lanza ? "1" : undefined}
            transform="translate({(w - ladoMarcador) / 2} {(h - ladoMarcador) / 2}) scale({ladoMarcador / 24})"
            style:stroke-width={28.8 / ladoMarcador}
          >
            <!-- eslint-disable-next-line svelte/no-at-html-tags -- trazos fijos del catálogo -->
            {@html ICONOS[marcador]}
            {#if e.lanza && e.marcador === "mensaje"}<path class="bpmn__solapa" d="M2 5l10 8 10-8" />{/if}
          </g>
        {/if}
      {:else if compuerta}
        <polygon class="bpmn__forma" points="{p(50, 0)} {p(100, 50)} {p(50, 100)} {p(0, 50)}" />
        {#each MARCAS_COMPUERTA[e.tipo] ?? [] as [x1, y1, x2, y2], i (i)}
          <line class="bpmn__marca" x1={(w * x1) / 100} y1={(h * y1) / 100} x2={(w * x2) / 100} y2={(h * y2) / 100} />
        {/each}
        {#each CIRCULOS_COMPUERTA[e.tipo] ?? [] as r (r)}
          <ellipse class={e.tipo === "compuerta-inclusiva" ? "bpmn__marca" : "bpmn__aro"} cx={w / 2} cy={h / 2} rx={(w * r) / 100} ry={(h * r) / 100} />
        {/each}
        {#if e.tipo === "compuerta-eventos"}
          <polygon class="bpmn__aro" points={PENTAGONO.split(" ").map((q) => p(Number(q.split(",")[0]), Number(q.split(",")[1]))).join(" ")} />
        {/if}
      {:else if e.tipo === "objeto-datos"}
        <path class="bpmn__forma" d="M0,0H{w - esquina}L{w},{esquina}V{h}H0Z" />
        <path class="bpmn__aro" d="M{w - esquina},0V{esquina}H{w}" />
      {:else}
        <g transform="scale({w / 100} {h / 100})">
          {#each CONTORNOS["cilindro"] ?? [] as trazado, i (i)}<path class={i === 0 ? "bpmn__forma" : "bpmn__aro"} d={trazado} vector-effect="non-scaling-stroke" />{/each}
        </g>
      {/if}
    </svg>
  {:else if !d.contenedor && e.icono && e.icono in ICONOS}
    <span class="bpmn__icono" data-icono-tarea={e.icono}><Mascara name={e.icono as NombreIcono} /></span>
  {/if}
  <div
    class="nodo__cab"
    class:bpmn__banda={banda}
    class:bpmn__rotulo={fuera}
    style:left={fuera && rotulo ? `${rotulo.x}px` : undefined}
    style:top={fuera && rotulo ? `${rotulo.y}px` : undefined}
    style:width={fuera && rotulo ? `${rotulo.ancho}px` : undefined}
    style:text-align={fuera && rotulo ? rotulo.lado : undefined}
  >
    <span class="nodo__titulo">{descripcion.titulo}</span>
    {#if d.fijado}<span class="nodo__alfiler" title={t("lienzo.fijado")}><Icon name="lock" /></span>{/if}
  </div>
  {#if e.marcador === "plegado"}<span class="bpmn__plegado" aria-hidden="true"><Mascara name="plus" /></span>{/if}
  <Handle id="derecha" type="source" position={Position.Right} isConnectable={false} />
  <Handle id="abajo" type="source" position={Position.Bottom} isConnectable={false} />
</div>

<style>
  /* Unidades de la escena: no crecen con el tamaño de la interfaz. */
  .nodo {
    box-sizing: border-box;
    position: relative;
    width: 100%;
    height: 100%;
    color: var(--text-primary);
    font-size: var(--scene-text-sm);
    line-height: var(--scene-bpmn-line);
  }
  .nodo--sel {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: 1px;
  }
  .bpmn--redondo {
    border-radius: 50%;
  }
  .nodo__titulo {
    overflow-wrap: anywhere;
  }
  .bpmn--actividad {
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    overflow: hidden;
    padding: 0 var(--scene-bpmn-inset);
    text-align: center;
    background: var(--fondo, color-mix(in srgb, var(--acento, var(--surface-raised)) 13%, var(--surface-raised)));
    border: 1px solid var(--trazo, var(--acento, var(--canvas-relation)));
    border-radius: var(--scene-bpmn-radius);
  }
  .bpmn--llamada {
    border-width: var(--scene-accent);
  }
  .bpmn--actividad:has(.bpmn__icono) {
    padding-top: var(--scene-bpmn-icon);
  }
  .bpmn__icono {
    position: absolute;
    top: var(--scene-bpmn-inset);
    left: var(--scene-bpmn-inset);
    display: inline-flex;
    font-size: var(--scene-bpmn-icon);
    color: var(--trazo, var(--acento, var(--text-primary)));
  }
  .bpmn__plegado {
    display: inline-flex;
    flex: none;
    border: 1px solid currentColor;
    font-size: var(--scene-bpmn-bracket);
    color: var(--trazo, var(--acento, var(--text-primary)));
  }
  .bpmn--anotacion {
    display: flex;
    align-items: center;
    padding-inline: var(--scene-bpmn-bracket) var(--scene-bpmn-inset);
    overflow: hidden;
  }
  /* El corchete de la anotación. */
  .bpmn--anotacion::before {
    content: "";
    position: absolute;
    inset-block: 0;
    left: 0;
    width: var(--scene-bpmn-bracket);
    border: 1px solid var(--trazo, var(--canvas-relation));
    border-right: none;
  }
  .bpmn__simbolo {
    position: absolute;
    inset: 0;
    overflow: visible;
    fill: none;
    stroke: var(--trazo, var(--acento, var(--canvas-relation)));
    stroke-width: var(--scene-bpmn-stroke);
  }
  .bpmn__forma {
    fill: var(--fondo, color-mix(in srgb, var(--acento, var(--surface-raised)) 13%, var(--surface-raised)));
    stroke-width: var(--grosor, 1.2);
  }
  .bpmn__forma--inicio {
    stroke-width: var(--grosor, 1.5);
  }
  .bpmn__forma--fin {
    stroke-width: var(--grosor, 3.4);
  }
  .bpmn__aro {
    fill: none;
    stroke-width: 1.2;
  }
  .bpmn__marca {
    fill: none;
    stroke-width: 2.6;
    stroke-linecap: round;
  }
  .bpmn__marcador {
    color: var(--trazo, var(--acento, var(--text-primary)));
    stroke: currentColor;
    stroke-linejoin: round;
    stroke-linecap: round;
  }
  .bpmn__marcador[data-lanza] {
    fill: currentColor;
  }
  .bpmn__solapa {
    fill: none;
    stroke: var(--surface-raised);
  }
  .bpmn__rotulo {
    position: absolute;
    top: 100%;
    left: 0;
    width: 100%;
    text-align: center;
  }
  /* RF-113c · Participantes y carriles: borde continuo y banda con el nombre. */
  .bpmn--contenedor {
    background: var(--fondo, color-mix(in srgb, var(--acento, transparent) 6%, transparent));
    border: 1px solid var(--trazo, var(--border));
  }
  .bpmn--contenedor[data-tipo="subproceso"] {
    border-color: var(--trazo, var(--acento, var(--canvas-relation)));
    border-radius: var(--scene-bpmn-radius);
  }
  .bpmn--contenedor[data-tipo="subproceso"] > .nodo__cab {
    padding: var(--scene-bpmn-inset);
    text-align: center;
    font-weight: 600;
  }
  .bpmn--contenedor[data-tipo="grupo"] {
    border-style: dashed;
    border-radius: var(--scene-bpmn-radius);
  }
  .bpmn__banda {
    position: absolute;
    top: -1px;
    bottom: -1px;
    left: -1px;
    box-sizing: border-box;
    width: var(--scene-bpmn-band);
    display: flex;
    justify-content: center;
    align-items: center;
    overflow: hidden;
    writing-mode: vertical-rl;
    transform: rotate(180deg);
    text-align: center;
    font-weight: 600;
    background: color-mix(in srgb, var(--acento, var(--border)) 18%, var(--surface-raised));
    border: 1px solid var(--trazo, var(--border));
  }
  .bpmn--vertical > .bpmn__banda {
    right: -1px;
    bottom: auto;
    width: auto;
    height: var(--scene-bpmn-band);
    writing-mode: horizontal-tb;
    transform: none;
  }
</style>
