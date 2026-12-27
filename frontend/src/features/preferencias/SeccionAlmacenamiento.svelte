<script lang="ts">
  // Preferencias › Almacenamiento (002 T086, RF-088): consumo del historial por
  // proyecto y tipo, liberación con vista previa y límites editables. Qué se
  // puede quitar lo decide Go: solo puntos automáticos.
  import Explica from "../ayuda/Explica.svelte";
  import { onMount } from "svelte";
  import { Alert, Button, Checkbox, FormField, Input } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";
  import type { AlmacenamientoDTO, CachesDTO, LiberacionDTO, LimitesHistorialDTO } from "../../shared/contratos-espacio";
  import SeccionApartados from "./SeccionApartados.svelte";
  import { tamanoLegible } from "./tamano";

  const i18n = usarTraductor();
  const t = i18n.t;
  const puerto = usarPuertosEspacio().almacenamiento;

  let datos = $state<AlmacenamientoDTO | null>(null);
  const elegidos = $state<Record<string, boolean>>({});
  let previa = $state<LiberacionDTO | null>(null);
  let dias = $state("");
  let versiones = $state("");
  let megabytes = $state("");
  let previaLimites = $state<LiberacionDTO | null>(null);
  let caches = $state<CachesDTO | null>(null);
  let mensaje = $state<string | null>(null);
  let error = $state<string | null>(null);
  let ocupado = $state(false);

  const proyectos = $derived(datos?.proyectos ?? []);
  const seleccion = $derived(proyectos.filter((p) => elegidos[p.id]).map((p) => p.id));
  const tamano = (n: number) => tamanoLegible(n, i18n.idioma);

  function mostrar(a: AlmacenamientoDTO) {
    datos = a;
    dias = String(a.limites.dias);
    versiones = String(a.limites.versiones);
    megabytes = String(a.limites.megabytes);
  }

  async function hacer(f: () => Promise<void>) {
    if (ocupado) return;
    ocupado = true;
    error = null;
    mensaje = null;
    try {
      await f();
    } catch (e) {
      const codigo = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
      const p = e instanceof FalloDominio ? e.parametros : undefined;
      error =
        codigo === "HIS-LIMITE-NO-VALIDO"
          ? t("alm.error.limite", { minimo: p?.["minimo"] ?? "?", maximo: p?.["maximo"] ?? "?" })
          : t("alm.error.otro", { codigo });
    } finally {
      ocupado = false;
    }
  }

  const cargar = () =>
    hacer(async () => {
      mostrar(await puerto!.consultar());
      caches = await puerto!.caches();
    });
  onMount(() => {
    if (puerto) void cargar();
  });

  const verPrevia = () => hacer(async () => void (previa = await puerto!.previsualizarLiberacion(seleccion)));
  const liberar = () =>
    hacer(async () => {
      const r = await puerto!.liberar(seleccion);
      previa = null;
      mostrar(await puerto!.consultar());
      mensaje = t("alm.liberar.hecho", { n: r.puntos, tamano: tamano(r.bytes) });
    });

  const vaciarCaches = () =>
    hacer(async () => {
      const r = await puerto!.limpiarCaches();
      caches = await puerto!.caches();
      mensaje = t("alm.caches.hecho", { dibujos: r.dibujos, indices: r.indices });
    });

  // Lo que no es un número viaja como 0 y lo rechaza Go.
  const entero = (v: string) => (Number.isInteger(Number(v)) ? Number(v) : 0);
  const limites = (): LimitesHistorialDTO => ({ dias: entero(dias), versiones: entero(versiones), megabytes: entero(megabytes) });

  async function aplicar() {
    mostrar(await puerto!.guardarLimites(limites()));
    previaLimites = null;
    mensaje = t("alm.limites.guardados");
  }
  // Bajar un límite borra puntos: se enseña cuántos antes de guardar.
  const guardar = () =>
    hacer(async () => {
      const r = await puerto!.previsualizarLimites(limites());
      if (r.puntos === 0) await aplicar();
      else previaLimites = r;
    });
</script>

