<script lang="ts">
  // Gráfico en paralelo (RF-062i, CA-062a). La escala y el desplazamiento son
  // uno solo para los dos lados. Cada marca lleva símbolo, texto y trazo; el
  // color nunca es la única señal. Disposición y atajos: propuesta sin aprobar.
  import { untrack } from "svelte";
  import { Button } from "../../design-system";
  import type { ComparacionCmp } from "../../shared/contratos-migraciones";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { ANCHO, FILA, SIMBOLO, disponer, marcas, puntoDe, type Casilla, type Lado, type Marca } from "./grafico";

  interface Props {
    datos: ComparacionCmp;
    filtro: string;
    elegida: string | null;
    titulos: Record<Lado, string>;
    onElegir: (diferencia: string) => void;
  }
  let { datos, filtro, elegida, titulos, onElegir }: Props = $props();
  const t = usarTraductor().t;

  const ALTO = 420;
  const PASO = 40;
  const LADOS = ["antes", "despues"] as const;
  let escala = $state(1);
  let x = $state(0);
  let y = $state(0);
  // Las dos ventanas miden lo mismo; se consulta al actuar (sin observador).
  let ventanas = $state<HTMLDivElement[]>([]);
  const ancho = () => ventanas[0]?.clientWidth ?? 0;
  const m = $derived(marcas(datos, filtro));
  const casillas = $derived(disponer(datos, m, filtro !== ""));
  const total = $derived({
    ancho: Math.max(0, ...casillas.map((c) => c.x + ANCHO)),
    alto: Math.max(0, ...casillas.map((c) => c.y + c.alto)),
  });

  function acercar(paso: number) {
    const nueva = Math.min(2, Math.max(0.25, escala + paso));
    // El centro visible se queda donde está.
    const cx = ancho() / 2;
    const cy = cx ? ALTO / 2 : 0;
    x = cx - ((cx - x) * nueva) / escala;
    y = cy - ((cy - y) * nueva) / escala;
    escala = nueva;
  }
  function restablecer() {
    escala = 1;
    x = y = 0;
  }
  function teclear(e: KeyboardEvent) {
    const mover: Record<string, [number, number]> = { ArrowLeft: [PASO, 0], ArrowRight: [-PASO, 0], ArrowUp: [0, PASO], ArrowDown: [0, -PASO] };
    const d = mover[e.key];
    if (d) {
      x += d[0];
      y += d[1];
    } else if (e.key === "+") acercar(0.25);
    else if (e.key === "-") acercar(-0.25);
    else if (e.key === "0") restablecer();
    else return;
    e.preventDefault();
  }
  function rueda(e: WheelEvent) {
    e.preventDefault();
    if (e.ctrlKey) acercar(e.deltaY < 0 ? 0.25 : -0.25);
    else {
      x -= e.deltaX;
      y -= e.deltaY;
    }
  }
  let agarre: { x: number; y: number } | null = null;
  function agarrar(e: PointerEvent) {
    if (e.button !== 0 || (e.target as Element).closest("button")) return;
    agarre = { x: e.clientX - x, y: e.clientY - y };
    (e.currentTarget as Element).setPointerCapture?.(e.pointerId);
  }
  function arrastrar(e: PointerEvent) {
    if (!agarre) return;
    x = e.clientX - agarre.x;
    y = e.clientY - agarre.y;
  }
  /** Centra la diferencia si queda fuera de lo visible. */
  function mostrar(diferencia: string) {
    const p = puntoDe(casillas, m, diferencia);
    const a = ancho();
    if (!p || !a) return;
    const px = p.x * escala + x;
    const py = p.y * escala + y;
    if (px >= 0 && px <= a && py >= 0 && py <= ALTO) return;
    x = a / 2 - p.x * escala;
    y = ALTO / 2 - p.y * escala;
  }
  $effect(() => {
    const id = elegida;
    if (id) untrack(() => mostrar(id));
  });

  /** Líneas de las claves foráneas, de la fila a la cabecera de la tabla. */
  function lineas(lado: Lado, lista: Casilla[]) {
    const porId = new Map(lista.flatMap((c) => (c[lado] ? [[c[lado].id, c] as const] : [])));
    return lista.flatMap((c) =>
      (c[lado]?.partes ?? []).flatMap((p, i) => {
        const destino = p.referencia ? porId.get(p.referencia) : undefined;
        if (!destino) return [];
        const derecha = destino.x > c.x;
        const x1 = c.x + (derecha ? ANCHO : 0);
        const x2 = destino.x + (destino.x < c.x ? ANCHO : 0);
        const y1 = c.y + (i + 1.5) * FILA;
        const y2 = destino.y + FILA / 2;
        const lazo = (derecha ? 1 : -1) * 24;
        return [{ id: p.id, marca: m[lado].get(p.id)?.[0], d: `M ${x1} ${y1} C ${x1 + lazo} ${y1}, ${x2 - (destino.x === c.x ? -lazo : lazo)} ${y2}, ${x2} ${y2}`, mx: (x1 + x2) / 2, my: (y1 + y2) / 2 }];
      }),
    );
  }
</script>

