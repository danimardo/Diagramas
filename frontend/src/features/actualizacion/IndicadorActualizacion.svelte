<script lang="ts">
  // Indicador de la barra de estado y panel flotante (UI-DEC-016 · B): solo
  // aparece con el paquete descargado y verificado. Antes de reiniciar, Go
  // comprueba los bloqueos; si los hay, se listan y la instalación espera.
  import { Button, Dialog, Icon, Tooltip } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { EstadoDistribucion } from "./distribucion.svelte";

  interface Props {
    estado: EstadoDistribucion;
  }

  let { estado }: Props = $props();
  const t = usarTraductor().t;
  const a = $derived(estado.actualizacion);
  let abierto = $state(false);

  function instalar() {
    void estado.puertos.actualizacion.instalar().catch(() => {});
  }
</script>

{#if a?.estado === "lista" || a?.estado === "instalando"}
  <Tooltip nombre={t("act.panel.titulo", { version: a.version ?? "" })} frase={t("tip.actualizacion")}>
    {#snippet children(globo)}
      <button type="button" class="estado__indicador indicador" data-indicador="actualizacion" {...globo} onclick={() => (abierto = true)}>
        <Icon name="download" />{t("act.indicador.lista", { version: a.version ?? "" })}
      </button>
    {/snippet}
  </Tooltip>
  <Dialog bind:open={abierto} title={t("act.panel.titulo", { version: a.version ?? "" })} closeLabel={t("acerca.cerrar")} size="md">
    {#if a.notas}
      <h3 class="seccion">{t("act.notas")}</h3>
      <pre class="texto">{a.notas}</pre>
    {/if}
    {#if a.bloqueos.length > 0}
      <p class="tenue" role="status">{t("act.bloqueos")}</p>
      <ul>
        {#each a.bloqueos as b, i (i)}
          <li>{t(`act.bloqueo.${b.tipo}`)}{b.detalle ? ` · ${b.detalle}` : ""}</li>
        {/each}
      </ul>
    {/if}
    <div class="acciones">
      <Button variant="secondary" onclick={() => (abierto = false)}>{t("act.cancelar")}</Button>
      <Button loading={a.estado === "instalando"} onclick={instalar}>{t("act.instalar")}</Button>
    </div>
  </Dialog>
{/if}

<style>
  .indicador {
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    cursor: pointer;
  }
  .seccion {
    margin: 0 0 var(--space-2);
    font-size: var(--text-body-size);
  }
  .texto {
    margin: 0;
    max-height: 30vh;
    overflow: auto;
    white-space: pre-wrap;
    font-size: var(--text-body-sm-size);
  }
  .tenue {
    color: var(--text-secondary);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-4);
  }
</style>
