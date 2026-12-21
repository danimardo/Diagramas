<script lang="ts">
  // Comparación entre dos orígenes (015 T015, UI-SCR-003, RF-062a/d). La lista
  // y el mapa muestran las mismas diferencias, distinguibles sin color: cada
  // tipo lleva texto y símbolo. Elegir una la resalta en ambos. Vincular dos
  // columnas se hace solo con teclado (dos selectores y un botón).
  import { Button } from "../../design-system";
  import type { ComparacionCmp, OrigenRef } from "../../shared/contratos-migraciones";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import type { PuertosMigraciones } from "../../shared/puertos-migraciones";

  interface Props {
    puertos: PuertosMigraciones;
    proyectoId: string;
    origen: OrigenRef;
    destino: OrigenRef;
    onPreparar?: (comparacionId: string) => void;
  }
  let { puertos, proyectoId, origen, destino, onPreparar }: Props = $props();
  const t = usarTraductor().t;

  const SIMBOLO: Record<string, string> = { alta: "+", baja: "−", cambio: "~", renombrado: "↔" };
  let datos = $state<ComparacionCmp | null>(null);
  let elegida = $state<string | null>(null);
  let error = $state<string | null>(null);
  let vinculado = $state(false);
  let colOrigen = $state("");
  let colDestino = $state("");

  $effect(() => {
    void puertos.comparacion
      .comparar(proyectoId, origen, destino)
      .then((c) => (datos = c))
      .catch((e) => (error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO"));
  });

  async function vincular() {
    if (!datos || !colOrigen || !colDestino) return;
    try {
      await puertos.comparacion.enlazar(proyectoId, datos.id, colOrigen, colDestino);
      vinculado = true;
    } catch (e) {
      error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
    }
  }
  async function resolver(id: string, resolucion: string) {
    if (!datos) return;
    try {
      datos = await puertos.comparacion.resolver(datos.id, [id], resolucion);
    } catch (e) {
      error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
    }
  }
</script>

<section class="comparador" aria-label={t("cmpr.titulo")}>
  <h2>{t("cmpr.titulo")}</h2>
  {#if datos}
    <p role="note">{t("cmpr.alcance")}</p>
    {#if datos.sinDiferencias}<p role="status">{t("cmpr.sinDiferencias")}</p>{/if}
    <div class="paneles">
      <ul class="lista" aria-label={t("cmpr.lista")}>
        {#each datos.diferencias as d (d.id)}
          <li class:elegida={elegida === d.id}>
            <button type="button" aria-pressed={elegida === d.id} onclick={() => (elegida = d.id)}>
              <span aria-hidden="true" class="simbolo">{SIMBOLO[d.tipo] ?? "?"}</span>
              <strong>{t(`cmpr.tipo.${d.tipo}` as "cmpr.tipo.alta")}</strong>
              {d.nombre}{d.aspecto ? ` · ${d.aspecto}: ${d.valorAntes ?? ""} → ${d.valorDespues ?? ""}` : ""}
            </button>
          </li>
        {/each}
      </ul>
      <ul class="mapa" aria-label={t("cmpr.mapa")}>
        {#each datos.diferencias as d (d.id)}
          <li class:elegida={elegida === d.id} data-nodo={d.id}>
            <span aria-hidden="true" class="simbolo">{SIMBOLO[d.tipo] ?? "?"}</span>
            {d.objeto}
            {#if elegida === d.id}<span class="marca">{t("cmpr.resaltada")}</span>{/if}
          </li>
        {/each}
      </ul>
    </div>
    {#if datos.conflictos.length > 0}
      <h3>{t("cmpr.conflictos")}</h3>
      <ul class="conflictos">
        {#each datos.conflictos as c (c.id)}
          <li>
            {c.objeto} · {c.aspecto}: {t("cmpr.base")} {c.base} / {t("cmpr.local")} {c.local} / {t("cmpr.remoto")} {c.remoto}
            {#if c.resolucion}<span class="marca">{c.resolucion}</span>{:else}
              <Button variant="secondary" onclick={() => resolver(c.id, "local")}>{t("cmpr.usarLocal")}</Button>
              <Button variant="secondary" onclick={() => resolver(c.id, "remoto")}>{t("cmpr.usarRemoto")}</Button>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
    <fieldset class="vincular">
      <legend>{t("cmpr.vincular")}</legend>
      <label>{t("cmpr.colOrigen")}
        <select bind:value={colOrigen}>
          <option value="">—</option>
          {#each datos.soloOrigen as o (o)}<option value={o}>{o}</option>{/each}
        </select>
      </label>
      <label>{t("cmpr.colDestino")}
        <select bind:value={colDestino}>
          <option value="">—</option>
          {#each datos.soloDestino as o (o)}<option value={o}>{o}</option>{/each}
        </select>
      </label>
      <Button variant="secondary" onclick={vincular} disabled={!colOrigen || !colDestino}>{t("cmpr.vincularAccion")}</Button>
      {#if vinculado}<p role="status">{t("cmpr.vinculado", { origen: colOrigen, destino: colDestino })}</p>{/if}
    </fieldset>
    <div class="acciones">
      <Button onclick={() => datos && onPreparar?.(datos.id)}>{t("cmpr.preparar")}</Button>
    </div>
  {/if}
  {#if error}<p role="alert">{t("mig.error", { codigo: error })}</p>{/if}
</section>

<style>
  .comparador { display: grid; gap: var(--space-2); padding: var(--space-3); font-size: var(--text-body-size); }
  .paneles { display: grid; grid-template-columns: 1fr 1fr; gap: var(--space-3); }
  ul { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--space-1); }
  li.elegida { outline: var(--focus-width) solid var(--focus); outline-offset: var(--focus-offset); }
  button { font: inherit; text-align: left; background: none; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: var(--space-1) var(--space-2); color: inherit; cursor: pointer; width: 100%; }
  button:focus-visible { outline: var(--focus-width) solid var(--focus); outline-offset: var(--focus-offset); }
  .simbolo { display: inline-block; min-width: 1.5ch; font-weight: 700; }
  .marca { border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: 0 var(--space-1); margin-left: var(--space-2); font-size: var(--text-body-sm-size); }
  .vincular { display: flex; gap: var(--space-2); align-items: end; flex-wrap: wrap; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); }
  .acciones { display: flex; gap: var(--space-2); }
  @media (prefers-reduced-motion: reduce) { * { transition: none; animation: none; } }
</style>
