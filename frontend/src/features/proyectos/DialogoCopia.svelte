<script lang="ts">
  // Copias cifradas y con vinculados (RF-082, RF-083): crear, verificar y
  // restaurar. La contraseña solo vive en este diálogo mientras está abierto;
  // no se guarda ni se registra.
  import { Button, Checkbox, Dialog, FormField, Input } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";

  export interface DatosCopia {
    destino: string;
    contrasena: string;
    incluirVinculados: boolean;
  }

  interface Props {
    open: boolean;
    modo: "crear" | "verificar" | "restaurar";
    hayVinculados?: boolean;
    onAceptar: (datos: DatosCopia) => void;
  }

  let { open = $bindable(), modo, hayVinculados = false, onAceptar }: Props = $props();
  const t = usarTraductor().t;
  const p = usarPuertosEspacio();
  // Mismo mínimo que `internal/backups`; Go vuelve a validar.
  const MINIMO = 8;

  let destino = $state("");
  let contrasena = $state("");
  let repetida = $state("");
  let cifrar = $state(false);
  let incluirVinculados = $state(false);

  const pideContrasena = $derived(modo !== "crear" || cifrar);
  const largo = $derived([...contrasena].length);
  const distintas = $derived(modo === "crear" && cifrar && repetida !== "" && repetida !== contrasena);
  const valido = $derived(
    (modo === "verificar" || destino.trim() !== "") &&
      (!pideContrasena || (modo === "crear" ? largo >= MINIMO && repetida === contrasena : contrasena !== "")),
  );
  // Orientativa: longitud y variedad. No bloquea nada más que el mínimo.
  const fortaleza = $derived.by(() => {
    const clases = [/\p{Ll}/u, /\p{Lu}/u, /\p{N}/u, /[^\p{L}\p{N}]/u].filter((r) => r.test(contrasena)).length;
    if (largo >= 16 || (largo >= 12 && clases >= 3)) return "alta";
    return largo >= 12 || (largo >= MINIMO && clases >= 3) ? "media" : "baja";
  });

  function limpiar() {
    destino = contrasena = repetida = "";
    cifrar = incluirVinculados = false;
  }

  // Cerrar por cualquier vía (Escape incluido) olvida la contraseña.
  $effect(() => {
    if (!open) limpiar();
  });

  async function examinar() {
    const r = await p.dialogos.elegirCarpeta();
    if (r) destino = r;
  }

  function aceptar() {
    if (!valido) return;
    const datos = { destino: destino.trim(), contrasena: pideContrasena ? contrasena : "", incluirVinculados };
    open = false;
    limpiar();
    onAceptar(datos);
  }

  const titulo = $derived(t(`copia.titulo.${modo}`));
</script>

<Dialog bind:open title={titulo} closeLabel={t("comun.cancelar")} size="md">
  <form
    class="formulario"
    onsubmit={(e) => {
      e.preventDefault();
      aceptar();
    }}
  >
    {#if modo !== "verificar"}
      <FormField label={t("ruta.etiqueta")} description={t("ruta.ayuda")}>
        {#snippet children(campo)}
          <Input id={campo.id} aria-describedby={campo.describedBy} bind:value={destino} autocomplete="off" spellcheck={false} />
        {/snippet}
      </FormField>
      <div><Button variant="secondary" onclick={examinar}>{t("ruta.examinar")}</Button></div>
    {/if}
    {#if modo === "crear"}
      {#if hayVinculados}
        <Checkbox label={t("copia.vinculados")} bind:checked={incluirVinculados} />
      {/if}
      <Checkbox label={t("copia.cifrar")} bind:checked={cifrar} />
    {/if}
    {#if pideContrasena}
      {#if modo === "crear"}
        <p class="nota">{t("copia.aviso")}</p>
      {/if}
      <FormField label={t("copia.contrasena")} description={modo === "crear" ? t("copia.minimo", { n: MINIMO }) : undefined}>
        {#snippet children(campo)}
          <Input id={campo.id} type="password" aria-describedby={campo.describedBy} bind:value={contrasena} autocomplete="off" spellcheck={false} />
        {/snippet}
      </FormField>
      {#if modo === "crear"}
        <p class="nota" aria-live="polite">{largo ? t(`copia.fortaleza.${fortaleza}`) : ""}</p>
        <FormField label={t("copia.repetir")} error={distintas ? t("copia.distintas") : undefined}>
          {#snippet children(campo)}
            <Input id={campo.id} type="password" aria-describedby={campo.describedBy} aria-invalid={campo.invalid} bind:value={repetida} autocomplete="off" spellcheck={false} />
          {/snippet}
        </FormField>
      {/if}
    {/if}
    <div class="acciones">
      <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant="primary" disabled={!valido}>{t("ruta.aceptar")}</Button>
    </div>
  </form>
</Dialog>

<style>
  .formulario {
    display: grid;
    gap: var(--space-3);
  }
  .nota {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
