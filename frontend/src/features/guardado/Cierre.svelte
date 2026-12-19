<script lang="ts">
  // UI-SCR-007 · Cierre con cambios (RF-007): lista con casillas, todas
  // marcadas; Guardar seleccionados, Mantener como borradores, Descartar…
  // (segunda confirmación que nombra los documentos) y Cancelar.
  import { Button, Checkbox, Dialog } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { DecisionCierre } from "../../shared/contratos-espacio";
  import type { DocumentoAbierto, Espacio } from "../proyectos/espacio.svelte";

  interface Props {
    open: boolean;
    espacio: Espacio;
    documentos: DocumentoAbierto[];
    /** Todos los documentos que se cierran, con y sin cambios. */
    todos: string[];
    onHecho: () => void;
  }

  let { open = $bindable(), espacio, documentos, todos, onHecho }: Props = $props();
  const t = usarTraductor().t;
  let marcados = $state<Record<string, boolean>>({});
  let confirmando = $state(false);
  let ocupado = $state(false);
  let botonGuardar: HTMLElement | undefined = $state();

  $effect(() => {
    if (open) {
      marcados = Object.fromEntries(documentos.map((d) => [d.id, true]));
      confirmando = false;
      queueMicrotask(() => botonGuardar?.querySelector("button")?.focus());
    }
  });

  const elegidos = $derived(documentos.filter((d) => marcados[d.id]));

  async function decidir(decision: DecisionCierre) {
    ocupado = true;
    const sinCambios = todos.filter((id) => !documentos.some((d) => d.id === id));
    const noMarcados = documentos.filter((d) => !marcados[d.id]).map((d) => d.id);
    // Los no marcados al guardar se mantienen como borradores (RF-007).
    if (decision === "guardar" && noMarcados.length) await espacio.cerrar(noMarcados, "mantener-borradores");
    const ids = decision === "guardar" ? elegidos.map((d) => d.id) : documentos.map((d) => d.id);
    const r = await espacio.cerrar([...ids, ...sinCambios], decision);
    ocupado = false;
    if (r.abiertos.length === 0) {
      open = false;
      onHecho();
    }
  }
</script>

<Dialog bind:open title={t("cierre.titulo")} closeLabel={t("comun.cancelar")} size="md">
  <p>{t("cierre.texto")}</p>
  <ul class="lista">
    {#each documentos as d (d.id)}
      <li><Checkbox label={espacio.etiqueta(d)} checked={marcados[d.id] ?? false} onchange={(e) => (marcados[d.id] = e.currentTarget.checked)} /></li>
    {/each}
  </ul>
  {#if confirmando}
    <p role="alert" class="aviso">{t("cierre.confirmar", { nombres: documentos.map((d) => espacio.etiqueta(d)).join(", ") })}</p>
  {/if}
  {#snippet footer()}
    {#if confirmando}
      <Button variant="secondary" onclick={() => (confirmando = false)}>{t("comun.cancelar")}</Button>
      <Button variant="danger" disabled={ocupado} onclick={() => decidir("descartar")}>{t("cierre.descartarSi")}</Button>
    {:else}
      <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
      <Button variant="ghost" disabled={ocupado} onclick={() => (confirmando = true)}>{t("cierre.descartar")}</Button>
      <Button variant="secondary" disabled={ocupado} onclick={() => decidir("mantener-borradores")}>{t("cierre.borradores")}</Button>
      <span bind:this={botonGuardar}>
        <Button variant="primary" disabled={ocupado || elegidos.length === 0} onclick={() => decidir("guardar")}>{t("cierre.guardar")}</Button>
      </span>
    {/if}
  {/snippet}
</Dialog>

<style>
  .lista {
    list-style: none;
    margin: var(--space-2) 0;
    padding: 0;
    display: grid;
    gap: var(--space-2);
  }
  .aviso {
    color: var(--text-danger);
  }
</style>
