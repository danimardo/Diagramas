<script lang="ts">
  // UI-DEC-006 · Banda de conflicto del documento activo: persiste mientras
  // dure y se resuelve una vez aunque haya varias vistas.
  import { Alert, Button } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { DocumentoAbierto, Espacio } from "../proyectos/espacio.svelte";

  interface Props {
    espacio: Espacio;
    documento: DocumentoAbierto;
    onGuardarComo: () => void;
  }

  let { espacio, documento, onGuardarComo }: Props = $props();
  const t = usarTraductor().t;
  let confirmando = $state(false);
</script>

<Alert tone="warning" title={t("conflicto.titulo", { nombre: documento.nombre })}>
  <p class="texto">{confirmando ? t("conflicto.confirmar") : t("conflicto.texto")}</p>
  <div class="acciones">
    {#if confirmando}
      <Button size="sm" variant="secondary" onclick={() => (confirmando = false)}>{t("comun.cancelar")}</Button>
      <Button
        size="sm"
        variant="danger"
        onclick={async () => {
          confirmando = false;
          await espacio.resolverConflicto(documento.id, "sobrescribir");
        }}>{t("conflicto.sobrescribir")}</Button
      >
    {:else}
      <Button size="sm" variant="secondary" onclick={() => espacio.resolverConflicto(documento.id, "recargar")}>{t("conflicto.recargar")}</Button>
      <Button size="sm" variant="secondary" onclick={() => (confirmando = true)}>{t("conflicto.sobrescribir")}</Button>
      <Button size="sm" variant="secondary" onclick={onGuardarComo}>{t("conflicto.guardarComo")}</Button>
      <Button size="sm" variant="ghost" onclick={() => espacio.resolverConflicto(documento.id, "mas-tarde")}>{t("conflicto.masTarde")}</Button>
    {/if}
  </div>
</Alert>

<style>
  .texto {
    margin: 0 0 var(--space-2);
  }
  .acciones {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }
</style>
