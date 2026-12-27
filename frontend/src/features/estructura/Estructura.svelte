<script lang="ts">
  // 005 · Actividad Estructura (RF-105) y 008 (UI-SPEC): árbol accesible de la
  // escena. Para BPMN anida procesos › carriles › elementos › flujos por
  // `padre`, en orden de recorrido; los demás lenguajes conservan su lista de
  // elementos con sus relaciones. Patrón de árbol de ARIA: flechas, Inicio,
  // Fin, abrir y cerrar; cada fila anuncia nivel, posición, tamaño del grupo y
  // estado. Solo se pintan las filas de una ventana alrededor de lo visible,
  // para que siga siendo usable con miles de elementos. Seleccionar aquí
  // selecciona en el lienzo y a la inversa.
  import Explica from "../ayuda/Explica.svelte";
  import { tick, untrack } from "svelte";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { es } from "../../shared/i18n/locales/es";
  import type { EscenaDTO } from "../../shared/contratos-escena";
  import Mascara from "../../design-system/icons/Mascara.svelte";
  import { colorCss, describirCampo, ICONO_FAMILIA, MARCAS } from "../lienzo/campo";
  import type { EstiloElemento } from "../lienzo/motor";
  import type { Seleccion } from "../lienzo/seleccion.svelte";
  import { CLAVE_CARDINALIDAD, aplanar, construirArbol, construirDbml, filtrarDbml, mapaDePadres, modoDe, type FilaArbol, type NodoArbol } from "./modelo";

  interface Props {
    escena: EscenaDTO | null;
    seleccion: Seleccion;
    /** Lenguaje de la escena; con jerarquía (BPMN) el árbol se anida por `padre`. */
    lenguaje?: string | undefined;
    /** Estilos resueltos del lienzo: el color puesto a mano o por una regla manda (006 RF-054e). */
    estilos?: ReadonlyMap<string, EstiloElemento> | undefined;
  }
  let { escena, seleccion, lenguaje, estilos }: Props = $props();
  const t = usarTraductor().t;

  /** Altura por omisión de una fila (2 rem a 16 px) hasta medir la real. */
  const ALTO_FILA_DEFECTO = 32;
  /** Altura de la vista cuando aún no se ha medido (jsdom o antes del primer pintado). */
  const ALTO_VISTA_DEFECTO = 640;
  /** Filas extra pintadas arriba y abajo de la vista. */
  const SOBRANTE = 10;
  const SALTO_PAGINA = 10;
  const FAMILIAS = Object.entries(ICONO_FAMILIA) as [keyof typeof ICONO_FAMILIA, (typeof ICONO_FAMILIA)[keyof typeof ICONO_FAMILIA]][];

  const modo = $derived(modoDe(lenguaje));
  const agrupado = $derived(lenguaje === "dbml");
  const todas = $derived(!escena ? [] : agrupado ? construirDbml(escena) : construirArbol(escena, modo));
  let filtro = $state("");
  const filtrando = $derived(agrupado && filtro.trim() !== "");
  const filtrado = $derived(filtrando ? filtrarDbml(todas, filtro) : null);
  const raices = $derived(filtrado?.nodos ?? todas);
  const padres = $derived(mapaDePadres(raices));

  let abiertos = $state<Record<string, boolean>>({});
  /** Lo abierto o cerrado a mano mientras se filtra; no toca el árbol sin filtro. */
  let abiertosFiltro = $state<Record<string, boolean>>({});
  $effect(() => {
    void filtro;
    untrack(() => (abiertosFiltro = {}));
  });
  const estaAbierto = (n: NodoArbol, nivel: number): boolean =>
    filtrado ? (abiertosFiltro[n.id] ?? filtrado.abrir.has(n.id)) : (abiertos[n.id] ?? (n.clase === "seccion" || (modo === "jerarquia" && nivel === 1)));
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
    if (f.nodo.hijos.length > 0) (filtrando ? abiertosFiltro : abiertos)[f.nodo.id] = abrir;
  }

  function elegir(n: NodoArbol, suma = false) {
    // Un área deducida no es un elemento del diagrama: su encabezado solo abre y cierra.
    if (n.clase === "seccion" && n.tipo === "area") return;
    const id = n.ref ?? n.id;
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
        if (f.nodo.clase === "seccion" && f.nodo.tipo === "area") return alternar(f);
        return elegir(f.nodo, e.ctrlKey);
      case "*": {
        e.preventDefault();
        const hermanos = f.padre === null ? raices : (hijosDe(f.padre) ?? []);
        for (const h of hermanos) if (h.hijos.length > 0) (filtrando ? abiertosFiltro : abiertos)[h.id] = true;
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
    elegir(f.nodo, e.ctrlKey);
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
    if (n.clase === "seccion")
      return t(n.tipo === "grupo" ? "estructura.grupo" : "estructura.area", { nombre: n.nombre || t("estructura.otras"), n: n.cuenta ?? 0 });
    if (n.campo) return `${t("estructura.columna", { nombre: n.nombre })}, ${describirCampo(n.campo, t).slice(n.nombre.length + 2)}`;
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
    return t("estructura.elemento", { tipo: textoSegun("estructura.tipo", n.tipo), nombre: n.nombre, n: n.cuenta ?? n.hijos.filter((h) => h.clase === "relacion").length });
  }

  const colorDe = (n: NodoArbol) => estilos?.get(n.id)?.acento ?? colorCss(n.color, n.colorOscuro);

  /** Del filtro al árbol con la flecha abajo. */
  function alTeclearFiltro(e: KeyboardEvent) {
    if (e.key === "ArrowDown") {
      e.preventDefault();
      void irA(0);
    } else if (e.key === "Escape" && filtro !== "") {
      e.preventDefault();
      e.stopPropagation();
      filtro = "";
    }
  }
</script>

<div class="est-panel">
{#if agrupado && todas.length > 0}
  <div class="con-ayuda">
    <div class="est__filtro">
      <Mascara name="search" />
      <input type="search" bind:value={filtro} aria-label={t("estructura.filtrar")} placeholder={t("estructura.filtrar")} onkeydown={alTeclearFiltro} />
    </div>
    <Explica de="estructura">
      <span class="est__leyenda">
        <span><span class="est__color" aria-hidden="true"></span>{t("estructura.leyenda.color")}</span>
        {#each FAMILIAS as [familia, icono] (familia)}
          <span><span class="est__icono" data-familia={familia} aria-hidden="true"><Mascara name={icono} /></span>{t(`campo.familia.${familia}`)}</span>
        {/each}
        {#each MARCAS as m (m.marca)}
          <span><span class="est__marca" data-marca={m.marca} aria-hidden="true"><Mascara name={m.icono} /></span>{t(`campo.${m.marca}`)}</span>
        {/each}
        <span><span class="est__icono" aria-hidden="true">?</span>{t("campo.nulable")}</span>
      </span>
    </Explica>
  </div>
{/if}
<div class="est" data-testid="estructura" bind:this={contenedor} onscroll={alDesplazar}>
  {#if filas.length === 0}
    <p class="est__vacio">{t(filtrando ? "estructura.sinCoincidencias" : "estructura.vacio")}</p>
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
          aria-selected={seleccion.tiene(f.nodo.ref ?? f.nodo.id)}
          aria-expanded={f.nodo.hijos.length > 0 ? abierta : undefined}
          aria-level={f.nivel}
          aria-posinset={f.posicion}
          aria-setsize={f.hermanos}
          class="est__item"
          class:est__item--rel={f.nodo.clase === "relacion"}
          class:est__item--seccion={f.nodo.clase === "seccion"}
          aria-label={agrupado ? nombre : undefined}
          style:--color={agrupado ? colorDe(f.nodo) : undefined}
          style:padding-inline-start="calc(var(--space-2) + {f.nivel - 1} * var(--space-4))"
          data-id={f.nodo.id}
          data-tipo={f.nodo.clase === "relacion" ? "relacion" : undefined}
          title={nombre}
          onkeydown={(e) => void alTeclear(e, f)}
          onfocus={() => (foco = f.nodo.id)}
          onclick={(e) => alHacerClic(f, e)}
        >
          <span class="est__flecha" aria-hidden="true"></span>
          {#if !agrupado}
            <span class="est__texto">{nombre}</span>
          {:else if f.nodo.clase === "seccion"}
            <span class="est__texto est__seccion" aria-hidden="true">{f.nodo.nombre || t("estructura.otras")}</span>
            <span class="est__cuenta" aria-hidden="true">{t("estructura.tablas", { n: f.nodo.cuenta ?? 0 })}</span>
          {:else if f.nodo.campo}
            {@const c = f.nodo.campo}
            <span class="est__icono" data-familia={c.familia} aria-hidden="true"><Mascara name={ICONO_FAMILIA[c.familia]} /></span>
            <span class="est__texto est__campo" class:est__campo--pk={c.pk} aria-hidden="true">{c.nombre}</span>
            {#each MARCAS as m (m.marca)}
              {#if c[m.marca]}<span class="est__marca" data-marca={m.marca} aria-hidden="true"><Mascara name={m.icono} /></span>{/if}
            {/each}
            {#if c.tipo}<span class="est__tipo" aria-hidden="true">{c.tipo}{c.nulable ? "?" : ""}</span>{/if}
          {:else if f.nodo.clase === "relacion"}
            <span class="est__icono" aria-hidden="true"><Mascara name="link" /></span>
            <span class="est__texto" aria-hidden="true">{f.nodo.origen} → {f.nodo.destino}</span>
          {:else if f.nodo.tipo === "tabla"}
            <span class="est__color" aria-hidden="true"></span>
            <span class="est__texto est__tabla" aria-hidden="true">{f.nodo.nombre}</span>
            <span class="est__cuenta" aria-hidden="true"><Mascara name="spline" />{f.nodo.cuenta}</span>
          {:else}
            <span class="est__texto" aria-hidden="true">{nombre}</span>
          {/if}
        </div>
      {/each}
    </div>
  {/if}
</div>
</div>

<style>
  .est-panel {
    display: flex;
    flex-direction: column;
    min-height: 0;
    height: 100%;
    gap: var(--space-2);
  }
  .est {
    flex: 1;
    min-height: 0;
    overflow: auto;
  }
  .est__leyenda {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--space-1) var(--space-3);
    margin-top: var(--space-3);
  }
  .est__leyenda > span {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .est__filtro {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-1) var(--space-2);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
  }
  .est__filtro:focus-within {
    outline: var(--focus-width) solid var(--focus);
  }
  .est__filtro input {
    flex: 1;
    min-width: 0;
    border: 0;
    outline: 0;
    background: transparent;
    color: var(--text-primary);
    font: inherit;
  }
  .est__item--seccion {
    color: var(--color, var(--text-secondary));
    font-size: var(--text-caption-size);
    font-weight: 600;
  }
  .est__item--seccion .est__seccion {
    flex: 1;
  }
  .est__tabla {
    flex: 1;
    font-family: var(--font-mono);
    font-weight: 600;
    font-size: var(--text-code-size);
  }
  .est__color {
    flex: none;
    width: var(--space-1);
    height: var(--space-4);
    border-radius: var(--radius-xs);
    background: var(--color, var(--border-strong));
  }
  .est__cuenta {
    display: inline-flex;
    flex: none;
    align-items: center;
    gap: var(--space-1);
    color: var(--text-secondary);
    font-size: var(--text-caption-size);
    font-weight: 400;
  }
  .est__campo {
    flex: 0 1 auto;
    margin-inline-end: 0;
  }
  .est__campo--pk {
    font-weight: 600;
  }
  .est__icono,
  .est__marca {
    display: inline-flex;
    flex: none;
    color: var(--text-secondary);
  }
  .est__icono[data-familia="numero"] { color: var(--cat-0); }
  .est__icono[data-familia="texto"] { color: var(--cat-1); }
  .est__icono[data-familia="fecha"] { color: var(--cat-4); }
  .est__icono[data-familia="logico"] { color: var(--cat-2); }
  .est__icono[data-familia="enumeracion"] { color: var(--cat-6); }
  .est__icono[data-familia="json"] { color: var(--cat-5); }
  .est__icono[data-familia="binario"] { color: var(--cat-7); }
  .est__icono[data-familia="identificador"] { color: var(--cat-3); }
  .est__marca[data-marca="pk"] { color: var(--status-warning); }
  .est__marca[data-marca="fk"] { color: var(--cat-0); }
  .est__marca[data-marca="unico"] { color: var(--cat-4); }
  .est__marca[data-marca="indice"] { color: var(--cat-6); }
  .est__tipo {
    max-width: 50%;
    margin-inline-start: auto;
    overflow: hidden;
    text-overflow: ellipsis;
    color: var(--text-secondary);
    font-size: var(--text-caption-size);
    font-weight: 400;
    flex: 0 100 auto;
    min-width: 4ch;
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
