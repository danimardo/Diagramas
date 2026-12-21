<script lang="ts">
  // 005 · Motor de dibujo de secuencias sobre konva (canvas). Las secuencias
  // tienen disposición propia (participantes en fila, mensajes en el orden del
  // texto), así que aquí solo se selecciona, se hace zoom y se desplaza; no se
  // mueven elementos (`admiteMover = false`).
  import type Konva from "konva";
  import { onDestroy, onMount } from "svelte";
  import { describir } from "./extensiones";
  import type { PropsMotor } from "./motor";
  import { usarTraductor } from "../../shared/i18n/index.svelte";

  let { lenguaje, escena, cajas, estilos, seleccion, movimientoReducido }: PropsMotor = $props();
  const t = usarTraductor().t;

  let contenedor: HTMLDivElement;
  let K: typeof Konva | undefined;
  let stage: Konva.Stage | undefined;
  let capa: Konva.Layer | undefined;
  let observador: ResizeObserver | undefined;
  let listo = $state(false);

  function css(nombre: string, porOmision: string): string {
    return getComputedStyle(contenedor).getPropertyValue(nombre).trim() || porOmision;
  }
  function resolver(valor: string | undefined, porOmision: string): string {
    if (!valor) return porOmision;
    const m = /^var\((--[a-z0-9-]+)\)$/.exec(valor);
    return m?.[1] ? css(m[1], porOmision) : valor;
  }

  function dibujar() {
    if (!K || !stage || !capa) return;
    capa.destroyChildren();
    const sel = new Set(seleccion.ids);
    const colorRel = css("--border-strong", css("--border", "#6A6E76"));
    const foco = css("--focus", "#2B5FA8");
    for (const r of escena.relaciones) {
      const a = cajas.get(r.origen);
      const b = cajas.get(r.destino);
      const pts = r.puntos.length >= 2 ? r.puntos.flatMap((p) => [p.x, p.y]) : a && b ? [a.x + a.ancho / 2, a.y + a.alto / 2, b.x + b.ancho / 2, b.y + b.alto / 2] : [];
      if (pts.length < 4) continue;
      const linea = new K.Line({ points: pts, stroke: sel.has(r.id) ? foco : colorRel, strokeWidth: sel.has(r.id) ? 3 : 1.5, hitStrokeWidth: 10, id: r.id });
      linea.on("click tap", (ev) => alElegir(r.id, ev.evt.ctrlKey || ev.evt.shiftKey));
      capa.add(linea);
    }
    for (const e of escena.elementos) {
      const c = cajas.get(e.id);
      if (!c) continue;
      const est = estilos.get(e.id);
      const g = new K.Group({ x: c.x, y: c.y, id: e.id });
      g.add(
        new K.Rect({
          width: c.ancho,
          height: c.alto,
          fill: resolver(est?.relleno, css("--surface-raised", "#fff")),
          stroke: sel.has(e.id) ? foco : resolver(est?.borde, css("--border", "#999")),
          strokeWidth: sel.has(e.id) ? 3 : (est?.grosor ?? 1),
          cornerRadius: 4,
        }),
      );
      g.add(new K.Text({ text: describir(lenguaje, e).titulo, width: c.ancho, height: c.alto, align: "center", verticalAlign: "middle", fill: resolver(est?.texto, css("--text-primary", "#111")), fontSize: 13, listening: false }));
      g.on("click tap", (ev) => alElegir(e.id, ev.evt.ctrlKey || ev.evt.shiftKey));
      capa.add(g);
    }
    capa.batchDraw();
  }

  function alElegir(id: string, suma: boolean) {
    if (suma) seleccion.alternar(id);
    else seleccion.fijar([id]);
  }

  function ajustar() {
    if (!stage) return;
    stage.width(contenedor.clientWidth || 600);
    stage.height(contenedor.clientHeight || 400);
    stage.batchDraw();
  }

  function encuadrar() {
    if (!stage) return;
    const caja = escena.limites;
    const w = stage.width();
    const h = stage.height();
    const z = Math.min(1, (w - 40) / Math.max(caja.ancho, 1), (h - 40) / Math.max(caja.alto, 1));
    stage.scale({ x: z, y: z });
    stage.position({ x: 20 - caja.x * z, y: 20 - caja.y * z });
  }

  onMount(() => {
    let vivo = true;
    void import("konva").then((m) => {
      if (!vivo) return;
      K = m.default;
      stage = new K.Stage({ container: contenedor, width: contenedor.clientWidth || 600, height: contenedor.clientHeight || 400, draggable: true });
      capa = new K.Layer();
      stage.add(capa);
      stage.on("wheel", (ev) => {
        ev.evt.preventDefault();
        if (!stage) return;
        const vieja = stage.scaleX();
        const p = stage.getPointerPosition();
        if (!p) return;
        const nueva = Math.min(4, Math.max(0.05, ev.evt.deltaY < 0 ? vieja * 1.1 : vieja / 1.1));
        const origen = { x: (p.x - stage.x()) / vieja, y: (p.y - stage.y()) / vieja };
        stage.scale({ x: nueva, y: nueva });
        stage.position({ x: p.x - origen.x * nueva, y: p.y - origen.y * nueva });
      });
      stage.on("click tap", (ev) => {
        if (ev.target === stage) seleccion.limpiar();
      });
      observador = new ResizeObserver(ajustar);
      observador.observe(contenedor);
      encuadrar();
      listo = true;
    });
    return () => {
      vivo = false;
    };
  });
  onDestroy(() => {
    observador?.disconnect();
    stage?.destroy();
  });

  $effect(() => {
    void [escena, cajas, estilos, seleccion.ids, listo];
    if (listo) dibujar();
  });

  $effect(() => {
    const r = seleccion.revelar;
    const c = r && cajas.get(r.id);
    if (!c || !stage) return;
    const z = stage.scaleX();
    stage.position({ x: stage.width() / 2 - (c.x + c.ancho / 2) * z, y: stage.height() / 2 - (c.y + c.alto / 2) * z });
    void movimientoReducido;
  });
</script>

<div class="secuencias" bind:this={contenedor} role="img" aria-label={t("lienzo.secuencias")} data-motor="konva" data-listo={listo ? "1" : "0"}></div>

<style>
  .secuencias {
    width: 100%;
    height: 100%;
    background: var(--surface-sunken);
  }
</style>
