<script lang="ts">
  // UI-SCR-032 · Nuevo proyecto (RF-020a): nombre y carpeta vacía. Go valida
  // ambos y el rechazo se muestra sin perder lo escrito.
  import { Button, Dialog } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import CamposProyecto from "./CamposProyecto.svelte";
  import { textoError } from "./errores";
  import type { Espacio } from "./espacio.svelte";

  interface Props {
    open: boolean;
    espacio: Espacio;
    onCreado: () => void;
  }

  let { open = $bindable(), espacio, onCreado }: Props = $props();
  const t = usarTraductor().t;
  let nombre = $state("");
  let carpeta = $state("");
  let error = $state("");
  let ocupado = $state(false);
  let campo = $state<HTMLInputElement | undefined>();

  // El foco empieza en Nombre, después de que el diálogo lo atrape.
  $effect(() => {
    if (!open || !campo) return;
    const c = campo;
    const h = setTimeout(() => c.focus(), 0);
    return () => clearTimeout(h);
  });

  async function crear() {
    if (ocupado || !nombre.trim() || !carpeta.trim()) return;
    ocupado = true;
    error = "";
    try {
      await espacio.crearProyecto(carpeta.trim(), nombre.trim());
      open = false;
      nombre = "";
      carpeta = "";
      onCreado();
    } catch (e) {
      error = textoError(t, e);
    } finally {
      ocupado = false;
    }
  }
</script>

<Dialog bind:open title={t("crear.titulo")} closeLabel={t("comun.cancelar")} size="md" onClose={() => (error = "")}>
  <form
    class="formulario"
    onsubmit={(e) => {
      e.preventDefault();
      void crear();
    }}
  >
    <CamposProyecto bind:nombre bind:carpeta bind:ref={campo} />
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="acciones">
      <Button variant="secondary" onclick={() => ((open = false), (error = ""))}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant="primary" disabled={ocupado || !nombre.trim() || !carpeta.trim()}>{t("crear.confirmar")}</Button>
    </div>
  </form>
</Dialog>

<style>
  .formulario {
    display: grid;
    gap: var(--space-3);
  }
  .error {
    margin: 0;
    color: var(--text-primary);
    font-weight: var(--text-label-weight);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
