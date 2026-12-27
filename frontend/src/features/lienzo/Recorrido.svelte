<script lang="ts">
  // 005 RF-154b y 008 RF-113e · Relación paralela a otras o con el recorrido y
  // el rótulo que declara un BPMN.
  import { BaseEdge, getSmoothStepPath, type EdgeProps } from "@xyflow/svelte";
  import type { LadoNodo } from "./geometria";
  import { puntosApartados, rutaDePuntos, type Punto, type Separacion } from "./recorridos";

  interface Datos extends Record<string, unknown> {
    separacion?: Separacion | undefined;
    /** Puntos del archivo, con los puntos de unión para los que valen. */
    puntos?: readonly Punto[] | undefined;
    anclas?: readonly [Punto, Punto] | undefined;
    rotulo?: { x: number; y: number; ancho: number; alto: number } | undefined;
  }
  let { sourceX, sourceY, targetX, targetY, sourcePosition, targetPosition, data, markerStart, markerEnd, label, style, interactionWidth }: EdgeProps = $props();
  const d = $derived((data ?? {}) as Datos);
  const LADOS: Record<string, LadoNodo> = { left: "izquierda", right: "derecha", top: "arriba", bottom: "abajo" };

  // Mientras se arrastra un extremo, los puntos del archivo ya no valen. El
  // margen cubre el borde del nodo, que desplaza el asa hacia dentro.
  const cerca = (x: number, y: number, a: Punto) => Math.abs(x - a.x) <= 4 && Math.abs(y - a.y) <= 4;
  const quietos = $derived(
    d.anclas !== undefined && cerca(sourceX, sourceY, d.anclas[0]) && cerca(targetX, targetY, d.anclas[1]),
  );
  const trazado = $derived.by(() => {
    if (d.puntos && quietos) return rutaDePuntos(d.puntos);
    const e = { sx: sourceX, sy: sourceY, tx: targetX, ty: targetY };
    const s = d.separacion ? puntosApartados(e, LADOS[sourcePosition]!, LADOS[targetPosition]!, d.separacion) : undefined;
    const p = s ?? e;
    const [ruta, x, y] = getSmoothStepPath({
      sourceX: p.sx, sourceY: p.sy, targetX: p.tx, targetY: p.ty, sourcePosition, targetPosition,
      ...(s?.centroX !== undefined ? { centerX: s.centroX } : {}),
      ...(s?.centroY !== undefined ? { centerY: s.centroY } : {}),
    });
    return { d: ruta, x, y: y + (d.separacion?.rotulo ?? 0) };
  });
  // El rótulo declarado acompaña al recorrido del archivo.
  const caja = $derived(quietos ? d.rotulo : undefined);
</script>

<BaseEdge
  path={trazado.d}
  labelX={caja ? caja.x + caja.ancho / 2 : trazado.x}
  labelY={caja ? caja.y + caja.alto / 2 : trazado.y}
  {...label !== undefined ? { label } : {}}
  {...caja ? { labelStyle: `width: ${Math.max(caja.ancho, 40)}px; text-align: center; white-space: normal;` } : {}}
  {...markerStart ? { markerStart } : {}}
  {...markerEnd ? { markerEnd } : {}}
  {...style ? { style } : {}}
  {...interactionWidth !== undefined ? { interactionWidth } : {}}
/>
