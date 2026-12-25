<script lang="ts">
  // Nombre y carpeta de un proyecto nuevo (RF-020a, RF-020c).
  import { Button, FormField, Input } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";

  interface Props {
    nombre: string;
    carpeta: string;
    ref?: HTMLInputElement | undefined;
  }

  let { nombre = $bindable(), carpeta = $bindable(), ref = $bindable() }: Props = $props();
  const t = usarTraductor().t;
  const p = usarPuertosEspacio();

  async function examinar() {
    const r = await p.dialogos.elegirCarpeta();
    if (r) carpeta = r;
  }
</script>

<FormField label={t("crear.nombre")}>
  {#snippet children(campo)}
    <Input bind:ref id={campo.id} bind:value={nombre} maxlength={255} autocomplete="off" />
  {/snippet}
</FormField>
<FormField label={t("crear.carpeta")} description={t("crear.carpetaAyuda")}>
  {#snippet children(campo)}
    <Input id={campo.id} aria-describedby={campo.describedBy} bind:value={carpeta} autocomplete="off" spellcheck={false} />
  {/snippet}
</FormField>
<div>
  <Button variant="secondary" onclick={examinar}>{t("ruta.examinar")}</Button>
</div>
