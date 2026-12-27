<script lang="ts">
  // 005 · Motor de dibujo de grafos (DBML, Mermaid, BPMN) sobre @xyflow/svelte.
  // Decisión provisional R-010: se mide en `tests/rendimiento/fps/` y se puede
  // sustituir sin tocar el resto (ver motor.ts).
  import { Background, ConnectionMode, SvelteFlow, type Edge, type Node } from "@xyflow/svelte";
  import "@xyflow/svelte/dist/style.css";
  import { setContext, untrack } from "svelte";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { ClaveTexto } from "../../shared/i18n/index.svelte";
  import { dasharray, describir as describirElemento, esContenedor, nivelPorZoom, seDibujaDentro, tipoNodo, trazoDe } from "./extensiones";
  import { destacar } from "./destacado";
  import { acompanarContenedores, ajustarACuadricula, desplazar, ladosDeRelacion, limitesDe, PASO_CUADRICULA, redimensionar, type Caja, type Redimension } from "./geometria";
  import InteriorGrafos from "./InteriorGrafos.svelte";
  import type { FormaNodo } from "./extensiones";
  import { CONTEXTO_NIVEL, type ElementoEscena, type NivelCompartido, type PropsMotor } from "./motor";
  import NodoBpmn from "./NodoBpmn.svelte";
  import NodoElemento from "./NodoElemento.svelte";
  import Recorrido from "./Recorrido.svelte";
  import { puntoDeLado, separaciones } from "./recorridos";
  import Puntas from "./Puntas.svelte";
  import { idPunta, puntasDe } from "./puntas";
  import { usarMemoriaVistas } from "./vista";
  import Panoramica from "./Panoramica.svelte";
  import { conservarMedidas } from "./medidas";
  import { colorCss } from "./campo";
  import { MIN_ELEMENTOS_PANORAMICA, segmentosDe, usarPanoramica, type NodoPanoramico } from "./panoramica";
  import AvisoCarga from "../rendimiento/AvisoCarga.svelte";
  import { CargaProgresiva, UMBRAL_CARGA } from "../rendimiento/carga.svelte";
  import NodoZona from "../rendimiento/NodoZona.svelte";
  import { fijarNivelVisto } from "./nivel-visto";

  let { lenguaje, escena, cajas, fijados, estilos, seleccion, cuadricula, minimapa, arrastre, ajuste, movimientoReducido, editable, decoraciones, redimensionable, onRedimensionar, onMover }: PropsMotor = $props();

  const t = usarTraductor().t;
  /** Mano pura (Espacio): nada se arrastra ni se elige. */
  const mano = $derived(arrastre === "mano");
  const nodeTypes = { elemento: NodoElemento, bpmn: NodoBpmn, zona: NodoZona };
  const edgeTypes = { recorrido: Recorrido };
  // 002 RF-006 · Zoom y desplazamiento guardados de cada documento.
  const vistas = usarMemoriaVistas();
  const guardada = untrack(() => vistas?.vistaLienzo(escena.documentoId));

  // 017 · El nivel de detalle se calcula aquí, una vez por paso de zoom, y los nodos lo leen por contexto.
  let zoomVista = 1;
  let nivelVista = $state(nivelPorZoom(untrack(() => lenguaje), 1));
  setContext<NivelCompartido>(CONTEXTO_NIVEL, {
    get valor() {
      return nivelVista;
    },
  });
  $effect(() => {
    const l = lenguaje;
    nivelVista = nivelPorZoom(l, untrack(() => zoomVista));
  });
  // 011 RF-042a · Lo que se ve, para exportar «como se ve»: el nivel común de
  // las decoraciones (nivel global de 006) o, sin él, el del zoom.
  $effect(() => {
    const propios = new Set([...(decoraciones?.nodos.values() ?? [])].map((d) => d.nivel));
    const [comun] = propios;
    fijarNivelVisto(escena.documentoId, propios.size === 1 && comun ? comun : nivelVista);
  });
  let nodes = $state.raw<Node[]>([]);
  let edges = $state.raw<Edge[]>([]);

  // Estructura de la escena: qué elementos son nodos y a cuál pertenece cada uno.
  const estructura = $derived.by(() => {
    /* eslint-disable svelte/prefer-svelte-reactivity -- estructuras locales de un cálculo puro dentro de $derived */
    const porId = new Map(escena.elementos.map((e) => [e.id, e]));
    const hijos = new Map<string, ElementoEscena[]>();
    const nodo = new Map<string, string>(); // id → id del nodo que lo dibuja
    for (const e of escena.elementos) {
      const p = e.padre ? porId.get(e.padre) : undefined;
      if (p && seDibujaDentro(lenguaje, p)) {
        const l = hijos.get(p.id) ?? [];
        l.push(e);
        hijos.set(p.id, l);
      }
    }
    for (const e of escena.elementos) {
      let actual = e;
      for (let i = 0; i < 16; i++) {
        const p = actual.padre ? porId.get(actual.padre) : undefined;
        if (!p || !seDibujaDentro(lenguaje, p)) break;
        actual = p;
      }
      nodo.set(e.id, actual.id);
    }
    /* eslint-enable svelte/prefer-svelte-reactivity */
    return { hijos, nodo, nodos: escena.elementos.filter((e) => nodo.get(e.id) === e.id) };
  });

  // 017 · Carga por zonas de los modelos grandes: de arriba abajo, un lote por
  // cuadro. Lo pedido (búsqueda, estructura) se dibuja sin esperar a su zona.
  const carga = new CargaProgresiva();
  const total = $derived(estructura.nodos.length);
  const grande = $derived(total > UMBRAL_CARGA);
  $effect.pre(() => {
    const [doc, n] = [escena.documentoId, total];
    untrack(() => carga.fijarTotal(doc, n));
  });

  // 017 · Un modelo grande visto entero (un encuadre normal) tendría miles de
  // elementos del DOM a la vez: por debajo de ZOOM_PANORAMICO se dibuja en un solo
  // lienzo y los nodos reales vuelven al acercar.
  const hayPanoramica = $derived(total > MIN_ELEMENTOS_PANORAMICA);
  let panoramica = $state(untrack(() => total > MIN_ELEMENTOS_PANORAMICA));
  /** Cada cambio pide encuadrar el modelo entero (InteriorGrafos). */
  let encuadre = $state(0);
  let clave = "";
  $effect.pre(() => {
    const k = `${escena.documentoId}|${hayPanoramica}`;
    untrack(() => {
      if (k === clave) return;
      clave = k;
      // Con una vista guardada no se encuadra: la repone InteriorGrafos.
      const vista = vistas?.vistaLienzo(escena.documentoId);
      if (hayPanoramica) {
        panoramica = vista ? usarPanoramica(vista.zoom, total, false) : true;
        if (!vista) encuadre++;
      }
    });
  });
  const nodosPanoramica = $derived.by((): NodoPanoramico[] => {
    if (!panoramica) return [];
    const out: NodoPanoramico[] = [];
    for (const e of estructura.nodos) {
      const c = cajas.get(e.id);
      if (c) out.push({ ...c, contenedor: esContenedor(lenguaje, e), color: estilos.get(e.id)?.acento ?? colorCss(e.color, e.colorOscuro) });
    }
    return out;
  });
  const segmentosPanoramica = $derived.by((): number[] => {
    if (!panoramica) return [];
    const pares: { origen: Caja; destino: Caja }[] = [];
    for (const r of escena.relaciones) {
      const [o, d] = [cajaDe(r.origen), cajaDe(r.destino)];
      if (o && d) pares.push({ origen: o, destino: d });
    }
    return segmentosDe(pares);
  });
  const seleccionadosPanoramica = $derived(new Set(seleccion.ids));
  let panoramicaRef: Panoramica | undefined = $state();
  const limitesTodo = () => limitesDe([...cajas.values()]);
  $effect(() => {
    if (carga.completa || carga.detenida) return;
    void carga.cargados;
    const h = requestAnimationFrame(() => carga.avanzar());
    return () => cancelAnimationFrame(h);
  });
  $effect(() => {
    const r = seleccion.revelar;
    const id = r ? estructura.nodo.get(r.id) : undefined;
    if (id) untrack(() => carga.pedir(id));
  });
  const cajaDe = (id: string) => {
    const nodo = estructura.nodo.get(id);
    return nodo ? cajas.get(nodo) : undefined;
  };
  const ordenados = $derived.by(() => {
    if (!grande) return estructura.nodos;
    const pos = (e: ElementoEscena) => cajas.get(e.id) ?? e.geometria;
    return [...estructura.nodos].sort((a, b) => pos(a).y - pos(b).y || pos(a).x - pos(b).x);
  });
  const cargadosAhora = $derived(carga.completa ? ordenados : ordenados.filter((e, i) => i < carga.cargados || carga.pedidos.has(e.id)));
  const zona = $derived.by((): Node[] => {
    if (carga.completa) return [];
    const l = limitesDe(ordenados.slice(carga.cargados).map((e) => cajas.get(e.id) ?? { id: e.id, ...e.geometria }));
    return [{ id: "zona:sin-cargar", type: "zona", position: { x: l.x, y: l.y }, width: l.ancho, height: l.alto, zIndex: -1, selectable: false, draggable: false, focusable: false, data: {} }];
  });

  // 010 RF-116 · Eventos y compuertas de BPMN: círculo y rombo no se deforman.
  const conProporcion = (tipo: string) => lenguaje === "bpmn" && ["circulo", "rombo"].includes(tipoNodo(lenguaje, tipo).forma ?? "");

  // Una sola función para todos los nodos: cambiarla no reconstruye la lista.
  const alRedimensionar = (r: Redimension) => onRedimensionar([r]);

  let raiz: HTMLDivElement;
  // RF-135 · Con menos zoom no cabría entero un modelo grande en un lienzo bajo.
  const ZOOM_MINIMO = 0.001;
  const ZOOM_MAXIMO = 4;
  let ancho = $state(0);
  let alto = $state(0);
  const tamano = () => ({ ancho: raiz.clientWidth, alto: raiz.clientHeight });
  const cajasNodos = () => estructura.nodos.map((e) => cajas.get(e.id)).filter((c): c is Caja => Boolean(c));

  // RF-138 · Lo que está bajo el puntero se marca en el DOM ya montado: rehacer
  // `nodes` y `edges` por cada paso del puntero no escala.
  const extremos = $derived(
    escena.relaciones.map((r) => ({ id: r.id, origen: estructura.nodo.get(r.origen) ?? r.origen, destino: estructura.nodo.get(r.destino) ?? r.destino })),
  );
  const PIEZAS = ".svelte-flow__node, .svelte-flow__edge";
  let apuntado: string | undefined;
  function quitarDestacado() {
    apuntado = undefined;
    for (const el of raiz?.querySelectorAll("[data-destacado]") ?? []) el.removeAttribute("data-destacado");
  }
  function alApuntar(e: PointerEvent) {
    // Arrastrando, con la mano pura o al tacto no se destaca.
    if (e.buttons !== 0 || mano || e.pointerType === "touch") return quitarDestacado();
    const id = (e.target as Element).closest(PIEZAS)?.getAttribute("data-id") ?? undefined;
    if (id === apuntado) return;
    quitarDestacado();
    const d = id ? destacar(id, extremos) : undefined;
    if (!d) return;
    apuntado = id;
    for (const el of raiz.querySelectorAll(PIEZAS)) {
      const marcados = el.classList.contains("svelte-flow__node") ? d.elementos : d.relaciones;
      if (marcados.has(el.getAttribute("data-id")!)) el.setAttribute("data-destacado", "1");
    }
  }
  $effect(() => {
    void [escena, mano];
    untrack(quitarDestacado);
  });

  // La escena y el complemento mandan: cada cambio reconstruye los nodos.
  $effect(() => {
    if (panoramica) {
      nodes = [];
      return;
    }
    const sel = new Set(seleccion.ids);
    const conAsas = editable && redimensionable;
    const nuevos = [...zona, ...cargadosAhora.map((e) => {
      const c = cajas.get(e.id);
      const tipo = tipoNodo(lenguaje, e.tipo);
      const contenedor = esContenedor(lenguaje, e);
      const forma = (e.forma as FormaNodo | undefined) ?? tipo.forma;
      const dec = decoraciones?.nodos.get(e.id);
      // 008 RF-113d · El tipo de un símbolo BPMN va en su nombre accesible.
      let nombre = e.etiqueta ?? e.id;
      if (lenguaje === "bpmn") {
        const d = describirElemento(lenguaje, e);
        const clase = e.marcador && e.marcador !== "plegado" ? `${d.subtitulo ?? e.tipo} ${t(`bpmn.marcador.${e.marcador}` as ClaveTexto)}` : (d.subtitulo ?? e.tipo);
        nombre = contenedor && e.etiqueta ? e.etiqueta : [e.etiqueta, clase].filter(Boolean).join(", ");
      }
      const n: Node = {
        id: e.id,
        type: lenguaje === "bpmn" ? "bpmn" : "elemento",
        position: { x: c?.x ?? e.geometria.x, y: c?.y ?? e.geometria.y },
        width: c?.ancho ?? e.geometria.ancho,
        height: c?.alto ?? e.geometria.alto,
        selected: sel.has(e.id),
        draggable: editable && !fijados.has(e.id),
        zIndex: contenedor ? -1 : 1,
        ariaLabel: dec?.previsualizacion ? t("lienzo.previsualizacionNombre", { nombre }) : nombre,
        data: { nombre, marcadas: estructura.hijos.get(e.id)?.filter((h) => sel.has(h.id)).map((h) => h.id), elemento: e, hijos: estructura.hijos.get(e.id) ?? [], decoracion: dec, estilo: estilos.get(e.id) ?? {}, fijado: fijados.has(e.id), contenedor, forma, proporcional: conProporcion(e.tipo), lenguaje, alRedimensionar: conAsas && !fijados.has(e.id) ? alRedimensionar : undefined },
      };
      return n;
    })];
    nodes = conservarMedidas(nuevos, untrack(() => nodes));
  });
  $effect(() => {
    if (panoramica) {
      edges = [];
      return;
    }
    const sel = new Set(seleccion.ids);
    const dibujados = carga.completa ? null : new Set(cargadosAhora.map((e) => e.id));
    const porId = new Map(escena.elementos.map((e) => [e.id, e]));
    // 008 RF-113e · Los puntos del archivo valen si ningún extremo se ha movido.
    const quieto = (id: string) => {
      const [c, g] = [cajas.get(id), porId.get(id)?.geometria];
      return Boolean(c && g && Math.abs(c.x - g.x) < 0.5 && Math.abs(c.y - g.y) < 0.5 && Math.abs(c.ancho - g.ancho) < 0.5 && Math.abs(c.alto - g.alto) < 0.5);
    };
    const conPuntos = (r: (typeof escena.relaciones)[number], o: string, d: string) => lenguaje === "bpmn" && r.puntos.length >= 2 && quieto(o) && quieto(d);
    // 005 RF-154b · Las que comparten nodos se apartan entre sí.
    const separadas = separaciones(
      escena.relaciones.flatMap((r) => {
        const [o, d] = [estructura.nodo.get(r.origen), estructura.nodo.get(r.destino)];
        return o && d && !conPuntos(r, o, d) ? [{ id: r.id, origen: o, destino: d }] : [];
      }),
      cajas,
      (id) => {
        const e = porId.get(id);
        return e ? ((e.forma as FormaNodo | undefined) ?? tipoNodo(lenguaje, e.tipo).forma) : undefined;
      },
    );
    edges = escena.relaciones
      .map((r) => ({ r, o: estructura.nodo.get(r.origen), d: estructura.nodo.get(r.destino) }))
      .filter((x): x is { r: typeof x.r; o: string; d: string } => Boolean(x.o && x.d && (!dibujados || (dibujados.has(x.o) && dibujados.has(x.d)))))
      .map(({ r, o, d }) => {
        const [a, b] = [cajas.get(o), cajas.get(d)];
        return { r, o, d, lados: a && b ? ladosDeRelacion(a, b) : (["derecha", "izquierda"] as const) };
      })
      .map(({ r, o, d, lados }) => {
        const trazo = r.trazo ?? trazoDe(lenguaje, r.tipo);
        const texto = [r.etiqueta, r.cardinalidad].filter(Boolean).join("  ");
        const puntos = conPuntos(r, o, d) ? r.puntos : undefined;
        const separacion = separadas.get(r.id);
        const anclas = puntos ? [puntoDeLado(cajas.get(o)!, lados[0]), puntoDeLado(cajas.get(d)!, lados[1])] : undefined;
        const estilo = [dasharray(trazo) && `stroke-dasharray: ${dasharray(trazo)}`, r.grueso && "stroke-width: 3", r.color && `stroke: ${r.color}`].filter(Boolean).join("; ");
        return {
        id: r.id,
        source: o,
        target: d,
        sourceHandle: lados[0],
        targetHandle: lados[1],
        type: puntos || separacion ? "recorrido" : "smoothstep",
        selected: sel.has(r.id),
        ...(estilo ? { style: estilo } : {}),
        ...(r.puntaOrigen ? { markerStart: idPunta(r.puntaOrigen, r.color) } : {}),
        ...(r.puntaDestino ? { markerEnd: idPunta(r.puntaDestino, r.color) } : {}),
        data: { trazo, puntos, anclas, separacion, rotulo: r.rotulo ?? undefined },
        ...(texto ? { label: texto } : {}),
        ariaLabel: texto ? `${r.tipo} ${texto}` : r.tipo,
        animated: false,
        };
      });
  });

  // RF-135 · Sin vista guardada se ve entero: lo encuadra InteriorGrafos con las
  // cajas de todo el modelo, sin depender de qué nodos estén montados o medidos.
  const inicial = untrack(() => guardada ?? { x: 0, y: 0, zoom: 1 });
  untrack(() => {
    zoomVista = inicial.zoom;
    nivelVista = nivelPorZoom(lenguaje, inicial.zoom);
  });

  const snap = $derived<[number, number] | undefined>(cuadricula ? [cuadricula, cuadricula] : undefined);

  // La selección de @xyflow solo pasa a la nuestra por gestos del usuario (clic,
  // arrastre o caja de selección): `onselectionchange` también se dispara al
  // reconstruir los nodos desde nuestra selección y no debe devolvérnosla vacía.
  let enCaja = false;
  let ultimaCaja: string[] = [];
  function alCambiarSeleccion({ nodes: ns, edges: es }: { nodes: Node[]; edges: Edge[] }) {
    ultimaCaja = [...ns.map((n) => n.id), ...es.map((e) => e.id)];
    if (enCaja) seleccion.fijar(ultimaCaja);
  }
  function elegir(id: string, suma: boolean) {
    if (suma) seleccion.alternar(id);
    else seleccion.fijar([id]);
  }
  const suma = (e: MouseEvent | TouchEvent) => "ctrlKey" in e && (e.ctrlKey || e.shiftKey);
  // 006 RF-055h · La primera pulsación selecciona la tabla, como siempre; con ella (o una de
  // sus columnas) ya seleccionada, pulsar una fila selecciona esa columna.
  function filaPulsada(nodo: string, objetivo: EventTarget | null): string | undefined {
    const dentro = seleccion.tiene(nodo) || (estructura.hijos.get(nodo)?.some((h) => seleccion.tiene(h.id)) ?? false);
    return dentro ? ((objetivo as Element | null)?.closest?.("[data-columna]")?.getAttribute("data-columna") ?? undefined) : undefined;
  }

  /** Un contenedor movido a mano lleva a su contenido (008 T007). */
  function conContenido(movs: ReturnType<typeof desplazar>) {
    const padres = new Map(escena.elementos.map((e) => [e.id, e.padre]));  
    const contenedores = new Set(escena.elementos.filter((e) => esContenedor(lenguaje, e)).map((e) => e.id));  
    return acompanarContenedores(movs, cajas, padres, contenedores, fijados);
  }

  function alSoltar({ nodes: movidos }: { nodes: Node[] }) {
    const movs = movidos
      .map((n) => ({ id: n.id, x: cuadricula ? ajustarACuadricula(n.position.x, cuadricula) : n.position.x, y: cuadricula ? ajustarACuadricula(n.position.y, cuadricula) : n.position.y }))
      .filter((m) => {
        const c = untrack(() => cajas.get(m.id));
        return !c || c.x !== m.x || c.y !== m.y;
      });
    if (movs.length > 0) onMover(conContenido(movs));
  }

  // Flechas: 1 paso de cuadrícula; Mayús, 10 (UI-SPEC T1). Con Alt, derecha e
  // izquierda cambian el ancho y abajo y arriba el alto (010 RF-116). Se captura
  // antes de que @xyflow mueva el nodo por su cuenta para que Go tenga una sola fuente.
  function alTeclear(e: KeyboardEvent) {
    if (!editable || !e.key.startsWith("Arrow") || e.ctrlKey) return;
    const objetivo = e.target as HTMLElement;
    if (objetivo.closest(".minimapa, input, textarea, select")) return;
    const dx = e.key === "ArrowLeft" ? -1 : e.key === "ArrowRight" ? 1 : 0;
    const dy = e.key === "ArrowUp" ? -1 : e.key === "ArrowDown" ? 1 : 0;
    if (!dx && !dy) return;
    // Lo que se dibuja dentro de un nodo (una columna) no se mueve por sí solo.
    const cs = seleccion.ids.map((id) => cajas.get(id)).filter((c): c is Caja => Boolean(c) && !fijados.has(c!.id) && estructura.nodo.get(c!.id) === c!.id);
    if (cs.length === 0) return;
    e.preventDefault();
    e.stopPropagation();
    const paso = (cuadricula ?? PASO_CUADRICULA) * (e.shiftKey ? 10 : 1);
    if (e.altKey) {
      if (!redimensionable) return;
      const proporcionales = new Set(escena.elementos.filter((x) => conProporcion(x.tipo)).map((x) => x.id));
      const rs = redimensionar(cs, dx * paso, dy * paso, cuadricula, proporcionales);
      if (rs.length > 0) onRedimensionar(rs);
      return;
    }
    onMover(conContenido(desplazar(cs, dx * paso, dy * paso, cuadricula)));
  }
