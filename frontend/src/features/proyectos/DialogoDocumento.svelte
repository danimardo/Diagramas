<script lang="ts">
  // Propiedades de un documento (011 RF-034, UI-DEC-025): sus etiquetas, que se
  // guardan en el proyecto y filtran los perfiles de publicación.
  import { untrack } from "svelte";
  import { Alert, Button, Dialog, FormField, Input } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import { razon } from "../exportacion/razon";

  interface Props {
    nombre: string;
    etiquetas: string[];
    soloLectura: boolean;
    onGuardar: (etiquetas: string[]) => Promise<void>;
    onCerrar: () => void;
  }

  let { nombre, etiquetas, soloLectura, onGuardar, onCerrar }: Props = $props();
  const i18n = usarTraductor();
  const t = i18n.t;

  let open = $state(true);
  let texto = $state(untrack(() => etiquetas.join(", ")));
  let error = $state<string | null>(null);
  let guardando = $state(false);

  $effect(() => {
    if (!open) onCerrar();
  });

  async function guardar() {
    if (soloLectura || guardando) return;
    error = null;
    guardando = true;
    try {
      await onGuardar(
        texto
          .split(",")
          .map((x) => x.trim())
          .filter(Boolean),
      );
      open = false;
    } catch (e) {
      error = razon(i18n, e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO");
    }
    guardando = false;
  }
</script>

<Dialog bind:open title={t("documento.propiedades.titulo", { nombre })} closeLabel={t("comun.cancelar")} size="md">
  <form
    onsubmit={(e) => {
      e.preventDefault();
      void guardar();
    }}
  >
    <FormField label={t("documento.etiquetas")} description={t("documento.etiquetas.ayuda")}>
      {#snippet children(campo)}
        <Input id={campo.id} bind:value={texto} disabled={soloLectura} autocomplete="off" spellcheck={false} />
      {/snippet}
    </FormField>
    {#if soloLectura}<p class="nota">{t("documento.etiquetas.soloLectura")}</p>{/if}
    {#if error}<Alert tone="danger">{error}</Alert>{/if}
    <div class="acciones">
      <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant="primary" disabled={soloLectura || guardando}>{t("documento.etiquetas.guardar")}</Button>
    </div>
  </form>
</Dialog>

<style>
  .nota {
    color: var(--text-secondary);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-4);
  }
</style>
