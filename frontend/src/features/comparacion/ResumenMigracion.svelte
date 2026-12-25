<script lang="ts">
  // Resumen previo a preparar desde tres versiones (RF-060a): qué hará la
  // migración con cada cambio. Lo decide Go; aquí solo se agrupa.
  import type { ComparacionCmp } from "../../shared/contratos-migraciones";
  import { usarTraductor } from "../../shared/i18n/index.svelte";

  let { cambios }: { cambios: NonNullable<ComparacionCmp["resumenMigracion"]> } = $props();
  const t = usarTraductor().t;
  const GRUPOS = ["operacion", "solo-modelo", "pendiente", "sin-operacion"] as const;
</script>

<section aria-labelledby="cmpr-resumen">
  <h3 id="cmpr-resumen">{t("cmpr.resumen")}</h3>
  {#if cambios.length === 0}<p>{t("cmpr.resumen.vacio")}</p>{/if}
  {#each GRUPOS as g (g)}
    {@const lista = cambios.filter((c) => c.consecuencia === g)}
    {#if lista.length}
      <h4 id={`cmpr-resumen-${g}`}>{t(`cmpr.resumen.${g}`, { n: String(lista.length) })}</h4>
      <ul aria-labelledby={`cmpr-resumen-${g}`}>
        {#each lista as c (c.id)}
          <li>{c.objeto}{c.aspecto ? ` · ${c.aspecto}` : ""}{c.motivo ? ` — ${t(`cmpr.resumen.motivo.${c.motivo}` as "cmpr.resumen.motivo.ya-coincide")}` : ""}</li>
        {/each}
      </ul>
    {/if}
  {/each}
</section>

<style>
  h3, h4 { margin: var(--space-1) 0; }
  ul { margin: 0; padding-left: var(--space-3); }
</style>
