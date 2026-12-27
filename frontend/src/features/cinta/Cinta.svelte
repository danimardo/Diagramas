<script lang="ts">
  // 005 · Cinta del documento (RF-152, UI-DEC-040): una sola barra sobre el
  // código y el diagrama, con grupos y sin pestañas. Se pliega a una fila de
  // iconos a petición o por falta de ancho, y lo que aun así no cabe pasa a
  // «Más». Es una barra de herramientas: una parada de tabulación y flechas.
  import Explica from "../ayuda/Explica.svelte";
  import type { IdAyuda } from "../ayuda/ids";
  import { onMount, tick, untrack, type Snippet } from "svelte";
  import { Button, flotar, Tooltip } from "../../design-system";
  import { NIVELES_DETALLE } from "../../shared/contratos-modelo";
  import type { EscenaDTO } from "../../shared/contratos-escena";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { EstadoDbml } from "../dbml/estado.svelte";
  import { AccionesLienzo } from "../lienzo/acciones.svelte";
  import type { ControlesLienzo } from "../lienzo/controles.svelte";
  import type { EstadoLienzo } from "../lienzo/estado.svelte";
  import type { Lenguaje } from "../lienzo/extensiones";
  import MenuBarra from "../lienzo/MenuBarra.svelte";
  import type { Disposicion } from "../paneles/disposicion.svelte";
  import BotonCinta from "./BotonCinta.svelte";

  interface Lienzo {
    estado: EstadoLienzo;
    escena: EscenaDTO;
    lenguaje: Lenguaje | undefined;
    soloLectura: boolean;
    dbml?: EstadoDbml | undefined;
  }
  interface Props {
    controles: ControlesLienzo;
    /** Diagrama a la vista; sin él no salen sus grupos. */
    lienzo?: Lienzo | undefined;
    /** Sin ella (segunda ventana) no sale el grupo «Ventana». */
    disposicion?: Disposicion | undefined;
    /** Abre el lienzo en otra ventana nativa. Sin función, la acción queda deshabilitada con su motivo. */
    onVentanaNueva?: (() => void) | undefined;
    /** El sistema no pudo abrir la ventana. */
    falloVentana?: boolean;
    conversion?:
      | {
          opciones: { id: string; texto: string; deshabilitada?: boolean; motivo?: string }[];
          onElegir: (id: string) => void;
          error: { codigo: string; texto: string } | undefined;
          aviso: string;
        }
      | undefined;
    /** Contenido al final de la fila (etiqueta de familia). */
    final?: Snippet | undefined;
  }
  let { controles, lienzo, disposicion, onVentanaNueva, falloVentana = false, conversion, final }: Props = $props();
  const t = usarTraductor().t;

  const acciones = new AccionesLienzo(() => ({ estado: lienzo!.estado, escena: lienzo!.escena, lenguaje: lienzo!.lenguaje, soloLectura: lienzo!.soloLectura, controles, t }));
  const dbml = $derived(lienzo?.dbml);
  const seleccion = $derived(lienzo ? acciones.seleccionados.length : 0);
  const todosFijados = $derived(lienzo ? acciones.todosFijados : false);
  const editable = $derived(lienzo ? acciones.editable : false);
  const calculando = $derived(lienzo ? acciones.calculando : false);
  const motivoEdicion = $derived(lienzo ? acciones.motivo : "");

  const motivoReorganizar = $derived(motivoEdicion || (calculando ? t("lienzo.reorganizando") : ""));
  const motivoAlinear = $derived(!lienzo ? "" : motivoEdicion || (!acciones.motor.admiteMover ? t("cinta.motivo.noAdmite") : seleccion < 2 ? t("lienzo.motivo.variosElementos") : ""));
  const motivoSeleccion = $derived(motivoEdicion || (seleccion === 0 ? t("lienzo.motivo.sinSeleccion") : ""));

  // Leyenda de los trazos (006): se abre desde su botón.
  let leyenda = $state(false);
  let anclaLeyenda = $state<HTMLElement>();
  const trazos = $derived([["fisica", ""], ["logica", "10 6"], ["sugerida", "2 5"], ...((dbml?.vistasBd.length ?? 0) > 0 ? [["vista", "12 4 2 4"]] : [])] as [string, string][]);

  const opcionesDetalle = $derived(
    !dbml
      ? []
      : [
          { id: "auto", texto: `${t("dbml.detalle.auto")}${dbml.niveles.global === null ? " ✓" : ""}` },
          ...NIVELES_DETALLE.map((n) => ({ id: n, texto: `${t(`dbml.nivel.${n}` as ClaveTexto)}${dbml.niveles.global === n ? " ✓" : ""}` })),
        ],
  );
  function alElegirVista(id: string) {
    if (!dbml) return;
    if (id === "") dbml.volverAlModelo();
    else void dbml.abrirVista(id);
  }

  // «Ventana»: distribución de los paneles (005 RF-017).
  const externo = $derived(disposicion?.externas.includes("lienzo") ?? false);
  let nombrando = $state(false);
  let nombre = $state("");
  const opcionesDistribucion = $derived(
    !disposicion
      ? []
      : [
          { id: "dividir:horizontal", texto: t("paneles.dividirDerecha") },
          { id: "dividir:vertical", texto: t("paneles.dividirAbajo") },
          { id: "unir", texto: t("paneles.unir"), deshabilitada: disposicion.paneles.length < 2, motivo: t("paneles.unirNoDisponible") },
          { id: "ventana", texto: t("paneles.ventanaNueva"), deshabilitada: !onVentanaNueva || externo, motivo: t(externo ? "paneles.lienzoExterno" : "paneles.ventanaNoDisponible") },
          { id: "maximizar", texto: disposicion.maximizado ? t("paneles.restaurar") : t("paneles.maximizar") },
          { id: "guardar", texto: t("paneles.guardar") },
          ...disposicion.guardadas.map((g) => ({ id: `usar:${g.nombre}`, texto: t("paneles.aplicar", { nombre: g.nombre }) })),
          { id: "restablecer", texto: t("paneles.restablecer") },
        ],
  );
  function distribuir(id: string) {
    if (!disposicion) return;
    if (id.startsWith("dividir:")) disposicion.dividir(id.slice(8) as "horizontal" | "vertical");
    else if (id === "unir") disposicion.unir();
    else if (id === "ventana") onVentanaNueva?.();
    else if (id === "maximizar") disposicion.alternarMaximizado();
    else if (id === "guardar") nombrando = true;
    else if (id.startsWith("usar:")) disposicion.aplicar(id.slice(5));
    else if (id === "restablecer") disposicion.restablecer();
  }
  function guardarDistribucion() {
    if (disposicion?.guardar(nombre)) {
      nombrando = false;
      nombre = "";
    }
  }

  // Ancho: primero solo iconos; después, grupos enteros a «Más» por la derecha.
  let barra = $state<HTMLElement>();
  let fila = $state<HTMLElement>();
  let finalEl = $state<HTMLElement>();
  let auto = $state(false);
  let fuera = $state(0);
  let mas = $state(false);
  let masEl = $state<HTMLElement>();
  let ancho = $state(0);
  let medida = 0;
  const compacta = $derived(controles.plegada || auto);

  const grupos = $derived(
    [
      lienzo && { id: "navegar", nombre: t("cinta.navegar"), contenido: navegar },
      lienzo && dbml && { id: "vista", nombre: t("cinta.vista"), contenido: vista },
      lienzo && { id: "mostrar", nombre: t("cinta.mostrar"), contenido: mostrar },
      lienzo && { id: "organizar", nombre: t("cinta.organizar"), contenido: organizar },
      disposicion && { id: "ventana", nombre: t("cinta.ventana"), contenido: ventana },
      conversion && { id: "convertir", nombre: t("cinta.convertir"), contenido: convertir },
    ].filter((g): g is { id: string; nombre: string; contenido: Snippet } => Boolean(g)),
  );
  // RF-155: qué grupo necesita explicación; plegada, una sola para todos.
  const explicaciones = $derived<Record<string, IdAyuda[]>>({
    vista: ["vista"],
    mostrar: dbml ? ["detalle", "indicadores", "sugeridas", "leyenda"] : [],
    organizar: lienzo && acciones.motor.admiteMover ? ["reorganizar"] : [],
  });
  const explicadas = $derived(grupos.flatMap((g) => explicaciones[g.id] ?? []));

  const visibles = $derived(grupos.slice(0, Math.max(0, grupos.length - fuera)));
  const ocultos = $derived(grupos.slice(Math.max(0, grupos.length - fuera)));
  // Todo lo que cambia la anchura natural de la fila.
  const firma = $derived(
    [ancho, controles.plegada, t("cinta.mas"), grupos.map((g) => g.id).join(), calculando, todosFijados, externo, dbml?.vistaActiva, dbml?.vistas.map((v) => v.nombre).join(), dbml?.vistasBd.length].join("|"),
  );

  const desborda = () => Boolean(fila && fila.scrollWidth > fila.clientWidth + 1);
  async function ajustarAncho() {
    const n = ++medida;
    auto = false;
    fuera = 0;
    await tick();
    if (n !== medida || !desborda()) return;
    auto = true;
    await tick();
    while (n === medida && fuera < grupos.length && desborda()) {
      fuera++;
      await tick();
    }
    if (fuera === 0) mas = false;
  }
  $effect(() => {
    void firma;
    untrack(() => void ajustarAncho());
  });

  // Una sola parada de tabulación; las flechas recorren los controles.
  let actual: HTMLElement | undefined;
  const controlesDeBarra = () =>
    [...(barra?.querySelectorAll<HTMLElement>("button, select") ?? [])].filter((e) => !e.closest("[role='menu'], form, [role='dialog']") && !(e as HTMLButtonElement).disabled);
  function repartirTabulacion() {
    const lista = controlesDeBarra();
    if (!actual || !lista.includes(actual)) actual = lista[0];
    for (const e of lista) {
      const i = e === actual ? 0 : -1;
      if (e.tabIndex !== i) e.tabIndex = i;
    }
  }
  function alEnfocar(e: FocusEvent) {
    if (controlesDeBarra().includes(e.target as HTMLElement)) {
      actual = e.target as HTMLElement;
      repartirTabulacion();
    }
  }
  function alTeclear(e: KeyboardEvent) {
    if (e.defaultPrevented) return;
    const objetivo = e.target as HTMLElement;
    if (objetivo.closest("input, textarea, [role='menu']")) return;
    if (e.key === "Escape" && (mas || leyenda)) {
      e.preventDefault();
      mas = false;
      leyenda = false;
      return;
    }
    if (lienzo) acciones.teclear(e);
    if (e.defaultPrevented || e.ctrlKey || e.altKey || e.metaKey) return;
    const lista = controlesDeBarra();
    const i = lista.indexOf(objetivo);
    if (i < 0) return;
    const destino = e.key === "ArrowRight" ? (i + 1) % lista.length : e.key === "ArrowLeft" ? (i - 1 + lista.length) % lista.length : e.key === "Home" ? 0 : e.key === "End" ? lista.length - 1 : -1;
    if (destino < 0) return;
    e.preventDefault();
    lista[destino]?.focus();
  }
  function alPulsarFuera(e: PointerEvent) {
    const o = e.target as Node;
    if (mas && !masEl?.contains(o)) mas = false;
    if (leyenda && !anclaLeyenda?.contains(o)) leyenda = false;
  }

  onMount(() => {
    const cambios = new MutationObserver(repartirTabulacion);
    cambios.observe(barra!, { childList: true, subtree: true });
    repartirTabulacion();
    let tamanos: ResizeObserver | undefined;
    if (typeof ResizeObserver !== "undefined") {
      tamanos = new ResizeObserver(() => (ancho = barra!.clientWidth + (finalEl?.offsetWidth ?? 0) / 10000));
      tamanos.observe(barra!);
      if (finalEl) tamanos.observe(finalEl);
    }
    void document.fonts?.ready.then(() => void ajustarAncho());
    return () => {
      medida++;
      cambios.disconnect();
      tamanos?.disconnect();
    };
  });
