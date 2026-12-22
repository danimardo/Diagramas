<script lang="ts">
  // 005 · Actividad Estructura (RF-105) y 008 (UI-SPEC): árbol accesible de la
  // escena. Para BPMN anida procesos › carriles › elementos › flujos por
  // `padre`, en orden de recorrido; los demás lenguajes conservan su lista de
  // elementos con sus relaciones. Patrón de árbol de ARIA: flechas, Inicio,
  // Fin, abrir y cerrar; cada fila anuncia nivel, posición, tamaño del grupo y
  // estado. Solo se pintan las filas de una ventana alrededor de lo visible,
  // para que siga siendo usable con miles de elementos. Seleccionar aquí
  // selecciona en el lienzo y a la inversa.
  import { tick, untrack } from "svelte";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { es } from "../../shared/i18n/locales/es";
  import type { EscenaDTO } from "../../shared/contratos-escena";
  import type { Seleccion } from "../lienzo/seleccion.svelte";
  import { CLAVE_CARDINALIDAD, aplanar, construirArbol, mapaDePadres, modoDe, type FilaArbol, type NodoArbol } from "./modelo";

  interface Props {
    escena: EscenaDTO | null;
    seleccion: Seleccion;
    /** Lenguaje de la escena; con jerarquía (BPMN) el árbol se anida por `padre`. */
    lenguaje?: string | undefined;
  }
  let { escena, seleccion, lenguaje }: Props = $props();
  const t = usarTraductor().t;

  /** Altura por omisión de una fila (2 rem a 16 px) hasta medir la real. */
  const ALTO_FILA_DEFECTO = 32;
  /** Altura de la vista cuando aún no se ha medido (jsdom o antes del primer pintado). */
  const ALTO_VISTA_DEFECTO = 640;
  /** Filas extra pintadas arriba y abajo de la vista. */
  const SOBRANTE = 10;
  const SALTO_PAGINA = 10;

  const modo = $derived(modoDe(lenguaje));
  const raices = $derived(escena ? construirArbol(escena, modo) : []);
  const padres = $derived(mapaDePadres(raices));

  let abiertos = $state<Record<string, boolean>>({});
  const estaAbierto = (n: NodoArbol, nivel: number): boolean => abiertos[n.id] ?? (modo === "jerarquia" && nivel === 1);
  const filas = $derived(aplanar(raices, estaAbierto));
  const indices = $derived(new Map(filas.map((f, i) => [f.nodo.id, i])));

  // Fila con el foco (tabulación itinerante). Si queda oculta por un plegado, el foco pasa al antecesor visible.
  let foco = $state<string | null>(null);
  const indiceFoco = $derived.by(() => {
    let id = foco;
    for (let k = 0; id !== null && k < 256; k++) {
      const i = indices.get(id);
      if (i !== undefined) return i;
      id = padres.get(id) ?? null;
    }
    return filas.length > 0 ? 0 : -1;
  });
  const idFoco = $derived(filas[indiceFoco]?.nodo.id ?? null);

  // Ventana de filas pintadas.
  let contenedor = $state<HTMLElement>();
  let arbol = $state<HTMLElement>();
  let desplazamiento = $state(0);
  let altoVista = $state(0);
  let altoFila = $state(ALTO_FILA_DEFECTO);
  const inicio = $derived(Math.max(0, Math.min(filas.length, Math.floor(desplazamiento / altoFila) - SOBRANTE)));
  const fin = $derived(Math.min(filas.length, Math.ceil((desplazamiento + (altoVista || ALTO_VISTA_DEFECTO)) / altoFila) + SOBRANTE));
  const pintadas = $derived(filas.slice(inicio, fin));
  const focoPintado = $derived(indiceFoco >= inicio && indiceFoco < fin);

  $effect(() => {
    const c = contenedor;
    if (!c) return;
    altoVista = c.clientHeight;
    if (typeof ResizeObserver === "undefined") return;
    const o = new ResizeObserver(() => (altoVista = c.clientHeight));
    o.observe(c);
    return () => o.disconnect();
  });
  // La altura real de una fila (depende del tamaño de letra del sistema) manda sobre la de por omisión.
  $effect(() => {
    void pintadas.length;
    const fila = untrack(() => arbol?.querySelector<HTMLElement>('[role="treeitem"]'));
    const alto = fila?.getBoundingClientRect().height ?? 0;
    if (alto > 0) untrack(() => (altoFila = alto));
  });

  function alDesplazar() {
    if (contenedor) desplazamiento = contenedor.scrollTop;
  }

  /** Desplaza lo justo para que la fila `j` quede a la vista. */
  function mostrar(j: number) {
    const vista = altoVista || ALTO_VISTA_DEFECTO;
    const arriba = j * altoFila;
    const abajo = arriba + altoFila;
    let nuevo = desplazamiento;
    if (arriba < desplazamiento) nuevo = arriba;
    else if (abajo > desplazamiento + vista) nuevo = abajo - vista;
    if (nuevo === desplazamiento) return;
    desplazamiento = nuevo;
    if (contenedor) contenedor.scrollTop = nuevo;
  }

  function filaDom(id: string): HTMLElement | undefined {
    return [...(arbol?.children ?? [])].find((x): x is HTMLElement => x instanceof HTMLElement && x.dataset["id"] === id);
  }

  async function irA(j: number) {
    if (filas.length === 0) return;
    const i = Math.max(0, Math.min(filas.length - 1, j));
    const id = (filas[i] as FilaArbol).nodo.id;
    foco = id;
    mostrar(i);
    const ya = filaDom(id);
    if (ya) return ya.focus();
    await tick();
    filaDom(id)?.focus();
  }

  // Con el árbol sin fila pintada con el foco, la tabulación entra por el propio árbol y lo lleva a su fila.
  function alEnfocarArbol(e: FocusEvent) {
    if (e.target === arbol && indiceFoco >= 0) void irA(indiceFoco);
  }

  // La selección hecha en el lienzo abre los antecesores, lleva el foco itinerante y muestra la fila.
  $effect(() => {
    const ultimo = seleccion.ids.at(-1);
    untrack(() => {
      if (ultimo === undefined || !padres.has(ultimo)) return;
      for (let p = padres.get(ultimo) ?? null, k = 0; p !== null && k < 256; p = padres.get(p) ?? null, k++) abiertos[p] = true;
      foco = ultimo;
      void tick().then(() => {
        const j = indices.get(ultimo);
        if (j !== undefined) mostrar(j);
      });
    });
  });

  function alternar(f: FilaArbol, abrir = !estaAbierto(f.nodo, f.nivel)) {
    if (f.nodo.hijos.length > 0) abiertos[f.nodo.id] = abrir;
  }

  function elegir(id: string, suma = false) {
    if (suma) seleccion.alternar(id);
    else seleccion.fijar([id]);
    seleccion.pedirRevelar(id);
  }

  let buscado = "";
  let temporizador: ReturnType<typeof setTimeout> | undefined;
  function escribir(tecla: string, desde: number) {
    clearTimeout(temporizador);
    buscado += tecla.toLowerCase();
    temporizador = setTimeout(() => (buscado = ""), 700);
    const n = filas.length;
    // Una misma letra repetida recorre las coincidencias; varias letras afinan la búsqueda desde la fila actual.
    const repetida = buscado.length > 1 && [...buscado].every((c) => c === buscado[0]);
    const prefijo = repetida ? (buscado[0] as string) : buscado;
    const arranque = repetida || buscado.length === 1 ? desde + 1 : desde;
    for (let k = 0; k < n; k++) {
      const j = (arranque + k) % n;
      if ((filas[j] as FilaArbol).nodo.nombre.toLowerCase().startsWith(prefijo)) {
        void irA(j);
        return;
      }
    }
  }

  async function alTeclear(e: KeyboardEvent, f: FilaArbol) {
    if (e.altKey || e.metaKey) return;
    const i = indices.get(f.nodo.id) ?? 0;
    const tieneHijos = f.nodo.hijos.length > 0;
    switch (e.key) {
      case "ArrowDown":
        e.preventDefault();
        return void irA(i + 1);
      case "ArrowUp":
        e.preventDefault();
        return void irA(i - 1);
      case "Home":
        e.preventDefault();
        return void irA(0);
      case "End":
        e.preventDefault();
        return void irA(filas.length - 1);
      case "PageDown":
        e.preventDefault();
        return void irA(i + SALTO_PAGINA);
      case "PageUp":
        e.preventDefault();
        return void irA(i - SALTO_PAGINA);
      case "ArrowRight":
        e.preventDefault();
        if (!tieneHijos) return;
        if (!estaAbierto(f.nodo, f.nivel)) return alternar(f, true);
        return void irA(i + 1);
      case "ArrowLeft": {
        e.preventDefault();
        if (tieneHijos && estaAbierto(f.nodo, f.nivel)) return alternar(f, false);
        const p = f.padre === null ? undefined : indices.get(f.padre);
        if (p !== undefined) void irA(p);
        return;
      }
      case "Enter":
      case " ":
        e.preventDefault();
        return elegir(f.nodo.id, e.ctrlKey);
      case "*": {
        e.preventDefault();
        const hermanos = f.padre === null ? raices : (hijosDe(f.padre) ?? []);
        for (const h of hermanos) if (h.hijos.length > 0) abiertos[h.id] = true;
        return;
      }
      default:
        if (e.key.length === 1 && !e.ctrlKey) escribir(e.key, i);
    }
  }

  function hijosDe(id: string): readonly NodoArbol[] | undefined {
    const j = indices.get(id);
    return j === undefined ? undefined : (filas[j] as FilaArbol).nodo.hijos;
  }

  function alHacerClic(f: FilaArbol, e: MouseEvent) {
    foco = f.nodo.id;
    elegir(f.nodo.id, e.ctrlKey);
    if (!e.ctrlKey) alternar(f);
  }

  const textoSegun = (prefijo: string, valor: string): string => {
    const clave = `${prefijo}.${valor}`;
    return clave in es ? t(clave as ClaveTexto) : valor;
  };

  function textoRelacion(r: { origen?: string | undefined; destino?: string | undefined; cardinalidad?: string | undefined }): string {
    const clave = r.cardinalidad ? CLAVE_CARDINALIDAD[r.cardinalidad] : undefined;
    const card = clave ? t(clave) : (r.cardinalidad ?? t("estructura.card.sinDato"));
    return t("estructura.relacion", { origen: r.origen ?? "", destino: r.destino ?? "", cardinalidad: card });
  }

  /** Nombre accesible de la fila: tipo, nombre y, si los tiene, cuántos elementos o flujos contiene. */
  function texto(f: FilaArbol): string {
    const n = f.nodo;
    if (modo === "jerarquia") {
      if (n.clase === "relacion") return t("estructura.bpmn.flujo", { tipo: textoSegun("estructura.flujo", n.tipo), origen: n.origen ?? "", destino: n.destino ?? "" });
      const marcas = { tipo: textoSegun("bpmn.tipo", n.tipo), nombre: n.nombre || t("estructura.sinNombre") };
      const flujos = n.hijos.length - n.nElementos;
      if (n.nElementos > 0) return t("estructura.bpmn.contenedor", { ...marcas, n: n.nElementos });
      if (flujos > 0) return t("estructura.bpmn.conFlujos", { ...marcas, n: flujos });
      return t("estructura.bpmn.elemento", marcas);
    }
    if (n.clase === "relacion") return textoRelacion(n);
    if (n.tipo === "columna") return t("estructura.columna", { nombre: n.nombre });
    return t("estructura.elemento", { tipo: n.tipo, nombre: n.nombre, n: n.hijos.filter((h) => h.clase === "relacion").length });
  }
