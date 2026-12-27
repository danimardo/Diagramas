<script lang="ts">
  // Explorador (UI-REG-003): proyectos y documentos con marcas de estado,
  // vínculos y destinos rotos con Relocalizar (RF-095, RF-098). Bajo cada modelo DBML
  // se muestran sus vistas guardadas (002 T044), con el patrón de árbol accesible:
  // teclado completo, foco único (tabindex itinerante) y estado anunciado.
  // Sobre una vista, F2 la renombra y Supr pide borrarla (014 RF-061c, UI-DEC-021).
  import { tick } from "svelte";
  import { Button, Icon, IconButton } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { DocumentoProyectoDTO, ProyectoDTO } from "../../shared/contratos-espacio";
  import { marcaDe } from "../guardado/marca";
  import DialogoDocumento from "./DialogoDocumento.svelte";
  import DialogoGestionVista from "./DialogoGestionVista.svelte";
  import type { Espacio } from "./espacio.svelte";
  import type { GestionVistas } from "./gestion-vistas";
  import type { EstadoVistasExplorador } from "./vistas-explorador.svelte";

  interface Props {
    espacio: Espacio;
    onAbrir: (proyectoId: string, documentoId: string) => void;
    onAcceso: (p: ProyectoDTO) => void;
    onPropiedades: (p: ProyectoDTO) => void;
    onRelocalizar: (d: DocumentoProyectoDTO) => void;
    /** Vistas guardadas por modelo; sin ellas el explorador muestra solo documentos. */
    vistas?: EstadoVistasExplorador | undefined;
    onAbrirVista?: (proyectoId: string, documentoId: string, vistaId: string) => void;
    /** RF-020a y RF-020c; sin ellos no se ofrecen. */
    onNuevoProyecto?: () => void;
    onAnadir?: () => void;
    /** Renombrar y borrar vistas; sin ella las filas solo se abren. */
    gestion?: GestionVistas | undefined;
  }

  let { espacio, onAbrir, onAcceso, onPropiedades, onRelocalizar, vistas, onAbrirVista, gestion, onNuevoProyecto, onAnadir }: Props = $props();
  const t = usarTraductor().t;

  const nombre = (ruta: string) => ruta.split("/").at(-1) ?? ruta;
  const conVistas = (d: DocumentoProyectoDTO) => vistas !== undefined && d.tipo === "dbml" && !d.pendiente;

  // Filas enfocables, en el orden visual: documentos y, bajo un modelo expandido, sus vistas.
  const filas = $derived(
    espacio.proyectos.flatMap((p) =>
      p.documentos.flatMap((d) => [`d:${d.id}`, ...(conVistas(d) && vistas?.abierto(d.id) ? vistas.de(d.id).vistas.map((v) => `v:${d.id}:${v.id}`) : [])]),
    ),
  );
  let filaActiva = $state("");
  const filaTab = $derived(filas.includes(filaActiva) ? filaActiva : (filas[0] ?? ""));

  function enfocar(raiz: HTMLElement, id: string) {
    filaActiva = id;
    raiz.querySelector<HTMLElement>(`[data-fila="${CSS.escape(id)}"]`)?.focus();
  }

  interface Pedida {
    accion: "renombrar" | "borrar";
    documentoId: string;
    vistaId: string;
    nombre: string;
    raiz: HTMLElement | null;
  }
  let pedida = $state<Pedida | null>(null);
  const soloLecturaDe = (documentoId: string) => espacio.documento(documentoId)?.soloLectura ?? false;

  function pedir(accion: Pedida["accion"], documentoId: string, v: { id: string; nombre: string }, origen: EventTarget | null) {
    const raiz = origen instanceof HTMLElement ? origen.closest<HTMLElement>('[role="tree"]') : null;
    pedida = { accion, documentoId, vistaId: v.id, nombre: v.nombre, raiz };
  }

  /** Documento cuyas propiedades están abiertas (011 RF-034). */
  let conPropiedades = $state<{ proyectoId: string; documentoId: string } | null>(null);
  const propiedades = $derived.by(() => {
    const p = espacio.proyectos.find((x) => x.id === conPropiedades?.proyectoId);
    const d = p?.documentos.find((x) => x.id === conPropiedades?.documentoId);
    return p && d ? { proyecto: p, documento: d } : null;
  });

  /** Alt+Intro abre las propiedades; el resto de teclas las atiende el árbol. */
  function alTeclearDocumento(e: KeyboardEvent, proyectoId: string, documentoId: string, esModelo: boolean) {
    if (e.key === "Enter" && e.altKey && !e.ctrlKey && !e.metaKey) {
      e.preventDefault();
      conPropiedades = { proyectoId, documentoId };
      return;
    }
    alTeclear(e, `d:${documentoId}`, documentoId, esModelo);
  }

  /** F2 y Supr sobre una vista; el resto de teclas las atiende el árbol. */
  function alTeclearVista(e: KeyboardEvent, id: string, documentoId: string, v: { id: string; nombre: string }) {
    if (gestion && !e.ctrlKey && !e.altKey && !e.metaKey && !e.shiftKey && (e.key === "F2" || e.key === "Delete")) {
      e.preventDefault();
      e.stopPropagation();
      pedir(e.key === "F2" ? "renombrar" : "borrar", documentoId, v, e.currentTarget);
      return;
    }
    alTeclear(e, id, documentoId, false);
  }

  async function confirmar(p: Pedida, nombre: string) {
    if (!gestion) return;
    if (p.accion === "renombrar") {
      await gestion.renombrar(p.documentoId, p.vistaId, nombre);
      return;
    }
    // El foco pasa a la vista siguiente, a la anterior o, sin vistas, al modelo.
    const suyas = filas.filter((f) => f.startsWith(`v:${p.documentoId}:`));
    const i = suyas.indexOf(`v:${p.documentoId}:${p.vistaId}`);
    const destino = suyas[i + 1] ?? suyas[i - 1] ?? `d:${p.documentoId}`;
    await gestion.borrar(p.documentoId, p.vistaId);
    void tick().then(() => {
      if (p.raiz) enfocar(p.raiz, destino);
    });
  }

  function alTeclear(e: KeyboardEvent, id: string, documentoId: string, esModelo: boolean) {
    if (e.ctrlKey || e.altKey || e.metaKey) return;
    const raiz = e.currentTarget instanceof HTMLElement ? e.currentTarget.closest<HTMLElement>('[role="tree"]') : null;
    if (!raiz) return;
    const i = filas.indexOf(id);
    let destino: string | undefined;
    switch (e.key) {
      case "ArrowDown":
        destino = filas[i + 1] ?? id;
        break;
      case "ArrowUp":
        destino = filas[Math.max(0, i - 1)];
        break;
      case "Home":
        destino = filas[0];
        break;
      case "End":
        destino = filas.at(-1);
        break;
      case "ArrowRight":
        if (!esModelo || !vistas) return;
        e.preventDefault();
        if (!vistas.abierto(documentoId)) void vistas.alternar(documentoId);
        else if (filas[i + 1]?.startsWith(`v:${documentoId}:`)) destino = filas[i + 1];
        if (!destino) return;
        break;
      case "ArrowLeft":
        if (esModelo && vistas?.abierto(documentoId)) {
          e.preventDefault();
          void vistas.alternar(documentoId);
          return;
        }
        if (!esModelo) destino = `d:${documentoId}`;
        else return;
        break;
      default:
        return;
    }
    e.preventDefault();
    if (destino) enfocar(raiz, destino);
  }
