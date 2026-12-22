<script lang="ts">
  // UI-SCR-010 · Nuevo documento (RF-020): elegir tipo; Entrar crea «Sin título N».
  import { Button, Dialog, Radio } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { TIPOS_DOCUMENTO, type TipoDocumento } from "../../shared/contratos-espacio";

  interface Props {
    open: boolean;
    onCrear: (tipo: TipoDocumento) => void;
  }

  let { open = $bindable(), onCrear }: Props = $props();
  const t = usarTraductor().t;
  // Se recuerda el último tipo elegido durante la sesión (UI-spec T2).
  let tipo = $state<TipoDocumento>("dbml");

  function crear() {
    open = false;
    onCrear(tipo);
  }
</script>

<Dialog bind:open title={t("nuevo.titulo")} closeLabel={t("comun.cancelar")} size="sm">
  <form
    onsubmit={(e) => {
      e.preventDefault();
      crear();
    }}
  >
    <fieldset class="tipos">
      <legend>{t("nuevo.tipo")}</legend>
      {#each TIPOS_DOCUMENTO as x (x)}
        <Radio name="tipo-documento" value={x} label={t(`tipo.${x}` as ClaveTexto)} checked={tipo === x} onchange={() => (tipo = x)} />
      {/each}
    </fieldset>
    <div class="acciones">
      <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant="primary">{t("nuevo.crear")}</Button>
    </div>
  </form>
</Dialog>

<style>
  .tipos {
    display: grid;
    gap: var(--space-2);
    border: 0;
    margin: 0;
    padding: 0;
  }
  .tipos legend {
    margin-bottom: var(--space-2);
    color: var(--text-secondary);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-4);
  }
</style>
