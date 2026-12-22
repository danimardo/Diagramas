<script lang="ts">
  // RF-015a · Aviso de un proyecto ya abierto desde otra ruta: abrirlo como
  // copia en solo lectura o cancelar. Ningún archivo se modifica.
  import { Button, Dialog } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { DuplicadoPendiente } from "./espacio.svelte";

  interface Props {
    duplicado: DuplicadoPendiente | null;
    onSoloLectura: () => void;
    onCancelar: () => void;
  }

  let { duplicado, onSoloLectura, onCancelar }: Props = $props();
  const t = usarTraductor().t;
</script>

<Dialog
  open={duplicado !== null}
  onClose={onCancelar}
  title={t("duplicado.titulo")}
  closeLabel={t("comun.cancelar")}
  size="md"
>
  {#if duplicado}
    <p>{t("duplicado.texto", { nombre: duplicado.nombre, abierto: duplicado.abierto })}</p>
    <p class="ruta"><code>{duplicado.ruta}</code></p>
    <div class="acciones">
      <Button variant="secondary" onclick={onCancelar}>{t("comun.cancelar")}</Button>
      <Button variant="primary" onclick={onSoloLectura}>{t("duplicado.soloLectura")}</Button>
    </div>
  {/if}
</Dialog>

<style>
  .ruta {
    overflow-wrap: anywhere;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-4);
  }
</style>
