<script lang="ts">
  // UI-SCR-014 · Copias automáticas (RF-081, RF-083). La contraseña solo vive
  // en el formulario hasta que se guarda en el llavero.
  import { onMount } from "svelte";
  import { Alert, Button, Checkbox, FormField, Input } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { AjustesCopiaDTO } from "../../shared/contratos-espacio";
  import { FalloDominio } from "../../shared/puertos";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";

  interface Props {
    proyectoId: string;
    /** Un duplicado abierto en solo lectura no se configura. */
    bloqueado?: boolean;
  }

  let { proyectoId, bloqueado = false }: Props = $props();
  const t = usarTraductor().t;
  const p = usarPuertosEspacio();
  // Mismo mínimo que `internal/backups`; Go vuelve a validar.
  const MINIMO = 8;

  let leidos = $state<AjustesCopiaDTO | null>(null);
  let activas = $state(true);
  let carpeta = $state("");
  let cifrar = $state(false);
  let contrasena = $state("");
  let repetida = $state("");
  let consentida = $state(false);
  let mensaje = $state<string | null>(null);
  let error = $state<string | null>(null);

  // Sin escribir nada se conserva la contraseña ya guardada.
  const conserva = $derived(Boolean(leidos?.claveGuardada) && contrasena === "" && repetida === "");
  const distintas = $derived(repetida !== "" && repetida !== contrasena);
  const valido = $derived(!cifrar || (consentida && (conserva || ([...contrasena].length >= MINIMO && repetida === contrasena))));

  async function cargar() {
    const a = await p.copias.ajustes(proyectoId).catch(() => null);
    if (!a) return;
    leidos = a;
    ({ activas, carpeta, cifrar } = a);
    consentida = a.claveGuardada;
    contrasena = repetida = "";
  }

  async function examinar() {
    const r = await p.dialogos.elegirCarpeta();
    if (r) carpeta = r;
  }

  async function guardar() {
    if (!valido || bloqueado) return;
    mensaje = error = null;
    try {
      await p.copias.configurar({
        proyectoId,
        activas,
        carpeta: carpeta.trim(),
        cifrar,
        ...(cifrar ? { ...(contrasena ? { contrasena } : {}), guardarEnLlavero: true } : {}),
      });
      await cargar();
      mensaje = t("automaticas.guardados");
    } catch (e) {
      const codigo = e instanceof FalloDominio ? e.codigo : "APP-ERROR";
      if (codigo === "COP-DESTINO-NO-VALIDO") error = t("automaticas.error.destino");
      else if (codigo === "COP-CLAVE-NO-DISPONIBLE") error = t("automaticas.error.clave");
      else error = t("operacion.error", { codigo });
    }
  }

  onMount(cargar);
</script>

<form
  class="automaticas"
  aria-label={t("propiedades.automaticas")}
  onsubmit={(e) => {
    e.preventDefault();
    void guardar();
  }}
>
  <Checkbox label={t("automaticas.activas")} bind:checked={activas} disabled={bloqueado} />
  <FormField label={t("automaticas.carpeta")} description={leidos?.carpeta ? undefined : t("automaticas.carpetaAyuda", { ruta: leidos?.carpetaEfectiva ?? "" })}>
    {#snippet children(campo)}
      <Input id={campo.id} aria-describedby={campo.describedBy} bind:value={carpeta} disabled={bloqueado} autocomplete="off" spellcheck={false} />
    {/snippet}
  </FormField>
  <div><Button variant="secondary" disabled={bloqueado} onclick={examinar}>{t("ruta.examinar")}</Button></div>
  {#if leidos?.enOneDrive}
    <Alert tone="warning">{t("automaticas.oneDrive")}</Alert>
  {/if}
  <Checkbox label={t("automaticas.cifrar")} bind:checked={cifrar} disabled={bloqueado} />
  {#if cifrar}
    <p class="nota">{t("copia.aviso")}</p>
    <FormField label={t("copia.contrasena")} description={leidos?.claveGuardada ? t("automaticas.claveGuardada") : t("copia.minimo", { n: MINIMO })}>
      {#snippet children(campo)}
        <Input id={campo.id} type="password" aria-describedby={campo.describedBy} bind:value={contrasena} autocomplete="off" spellcheck={false} />
      {/snippet}
    </FormField>
    <FormField label={t("copia.repetir")} error={distintas ? t("copia.distintas") : undefined}>
      {#snippet children(campo)}
        <Input id={campo.id} type="password" aria-describedby={campo.describedBy} aria-invalid={campo.invalid} bind:value={repetida} autocomplete="off" spellcheck={false} />
      {/snippet}
    </FormField>
    <Checkbox label={t("automaticas.consentir")} bind:checked={consentida} disabled={bloqueado} />
  {/if}
  <div><Button type="submit" variant="secondary" disabled={bloqueado || !leidos || !valido}>{t("automaticas.guardar")}</Button></div>
  <div role="status">
    {#if mensaje}<Alert tone="success">{mensaje}</Alert>{/if}
    {#if error}<Alert tone="danger">{error}</Alert>{/if}
  </div>
</form>

<style>
  .automaticas {
    display: grid;
    gap: var(--space-3);
  }
  .nota {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
</style>