</script>

<div class="proyecto__acciones">
  {#if onNuevoProyecto}
    <Button size="sm" variant="ghost" onclick={onNuevoProyecto}>{t("bienvenida.nuevoProyecto")}</Button>
  {/if}
  {#if onAnadir && espacio.documentos.some((d) => !d.proyectoId)}
    <Button size="sm" variant="ghost" onclick={onAnadir}>{t("anadir.accion")}</Button>
  {/if}
</div>

{#if espacio.proyectos.length === 0}
  <p class="nota">{t("panel.sinProyectos")}</p>
{:else}
  <ul class="arbol" role="tree" aria-label={t("explorador.titulo")}>
    {#each espacio.proyectos as p (p.id)}
      <li role="treeitem" aria-expanded="true" aria-selected="false" class="proyecto">
        <div class="proyecto__cabecera">
          <Icon name="folder" />
          <span class="proyecto__nombre">{p.nombre}</span>
          {#if p.ajeno}<span role="img" aria-label={t("ajeno.titulo")} title={t("ajeno.titulo")}><Icon name="shield" /></span>{/if}
          {#if p.copia}<span class="proyecto__etiqueta" data-copia>{t("duplicado.etiqueta")}</span>{/if}
        </div>
        <div class="proyecto__acciones">
          <Button size="sm" variant="ghost" onclick={() => espacio.guardarProyecto(p.id)}>{t("explorador.guardar")}</Button>
          <Button size="sm" variant="ghost" onclick={() => onAcceso(p)}>{t("explorador.acceso")}</Button>
          <Button size="sm" variant="ghost" onclick={() => onPropiedades(p)}>{t("explorador.propiedades")}</Button>
        </div>
        <ul role="group" class="documentos">
          {#each p.documentos as d (d.id)}
            {@const abierto = espacio.documento(d.id)}
            {@const marca = abierto ? marcaDe(abierto) : null}
            {@const n = d.ruta ? nombre(d.ruta) : d.id}
            {@const hijas = conVistas(d) && vistas ? vistas.de(d.id) : null}
            <li role="treeitem" aria-selected={espacio.activo === d.id} aria-expanded={conVistas(d) && vistas ? vistas.abierto(d.id) : undefined} class="documento">
             <div class="documento__fila">
              {#if conVistas(d) && vistas}
                <button type="button" class="documento__plegar" tabindex="-1" aria-label={t("explorador.vistas.mostrar", { nombre: n })} onclick={() => void vistas.alternar(d.id)}>
                  <span aria-hidden="true">{vistas.abierto(d.id) ? "▾" : "▸"}</span>
                </button>
              {/if}
              <button
                type="button"
                class="documento__abrir"
                data-fila={`d:${d.id}`}
                aria-keyshortcuts="Alt+Enter"
                tabindex={filaTab === `d:${d.id}` ? 0 : -1}
                onfocus={() => (filaActiva = `d:${d.id}`)}
                onkeydown={(e) => alTeclearDocumento(e, p.id, d.id, conVistas(d))}
                disabled={d.pendiente}
                title={d.ruta}
                onclick={() => onAbrir(p.id, d.id)}
                aria-label={marca?.texto ? `${n}, ${t(marca.texto)}` : undefined}
              >
                <Icon name="file" />
                <span>{n}</span>
                {#if marca?.punto}<span class="punto" aria-hidden="true">●</span>{/if}
                {#if d.vinculado}<span class="nota">{t("explorador.vinculado")}</span>{/if}
                {#if d.pendiente}<span class="nota">{t("explorador.noEncontrado")}</span>{/if}
              </button>
              <!-- Para el ratón: con teclado es Alt+Intro y el árbol conserva una sola parada. -->
              {#snippet ajustes()}<Icon name="settings" />{/snippet}
              <IconButton size="sm" tabindex={-1} icon={ajustes} ayuda={t("tip.propiedades")} label={t("explorador.documento.propiedades", { nombre: n })} onclick={() => (conPropiedades = { proyectoId: p.id, documentoId: d.id })} />
              {#if d.pendiente || d.vinculado}
                <Button size="sm" variant="ghost" aria-label={t("explorador.relocalizar", { nombre: n })} onclick={() => onRelocalizar(d)}>
                  {t("reciente.relocalizar")}
                </Button>
              {/if}
             </div>
              {#if hijas && vistas?.abierto(d.id)}
                <ul role="group" class="vistas" aria-label={t("explorador.vistas.de", { nombre: n })}>
                  {#each hijas.vistas as v (v.id)}
                    {@const id = `v:${d.id}:${v.id}`}
                    <li role="treeitem" aria-selected="false" class="vista">
                      <button
                        type="button"
                        class="documento__abrir"
                        data-fila={id}
                        data-vista={v.id}
                        tabindex={filaTab === id ? 0 : -1}
                        onfocus={() => (filaActiva = id)}
                        onkeydown={(e) => alTeclearVista(e, id, d.id, v)}
                        aria-keyshortcuts={gestion ? "F2 Delete" : undefined}
                        aria-label={`${v.nombre}, ${t(v.modalidad === "dinamica" ? "explorador.vista.dinamica" : "explorador.vista.estatica")}`}
                        onclick={() => onAbrirVista?.(p.id, d.id, v.id)}
                      >
                        <Icon name="file" />
                        <span>{v.nombre}</span>
                      </button>
                      {#if gestion}
                        <!-- Para el ratón: con teclado son F2 y Supr, y el árbol conserva una sola parada. -->
                        {#snippet lapiz()}<Icon name="pencil" />{/snippet}
                        {#snippet papelera()}<Icon name="trash-2" />{/snippet}
                        <IconButton size="sm" tabindex={-1} icon={lapiz} ayuda={t("tip.renombrarVista")} motivo={t("lienzo.motivo.soloLectura")} disabled={soloLecturaDe(d.id)} label={t("explorador.vista.renombrar", { nombre: v.nombre })} onclick={(e) => pedir("renombrar", d.id, v, e.currentTarget)} />
                        <IconButton size="sm" tabindex={-1} icon={papelera} ayuda={t("tip.borrarVista")} motivo={t("lienzo.motivo.soloLectura")} disabled={soloLecturaDe(d.id)} label={t("explorador.vista.borrar", { nombre: v.nombre })} onclick={(e) => pedir("borrar", d.id, v, e.currentTarget)} />
                      {/if}
                    </li>
                  {/each}
                  {#if hijas.estado === "cargando" && hijas.vistas.length === 0}
                    <li role="none" class="nota">{t("explorador.vistas.cargando")}</li>
                  {:else if hijas.estado === "error"}
                    <li role="none" class="nota">{t("explorador.vistas.error")}</li>
                  {:else if hijas.estado === "listo" && hijas.vistas.length === 0}
                    <li role="none" class="nota">{t("explorador.vistas.vacio")}</li>
                  {/if}
                </ul>
              {/if}
            </li>
          {/each}
        </ul>
      </li>
    {/each}
  </ul>
{/if}

{#if propiedades}
  {@const x = propiedades}
  {#key x.documento.id}
    <DialogoDocumento
      nombre={x.documento.ruta ? nombre(x.documento.ruta) : x.documento.id}
      etiquetas={x.documento.etiquetas ?? []}
      soloLectura={x.proyecto.soloLectura || x.proyecto.copia}
      onGuardar={(es) => espacio.etiquetar(x.proyecto.id, x.documento.id, es)}
      onCerrar={() => (conPropiedades = null)}
    />
  {/key}
{/if}

{#if pedida}
  {@const p = pedida}
  <DialogoGestionVista accion={p.accion} nombre={p.nombre} soloLectura={soloLecturaDe(p.documentoId)} onConfirmar={(n) => confirmar(p, n)} onCerrar={() => (pedida = null)} />
{/if}

<style>
  .arbol,
  .documentos {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .arbol {
    padding: var(--space-2) var(--space-3);
  }
  .proyecto__cabecera,
  .documento,
  .documento__abrir {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .proyecto__nombre {
    font-weight: var(--text-label-weight);
  }
  .proyecto__acciones {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
    margin: var(--space-1) 0;
  }
  .documentos {
    padding-inline-start: var(--space-4);
  }
  .documento__fila {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-1);
  }
  .documento {
    flex-wrap: wrap;
  }
  .documento__fila {
    min-width: 0;
  }
  .vistas {
    flex-basis: 100%;
    list-style: none;
    margin: 0;
    padding: 0 0 0 var(--space-5);
  }
  .vista {
    display: flex;
  }
  .documento__plegar {
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 0 var(--space-1);
    font: inherit;
  }
  .documento__abrir {
    flex: 1;
    padding: var(--space-1) var(--space-2);
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    background: transparent;
    color: inherit;
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .documento__abrir:hover:not(:disabled) {
    background: var(--surface-sunken);
  }
  .documento__abrir:disabled {
    color: var(--text-secondary);
  }
  .nota {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .punto {
    color: var(--text-accent);
  }
  .proyecto__etiqueta {
    padding: 0 var(--space-2);
    border-radius: var(--radius-md);
    background: var(--surface-sunken);
    color: var(--text-secondary);
    font-size: var(--text-caption-size);
  }
</style>
