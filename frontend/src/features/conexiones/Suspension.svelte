<script lang="ts">
  // 013 T035 (UI-DEC-027) · Suspende temporalmente las comprobaciones
  // automáticas sin perder la autorización. Reanudar es suspender hasta ya.
  import { Button, FormField, Select } from "../../design-system";
  import type { Autorizacion } from "../../shared/contratos-conexiones";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { PuertosConexiones } from "../../shared/puertos-conexiones";
  import { codigoDe } from "./estado.svelte";
  import { textoDeError } from "./textos";

  interface Props {
    puertos: PuertosConexiones;
    autorizacion: Autorizacion;
    onCambio: (a: Autorizacion) => void;
  }
  let { puertos, autorizacion, onCambio }: Props = $props();
  const t = usarTraductor().t;

  const PLAZOS = [1, 24, 168];
  let horas = $state("1");
  let ocupado = $state(false);
  let error = $state<string | null>(null);

  const suspendida = $derived(autorizacion.motivo === "suspendida");

  async function suspender(ms: number) {
    ocupado = true;
    error = null;
    try {
      onCambio(await puertos.suspender(autorizacion.proyectoId, autorizacion.conexionId, new Date(Date.now() + ms).toISOString()));
    } catch (e) {
      error = codigoDe(e);
    } finally {
      ocupado = false;
    }
  }
</script>

<div class="suspension">
  {#if suspendida}
    <p class="texto" role="status" data-estado-autorizacion="suspendida">
      {t("cx.aut.suspendidaHasta", { hasta: new Date(autorizacion.suspendidaHasta ?? "").toLocaleString() })}
    </p>
    <Button variant="secondary" size="sm" disabled={ocupado} onclick={() => suspender(0)}>{t("cx.aut.reanudar")}</Button>
  {:else}
    <FormField label={t("cx.aut.durante")}>
      {#snippet children({ id })}
        <Select {id} bind:value={horas}>
          {#each PLAZOS as p (p)}<option value={String(p)}>{t(`cx.aut.plazo.${p}` as ClaveTexto)}</option>{/each}
        </Select>
      {/snippet}
    </FormField>
    <Button variant="secondary" size="sm" disabled={ocupado} onclick={() => suspender(Number(horas) * 3_600_000)}>{t("cx.aut.suspender")}</Button>
  {/if}
  {#if error}<p role="alert" class="error">{textoDeError(t, error)}</p>{/if}
</div>

<style>
  .suspension {
    display: flex;
    flex-wrap: wrap;
    align-items: end;
    gap: var(--space-2);
  }
  .texto {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .error {
    margin: 0;
    color: var(--text-danger);
  }
</style>