</script>

<div class="est" data-testid="estructura" bind:this={contenedor} onscroll={alDesplazar}>
  {#if filas.length === 0}
    <p class="est__vacio">{t("estructura.vacio")}</p>
  {:else}
    <div
      role="tree"
      aria-label={t("estructura.arbol")}
      aria-multiselectable="true"
      tabindex={focoPintado ? undefined : 0}
      bind:this={arbol}
      class="est__arbol"
      style:padding-block-start="{inicio * altoFila}px"
      style:padding-block-end="{(filas.length - fin) * altoFila}px"
      onfocus={alEnfocarArbol}
    >
      {#each pintadas as f (f.nodo.id)}
        {@const abierta = estaAbierto(f.nodo, f.nivel)}
        {@const nombre = texto(f)}
        <div
          role="treeitem"
          tabindex={f.nodo.id === idFoco ? 0 : -1}
          aria-selected={seleccion.tiene(f.nodo.id)}
          aria-expanded={f.nodo.hijos.length > 0 ? abierta : undefined}
          aria-level={f.nivel}
          aria-posinset={f.posicion}
          aria-setsize={f.hermanos}
          class="est__item"
          class:est__item--rel={f.nodo.clase === "relacion"}
          style:padding-inline-start="calc(var(--space-2) + {f.nivel - 1} * var(--space-4))"
          data-id={f.nodo.id}
          data-tipo={f.nodo.clase === "relacion" ? "relacion" : undefined}
          title={nombre}
          onkeydown={(e) => void alTeclear(e, f)}
          onfocus={() => (foco = f.nodo.id)}
          onclick={(e) => alHacerClic(f, e)}
        >
          <span class="est__flecha" aria-hidden="true"></span>
          <span class="est__texto">{nombre}</span>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .est {
    min-height: 0;
    height: 100%;
    overflow: auto;
  }
  .est__arbol {
    box-sizing: border-box;
  }
  .est__item {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    height: var(--space-8);
    padding-block: 0;
    padding-inline-end: var(--space-2);
    border-radius: var(--radius-sm);
    cursor: pointer;
    white-space: nowrap;
  }
  .est__texto {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  /* Triángulo que indica si la fila se puede abrir; las filas sin hijos reservan el mismo hueco. */
  .est__flecha {
    flex: none;
    width: var(--space-2);
    height: var(--space-2);
  }
  .est__item[aria-expanded] .est__flecha {
    border-inline-start: var(--space-2) solid currentColor;
    border-block: var(--space-1) solid transparent;
    width: 0;
    height: 0;
  }
  .est__item[aria-expanded="true"] .est__flecha {
    transform: rotate(90deg);
  }
  .est__item[aria-selected="true"] {
    background: var(--surface-sunken);
    font-weight: 600;
  }
  .est__item:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: -2px;
  }
  .est__arbol:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: -2px;
  }
  .est__vacio {
    margin: 0;
    color: var(--text-secondary);
  }
</style>
