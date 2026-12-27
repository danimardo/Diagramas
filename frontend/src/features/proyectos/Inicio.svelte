<script lang="ts">
  // UI-SCR-001 · Inicio (UI-DEC-044, RF-006a): crear a la izquierda; recientes
  // y abrir a la derecha (RF-095, RF-095a). Un reciente que no está muestra su
  // motivo y Relocalizar.
  import { onMount } from "svelte";
  import { Button, Icon, Tooltip } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { TIPOS_DOCUMENTO, type RecienteDTO, type TipoDocumento } from "../../shared/contratos-espacio";
  import Dibujo, { type NombreDibujo } from "./Dibujo.svelte";
  import type { Espacio } from "./espacio.svelte";

  interface Props {
    espacio: Espacio;
    /** Sin tipo, el diálogo conserva el último elegido. */
    onNuevo: (tipo?: TipoDocumento) => void;
    onNuevoProyecto: () => void;
    onAbrirArchivo: () => void;
    onAbrirCarpeta: () => void;
    onRelocalizar: (r: RecienteDTO) => void;
  }

  let { espacio, onNuevo, onNuevoProyecto, onAbrirArchivo, onAbrirCarpeta, onRelocalizar }: Props = $props();
  const t = usarTraductor().t;
  const uid = $props.id();
  let lista: HTMLElement | undefined = $state();

  onMount(() => {
    void espacio.cargarRecientes().then(() => {
      queueMicrotask(() => lista?.querySelector<HTMLElement>("button")?.focus());
    });
  });
</script>

