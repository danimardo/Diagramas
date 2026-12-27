<script lang="ts">
  // Preparación de una migración (015 T015, UI-SCR-030, RF-062 a RF-064 y
  // RF-127). Cinco secciones con estado: destino, operaciones, estrategia,
  // simulación y generación. Las destructivas aparecen excluidas; incluir
  // una exige marcarla. «Generar» queda deshabilitado con su motivo hasta que
  // hay una simulación vigente. La aplicación no ejecuta SQL: solo escribe
  // archivos para revisar.
  import Explica from "../ayuda/Explica.svelte";
  import { onMount, untrack } from "svelte";
  import { Button } from "../../design-system";
  import type { ConjuntoGenerado, Migracion, OperacionMig, RamaMig } from "../../shared/contratos-migraciones";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import type { PuertosMigraciones } from "../../shared/puertos-migraciones";
  import { legible, nombreOperacion, textoBloqueo } from "./codigos";

  interface Props {
    puertos: PuertosMigraciones;
    proyectoId: string;
    comparacionId: string;
    ruta?: string;
    /** Cambia con cada revisión de los modelos del proyecto. */
    revisionModelos?: number;
    motorInicial?: string;
    elegirCarpeta?: (() => Promise<string | null>) | undefined;
  }
  let { puertos, proyectoId, comparacionId, ruta = "", motorInicial = "postgres", elegirCarpeta, revisionModelos = 0 }: Props = $props();
  const t = usarTraductor().t;

  let mig = $state<Migracion | null>(null);
  // Versión de partida por motor; la persona la cambia en «Destino».
  const VERSIONES: Record<string, string> = { postgres: "16", mysql: "8.4", mariadb: "11.4", mssql: "2022", sqlite: "3" };
  const NORMAL: Record<string, string> = { postgresql: "postgres", sqlserver: "mssql" };
  const motor = untrack(() => NORMAL[motorInicial] ?? motorInicial);
  const version = VERSIONES[motor] ?? "16";
  let destino = $state(untrack(() => ruta));
  let tarea = $state<string | null>(null);
  let lenta = $state(false);
  const UMBRALES = [3, 5, 10, 15, 30, 60];
  let resultado = $state<ConjuntoGenerado | null>(null);
  let error = $state<string | null>(null);

  const nombre = (id: string) => nombreOperacion(t, mig?.operaciones ?? [], id);
  const estrategia = (x: string) => (["global", "bloques", "ninguna"].includes(x) ? t(`mig.estrategia.${x}` as "mig.estrategia.global") : x);
  const parametros = (x: object) => ((x as { parametros?: Record<string, string> }).parametros ?? {});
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
      if (p.migracionId !== mig?.id) return;
      if (p.estado === "en-curso") {
        tarea = p.tareaId;
        lenta = false;
      } else if (p.tareaId !== tarea) {
        return; // una simulación sustituida por otra más reciente
      } else if (p.estado === "lenta") {
        lenta = true;
      } else {
        tarea = null;
        lenta = false;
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

  // Editar el modelo invalida la simulación: al volver a leerla, el servicio
  // la recalcula si procede (RF-063o). Se espera a que pare la escritura.
  $effect(() => {
    if (revisionModelos === 0) return;
    const espera = setTimeout(() => void envolver(async () => {
      if (mig) mig = await puertos.migraciones.obtener(proyectoId, mig.id);
    }), 800);
    return () => clearTimeout(espera);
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
  const generar = (escribir: boolean) =>
    envolver(async () => {
      if (mig) resultado = await puertos.migraciones.generar(proyectoId, mig.id, escribir ? destino.trim() : "");
    });
</script>

{#snippet rama(r: RamaMig)}
  <li>{nombre(r.operacion)} — {t("mig.arbol.requisito", { requisito: nombre(r.requisito) })}
    {#if r.ramas.length > 0}<ul>{#each r.ramas as h (h.operacion)}{@render rama(h)}{/each}</ul>{/if}
  </li>
{/snippet}

<section class="preparacion" aria-label={t("mig.titulo")}>
  <h2>{t("mig.titulo")}</h2>
  {#if mig}
    <ol class="secciones" aria-label={t("mig.secciones")}>
      {#each mig.secciones as s (s.id)}
        <li data-seccion={s.id}>{t(`mig.seccion.${s.id}` as "mig.seccion.destino")}: <strong>{t(`mig.estado.${s.estado}` as "mig.estado.completa")}</strong>{s.motivo ? ` (${legible(t, "motivo", s.motivo)})` : ""}</li>
      {/each}
    </ol>
    {#if mig.instantaneaAnterior}<p role="note">{t("mig.instantaneaAnterior")}</p>{/if}

    <div class="con-ayuda"><h3>{t("mig.seccion.destino")}</h3><Explica de="destino" /></div>
    <label>{t("mig.motor")}
      <select value={mig.motor} onchange={(e) => configurar({ motor: e.currentTarget.value, version: VERSIONES[e.currentTarget.value] ?? "1" })}>
        {#each ["postgres", "mysql", "mariadb", "mssql", "sqlite"] as m (m)}<option value={m}>{legible(t, "motor", m)}</option>{/each}
      </select>
    </label>

    <label>{t("mig.version")}
      <input value={mig.version} maxlength="64" onchange={(e) => configurar({ version: e.currentTarget.value })} />
    </label>

    <h3>{t("mig.seccion.operaciones")}</h3>
    <ul class="operaciones" aria-label={t("mig.seccion.operaciones")}>
      {#each mig.operaciones as o (o.id)}
        <li data-op={o.id}>
          <label>
            <input type="checkbox" aria-label={t("mig.incluir", { id: o.id })} checked={o.estado === "incluida"} disabled={o.estado === "revision-manual"} onchange={() => alternar(o)} />
            <strong>{legible(t, "op", o.tipo)}</strong> {o.objeto}
          </label>
          <span class="marca">{t("mig.riesgo")}: {t(`mig.riesgo.${o.riesgo}` as "mig.riesgo.alto")}</span>
          <span class="marca">{t(`mig.estadoOp.${o.estado}` as "mig.estadoOp.incluida")}</span>
          {#if o.destructiva}
            <label class="destructiva">
              <input type="checkbox" aria-label={t("mig.autorizar", { id: o.id })} checked={o.autorizada} onchange={() => configurar(o.autorizada ? { revocar: [o.id] } : { autorizar: [o.id] })} />
              {t("mig.autorizar", { id: o.id })}
            </label>
          {/if}
          {#if o.bloqueo}<span class="marca" role="note">{t("mig.bloqueada", { motivo: textoBloqueo(t, o.bloqueo) })}</span>{/if}
          {#if mig.arboles[o.id]}
            <div role="group" aria-label={t("mig.arbol", { id: o.id })}>
              <ul>{#each mig.arboles[o.id]?.ramas ?? [] as r (r.operacion)}{@render rama(r)}{/each}</ul>
            </div>
          {/if}
        </li>
      {/each}
    </ul>

    <div class="con-ayuda"><h3>{t("mig.seccion.estrategia")}</h3><Explica de="estrategia" /></div>
    <p>{t("mig.estrategia.recomendada", { estrategia: estrategia(mig.recomendacion.estrategia), motivo: legible(t, "motivo", mig.recomendacion.motivo) })}</p>
    <label>{t("mig.estrategia")}
      <select value={mig.estrategia} onchange={(e) => configurar({ estrategia: e.currentTarget.value })}>
        {#each ["global", "bloques", "ninguna"] as const as x (x)}<option value={x}>{t(`mig.estrategia.${x}`)}</option>{/each}
      </select>
    </label>
    <label>{t("mig.modalidad")}
      <select value={mig.modalidad} onchange={(e) => configurar({ modalidad: e.currentTarget.value })}>
        {#each ["unico", "varios"] as const as x (x)}<option value={x}>{t(`mig.modalidad.${x}`)}</option>{/each}
      </select>
    </label>
    {#each mig.avisos as a (a.codigo)}<p role="note">{t("mig.aviso", { codigo: legible(t, "motivo", a.codigo) })}</p>{/each}

    <div class="con-ayuda"><h3>{t("mig.seccion.simulacion")}</h3><Explica de="simulacion" /></div>
    {#if mig.simulacion}
      <p role="status">{mig.simulacion.vigente ? t("mig.simulacion.vigente") : t("mig.simulacion.obsoleta")}</p>
      <p>{t("mig.simulacion.resumen", { correctas: String(mig.simulacion.correctas.length), errores: String(mig.simulacion.errores.length), bloqueadas: String(mig.simulacion.bloqueadas.length) })}</p>
      {#if mig.simulacion.errores.length + mig.simulacion.bloqueadas.length > 0}
        <ul aria-label={t("mig.simulacion.problemas")}>
          {#each mig.simulacion.errores as x, i (i)}<li>{nombre(x.operacion)}: {legible(t, "sim", x.codigo, parametros(x))}</li>{/each}
          {#each mig.simulacion.bloqueadas as x, i (i)}<li>{nombre(x.operacion)}: {t("mig.bloqueada", { motivo: t("mig.cod.bloqueo.depende", { operacion: nombre(x.causa) }) })}</li>{/each}
        </ul>
      {/if}
      {#if !mig.simulacion.vigente}
        <Button variant="secondary" onclick={() => envolver(async () => { if (mig) mig = await puertos.migraciones.descartarSimulacion(proyectoId, mig.id); })}>{t("mig.simulacion.descartar")}</Button>
      {/if}
    {/if}
    <div class="ajustes">
      <label>{t("mig.recalculo")}
        <select value={mig.modoRecalculo} onchange={(e) => configurar({ recalculoManual: e.currentTarget.value === "manual" })}>
          <option value="automatico">{t("mig.recalculo.automatico")}</option>
          <option value="manual">{t("mig.recalculo.manual")}</option>
        </select>
      </label>
      <span class="origen" data-origen={mig.origenModo}>{t(`mig.recalculo.origen.${mig.origenModo}`)}</span>
      {#if mig.origenModo === "proyecto"}
        <Button variant="secondary" onclick={() => configurar({ restablecerModo: true })}>{t("mig.recalculo.restablecer")}</Button>
      {/if}
      <label>{t("mig.recalculo.umbral")}
        <select value={mig.umbralSegundos} onchange={(e) => configurar({ umbralSegundos: Number(e.currentTarget.value) })}>
          {#each UMBRALES as u (u)}<option value={u}>{t("mig.recalculo.segundos", { n: String(u) })}</option>{/each}
        </select>
      </label>
      <span class="origen" data-origen={mig.origenUmbral}>{t(`mig.recalculo.origen.${mig.origenUmbral}`)}</span>
      {#if mig.origenUmbral === "proyecto"}
        <Button variant="secondary" onclick={() => configurar({ restablecerUmbral: true })}>{t("mig.recalculo.restablecer")}</Button>
      {/if}
    </div>
    {#if mig.modoRecalculo === "manual" && mig.factorRecalculo}<p>{t(`mig.recalculo.factor.${mig.factorRecalculo}`)}</p>{/if}
    {#if tarea}<p role="status">{t("mig.simulando")}</p>{/if}
    {#if (tarea && lenta) || mig.ofertaManual}
      <div role="group" aria-label={t("mig.lenta.titulo")} class="lenta">
        <p role="alert">{t(tarea && lenta ? "mig.lenta" : "mig.oferta", { n: String(mig.umbralSegundos) })}</p>
        <Button variant="secondary" onclick={() => configurar({ recalculoManual: true }).then(() => (lenta = false))}>{t("mig.lenta.manual")}</Button>
        <Button variant="secondary" onclick={() => configurar({ recalculoManual: false }).then(() => (lenta = false))}>{t("mig.lenta.automatico")}</Button>
      </div>
    {/if}
    <div class="acciones">
      <Button variant="secondary" onclick={simular}>{t(mig.simulacion ? "mig.recalcular" : "mig.simular")}</Button>
      {#if tarea}<Button variant="secondary" onclick={() => envolver(async () => { if (tarea) await puertos.migraciones.cancelarSimulacion(tarea); })}>{t("mig.cancelar")}</Button>{/if}
    </div>

    <div class="con-ayuda"><h3>{t("mig.seccion.generacion")}</h3><Explica de="sql" /></div>
    <label>{t("mig.carpeta")}
      <input class="ruta" bind:value={destino} />
    </label>
    <div class="acciones">
      {#if elegirCarpeta}<Button variant="secondary" onclick={async () => (destino = (await elegirCarpeta()) ?? destino)}>{t("mig.examinar")}</Button>{/if}
      <Button variant="secondary" onclick={() => generar(false)} disabled={!mig.generarHabilitado}>{t("mig.previsualizar")}</Button>
      <Button onclick={() => generar(true)} disabled={!mig.generarHabilitado || !destino.trim()} aria-describedby="motivo-generar">{t("mig.generar")}</Button>
    </div>
    {#if !mig.generarHabilitado}<p id="motivo-generar" role="note">{t("mig.generar.motivo", { motivo: legible(t, "motivo", mig.motivoGenerar ?? "") })}</p>{/if}
    {#if resultado}
      {#if resultado.nadaGenerable}
        <p role="status">{t("mig.nadaGenerable")}</p>
        <p>{t("mig.anterioresIntactos")}</p>
      {:else}
        <p role="status">{resultado.escrito ? t("mig.escrito", { n: String(resultado.archivos.length), ruta: resultado.ruta ?? "" }) : t("mig.generado", { n: String(resultado.archivos.length) })}</p>
      {/if}
      <ul aria-label={t("mig.archivos")}>{#each resultado.archivos as a (a.nombre)}<li><details><summary>{a.nombre} · {legible(t, "archivo", a.tipo)}</summary><pre>{a.contenido}</pre></details></li>{/each}</ul>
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
  .ajustes { display: flex; gap: var(--space-4); flex-wrap: wrap; }
  .origen { color: var(--text-secondary); font-size: var(--text-body-sm-size); }
  .lenta { display: flex; gap: var(--space-2); align-items: center; flex-wrap: wrap; }
  .ruta { width: 100%; box-sizing: border-box; }
  pre { overflow: auto; max-height: 50vh; padding: var(--space-2); background: var(--surface-sunken); font-family: var(--font-mono); font-size: var(--text-body-sm-size); }
  .destructiva { margin-left: var(--space-2); }
  @media (prefers-reduced-motion: reduce) { * { transition: none; animation: none; } }
</style>