</script>

<div bind:this={raiz} bind:clientWidth={ancho} bind:clientHeight={alto} class="grafos" class:grafos--mano={mano} class:grafos--inteligente={arrastre === "inteligente"} role="presentation" onkeydowncapture={alTeclear} onpointerover={alApuntar} onpointerdowncapture={quitarDestacado} onpointerleave={quitarDestacado} data-motor="xyflow" data-nodos={cargadosAhora.length} data-total={total}>
  <SvelteFlow
    bind:nodes
    bind:edges
    {nodeTypes}
    {edgeTypes}
    {...snap ? { snapGrid: snap } : {}}
    minZoom={ZOOM_MINIMO}
    maxZoom={ZOOM_MAXIMO}
    initialViewport={inicial}
    nodesConnectable={false}
    connectionMode={ConnectionMode.Loose}
    nodesDraggable={editable}
    onlyRenderVisibleElements={total > MIN_ELEMENTOS_PANORAMICA}
    onmove={(_, v) => {
      vistas?.recordarLienzo(escena.documentoId, v);
      zoomVista = v.zoom;
      nivelVista = nivelPorZoom(lenguaje, v.zoom);
      panoramica = usarPanoramica(v.zoom, total, panoramica);
    }}
    deleteKey={null}
    selectionOnDrag={arrastre === "recuadro"}
    selectionKey={mano ? null : "Shift"}
    panOnDrag={arrastre === "recuadro" ? [1, 2] : [0, 1, 2]}
    panActivationKey={null}
    multiSelectionKey={["Control", "Shift"]}
    onselectionchange={alCambiarSeleccion}
    onselectionstart={() => (enCaja = true)}
    onselectionend={() => {
      enCaja = false;
      seleccion.fijar(ultimaCaja);
    }}
    onnodeclick={({ node, event }) => elegir(filaPulsada(node.id, event.target) ?? node.id, suma(event))}
    onedgeclick={({ edge, event }) => elegir(edge.id, suma(event))}
    onpaneclick={({ event }) => {
      if (mano) return;
      const id = panoramica ? panoramicaRef?.bajo(event.clientX, event.clientY) : undefined;
      if (id) elegir(id, suma(event));
      else seleccion.limpiar();
    }}
    onnodedragstart={({ targetNode }) => {
      if (targetNode && !seleccion.tiene(targetNode.id)) seleccion.fijar([targetNode.id]);
    }}
    onnodedragstop={alSoltar}
    proOptions={{ hideAttribution: true }}
  >
    {#if cuadricula}<Background gap={cuadricula} />{/if}
    <InteriorGrafos documentoId={escena.documentoId} {seleccion} {cajaDe} {minimapa} {movimientoReducido} medida={{ ancho, alto }} zoomMinimo={ZOOM_MINIMO} zoomMaximo={ZOOM_MAXIMO} {encuadre} {ajuste} {guardada} {limitesTodo} {cajasNodos} {tamano} raiz={() => raiz} />
    {#if panoramica}
      <Panoramica bind:this={panoramicaRef} nodos={nodosPanoramica} segmentos={segmentosPanoramica} seleccionados={seleccionadosPanoramica} nombre={t("lienzo.panoramica.nombre", { elementos: total })} indicador={t("lienzo.panoramica.indicador")} />
    {/if}
  </SvelteFlow>
  <Puntas puntas={puntasDe(escena.relaciones)} />
  <AvisoCarga {carga} />
</div>

<style>
  .grafos {
    width: 100%;
    height: 100%;
    position: relative;
  }
  /* 006 RF-054h · La biblioteca pinta las líneas en un gris casi invisible: se
     usan los tokens de relación y del lienzo (DS-002). */
  .grafos :global(.svelte-flow) {
    --xy-edge-stroke: var(--canvas-relation);
    --xy-edge-stroke-width: 1.25;
    --xy-edge-stroke-selected: var(--focus);
    --xy-edge-label-background-color: var(--canvas);
    --xy-edge-label-color: var(--text-primary);
  }
  /* RF-138 · Grosor y contorno discontinuo: no depende solo del color. */
  .grafos :global(.svelte-flow__edge[data-destacado] .svelte-flow__edge-path) {
    stroke: var(--focus);
    stroke-width: 3;
  }
  .grafos :global(.svelte-flow__node[data-destacado]) {
    outline: var(--focus-width) dashed var(--focus);
    outline-offset: var(--space-1);
  }
  /* Con la mano, todo el gesto llega al fondo del lienzo: nada se arrastra ni se elige. */
  .grafos--mano :global(:is(.svelte-flow__node, .svelte-flow__node *, .svelte-flow__edge, .svelte-flow__edge *, .svelte-flow__selection, .svelte-flow__selection-wrapper, .svelte-flow__resize-control)) {
    pointer-events: none !important;
  }
  .grafos--mano :global(.svelte-flow__pane),
  .grafos--inteligente :global(.svelte-flow__pane) {
    cursor: grab;
  }
  .grafos--mano :global(.svelte-flow__pane:active),
  .grafos--inteligente :global(.svelte-flow__pane:active) {
    cursor: grabbing;
  }
</style>
