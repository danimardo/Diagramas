<script lang="ts">
  // Identidad escrita sobre la plantilla (011 RF-036, UI-DEC-025): sin editor
  // visual. Un campo vacío es el de la plantilla; Go valida todo.
  import { FormField, Input, Select } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { CAMPOS_IDENTIDAD, type CampoIdentidad } from "./identidad";

  interface Props {
    valores: Record<CampoIdentidad, string>;
  }

  let { valores = $bindable() }: Props = $props();
  const t = usarTraductor().t;
  const TIPOGRAFIAS = ["Inter", "JetBrains Mono"];
  const tipografia = (c: CampoIdentidad) => c === "tipografiaTitulos" || c === "tipografiaTexto";
  const etiqueta = (c: CampoIdentidad) => t(`ix.identidad.${c}` as ClaveTexto);
</script>

<fieldset>
  <legend>{t("ix.identidad.titulo")}</legend>
  <p class="ayuda">{t("ix.identidad.ayuda")}</p>
  {#each CAMPOS_IDENTIDAD as c (c)}
    <FormField label={etiqueta(c)}>
      {#snippet children(campo)}
        {#if tipografia(c)}
          <Select id={campo.id} bind:value={valores[c]}>
            <option value="">{t("ix.identidad.dePlantilla")}</option>
            {#each TIPOGRAFIAS as f (f)}<option value={f}>{f}</option>{/each}
          </Select>
        {:else}
          <Input id={campo.id} bind:value={valores[c]} autocomplete="off" spellcheck={false} />
        {/if}
      {/snippet}
    </FormField>
  {/each}
</fieldset>

<style>
  fieldset {
    display: grid;
    gap: var(--space-2);
    margin: var(--space-3) 0;
    padding: var(--space-2);
    border: 1px solid var(--border-subtle);
  }
  .ayuda {
    margin: 0;
    color: var(--text-secondary);
  }
</style>
