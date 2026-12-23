<script lang="ts">
  // UI-SCR-029 · Centro de avisos y Reglas y exclusiones (014 T016). La
  // importancia se distingue por forma y texto, no solo por color. «Descartar ▾»
  // ofrece plazo, «mientras no cambie» y «siempre (regla)». Las exclusiones
  // son personales y nunca ocultan la comparación manual (RF-059k, RF-059l).
  import { onMount } from "svelte";
  import { Button } from "../../design-system";
  import type { Aviso, Exclusion, Importancia, ModoDescarte, Recordatorio, Regla } from "../../shared/contratos-ingenieria";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import type { PuertosIngenieria } from "../../shared/puertos-ingenieria";

  interface Props {
    puertos: PuertosIngenieria;
    proyectoId: string;
    /** Abre la comparación del aviso sin aplicar nada. */
    onVerComparacion: (a: Aviso) => void;
  }

  let { puertos, proyectoId, onVerComparacion }: Props = $props();
  const t = usarTraductor().t;

  const GLIFO: Record<Importancia, string> = { alta: "▲", media: "◆", baja: "▽", informativa: "○" };
  const IMPORTANCIAS: Importancia[] = ["alta", "media", "baja", "informativa"];

  let pestana = $state<"avisos" | "historial" | "reglas">("avisos");
  let avisos = $state<Aviso[]>([]);
  let historial = $state<Aviso[]>([]);
  let reglas = $state<Regla[]>([]);
  let exclusiones = $state<Exclusion[]>([]);
  let recordatorios = $state<Recordatorio[]>([]);
  let error = $state<string | null>(null);

  let menu = $state<string | null>(null);
  let descarte = $state<{ id: string; modo: ModoDescarte } | null>(null);
  let hasta = $state("");
  let motivo = $state("");

  let ambito = $state<"proyecto" | "esquema" | "tabla">("proyecto");
  let objetivo = $state("");
  let tipoCambio = $state("");
  let importancia = $state<Importancia>("media");
  let prioridad = $state("0");

  const marca = (e: unknown) => (e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO");

  async function cargar() {
    try {
      [avisos, historial, reglas, exclusiones, recordatorios] = await Promise.all([
        puertos.avisos.listar({ proyectoId }),
        puertos.avisos.listar({ proyectoId, estado: "resuelto" }),
        puertos.avisos.reglas(proyectoId),
        puertos.avisos.exclusiones(proyectoId),
        puertos.avisos.recordatorios(),
      ]);
    } catch (e) {
      error = marca(e);
    }
  }

  onMount(() => {
    void cargar();
    return puertos.avisos.alCambiar(() => void cargar());
  });

  async function accion(f: () => Promise<void>) {
    try {
      error = null;
      await f();
      await cargar();
    } catch (e) {
      error = marca(e);
    }
  }

  function elegirModo(id: string, modo: ModoDescarte) {
    descarte = { id, modo };
    menu = null;
  }

  const confirmarDescarte = () =>
    accion(async () => {
      if (!descarte) return;
      const d = descarte;
      await puertos.avisos.descartar(d.id, d.modo, d.modo === "plazo" && hasta ? new Date(hasta).toISOString() : undefined, motivo.trim() || undefined);
      descarte = null;
      hasta = "";
      motivo = "";
    });

  const guardarRegla = () =>
    accion(() => puertos.avisos.guardarRegla({ proyectoId, ambito, objetivo: ambito === "proyecto" ? undefined : objetivo.trim(), tipoCambio: tipoCambio.trim() || undefined, importancia, prioridad: Number(prioridad) || 0 }));

  // RF-059h: cada cuánto se recuerda un aviso pendiente; 0 lo desactiva.
  function recordar(importancia: Importancia, valor: string) {
    void accion(() => puertos.avisos.configurarRecordatorio({ importancia, horas: valor.trim() ? Number(valor) : 0 }));
  }

  const textoTipo = (tipo: string) => t(`cmp.tipo.${tipo}` as "cmp.tipo.alta");
</script>

<section class="avisos" aria-label={t("av.titulo")}>
  <h2>{t("av.titulo")}</h2>
  <div role="tablist" aria-label={t("av.titulo")} class="pestanas">
    {#each ["avisos", "historial", "reglas"] as const as p (p)}
      <button type="button" role="tab" aria-selected={pestana === p} class:activa={pestana === p} onclick={() => (pestana = p)}>{t(`av.pestana.${p}` as "av.pestana.avisos")}</button>
    {/each}
  </div>

  {#if pestana === "avisos"}
    {#if avisos.length === 0}<p>{t("av.vacio")}</p>{/if}
    <ul class="lista">
      {#each avisos as a (a.id)}
        <li class="aviso">
          <div class="cabecera">
            <span class="insignia importancia-{a.importancia}"><span aria-hidden="true">{GLIFO[a.importancia]}</span>{t(`av.importancia.${a.importancia}` as "av.importancia.alta")}</span>
            <span>{`${textoTipo(a.tipo)} · ${a.objeto}`}</span>
          </div>
          <div class="detalle">
            <span>{t("av.detectado", { n: a.repeticiones + 1 })}</span>
            {#if a.dependientes > 0}<span>{t("av.dependientes", { n: a.dependientes })}</span>{/if}
            {#if a.dependenciasDesconocidas}<span>{t("av.depDesconocidas")}</span>{/if}
            <span>{a.reglas.length > 0 ? t("av.reglasQueAplican", { reglas: a.reglas.join(", ") }) : t("av.predeterminada")}</span>
          </div>
          <div class="acciones">
            <Button variant="secondary" onclick={() => onVerComparacion(a)}>{t("av.verComparacion")}</Button>
            <div class="menu">
              <Button variant="secondary" aria-haspopup="menu" aria-expanded={menu === a.id} onclick={() => (menu = menu === a.id ? null : a.id)}>{t("av.descartar")}</Button>
              {#if menu === a.id}
                <div role="menu" class="opciones">
                  <button type="button" role="menuitem" onclick={() => elegirModo(a.id, "plazo")}>{t("av.descartar.plazo")}</button>
                  <button type="button" role="menuitem" onclick={() => elegirModo(a.id, "identica")}>{t("av.descartar.identica")}</button>
                  <button type="button" role="menuitem" onclick={() => elegirModo(a.id, "permanente")}>{t("av.descartar.permanente")}</button>
                </div>
              {/if}
            </div>
          </div>
          {#if descarte?.id === a.id}
            <div class="descarte">
              {#if descarte.modo === "plazo"}
                <label>{t("av.descartar.hasta")} <input type="datetime-local" bind:value={hasta} /></label>
              {/if}
              <label>{t("av.descartar.motivo")} <input type="text" maxlength="500" bind:value={motivo} /></label>
              <Button onclick={confirmarDescarte}>{t("av.descartar.confirmar")}</Button>
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  {:else if pestana === "historial"}
    {#if historial.length === 0}<p>{t("av.historial.vacio")}</p>{/if}
    <ul class="lista">
      {#each historial as a (a.id)}
        <li class="aviso">{`${textoTipo(a.tipo)} · ${a.objeto}`} — {a.resolucion ? t(`av.resolucion.${a.resolucion}` as "av.resolucion.descartado") : ""}</li>
      {/each}
    </ul>
  {:else}
    <h3>{t("av.reglas.titulo")}</h3>
    <ul class="lista">
      {#each reglas as r (r.id)}
        <li class="aviso">
          <span>{t(`av.regla.ambito.${r.ambito}` as "av.regla.ambito.tabla")}{r.objetivo ? ` ${r.objetivo}` : ""}{r.tipoCambio ? ` · ${r.tipoCambio}` : ""} → {t(`av.importancia.${r.importancia}` as "av.importancia.alta")}</span>
          <Button variant="secondary" onclick={() => accion(() => puertos.avisos.borrarRegla(proyectoId, r.id ?? ""))}>{t("av.regla.borrar", { id: r.id ?? "" })}</Button>
        </li>
      {/each}
    </ul>
    <div class="formulario">
      <label>{t("av.regla.ambito")}
        <select bind:value={ambito}>
          {#each ["proyecto", "esquema", "tabla"] as const as o (o)}<option value={o}>{t(`av.regla.ambito.${o}` as "av.regla.ambito.tabla")}</option>{/each}
        </select>
      </label>
      <label>{t("av.regla.objetivo")} <input type="text" disabled={ambito === "proyecto"} bind:value={objetivo} /></label>
      <label>{t("av.regla.tipo")} <input type="text" bind:value={tipoCambio} /></label>
      <label>{t("av.regla.importancia")}
        <select bind:value={importancia}>
          {#each IMPORTANCIAS as i (i)}<option value={i}>{t(`av.importancia.${i}` as "av.importancia.alta")}</option>{/each}
        </select>
      </label>
      <Button onclick={guardarRegla}>{t("av.regla.guardar")}</Button>
    </div>
    <h3>{t("av.recordatorios.titulo")}</h3>
    <p class="nota">{t("av.recordatorios.nota")}</p>
    <div class="formulario">
      {#each recordatorios as r (r.importancia)}
        <label>{t(`av.importancia.${r.importancia}` as "av.importancia.alta")}
          <input type="number" min="0" max="8760" step="1" value={r.horas} onchange={(e) => recordar(r.importancia, e.currentTarget.value)} />
        </label>
      {/each}
    </div>
    <h3>{t("av.exclusiones.titulo")}</h3>
    <p class="nota">{t("av.exclusiones.nota")}</p>
    {#if exclusiones.length === 0}<p>{t("av.exclusiones.vacio")}</p>{/if}
    <ul class="lista">
      {#each exclusiones as e (e.id)}
        <li class="aviso">
          <span>{e.objeto} · {e.tipoCambio} · {e.modo === "plazo" ? t("av.exclusion.plazo", { hasta: e.hasta ?? "" }) : t(`av.exclusion.${e.modo}` as "av.exclusion.identica")}{e.motivo ? ` · ${e.motivo}` : ""}</span>
          <Button variant="secondary" onclick={() => accion(() => puertos.avisos.borrarExclusion(proyectoId, e.id))}>{t("av.exclusion.borrar", { objeto: e.objeto })}</Button>
        </li>
      {/each}
    </ul>
  {/if}
  {#if error}<p role="alert">{t("av.error", { codigo: error })}</p>{/if}
</section>

<style>
  .avisos {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-3);
    font-size: var(--text-body-size);
  }
  .pestanas {
    display: flex;
    gap: var(--space-1);
  }
  .pestanas button {
    padding: var(--space-1) var(--space-3);
    border: 1px solid var(--border-subtle);
    background: transparent;
    color: inherit;
    border-radius: var(--radius-md) var(--radius-md) 0 0;
  }
  .pestanas .activa {
    font-weight: 600;
    border-bottom-color: transparent;
    background: var(--surface-raised, transparent);
  }
  .lista {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: var(--space-2);
  }
  .aviso {
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-md);
    padding: var(--space-2) var(--space-3);
    display: grid;
    gap: var(--space-1);
  }
  .insignia {
    border: 1px solid currentcolor;
    border-radius: var(--radius-sm);
    padding: 0 var(--space-1);
    margin-right: var(--space-2);
    font-weight: 600;
  }
  .insignia [aria-hidden] {
    margin-right: var(--space-1);
  }
  .detalle {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .acciones,
  .descarte,
  .formulario {
    display: flex;
    flex-wrap: wrap;
    align-items: end;
    gap: var(--space-2);
  }
  .menu {
    position: relative;
  }
  .opciones {
    position: absolute;
    z-index: 2;
    display: grid;
    background: var(--surface-raised, canvas);
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-md);
    min-inline-size: 100%;
  }
  .opciones button {
    text-align: left;
    background: transparent;
    border: 0;
    color: inherit;
    padding: var(--space-1) var(--space-3);
  }
  .nota {
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
</style>