{#snippet ficha(clave: "nuevo" | "proyecto" | "abrirArchivo" | "abrirCarpeta", dibujo: NombreDibujo, color: string, alPulsar: () => void, chica = false)}
  <!-- El botón es solo el título (WCAG 2.5.3); su zona pulsable cubre la ficha. -->
  <div class="ficha" class:ficha--chica={chica} style:--ficha={color}>
    <div class="ficha__portada"><Dibujo nombre={dibujo} ancho={chica ? 72 : 138} /></div>
    <div class="ficha__cuerpo">
      <div class="ficha__titulo">
        <button type="button" class="ficha__boton" aria-describedby={`${uid}-${clave}`} aria-keyshortcuts={clave === "nuevo" ? "Control+N" : undefined} onclick={alPulsar}>{t(`bienvenida.${clave}`)}</button>
        {#if clave === "nuevo"}<kbd class="ficha__atajo" aria-hidden="true">Ctrl+N</kbd>{/if}
      </div>
      <p class="ficha__texto" id={`${uid}-${clave}`}>{t(`bienvenida.${clave}.texto`)}</p>
    </div>
  </div>
{/snippet}

<section class="inicio" aria-labelledby={`${uid}-pregunta`}>
  <div class="centro">
    <h1 id={`${uid}-pregunta`} class="pregunta">{t("bienvenida.pregunta")}</h1>
    <p class="intro">{t("bienvenida.intro")}</p>

    <div class="columnas">
      <section class="columna" aria-labelledby={`${uid}-crear`}>
        <h2 id={`${uid}-crear`} class="subtitulo">{t("bienvenida.crear")}</h2>
        <div class="tarjeta" style:--ficha="var(--cat-0)">
          {@render ficha("nuevo", "documento", "var(--cat-0)", () => onNuevo())}
          <div class="lenguajes" role="group" aria-label={t("bienvenida.lenguajes")}>
            {#each TIPOS_DOCUMENTO as x (x)}
              <button type="button" class="lenguaje" onclick={() => onNuevo(x)}>
                <Dibujo nombre={x} ancho={52} />
                <span class="lenguaje__nombre">{t(`tipo.${x}`)}</span>
                <span class="lenguaje__breve">{t(`tipo.${x}.breve`)}</span>
              </button>
            {/each}
          </div>
        </div>
        {@render ficha("proyecto", "proyecto", "var(--cat-1)", onNuevoProyecto)}
      </section>

      <section class="columna" aria-labelledby={`${uid}-continuar`}>
        <h2 id={`${uid}-continuar`} class="subtitulo">{t("bienvenida.continuar")}</h2>
        {#if espacio.recientes.length === 0}
          <p class="nota" data-estado="UI-EST-002">{t("bienvenida.sinRecientes")}</p>
        {:else}
          <ul class="recientes" aria-label={t("bienvenida.recientes")} bind:this={lista}>
            {#each espacio.recientes as r (r.clave)}
              <li class="reciente" data-reciente={r.disponible ? "disponible" : "no-disponible"}>
                <button type="button" class="reciente__abrir" disabled={!r.disponible} title={r.ruta} onclick={() => espacio.abrirReciente(r)}>
                  <Icon name={r.tipo === "proyecto" ? "folder" : "file"} />
                  <span class="reciente__nombre">{r.nombre}</span>
                  <span class="reciente__detalle">
                    {#if !r.disponible}<span class="reciente__motivo">{t(`reciente.motivo.${r.motivo ?? "no-existe"}` as ClaveTexto)}</span> ·{/if}
                    {t(r.tipo === "proyecto" ? "reciente.proyecto" : "reciente.documento")} · {r.ruta}
                  </span>
                </button>
                {#if !r.disponible}
                  <Button size="sm" variant="ghost" onclick={() => onRelocalizar(r)}>{t("reciente.relocalizar")}</Button>
                {/if}
                <Tooltip nombre={t("reciente.quitar")} frase={t("reciente.quitarAyuda")}>
                  {#snippet children(globo)}
                    <button type="button" class="reciente__quitar" aria-label={t("reciente.quitarNombre", { nombre: r.nombre })} {...globo} onclick={() => espacio.quitarReciente(r.clave)}>
                      <Icon name="x" />
                    </button>
                  {/snippet}
                </Tooltip>
              </li>
            {/each}
          </ul>
        {/if}
        {@render ficha("abrirArchivo", "archivo", "var(--cat-7)", onAbrirArchivo, true)}
        {@render ficha("abrirCarpeta", "carpeta", "var(--cat-4)", onAbrirCarpeta, true)}
      </section>
    </div>
  </div>
</section>

<style>
  .inicio {
    padding: var(--space-5) var(--space-6) var(--space-6);
  }
  .centro {
    max-width: calc(var(--space-10) * 28);
    margin: 0 auto;
  }
  .pregunta {
    margin: 0;
    font-size: var(--text-h1-size);
    font-weight: var(--text-h1-weight);
    line-height: var(--text-h1-leading);
  }
  .intro {
    margin: var(--space-1) 0 var(--space-4);
    color: var(--text-secondary);
  }
  .columnas {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-6);
    align-items: flex-start;
  }
  /* Dos columnas mientras quepan sus anchos base; si no, una. */
  .columna {
    flex: 1 1 calc(var(--space-16) * 5);
    display: grid;
    gap: var(--space-3);
    min-width: 0;
  }
  .columna:first-child {
    flex: 1.55 1 calc(var(--space-16) * 8);
  }
  .subtitulo {
    margin: 0;
    font-size: var(--text-h5-size);
    font-weight: var(--text-h5-weight);
  }
  .tarjeta,
  .ficha {
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--surface-raised);
    box-shadow: var(--shadow-raised);
    overflow: hidden;
  }
  .ficha {
    position: relative;
    display: grid;
    grid-template-columns: calc(var(--space-12) * 3) minmax(0, 1fr);
  }
  .ficha__boton {
    padding: 0;
    border: 0;
    background: transparent;
    color: inherit;
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .ficha__boton::after {
    content: "";
    position: absolute;
    inset: 0;
    border-radius: var(--radius-lg);
  }
  .ficha--chica {
    grid-template-columns: calc(var(--space-12) * 2) minmax(0, 1fr);
  }
  .tarjeta .ficha {
    border: 0;
    border-radius: 0;
    box-shadow: none;
  }
  .ficha:hover {
    border-color: var(--ficha);
    background: color-mix(in srgb, var(--ficha) 6%, var(--surface-raised));
  }
  .ficha__boton:focus-visible {
    outline: none;
  }
  .ficha__boton:focus-visible::after,
  .lenguaje:focus-visible,
  .reciente__abrir:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: calc(-1 * var(--focus-offset));
  }
  .ficha__portada {
    display: grid;
    place-items: center;
    padding: var(--space-2) 0;
    background: var(--ficha);
  }
  .ficha__cuerpo {
    display: grid;
    gap: var(--space-1);
    align-content: center;
    padding: var(--space-3) var(--space-4);
  }
  .ficha--chica .ficha__cuerpo {
    gap: 0;
    padding: var(--space-2) var(--space-3);
  }
  .ficha__titulo {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--text-h4-size);
    font-weight: var(--text-h4-weight);
  }
  .ficha__atajo {
    padding: 0 var(--space-1);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-family: inherit;
    font-size: var(--text-caption-size);
    font-weight: var(--text-caption-weight);
    white-space: nowrap;
  }
  .ficha__texto {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
    line-height: var(--text-body-sm-leading);
  }
  .lenguajes {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(calc(var(--space-12) * 2), 1fr));
    gap: 1px;
    border-top: 1px solid var(--border);
    background: var(--border);
  }
  .lenguaje {
    display: grid;
    justify-items: center;
    align-content: start;
    gap: var(--space-1);
    padding: var(--space-3) var(--space-1);
    border: 0;
    background: var(--surface-raised);
    color: inherit;
    font: inherit;
    font-size: var(--text-body-sm-size);
    text-align: center;
    cursor: pointer;
  }
  .lenguaje :global(.dibujo) {
    color: var(--ficha);
  }
  .lenguaje:hover {
    background: color-mix(in srgb, var(--ficha) 8%, var(--surface-raised));
  }
  .lenguaje__nombre {
    font-weight: var(--text-h5-weight);
  }
  .lenguaje__breve {
    color: var(--text-secondary);
  }
  .nota {
    margin: 0;
    padding: var(--space-4);
    border: 1px dashed var(--border-strong);
    border-radius: var(--radius-lg);
    color: var(--text-secondary);
  }
  .recientes {
    max-height: calc(var(--space-12) * 6.5);
    margin: 0;
    padding: 0;
    overflow-y: auto;
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--surface-raised);
    list-style: none;
  }
  .reciente {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding-inline-end: var(--space-2);
  }
  .reciente + .reciente {
    border-top: 1px solid var(--border);
  }
  .reciente:hover {
    background: var(--surface-sunken);
  }
  .reciente__abrir {
    flex: 1;
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    align-items: center;
    column-gap: var(--space-3);
    min-width: 0;
    padding: var(--space-2) var(--space-3);
    border: 0;
    background: transparent;
    color: inherit;
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .reciente__abrir > :global(svg) {
    grid-row: span 2;
    color: var(--text-secondary);
  }
  .reciente__abrir:disabled {
    color: var(--text-secondary);
    cursor: default;
  }
  .reciente__nombre,
  .reciente__detalle {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .reciente__nombre {
    font-weight: var(--text-label-weight);
  }
  .reciente__detalle {
    color: var(--text-secondary);
    font-size: var(--text-caption-size);
  }
  .reciente__motivo {
    color: var(--text-warning);
  }
  .reciente__quitar {
    display: grid;
    place-items: center;
    width: var(--space-8);
    height: var(--space-8);
    padding: 0;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-secondary);
    cursor: pointer;
  }
  .reciente__quitar:hover {
    background: var(--border);
    color: var(--text-primary);
  }
</style>
