<script lang="ts">
  // Preparación de una migración (015 T015, UI-SCR-030, RF-062 a RF-064 y
  // RF-127). Cinco secciones con estado: destino, operaciones, estrategia,
  // simulación y generación. Las destructivas aparecen excluidas; incluir
  // una exige marcarla. «Generar» queda deshabilitado con su motivo hasta que
  // hay una simulación vigente. La aplicación no ejecuta SQL: solo escribe
  // archivos para revisar.
  import { onMount } from "svelte";
  import { Button } from "../../design-system";
  import type { ConjuntoGenerado, Migracion, OperacionMig, RamaMig } from "../../shared/contratos-migraciones";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import type { PuertosMigraciones } from "../../shared/puertos-migraciones";

  interface Props {
    puertos: PuertosMigraciones;
    proyectoId: string;
    comparacionId: string;
    ruta?: string;
  }
  let { puertos, proyectoId, comparacionId, ruta = "" }: Props = $props();
  const t = usarTraductor().t;

  let mig = $state<Migracion | null>(null);
  let motor = $state("postgres");
  let version = $state("16");
  let tarea = $state<string | null>(null);
  let resultado = $state<ConjuntoGenerado | null>(null);
  let error = $state<string | null>(null);

  const msg = (e: unknown) => (e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO");
  async function envolver(f: () => Promise<void>) {
    error = null;
    try {
      await f();
    } catch (e) {
      error = msg(e);
    }
  }
  onMount(() => {
    const off = puertos.migraciones.alProgreso((p) => {
      if (p.migracionId === mig?.id && p.estado !== "en-curso") {
        tarea = null;
        void envolver(async () => {
          if (mig) mig = await puertos.migraciones.obtener(proyectoId, mig.id);
        });
      }
    });
    void envolver(async () => {
      mig = await puertos.migraciones.preparar(proyectoId, comparacionId, motor, version);
    });
    return off;
  });

  const configurar = (c: Parameters<PuertosMigraciones["migraciones"]["configurar"]>[2]) =>
    envolver(async () => {
      if (mig) mig = await puertos.migraciones.configurar(proyectoId, mig.id, c);
    });
  const alternar = (o: OperacionMig) => {
    if (o.estado === "excluida") return configurar({ incluir: [o.id] });
    return configurar({ excluir: [o.id] });
  };
  const simular = () =>
    envolver(async () => {
      if (mig) tarea = await puertos.migraciones.simular(proyectoId, mig.id);
    });
  const generar = () =>
    envolver(async () => {
      if (mig) resultado = await puertos.migraciones.generar(proyectoId, mig.id, ruta);
    });
</script>

{#snippet rama(r: RamaMig)}
  <li>{r.operacion} — {t("mig.arbol.requisito", { requisito: r.requisito })}
    {#if r.ramas.length > 0}<ul>{#each r.ramas as h (h.operacion)}{@render rama(h)}{/each}</ul>{/if}
  </li>
{/snippet}

<section class="preparacion" aria-label={t("mig.titulo")}>
  <h2>{t("mig.titulo")}</h2>
  {#if mig}
    <ol class="secciones" aria-label={t("mig.secciones")}>
      {#each mig.secciones as s (s.id)}
        <li data-seccion={s.id}>{t(`mig.seccion.${s.id}` as "mig.seccion.destino")}: <strong>{t(`mig.estado.${s.estado}` as "mig.estado.completa")}</strong>{s.motivo ? ` (${s.motivo})` : ""}</li>
      {/each}
    </ol>
    {#if mig.instantaneaAnterior}<p role="note">{t("mig.instantaneaAnterior")}</p>{/if}

    <h3>{t("mig.seccion.destino")}</h3>
    <label>{t("mig.motor")}
      <select value={mig.motor} onchange={(e) => configurar({ motor: e.currentTarget.value })}>
        {#each ["postgres", "mysql", "mariadb", "mssql", "sqlite"] as m (m)}<option value={m}>{m}</option>{/each}
      </select>
    </label>

    <h3>{t("mig.seccion.operaciones")}</h3>
    <ul class="operaciones" aria-label={t("mig.seccion.operaciones")}>
      {#each mig.operaciones as o (o.id)}
        <li data-op={o.id}>
          <label>
            <input type="checkbox" aria-label={t("mig.incluir", { id: o.id })} checked={o.estado === "incluida"} disabled={o.estado === "revision-manual"} onchange={() => alternar(o)} />
            <strong>{o.tipo}</strong> {o.objeto}
          </label>
          <span class="marca">{t("mig.riesgo")}: {t(`mig.riesgo.${o.riesgo}` as "mig.riesgo.alto")}</span>
          <span class="marca">{t(`mig.estadoOp.${o.estado}` as "mig.estadoOp.incluida")}</span>
          {#if o.destructiva}
            <label class="destructiva">
              <input type="checkbox" aria-label={t("mig.autorizar", { id: o.id })} checked={o.autorizada} onchange={() => configurar(o.autorizada ? { revocar: [o.id] } : { autorizar: [o.id] })} />
              {t("mig.autorizar", { id: o.id })}
            </label>
          {/if}
          {#if o.bloqueo}<span class="marca" role="note">{t("mig.bloqueada", { motivo: o.bloqueo })}</span>{/if}
          {#if mig.arboles[o.id]}
            <div role="group" aria-label={t("mig.arbol", { id: o.id })}>
              <ul>{#each mig.arboles[o.id]?.ramas ?? [] as r (r.operacion)}{@render rama(r)}{/each}</ul>
            </div>
          {/if}
        </li>
      {/each}
    </ul>

    <h3>{t("mig.seccion.estrategia")}</h3>
    <p>{t("mig.estrategia.recomendada", { estrategia: mig.recomendacion.estrategia, motivo: mig.recomendacion.motivo })}</p>
    {#each mig.avisos as a (a.codigo)}<p role="note">{t("mig.aviso", { codigo: a.codigo })}</p>{/each}

    <h3>{t("mig.seccion.simulacion")}</h3>
    {#if mig.simulacion}
      <p role="status">{mig.simulacion.vigente ? t("mig.simulacion.vigente") : t("mig.simulacion.obsoleta")}</p>
      {#if !mig.simulacion.vigente}
        <Button variant="secondary" onclick={() => envolver(async () => { if (mig) mig = await puertos.migraciones.descartarSimulacion(proyectoId, mig.id); })}>{t("mig.simulacion.descartar")}</Button>
      {/if}
    {/if}
    <div class="acciones">
      <Button variant="secondary" onclick={simular}>{t("mig.simular")}</Button>
      {#if tarea}<Button variant="secondary" onclick={() => envolver(async () => { if (tarea) await puertos.migraciones.cancelarSimulacion(tarea); })}>{t("mig.cancelar")}</Button>{/if}
    </div>

    <h3>{t("mig.seccion.generacion")}</h3>
    <div class="acciones">
      <Button onclick={generar} disabled={!mig.generarHabilitado} aria-describedby="motivo-generar">{t("mig.generar")}</Button>
    </div>
    {#if !mig.generarHabilitado}<p id="motivo-generar" role="note">{t("mig.generar.motivo", { motivo: mig.motivoGenerar ?? "" })}</p>{/if}
    {#if resultado}
      {#if resultado.nadaGenerable}
        <p role="status">{t("mig.nadaGenerable")}</p>
        <p>{t("mig.anterioresIntactos")}</p>
      {:else}
        <p role="status">{t("mig.generado", { n: String(resultado.archivos.length) })}</p>
      {/if}
      <ul aria-label={t("mig.archivos")}>{#each resultado.archivos as a (a.nombre)}<li>{a.nombre} · {a.tipo}</li>{/each}</ul>
    {/if}
  {/if}
  {#if error}<p role="alert">{t("mig.error", { codigo: error })}</p>{/if}
</section>

<style>
  .preparacion { display: grid; gap: var(--space-2); padding: var(--space-3); font-size: var(--text-body-size); }
  ul, ol { margin: 0; padding-inline-start: var(--space-4); display: grid; gap: var(--space-1); }
  .operaciones { list-style: none; padding: 0; }
  .marca { border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: 0 var(--space-1); margin-left: var(--space-2); font-size: var(--text-body-sm-size); }
  .acciones { display: flex; gap: var(--space-2); }
  .destructiva { margin-left: var(--space-2); }
  @media (prefers-reduced-motion: reduce) { * { transition: none; animation: none; } }
</style>
