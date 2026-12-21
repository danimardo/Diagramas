<script lang="ts">
  // Comparación con la importación (014 T016, RF-059m, RF-ACL-064). Las
  // partes no leídas se marcan y nunca aparecen como bajas; la baja de un
  // objeto no leído solo se aplica si la persona la confirma (D-EJ-03).
  // Las diferencias se revisan (simulación) antes de aplicar.
  import { Button } from "../../design-system";
  import type { Comparacion } from "../../shared/contratos-ingenieria";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import type { PuertosIngenieria } from "../../shared/puertos-ingenieria";

  interface Props {
    puertos: PuertosIngenieria;
    documentoId: string;
    revision: number;
    onAplicada?: (revision: number) => void;
  }

  let { puertos, documentoId, revision, onAplicada }: Props = $props();
  const t = usarTraductor().t;

  let datos = $state<Comparacion | null>(null);
  let seleccion = $state<Record<string, boolean>>({});
  let renombrados = $state<Record<string, boolean>>({});
  let bajas = $state<Record<string, boolean>>({});
  let afectadas = $state<string[] | null>(null);
  let aplicada = $state(false);
  let error = $state<string | null>(null);

  const activos = (m: Record<string, boolean>) => Object.keys(m).filter((k) => m[k]);

  $effect(() => {
    void puertos.inversa
      .comparar(documentoId)
      .then((c) => (datos = c))
      .catch((e) => (error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO"));
  });

  async function enviar(simular: boolean) {
    error = null;
    try {
      const r = await puertos.inversa.aplicar({
        documentoId,
        revisionBase: revision,
        seleccion: activos(seleccion),
        renombrados: activos(renombrados),
        bajasConfirmadas: activos(bajas),
        simular,
      });
      if (simular) {
        afectadas = r.afectadas;
      } else {
        aplicada = true;
        onAplicada?.(r.revision);
      }
    } catch (e) {
      error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
    }
  }
</script>

<section class="comparacion" aria-label={t("cmp.titulo")}>
  <h2>{t("cmp.titulo")}</h2>
  {#if datos}
    {#if datos.noLeidas.length > 0}
      <p role="note" class="no-leido">{t("cmp.noLeidas", { partes: datos.noLeidas.join(", ") })}</p>
    {/if}
    {#if datos.diferencias.length === 0}
      <p>{t("cmp.sinCambios")}</p>
    {/if}
    <ul class="diferencias">
      {#each datos.diferencias as d (d.id)}
        <li>
          <label>
            <input type="checkbox" aria-label={t("cmp.seleccionar", { id: d.id })} bind:checked={seleccion[d.id]} />
            <strong>{t(`cmp.tipo.${d.tipo}` as "cmp.tipo.alta")}</strong>
            {d.objeto}{d.destino ? ` → ${d.destino}` : ""}
            {#if d.aspecto}· {d.aspecto}: {d.antes} → {d.despues}{/if}
          </label>
          {#if d.tipo === "renombrado"}
            <label class="confirmar">
              <input type="checkbox" aria-label={t("cmp.confirmarRenombrado", { id: d.id })} bind:checked={renombrados[d.id]} />
              {t("cmp.confirmarRenombrado", { id: d.id })}
            </label>
          {/if}
        </li>
      {/each}
    </ul>
    {#if datos.pendientes.length > 0}
      <h3>{t("cmp.pendientes")}</h3>
      <ul class="pendientes" aria-label={t("cmp.pendientes")}>
        {#each datos.pendientes as p (p)}
          <li>
            <span class="marca">{t("ing.noLeido")}</span>
            <label>
              <input type="checkbox" aria-label={t("cmp.confirmarBaja", { objeto: p })} bind:checked={bajas[p]} />
              {t("cmp.confirmarBaja", { objeto: p })}
            </label>
          </li>
        {/each}
      </ul>
    {/if}
    <div class="acciones">
      <Button variant="secondary" onclick={() => enviar(true)}>{t("cmp.revisar")}</Button>
      <Button onclick={() => enviar(false)}>{t("cmp.aplicar")}</Button>
    </div>
    {#if afectadas && afectadas.length > 0}
      <p role="status">{t("cmp.afectadas", { objetos: afectadas.join(", ") })}</p>
    {/if}
    {#if aplicada}<p role="status">{t("cmp.aplicada")}</p>{/if}
  {/if}
  {#if error}<p role="alert">{t("av.error", { codigo: error })}</p>{/if}
</section>

<style>
  .comparacion {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-3);
    font-size: var(--text-body-size);
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: var(--space-1);
  }
  .marca {
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-sm);
    padding: 0 var(--space-1);
    margin-right: var(--space-2);
    font-size: var(--text-body-sm-size);
  }
  .no-leido {
    color: var(--text-secondary);
  }
  .acciones {
    display: flex;
    gap: var(--space-2);
  }
</style>
