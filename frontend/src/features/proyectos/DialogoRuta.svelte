<script lang="ts">
  // Pide una ruta absoluta: Examinar usa el diálogo nativo y el campo permite
  // escribirla (server build, Narrador). Go valida la ruta (VAL-001).
  import { Button, Dialog, FormField, Input } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";

  interface Props {
    open: boolean;
    titulo: string;
    modo: "archivo" | "carpeta" | "destino";
    nombre?: string;
    onAceptar: (ruta: string) => void;
  }

  let { open = $bindable(), titulo, modo, nombre = "", onAceptar }: Props = $props();
  const t = usarTraductor().t;
  const p = usarPuertosEspacio();
  let ruta = $state("");

  async function examinar() {
    const r = modo === "carpeta" ? await p.dialogos.elegirCarpeta() : modo === "destino" ? await p.dialogos.elegirDestino(nombre) : await p.dialogos.elegirArchivo();
    if (r) ruta = r;
  }

  function aceptar() {
    const r = ruta.trim();
    if (!r) return;
    open = false;
    ruta = "";
    onAceptar(r);
  }
</script>

<Dialog bind:open title={titulo} closeLabel={t("comun.cancelar")} size="md">
  <form
    onsubmit={(e) => {
      e.preventDefault();
      aceptar();
    }}
  >
    <FormField label={t("ruta.etiqueta")} description={t("ruta.ayuda")}>
      {#snippet children(campo)}
        <Input id={campo.id} aria-describedby={campo.describedBy} bind:value={ruta} autocomplete="off" spellcheck={false} />
      {/snippet}
    </FormField>
    <div class="acciones">
      <Button variant="secondary" onclick={examinar}>{t("ruta.examinar")}</Button>
      <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant="primary" disabled={!ruta.trim()}>{t("ruta.aceptar")}</Button>
    </div>
  </form>
</Dialog>

<style>
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-4);
  }
</style>
