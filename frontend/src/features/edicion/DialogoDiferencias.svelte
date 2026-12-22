<script lang="ts">
  // 010 · Diferencias antes de aplicar (UI-SCR-008, UI-REG-012): renombrado
  // multidocumento (RF-049), regeneraciones y grupos de cambios (RF-089).
  // Las ocurrencias inequívocas llegan marcadas; las ambiguas y el texto libre
  // aparecen sin marcar y deshabilitadas con su motivo. Aplicar solo envía lo
  // marcado, y Cancelar no toca la fuente.
  import { tick, untrack } from "svelte";
  import { Button, Dialog } from "../../design-system";
  import type { OcurrenciaDTO } from "../../shared/contratos-edicion";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { EstadoEdicion } from "./edicion.svelte";
  import { textoErrorEdicion, textoMotivo } from "./errores";

  interface Props {
    estado: EstadoEdicion;
    /** Nombre visible de un documento a partir de su identificador. */
    nombreDe: (documentoId: string) => string;
    /** Se aplicó con la selección elegida. */
    onAplicado?: (() => void) | undefined;
  }
  let { estado, nombreDe, onAplicado }: Props = $props();
  const t = usarTraductor().t;

  const rev = $derived(estado.revision);
  const propuesta = $derived(rev?.propuesta);
  const abierto = $derived(rev !== null);

  // Marcas por índice de ocurrencia; se reinician con cada propuesta.
  let marcadas = $state<Record<number, boolean>>({});
  let aplicando = $state(false);
  let cuerpo = $state<HTMLElement | undefined>();
  $effect(() => {
    const p = propuesta;
    untrack(() => {
      marcadas = Object.fromEntries((p?.ocurrencias ?? []).map((o, i) => [i, o.seleccionada && o.clase === "inequivoca"]));
    });
    if (p) void tick().then(() => cuerpo?.querySelector<HTMLInputElement>("input[type=checkbox]:not(:disabled)")?.focus());
  });

  const seleccionables = (o: OcurrenciaDTO) => o.clase === "inequivoca";
  const porDocumento = $derived.by(() => {
    // eslint-disable-next-line svelte/prefer-svelte-reactivity -- agrupación local dentro de $derived, no estado
    const m = new Map<string, { i: number; o: OcurrenciaDTO }[]>();
    (propuesta?.ocurrencias ?? []).forEach((o, i) => {
      const l = m.get(o.documentoId) ?? [];
      l.push({ i, o });
      m.set(o.documentoId, l);
    });
    return [...m.entries()];
  });
  const hayOcurrencias = $derived((propuesta?.ocurrencias.length ?? 0) > 0);
  const nMarcadas = $derived(Object.entries(marcadas).filter(([, v]) => v).length);
  const nDocumentos = $derived(porDocumento.length);
  const nGrupos = $derived(propuesta?.grupos.length ?? 0);
  const nSeguros = $derived((propuesta?.grupos ?? []).filter((g) => g.estado !== "bloqueado").length);
  // Con ocurrencias se aplican las marcadas; sin ellas, los grupos seguros o los cambios listados.
  const todoBloqueado = $derived(nGrupos > 0 && nSeguros === 0);
  const nCambios = $derived(todoBloqueado ? 0 : hayOcurrencias ? nMarcadas : nGrupos > 0 ? nSeguros : (propuesta?.documentos ?? []).reduce((n, x) => n + x.diferencias.length, 0));
  const sinCambios = $derived(nCambios === 0);

  const motivoDe = (m: string | undefined) => textoMotivo(t, m);
  const ESTADOS: Record<string, ClaveTexto> = {
    aplicable: "edicion.grupo.aplicable",
    bloqueado: "edicion.grupo.bloqueado",
    independiente: "edicion.grupo.independiente",
  };

  async function aplicar() {
    if (aplicando || sinCambios) return;
    aplicando = true;
    const indices = hayOcurrencias ? Object.entries(marcadas).filter(([, v]) => v).map(([k]) => Number(k)) : undefined;
    const r = await estado.aplicar(indices, undefined);
    aplicando = false;
    if (r.tipo === "aplicado") onAplicado?.();
  }
  async function cancelar() {
    await estado.cancelar();
  }
</script>

