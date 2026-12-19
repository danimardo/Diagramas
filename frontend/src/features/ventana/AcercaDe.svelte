<script lang="ts">
  // Ayuda › Acerca de (001 T053). Contenido mínimo: producto y versión. Las
  // novedades y licencias de terceros son de 016 (UI-SCR-005, UI-TEST-062).
  import { Button, Dialog } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";

  interface Props {
    open: boolean;
    version: string;
  }

  let { open = $bindable(), version }: Props = $props();
  const t = usarTraductor().t;
</script>

<Dialog bind:open title={t("acerca.titulo")} closeLabel={t("acerca.cerrar")} size="sm">
  <p class="version">{t("acerca.version", { version })}</p>
  <div class="acciones">
    <Button variant="secondary" onclick={() => (open = false)}>{t("acerca.cerrar")}</Button>
  </div>
</Dialog>

<style>
  .version {
    margin: 0;
    color: var(--text-secondary);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    margin-top: var(--space-4);
  }
</style>
