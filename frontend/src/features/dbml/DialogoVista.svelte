<script lang="ts">
  // 006 · UI-SCR-018 · Guardar como vista: nombre y tipo, estática o dinámica
  // (RF-055c). No cambia la fuente ni la vista de trabajo.
  import { Button, Dialog, Radio } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";

  interface Props {
    open: boolean;
    onGuardar: (nombre: string, modalidad: "estatica" | "dinamica") => Promise<boolean>;
  }
  let { open = $bindable(), onGuardar }: Props = $props();
  const t = usarTraductor().t;
  let nombre = $state("");
  let modalidad = $state<"estatica" | "dinamica">("estatica");
  let guardando = $state(false);

  async function guardar() {
    guardando = true;
    const ok = await onGuardar(nombre, modalidad);
    guardando = false;
    if (ok) {
      open = false;
      nombre = "";
    }
  }
</script>

<Dialog bind:open title={t("dbml.dialogo.titulo")} closeLabel={t("comun.cancelar")} size="sm">
  <form
    onsubmit={(e) => {
      e.preventDefault();
      void guardar();
    }}
  >
    <label class="campo">
      <span>{t("dbml.dialogo.nombre")}</span>
      <!-- svelte-ignore a11y_autofocus -->
      <input type="text" bind:value={nombre} maxlength="128" autofocus />
    </label>
    <fieldset class="tipos">
      <legend>{t("dbml.dialogo.tipo")}</legend>
      <Radio name="dbml-modalidad" value="estatica" label={t("dbml.dialogo.estatica")} checked={modalidad === "estatica"} onchange={() => (modalidad = "estatica")} />
      <Radio name="dbml-modalidad" value="dinamica" label={t("dbml.dialogo.dinamica")} checked={modalidad === "dinamica"} onchange={() => (modalidad = "dinamica")} />
    </fieldset>
    <div class="acciones">
      <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant="primary" disabled={guardando}>{t("dbml.dialogo.guardar")}</Button>
    </div>
  </form>
</Dialog>

<style>
  .campo {
    display: grid;
    gap: var(--space-1);
    margin-bottom: var(--space-3);
  }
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