<Dialog open={abierto} title={rev?.titulo ?? ""} size="lg" closeLabel={t("edicion.cerrar")} onClose={() => void cancelar()}>
  <div bind:this={cuerpo} class="dif" data-testid="dialogo-diferencias" data-pantalla="UI-SCR-008">
    {#if propuesta}
      {#if propuesta.tablasAfectadas.length > 0}
        <div class="dif__afectadas" role="alert" data-testid="tablas-afectadas">
          <p class="dif__titulo">{t("edicion.dif.afectadas")}</p>
          <ul>
            {#each propuesta.tablasAfectadas as nombre (nombre)}
              <li>{nombre}</li>
            {/each}
          </ul>
        </div>
      {/if}
      {#if propuesta.expresionesAfectadas.length > 0}
        <div class="dif__afectadas" role="alert" data-testid="expresiones-afectadas">
          <p class="dif__titulo">{t("edicion.dif.expresiones")}</p>
          <ul>
            {#each propuesta.expresionesAfectadas as e (`${e.origen}\n${e.expresion}`)}
              <li>{e.origen}: <code class="dif__contexto">{e.expresion}</code></li>
            {/each}
          </ul>
        </div>
      {/if}
      {#if hayOcurrencias}
        <p class="dif__resumen">{t("edicion.dif.resumen", { n: propuesta.ocurrencias.length, d: nDocumentos })}</p>
      {/if}
      {#each porDocumento as [documentoId, lista] (documentoId)}
        <section class="dif__documento" aria-label={t("edicion.dif.documento", { nombre: nombreDe(documentoId), n: lista.length })}>
          <h3 class="dif__titulo">{nombreDe(documentoId)} ({lista.length})</h3>
          <ul class="dif__lista">
            {#each lista as { i, o } (i)}
              {@const motivo = motivoDe(o.motivo)}
              <li class="dif__fila" data-clase={o.clase}>
                <label class="dif__etiqueta">
                  <input
                    type="checkbox"
                    checked={marcadas[i] ?? false}
                    disabled={!seleccionables(o)}
                    aria-describedby={!seleccionables(o) ? `dif-motivo-${i}` : undefined}
                    onchange={(e) => (marcadas = { ...marcadas, [i]: e.currentTarget.checked })}
                  />
                  <code class="dif__contexto">{o.contexto}</code>
                </label>
                {#if !seleccionables(o)}
                  <span class="dif__motivo" id={`dif-motivo-${i}`}>{o.clase === "ambigua" ? t("edicion.dif.ambigua") : t("edicion.dif.textoLibre")} {motivo}</span>
                {/if}
              </li>
            {/each}
          </ul>
        </section>
      {/each}
      {#if !hayOcurrencias}
        {#each propuesta.documentos as d (d.documentoId)}
          <section class="dif__documento" aria-label={nombreDe(d.documentoId)}>
            <h3 class="dif__titulo">{nombreDe(d.documentoId)}{d.regeneracion ? ` · ${t("edicion.dif.regeneracion")}` : ""}</h3>
            <ul class="dif__lista">
              {#each d.diferencias as f, k (k)}
                <li class="dif__fila"><del class="dif__antes">{f.antes}</del> <ins class="dif__despues">{f.despues}</ins></li>
              {/each}
            </ul>
          </section>
        {/each}
      {/if}
      {#if nGrupos > 0}
        <section class="dif__grupos" aria-label={t("edicion.dif.grupos")}>
          <h3 class="dif__titulo">{t("edicion.dif.grupos")}</h3>
          {#if todoBloqueado}<p class="dif__error" role="status">{t("edicion.dif.todoBloqueado")}</p>{/if}
          <ul class="dif__lista" data-testid="grupos">
            {#each propuesta.grupos as g (g.id)}
              <li class="dif__fila" data-estado={g.estado}>
                <span class="dif__estado">{ESTADOS[g.estado] ? t(ESTADOS[g.estado]!) : g.estado}</span>
                {g.documentos.map(nombreDe).join(", ")}
                {#if g.motivo}<span class="dif__motivo">{motivoDe(g.motivo)}</span>{/if}
              </li>
            {/each}
          </ul>
        </section>
      {/if}
      {#if propuesta.noLeidos.length > 0}
        <section aria-label={t("edicion.dif.noLeidos")}>
          <h3 class="dif__titulo">{t("edicion.dif.noLeidos")}</h3>
          <ul class="dif__lista">
            {#each propuesta.noLeidos as n (n.documentoId)}
              <li class="dif__fila">{nombreDe(n.documentoId)} <span class="dif__motivo">{n.motivo}</span></li>
            {/each}
          </ul>
        </section>
      {/if}
      <p class="dif__punto">{t("edicion.dif.punto")}</p>
      {#if estado.aviso?.tipo === "error" && estado.aviso.fallo}
        <p class="dif__error" role="alert" data-codigo={estado.aviso.fallo.codigo}>{textoErrorEdicion(t, estado.aviso.fallo.codigo, estado.aviso.fallo.parametros)}</p>
      {/if}
    {/if}
  </div>
  {#snippet footer()}
    <Button variant="secondary" onclick={() => void cancelar()}>{t("edicion.cancelar")}</Button>
    <Button variant="primary" disabled={sinCambios || aplicando} onclick={() => void aplicar()}>{nCambios === 1 ? t("edicion.dif.aplicar.uno") : t("edicion.dif.aplicar", { n: nCambios })}</Button>
  {/snippet}
</Dialog>

<style>
  .dif {
    display: grid;
    gap: var(--space-3);
    max-block-size: 60vh;
    overflow: auto;
  }
  .dif__afectadas {
    border-inline-start: var(--space-1) solid var(--text-danger);
    padding-inline-start: var(--space-2);
  }
  .dif__afectadas ul {
    margin: 0;
  }
  .dif__resumen,
  .dif__punto {
    margin: 0;
    color: var(--text-secondary);
  }
  .dif__titulo {
    margin: 0 0 var(--space-1);
    font-size: var(--text-body-size);
  }
  .dif__lista {
    margin: 0;
    padding: 0;
    list-style: none;
    display: grid;
    gap: var(--space-1);
  }
  .dif__etiqueta {
    display: inline-flex;
    gap: var(--space-2);
    align-items: center;
  }
  .dif__contexto {
    font-family: var(--font-mono);
    font-size: var(--text-code-size);
  }
  .dif__motivo,
  .dif__estado {
    display: block;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
    padding-inline-start: var(--space-5);
  }
  .dif__fila[data-estado="bloqueado"] .dif__estado {
    color: var(--text-danger);
  }
  .dif__antes {
    color: var(--text-danger);
  }
  .dif__despues {
    text-decoration: none;
    color: var(--text-success);
  }
  .dif__error {
    margin: 0;
    color: var(--text-danger);
  }
</style>