{#snippet etiquetas(lista: Marca[] | undefined)}
  {#each lista ?? [] as k (k.id)}
    <button type="button" class="marca {k.tipo}" data-nodo={k.id} aria-pressed={elegida === k.id} onclick={() => onElegir(k.id)} onfocus={() => mostrar(k.id)}>
      <span aria-hidden="true">{SIMBOLO[k.tipo]}</span>
      {t(`cmpr.tipo.${k.tipo}` as "cmpr.tipo.alta")}
      {#if elegida === k.id}<strong>{t("cmpr.resaltada")}</strong>{/if}
    </button>
  {/each}
{/snippet}

<div class="grafico" role="group" aria-label={t("cmpr.grafico")}>
  <div class="barra">
    <Button variant="secondary" size="sm" onclick={() => acercar(0.25)}>{t("cmpr.grafico.acercar")}</Button>
    <Button variant="secondary" size="sm" onclick={() => acercar(-0.25)}>{t("cmpr.grafico.alejar")}</Button>
    <Button variant="secondary" size="sm" onclick={restablecer}>{t("cmpr.grafico.restablecer")}</Button>
    <span role="status">{t("cmpr.grafico.escala", { n: String(Math.round(escala * 100)) })}</span>
    <span class="ayuda">{t("cmpr.grafico.teclado")}</span>
  </div>
  <div class="lados">
    {#each LADOS as lado, i (lado)}
      <div class="lado">
        <h4>{titulos[lado]}</h4>
        <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
        <div
          class="ventana"
          role="group"
          aria-label={t("cmpr.grafico.lado", { lado: titulos[lado] })}
          tabindex="0"
          style:height={`${ALTO}px`}
          data-escala={escala}
          data-x={x}
          data-y={y}
          bind:this={ventanas[i]}
          onkeydown={teclear}
          onwheel={rueda}
          onpointerdown={agarrar}
          onpointermove={arrastrar}
          onpointerup={() => (agarre = null)}
          onpointercancel={() => (agarre = null)}
        >
          <div class="plano" style:width={`${total.ancho}px`} style:height={`${total.alto}px`} style:transform={`translate(${x}px, ${y}px) scale(${escala})`}>
            <svg width={total.ancho} height={total.alto} aria-hidden="true">
              {#each lineas(lado, casillas) as l (l.id)}
                <path class="linea {l.marca?.tipo ?? ''}" d={l.d} />
                {#if l.marca}<text class="linea-marca" x={l.mx} y={l.my}>{SIMBOLO[l.marca.tipo]}</text>{/if}
              {/each}
            </svg>
            <ul>
              {#each casillas as c (c.clave)}
                {@const o = c[lado]}
                {#if o}
                  <li class="caja {m[lado].get(o.id)?.[0]?.tipo ?? ''}" data-objeto={o.id} style:left={`${c.x}px`} style:top={`${c.y}px`} style:width={`${ANCHO}px`}>
                    <div class="fila cabecera" style:height={`${FILA}px`}>
                      <span class="texto" title={o.nombre}>{o.nombre}</span>
                      {@render etiquetas(m[lado].get(o.id))}
                    </div>
                    <ul>
                      {#each o.partes as p (p.id)}
                        {@const texto = p.tipo === "columna" ? `${p.nombre} ${p.detalle ?? ""}` : `${t(`cmpr.grafico.parte.${p.tipo}` as "cmpr.grafico.parte.indice")} ${p.detalle ?? ""}`}
                        <li class="fila {m[lado].get(p.id)?.[0]?.tipo ?? ''}" style:height={`${FILA}px`}>
                          <span class="texto" title={texto}>{texto}</span>
                          {@render etiquetas(m[lado].get(p.id))}
                        </li>
                      {/each}
                    </ul>
                  </li>
                {/if}
              {/each}
            </ul>
          </div>
        </div>
      </div>
    {/each}
  </div>
</div>

<style>
  .grafico { display: grid; gap: var(--space-1); }
  .barra { display: flex; gap: var(--space-2); align-items: center; flex-wrap: wrap; }
  .ayuda { color: var(--text-secondary); font-size: var(--text-body-sm-size); }
  .lados { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: var(--space-2); }
  h4 { margin: 0; }
  .ventana { position: relative; overflow: clip; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); touch-action: none; cursor: grab; }
  .ventana:focus-visible { outline: var(--focus-width) solid var(--focus); outline-offset: var(--focus-offset); }
  .plano { position: absolute; transform-origin: 0 0; }
  svg { position: absolute; overflow: visible; }
  ul { list-style: none; margin: 0; padding: 0; }
  .caja { position: absolute; border: 1px solid var(--border-subtle); background: var(--surface-base, Canvas); box-sizing: border-box; }
  .fila { display: flex; gap: var(--space-1); align-items: center; padding: 0 var(--space-1); box-sizing: border-box; font-size: var(--text-body-sm-size); }
  .cabecera { font-weight: 700; border-bottom: 1px solid var(--border-subtle); }
  .texto { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .marca { font: inherit; font-weight: 400; background: none; color: inherit; border: 1px solid; border-radius: var(--radius-sm); padding: 0 var(--space-1); white-space: nowrap; cursor: pointer; line-height: 1.2; }
  .marca[aria-pressed="true"] { outline: var(--focus-width) solid var(--focus); }
  .marca:focus-visible { outline: var(--focus-width) solid var(--focus); outline-offset: var(--focus-offset); }
  .marca.alta { border-color: var(--status-success); color: var(--status-success); }
  .marca.baja { border-color: var(--status-danger); color: var(--status-danger); border-style: dashed; }
  .marca.cambio { border-color: var(--status-warning); color: var(--status-warning); border-style: dotted; }
  .marca.renombrado { border-color: var(--status-info); color: var(--status-info); border-style: double; }
  .marca.conflicto { border-color: var(--status-danger); color: var(--status-danger); }
  .linea { fill: none; stroke: var(--border-subtle); }
  .linea.alta { stroke: var(--status-success); }
  .linea.baja { stroke: var(--status-danger); stroke-dasharray: 6 4; }
  .linea.cambio { stroke: var(--status-warning); stroke-dasharray: 2 3; }
  .linea.renombrado { stroke: var(--status-info); }
  .linea-marca { fill: currentColor; font-weight: 700; }
</style>