<div class="almacenamiento">
  {#if datos}
    <p>{t("alm.consumo", { total: tamano(datos.bytes) })}</p>
  {/if}
  <div role="status">
    {#if mensaje}<Alert tone="success">{mensaje}</Alert>{/if}
  </div>
  {#if error}<p class="error" role="alert">{error}</p>{/if}

  <section aria-labelledby="alm-proyectos">
    <h3 id="alm-proyectos">{t("alm.porProyecto")}</h3>
    {#if datos && proyectos.length === 0}
      <p class="nota">{t("alm.vacio")}</p>
    {/if}
    <ul>
      {#each proyectos as p (p.id)}
        <li>
          <Checkbox
            label={`${p.id ? p.nombre || p.id : t("alm.sinProyecto")} · ${tamano(p.bytes)}`}
            checked={Boolean(elegidos[p.id])}
            onchange={(e) => {
              elegidos[p.id] = e.currentTarget.checked;
              previa = null;
            }}
          />
          <dl>
            {#each p.tipos ?? [] as u (u.tipo)}
              <dt>{t(`alm.tipo.${u.tipo}` as ClaveTexto)}</dt>
              <dd>{tamano(u.bytes)}</dd>
            {/each}
          </dl>
        </li>
      {/each}
    </ul>
  </section>

  <section aria-labelledby="alm-liberar">
    <h3 id="alm-liberar">{t("alm.liberar.titulo")}</h3>
    <p class="nota">{t("alm.liberar.nota")}</p>
    <Button variant="secondary" disabled={seleccion.length === 0 || ocupado} onclick={() => void verPrevia()}>{t("alm.liberar.previa")}</Button>
    {#if previa}
      <div role="status">
        {#if previa.puntos === 0}
          <p>{t("alm.liberar.nada")}</p>
        {:else}
          <p>{t("alm.liberar.resumen", { n: previa.puntos, tamano: tamano(previa.bytes) })}</p>
        {/if}
      </div>
      {#if previa.puntos > 0}
        <div class="ordenes">
          <Button variant="secondary" onclick={() => (previa = null)}>{t("comun.cancelar")}</Button>
          <Button variant="primary" disabled={ocupado} onclick={() => void liberar()}>{t("alm.liberar.confirmar")}</Button>
        </div>
      {/if}
    {/if}
  </section>

  <section aria-labelledby="alm-caches">
    <div class="con-ayuda"><h3 id="alm-caches">{t("alm.caches.titulo")}</h3><Explica de="caches" /></div>
    <p class="nota">{t("alm.caches.sinDisco")}</p>
    {#if caches}
      <ul class="cuentas">
        <li>{t("alm.caches.dibujos", { n: caches.dibujos })}</li>
        <li>{t("alm.caches.indices", { n: caches.indices })}</li>
      </ul>
    {/if}
    <Button variant="secondary" disabled={!caches || caches.dibujos + caches.indices === 0 || ocupado} onclick={() => void vaciarCaches()}>{t("alm.caches.vaciar")}</Button>
  </section>

  <SeccionApartados />

  <form
    aria-labelledby="alm-limites"
    onsubmit={(e) => {
      e.preventDefault();
      void guardar();
    }}
    oninput={() => (previaLimites = null)}
  >
    <div class="con-ayuda"><h3 id="alm-limites">{t("alm.limites.titulo")}</h3><Explica de="limites" /></div>
    <FormField label={t("alm.limites.dias")}>
      {#snippet children(c)}<Input id={c.id} bind:value={dias} inputmode="numeric" autocomplete="off" />{/snippet}
    </FormField>
    <FormField label={t("alm.limites.versiones")}>
      {#snippet children(c)}<Input id={c.id} bind:value={versiones} inputmode="numeric" autocomplete="off" />{/snippet}
    </FormField>
    <FormField label={t("alm.limites.megabytes")}>
      {#snippet children(c)}<Input id={c.id} bind:value={megabytes} inputmode="numeric" autocomplete="off" />{/snippet}
    </FormField>
    <Button type="submit" variant="secondary" disabled={!datos || ocupado}>{t("alm.limites.guardar")}</Button>
    {#if previaLimites}
      <p role="alert">{t("alm.limites.resumen", { n: previaLimites.puntos, tamano: tamano(previaLimites.bytes) })}</p>
      <div class="ordenes">
        <Button variant="secondary" onclick={() => (previaLimites = null)}>{t("comun.cancelar")}</Button>
        <Button variant="primary" disabled={ocupado} onclick={() => void hacer(aplicar)}>{t("alm.limites.aplicar")}</Button>
      </div>
    {/if}
  </form>
</div>

<style>
  .almacenamiento,
  form {
    display: grid;
    gap: var(--space-3);
    justify-items: start;
  }
  h3 {
    margin: var(--space-3) 0 var(--space-2);
    font-size: var(--text-h6-size);
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: var(--space-3);
  }
  dl {
    display: grid;
    grid-template-columns: max-content max-content;
    gap: 0 var(--space-4);
    margin: var(--space-1) 0 0 var(--space-6);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  dd {
    margin: 0;
    text-align: end;
  }
  .cuentas {
    gap: var(--space-1);
    margin-bottom: var(--space-2);
  }
  .ordenes {
    display: flex;
    gap: var(--space-2);
  }
  .nota {
    margin: 0 0 var(--space-2);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .error {
    color: var(--text-danger);
  }
</style>
