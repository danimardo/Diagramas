<script lang="ts">
  // UI-SCR-001 · Bienvenida: nuevo, abrir y recientes con disponibilidad
  // (RF-095). Un reciente que no está muestra su motivo, Quitar y Relocalizar.
  import { onMount } from "svelte";
  import { Button, Icon } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { RecienteDTO } from "../../shared/contratos-espacio";
  import type { Espacio } from "./espacio.svelte";

  interface Props {
    espacio: Espacio;
    onNuevo: () => void;
    onNuevoProyecto: () => void;
    onAbrirArchivo: () => void;
    onAbrirCarpeta: () => void;
    onRelocalizar: (r: RecienteDTO) => void;
    onAbierto: () => void;
  }

  let { espacio, onNuevo, onNuevoProyecto, onAbrirArchivo, onAbrirCarpeta, onRelocalizar, onAbierto }: Props = $props();
  const t = usarTraductor().t;
  let lista: HTMLElement | undefined = $state();

  onMount(() => {
    void espacio.cargarRecientes().then(() => {
      queueMicrotask(() => lista?.querySelector<HTMLElement>("button")?.focus());
    });
  });

  async function abrir(r: RecienteDTO) {
    if (await espacio.abrirReciente(r)) onAbierto();
  }
</script>

<section class="bienvenida" aria-labelledby="bienvenida-titulo">
  <h1 id="bienvenida-titulo" class="titulo">{t("bienvenida.titulo")}</h1>
  <div class="acciones">
    <Button variant="primary" onclick={onNuevo} aria-keyshortcuts="Control+N">{t("bienvenida.nuevo")}</Button>
    <Button variant="secondary" onclick={onNuevoProyecto}>{t("bienvenida.nuevoProyecto")}</Button>
    <Button variant="secondary" onclick={onAbrirArchivo}>{t("bienvenida.abrirArchivo")}</Button>
    <Button variant="secondary" onclick={onAbrirCarpeta}>{t("bienvenida.abrirCarpeta")}</Button>
  </div>

  <h2 class="subtitulo">{t("bienvenida.recientes")}</h2>
  {#if espacio.recientes.length === 0}
    <p class="nota" data-estado="UI-EST-002">{t("bienvenida.sinRecientes")}</p>
  {:else}
    <ul class="recientes" bind:this={lista}>
      {#each espacio.recientes as r (r.clave)}
        <li class="reciente" data-reciente={r.disponible ? "disponible" : "no-disponible"}>
          <button type="button" class="reciente__abrir" disabled={!r.disponible} title={r.ruta} onclick={() => abrir(r)}>
            <Icon name={r.tipo === "proyecto" ? "folder" : "file"} />
            <span class="reciente__nombre">{r.nombre}</span>
            <span class="reciente__tipo">{t(r.tipo === "proyecto" ? "reciente.proyecto" : "reciente.documento")}</span>
          </button>
          {#if !r.disponible}
            <span class="reciente__motivo">{t(`reciente.motivo.${r.motivo ?? "no-existe"}` as ClaveTexto)}</span>
            <Button size="sm" variant="ghost" onclick={() => onRelocalizar(r)}>{t("reciente.relocalizar")}</Button>
          {/if}
          <Button size="sm" variant="ghost" aria-label={t("reciente.quitarNombre", { nombre: r.nombre })} onclick={() => espacio.quitarReciente(r.clave)}>
            {t("reciente.quitar")}
          </Button>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .bienvenida {
    display: grid;
    gap: var(--space-4);
    padding: var(--space-6);
  }
  .titulo {
    margin: 0;
    font-size: var(--text-h2-size);
    font-weight: var(--text-h2-weight);
  }
  .subtitulo {
    margin: 0;
    font-size: var(--text-overline-size);
    font-weight: var(--text-overline-weight);
    text-transform: uppercase;
    color: var(--text-secondary);
  }
  .acciones {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }
  .nota {
    margin: 0;
    color: var(--text-secondary);
  }
  .recientes {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: var(--space-1);
  }
  .reciente {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .reciente__abrir {
    flex: 1;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2);
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    background: transparent;
    color: inherit;
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .reciente__abrir:hover:not(:disabled) {
    background: var(--surface-sunken);
  }
  .reciente__abrir:disabled {
    color: var(--text-secondary);
    cursor: default;
  }
  .reciente__nombre {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .reciente__tipo,
  .reciente__motivo {
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
</style>
