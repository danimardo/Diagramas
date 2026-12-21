<script>
  import { SvelteFlow } from "@xyflow/svelte";
  import "@xyflow/svelte/dist/style.css";
  import Tabla from "./Tabla.svelte";
  import { tablas, relaciones } from "../datos.js";

  const parametros = new URLSearchParams(location.search);
  const soloVisibles = parametros.get("visibles") === "1";
  const tipoRelacion = parametros.get("relacion") ?? "default";
  // detalle=1: niveles de detalle por zoom (RF-054). Por debajo de UMBRAL, tabla
  // esquemática (nombre, sin campos) y relaciones rectas simples.
  const detalle = parametros.get("detalle") === "1";
  const UMBRAL = 0.4;

  const nodeTypes = { tabla: Tabla };
  let nodes = $state.raw(tablas().map((t) => ({ id: t.id, type: "tabla", position: { x: t.x, y: t.y }, data: { titulo: t.titulo, detalle, umbral: UMBRAL } })));
  const rels = relaciones();
  let viewport = $state.raw({ x: 0, y: 0, zoom: 1 });
  const esquema = $derived(detalle && viewport.zoom < UMBRAL);
  const edges = $derived(rels.map((r) => ({ id: r.id, source: `t${r.de}`, target: `t${r.a}`, type: esquema ? "straight" : tipoRelacion })));

  // Puerta de control del banco: el medidor mueve el viewport por programa.
  window.banco = {
    biblioteca: "@xyflow/svelte",
    modo: (detalle ? "detalle+" : "") + (soloVisibles ? "onlyRenderVisibleElements" : "todo-renderizado"),
    fijar(v) { viewport = v; },
    nodosEnDom: () => document.querySelectorAll(".svelte-flow__node").length,
    aristasEnDom: () => document.querySelectorAll(".svelte-flow__edge").length,
  };
  window.bancoListo = true;
</script>

<div style="width:100vw;height:100vh">
  <SvelteFlow
    bind:viewport
    {nodes}
    {edges}
    {nodeTypes}
    minZoom={0.02}
    maxZoom={4}
    onlyRenderVisibleElements={soloVisibles}
    nodesDraggable={false}
    nodesConnectable={false}
    elementsSelectable={false}
  />
</div>