</script>

<svelte:window onpointerdowncapture={alPulsarFuera} />

{#snippet navegar()}
  <BotonCinta grande icono="hand" nombre={t("lienzo.mano")} pulsado={controles.mano} atajo={t("tecla.espacio")} ayuda={t("tip.mano")} onclick={() => controles.alternarMano()} />
  <BotonCinta grande icono="scan" nombre={t("lienzo.ajustarVentana")} texto={t("cinta.ajustar")} atajo="Ctrl+0" aria-keyshortcuts="Control+0" ayuda={t("tip.ajustar")} onclick={() => controles.ajuste++} />
{/snippet}

{#snippet vista()}
  {#if dbml}
    <div class="cinta__columna">
      <Tooltip nombre={t("dbml.vista")} frase={t("tip.vista")}>
        {#snippet children(globo)}
          <select class="cinta__vista" aria-label={t("dbml.vista")} {...globo} value={dbml.vistaActiva ?? ""} onchange={(e) => alElegirVista(e.currentTarget.value)}>
            <option value="">{t("dbml.vista.modelo")}</option>
            {#each dbml.vistas as v (v.id)}
              <option value={v.id}>{v.desactualizada ? t("dbml.vista.desactualizada", { nombre: v.nombre }) : v.nombre}</option>
            {/each}
          </select>
        {/snippet}
      </Tooltip>
      <BotonCinta icono="bookmark-plus" nombre={t("dbml.vista.guardar")} ayuda={t("tip.guardarVista")} motivo={lienzo?.soloLectura ? t("lienzo.motivo.soloLectura") : undefined} onclick={() => (dbml.dialogoVista = true)} />
      <BotonCinta icono="undo-2" nombre={t("dbml.vista.volver")} ayuda={t("tip.volver")} motivo={dbml.tablasVista === null ? t("cinta.motivo.modeloCompleto") : undefined} onclick={() => dbml.volverAlModelo()} />
    </div>
  {/if}
{/snippet}

{#snippet mostrar()}
  {#if dbml}
    <MenuBarra id="dbml-detalle" etiqueta={t("dbml.detalle")} opciones={opcionesDetalle} onElegir={(id) => dbml.fijarNivelGlobal(id === "auto" ? null : (id as (typeof NIVELES_DETALLE)[number]))}>
      {#snippet disparador(p)}
        <BotonCinta {...p} grande menu icono="rows-3" nombre={t("dbml.detalle")} ayuda={t("tip.detalle")} />
      {/snippet}
    </MenuBarra>
  {/if}
  <div class="cinta__columna">
    <BotonCinta icono="grid-3x3" nombre={t("lienzo.cuadricula")} pulsado={controles.cuadricula} ayuda={t("tip.cuadricula")} onclick={() => (controles.cuadricula = !controles.cuadricula)} />
    <BotonCinta icono="map" nombre={t("lienzo.minimapa")} pulsado={controles.minimapa} ayuda={t("tip.minimapa")} onclick={() => (controles.minimapa = !controles.minimapa)} />
    {#if dbml}
      <BotonCinta icono="info" nombre={t("dbml.indicadores")} pulsado={!dbml.ocultarIndicadores} ayuda={t("tip.indicadores")} onclick={() => (dbml.ocultarIndicadores = !dbml.ocultarIndicadores)} />
    {/if}
  </div>
  {#if dbml}
    <div class="cinta__columna">
      <BotonCinta icono="lightbulb" nombre={t("dbml.sugeridas")} pulsado={!dbml.ocultarSugeridas} ayuda={t("tip.sugeridas")} onclick={() => (dbml.ocultarSugeridas = !dbml.ocultarSugeridas)} />
      {#if dbml.vistasBd.length > 0}
        <BotonCinta icono="eye" nombre={t("dbml.vistabd.mostrar")} pulsado={!dbml.ocultarVistasBd} ayuda={t("tip.vistasbd")} onclick={() => (dbml.ocultarVistasBd = !dbml.ocultarVistasBd)} />
      {/if}
      <span class="cinta__ancla" bind:this={anclaLeyenda}>
        <BotonCinta icono="spline" nombre={t("cinta.leyenda")} aria-expanded={leyenda} ayuda={t("tip.leyenda")} onclick={() => (leyenda = !leyenda)} />
        {#if leyenda}
          <ul class="cinta__flotante cinta__leyenda" aria-label={t("dbml.leyenda")} use:flotar={{ ancla: () => anclaLeyenda }}>
            {#each trazos as [tipo, trazo] (tipo)}
              <li data-trazo={tipo}>
                <svg width="28" height="8" aria-hidden="true"><line x1="0" y1="4" x2="28" y2="4" stroke="currentColor" stroke-width="2" stroke-dasharray={trazo} /></svg>
                <span>{t(`dbml.leyenda.${tipo}` as ClaveTexto)}</span>
              </li>
            {/each}
          </ul>
        {/if}
      </span>
    </div>
  {/if}
{/snippet}

{#snippet organizar()}
  <MenuBarra id="lienzo-reorganizar" etiqueta={t("lienzo.reorganizar")} opciones={acciones.opcionesReorganizar} deshabilitado={!editable || calculando} onElegir={(o) => void acciones.elegir(o)}>
    {#snippet disparador(p)}
      <BotonCinta {...p} grande menu icono="wand-sparkles" nombre={t("lienzo.reorganizar")} ayuda={t("tip.reorganizar")} motivo={motivoReorganizar || undefined} />
    {/snippet}
  </MenuBarra>
  <div class="cinta__columna">
    <MenuBarra id="lienzo-alinear" etiqueta={t("lienzo.alinearDistribuir")} opciones={acciones.opcionesAlinear} deshabilitado={Boolean(motivoAlinear)} onElegir={(o) => void acciones.elegir(o)}>
      {#snippet disparador(p)}
        <BotonCinta {...p} menu icono="align-center-vertical" nombre={t("lienzo.alinearDistribuir")} texto={t("cinta.alinear")} ayuda={t("tip.alinear")} motivo={motivoAlinear || undefined} />
      {/snippet}
    </MenuBarra>
    <BotonCinta icono={todosFijados ? "pin-off" : "pin"} nombre={todosFijados ? t("lienzo.soltar") : t("lienzo.fijar")} pulsado={todosFijados} ayuda={todosFijados ? t("tip.soltar") : t("tip.fijar")} motivo={motivoSeleccion || undefined} onclick={() => void acciones.alternarFijado()} />
    <BotonCinta icono="eraser" nombre={t("lienzo.restablecerFormato")} ayuda={t("tip.quitarFormato")} motivo={motivoSeleccion || undefined} onclick={() => void acciones.quitarFormato()} />
  </div>
  {#if calculando}
    <BotonCinta grande icono="circle-x" nombre={t("lienzo.cancelarReorganizacion")} ayuda={t("tip.cancelar")} onclick={() => void lienzo?.estado.cancelarReorganizacion()} />
  {/if}
{/snippet}

{#snippet ventana()}
  <MenuBarra id="paneles-menu" etiqueta={t("paneles.menu")} opciones={opcionesDistribucion} onElegir={distribuir}>
    {#snippet disparador(p)}
      <BotonCinta {...p} grande menu icono="columns-2" nombre={t("paneles.menu")} ayuda={t("tip.distribucion")} />
    {/snippet}
  </MenuBarra>
  {#if externo}
    <div class="cinta__columna">
      <span class="cinta__nota" role="status">{t("paneles.lienzoExterno")}</span>
      <Button variant="secondary" size="sm" onclick={() => disposicion?.traerDeVentana("lienzo")}>{t("paneles.traer")}</Button>
    </div>
  {/if}
{/snippet}

{#snippet convertir()}
  {#if conversion}
    <MenuBarra id="conversion-menu" etiqueta={t("conversion.menu")} opciones={conversion.opciones} onElegir={conversion.onElegir}>
      {#snippet disparador(p)}
        <BotonCinta {...p} grande menu icono="refresh-cw" nombre={t("conversion.menu")} texto={t("cinta.convertir")} ayuda={t("tip.convertir")} />
      {/snippet}
    </MenuBarra>
  {/if}
{/snippet}

{#snippet pie(g: { id: string; nombre: string }, conAyuda: boolean)}
  <div class="cinta__pie">
    <span class="cinta__rotulo" aria-hidden="true">{g.nombre}</span>
    {#if conAyuda && explicaciones[g.id]?.length}
      <Explica de={explicaciones[g.id]!} grupo={g.nombre} />
    {/if}
  </div>
{/snippet}

<div class="cinta" data-region="cinta">
  <div class="cinta__barra" role="toolbar" tabindex="-1" aria-label={t("lienzo.barra")} bind:this={barra} data-plegada={compacta ? "1" : "0"} onkeydown={alTeclear} onfocusin={alEnfocar}>
    <div class="cinta__fila" bind:this={fila} data-compacta={compacta ? "1" : "0"}>
      {#each visibles as g (g.id)}
        <div class="cinta__grupo" role="group" aria-label={g.nombre} data-grupo={g.id}>
          <div class="cinta__cuerpo">{@render g.contenido()}</div>
          {@render pie(g, !compacta)}
        </div>
      {/each}
    </div>
    {#if ocultos.length > 0}
      <span class="cinta__ancla" bind:this={masEl} data-compacta="0">
        <BotonCinta icono="ellipsis" nombre={t("cinta.mas")} aria-expanded={mas} ayuda={t("tip.mas")} onclick={() => (mas = !mas)} />
        {#if mas}
          <div class="cinta__flotante cinta__mas" role="group" aria-label={t("cinta.mas")} use:flotar={{ ancla: () => masEl }}>
            {#each ocultos as g (g.id)}
              <div class="cinta__grupo" role="group" aria-label={g.nombre} data-grupo={g.id}>
                <div class="cinta__cuerpo">{@render g.contenido()}</div>
                {@render pie(g, true)}
              </div>
            {/each}
          </div>
        {/if}
      </span>
    {/if}
    <div class="cinta__final" bind:this={finalEl}>{@render final?.()}</div>
    <span class="cinta__plegar" data-compacta="1">
      {#if compacta && explicadas.length > 0}
        <Explica de={explicadas} grupo={t("ayuda.cinta")} />
      {/if}
      <BotonCinta
        icono={compacta ? "chevron-down" : "chevron-up"}
        nombre={compacta ? t("cinta.desplegar") : t("cinta.plegar")}
        ayuda={compacta ? t("tip.desplegar") : t("tip.plegar")}
        motivo={auto && !controles.plegada ? t("cinta.motivo.sinSitio") : undefined}
        onclick={() => controles.alternarPlegado()}
      />
    </span>
  </div>

  <div class="cinta__avisos">
    {#if nombrando}
      <form
        class="cinta__nombre"
        onsubmit={(e) => {
          e.preventDefault();
          guardarDistribucion();
        }}
      >
        <input type="text" aria-label={t("paneles.nombre")} maxlength="60" bind:value={nombre} />
        <Button variant="secondary" size="sm" type="submit" disabled={!nombre.trim()}>{t("paneles.guardarAccion")}</Button>
      </form>
    {/if}
    {#if falloVentana}<span class="cinta__nota" role="alert">{t("paneles.ventanaFallo")}</span>{/if}
    {#if conversion}
      {#if conversion.error}<span class="cinta__nota" role="alert" data-codigo={conversion.error.codigo}>{conversion.error.texto}</span>{/if}
      <span class="cinta__nota" role="status">{conversion.aviso}</span>
    {/if}
  </div>
</div>

<style>
  .cinta {
    min-width: 0;
    background: var(--surface-raised);
    border-bottom: 1px solid var(--border);
  }
  .cinta__barra {
    display: flex;
    align-items: stretch;
    gap: var(--space-1);
    padding: var(--space-1) var(--space-2);
  }
  .cinta__fila {
    display: flex;
    align-items: stretch;
    flex: 1;
    min-width: 0;
    /* clip y no hidden: una fila recortada no se desplaza al enfocar o abrir una ayuda. */
    overflow: clip;
  }
  .cinta__grupo {
    display: flex;
    flex-direction: column;
    flex-shrink: 0;
    gap: var(--space-1);
    padding: 0 var(--space-2);
    border-right: 1px solid var(--border);
  }
  .cinta__grupo:first-child {
    padding-left: 0;
  }
  .cinta__cuerpo {
    display: flex;
    flex: 1;
    align-items: stretch;
    gap: var(--space-1);
  }
  .cinta__cuerpo :global(.menu) {
    display: flex;
    flex-direction: column;
  }
  .cinta__cuerpo :global(.menu > .ds-tooltip) {
    flex: 1;
  }
  .cinta__rotulo {
    color: var(--text-secondary);
    font-size: var(--text-caption-size);
    line-height: var(--text-caption-leading);
    text-align: center;
    white-space: nowrap;
  }
  .cinta__pie {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--space-1);
    height: calc(var(--text-caption-size) * var(--text-caption-leading));
  }
  /* El objetivo de 24 px invade los huecos de arriba y abajo: la cinta no crece. */
  .cinta__pie :global(.ds-toggletip__boton) {
    margin-block: calc((var(--text-caption-size) * var(--text-caption-leading) - var(--space-6)) / 2);
  }
  .cinta__columna {
    display: flex;
    flex-direction: column;
  }
  .cinta__ancla {
    display: inline-flex;
  }
  .cinta__vista {
    max-width: 20ch;
    min-height: var(--space-6);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-sm);
    background: var(--surface);
    color: var(--text-primary);
    font: inherit;
    font-size: var(--text-caption-size);
  }
  /* Plegada: una fila de iconos, sin rótulos. */
  [data-compacta="1"] .cinta__pie {
    display: none;
  }
  [data-compacta="1"] .cinta__columna,
  [data-compacta="1"] .cinta__cuerpo :global(.menu) {
    flex-direction: row;
    align-items: center;
  }
  [data-compacta="1"] .cinta__cuerpo {
    align-items: center;
  }
  [data-compacta="1"] .cinta__grupo {
    justify-content: center;
    padding: 0 var(--space-1);
  }
  .cinta__final {
    display: flex;
    flex-shrink: 0;
    align-items: center;
  }
  .cinta__plegar {
    display: inline-flex;
    align-items: flex-end;
    margin-left: auto;
  }
  .cinta__plegar :global(.ds-toggletip) {
    align-self: center;
  }
  .cinta__flotante {
    box-sizing: border-box;
    padding: var(--space-2);
    background: var(--surface-raised);
    color: var(--text-primary);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    box-shadow: var(--shadow-floating);
  }
  .cinta__mas {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }
  .cinta__leyenda {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin: 0;
    list-style: none;
    font-size: var(--text-body-sm-size);
  }
  .cinta__leyenda li {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .cinta__avisos {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    padding: 0 var(--space-2);
  }
  .cinta__nota {
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .cinta__nombre {
    display: flex;
    gap: var(--space-1);
    padding-bottom: var(--space-1);
  }
</style>
