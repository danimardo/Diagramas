<script lang="ts">
  // 015 T015 · Pestaña «Comparar y migrar»: elige los dos lados, compara
  // (UI-SCR-003), gestiona las correspondencias (UI-SCR-031) y prepara la
  // migración (UI-SCR-030). La aplicación nunca ejecuta el SQL.
  import Explica from "../ayuda/Explica.svelte";
  import { untrack } from "svelte";
  import { Button, Select } from "../../design-system";
  import type { OrigenRef, ResumenGuardada } from "../../shared/contratos-migraciones";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { PuertosMigraciones } from "../../shared/puertos-migraciones";
  import Biblioteca from "../comparacion/Biblioteca.svelte";
  import Comparador from "../comparacion/Comparador.svelte";
  import Preparacion from "./Preparacion.svelte";

  interface Dialogos {
    elegirArchivo: () => Promise<string | null>;
    elegirCarpeta: () => Promise<string | null>;
    elegirDestino: (nombre: string) => Promise<string | null>;
  }
  interface Props {
    puertos: PuertosMigraciones;
    proyectoId: string;
    /** Modelos DBML del proyecto. */
    documentos: { id: string; nombre: string }[];
    documentoInicial?: string | undefined;
    conexiones: { id: string; nombre: string; motor: string }[];
    restringido?: boolean;
    revisionModelos?: number;
    dialogos?: Dialogos | undefined;
    /** Vistas guardadas de un modelo; ausente, no se ofrece compararlas. */
    listarVistas?: ((documentoId: string) => Promise<{ id: string; nombre: string }[]>) | undefined;
    /** Aviso previo a leer una conexión de producción (013, CA-CONEX-05). */
    antesDeConectar?: ((conexionId: string) => Promise<boolean>) | undefined;
  }
  let { puertos, proyectoId, documentos, documentoInicial, conexiones, restringido = false, dialogos, revisionModelos = 0, listarVistas, antesDeConectar }: Props = $props();
  const t = usarTraductor().t;

  const SECCIONES = ["comparacion", "correspondencias", "migracion"] as const;
  let modelo = $state(untrack(() => documentos.find((d) => d.id === documentoInicial)?.id ?? documentos[0]?.id ?? ""));
  let actual = $state("");
  let vuelta = $state(0);
  let lados = $state.raw<{ origen: OrigenRef; destino: OrigenRef; motor: string; base?: OrigenRef; vistas?: { documentoId: string; a: string; b: string }; guardada?: string } | null>(null);
  let conImportacion = $state(false);
  let vistas = $state.raw<{ id: string; nombre: string }[]>([]);
  let vistaA = $state("");
  let vistaB = $state("");
  let comparacionId = $state<string | null>(null);
  let seccion = $state<(typeof SECCIONES)[number]>("comparacion");
  let preparada = $state(0);

  let guardadas = $state.raw<ResumenGuardada[]>([]);
  function cargarGuardadas() {
    void puertos.comparacion.guardadas(proyectoId).then(
      (l) => (guardadas = l),
      () => (guardadas = []),
    );
  }
  $effect(() => {
    if (!restringido) untrack(cargarGuardadas);
  });
  function abrirGuardada(id: string) {
    lados = { origen: { tipo: "documento" }, destino: { tipo: "documento" }, motor: "postgres", guardada: id };
    nueva();
  }

  const motivo = $derived(restringido ? "restringido" : documentos.length === 0 ? "sinModelos" : !modelo || !actual ? "elegir" : actual === `documento:${modelo}` ? "iguales" : null);

  // Las vistas se piden al elegir modelo y al volver a él: pueden guardarse
  // mientras esta pantalla sigue abierta.
  function cargarVistas(documentoId: string) {
    void listarVistas?.(documentoId).then(
      (l) => {
        if (documentoId === modelo) vistas = l;
      },
      () => (vistas = []),
    );
  }
  $effect(() => {
    const id = modelo;
    vistas = [];
    vistaA = vistaB = "";
    if (id) untrack(() => cargarVistas(id));
  });

  function nueva() {
    comparacionId = null;
    preparada = 0;
    seccion = "comparacion";
    vuelta++;
  }
  function compararVistas() {
    lados = { origen: { tipo: "vista" }, destino: { tipo: "vista" }, motor: "postgres", vistas: { documentoId: modelo, a: vistaA, b: vistaB } };
    nueva();
  }

  async function comparar() {
    const corte = actual.indexOf(":");
    const id = actual.slice(corte + 1);
    const esConexion = actual.startsWith("conexion:");
    if (esConexion && antesDeConectar && !(await antesDeConectar(id))) return;
    lados = {
      origen: { tipo: "documento", documentoId: modelo },
      destino: esConexion ? { tipo: "conexion", conexionId: id } : { tipo: "documento", documentoId: id },
      motor: conexiones.find((c) => c.id === id)?.motor ?? "postgres",
      ...(esConexion && conImportacion ? { base: { tipo: "importacion", documentoId: modelo } } : {}),
    };
    nueva();
  }
</script>

<div class="pantalla" data-pantalla="migracion">
  <form class="fila" onsubmit={(e) => { e.preventDefault(); if (!motivo) void comparar(); }}>
    <label>{t("cmpr.modelo")}
      <Select bind:value={modelo}>{#each documentos as d (d.id)}<option value={d.id}>{d.nombre}</option>{/each}</Select>
    </label>
    <label>{t("cmpr.actual")}
      <Select bind:value={actual}>
        <option value="">—</option>
        {#each conexiones as c (c.id)}<option value={`conexion:${c.id}`}>{t("cmpr.actual.conexion", { nombre: c.nombre })}</option>{/each}
        {#each documentos as d (d.id)}<option value={`documento:${d.id}`}>{d.nombre}</option>{/each}
      </Select>
    </label>
    {#if actual.startsWith("conexion:")}
      <label class="casilla"><input type="checkbox" bind:checked={conImportacion} /> {t("cmpr.conImportacion")}</label>
    {/if}
    <Button type="submit" disabled={motivo !== null}>{t("cmpr.comparar")}</Button>
    {#if motivo}<p class="nota">{t(`cmpr.motivo.${motivo}`)}</p>{/if}
  </form>
  {#if listarVistas && documentos.length > 0}
    <form class="fila" aria-label={t("cmpr.vistas.titulo")} onsubmit={(e) => { e.preventDefault(); compararVistas(); }} onfocusin={() => modelo && cargarVistas(modelo)}>
      <label>{t("cmpr.vistas.a")}
        <Select bind:value={vistaA}><option value="">—</option>{#each vistas as v (v.id)}<option value={v.id}>{v.nombre}</option>{/each}</Select>
      </label>
      <label>{t("cmpr.vistas.b")}
        <Select bind:value={vistaB}><option value="">—</option>{#each vistas as v (v.id)}<option value={v.id}>{v.nombre}</option>{/each}</Select>
      </label>
      <Button type="submit" variant="secondary" disabled={restringido || !vistaA || !vistaB || vistaA === vistaB}>{t("cmpr.vistas.comparar")}</Button>
    </form>
  {/if}
  {#if guardadas.length > 0}
    <section aria-labelledby="cmpr-guardadas">
      <h3 id="cmpr-guardadas">{t("cmpr.guardada.lista")}</h3>
      <ul class="fila" aria-labelledby="cmpr-guardadas">
        {#each guardadas as g (g.id)}
          <li><Button variant="secondary" size="sm" disabled={restringido} onclick={() => abrirGuardada(g.id)}>{g.nombre} · {new Date(g.creada).toLocaleDateString()}</Button></li>
        {/each}
      </ul>
    </section>
  {/if}
  <div class="con-ayuda"><p class="nota">{t("cmpr.sinEjecucion")}</p><Explica de="comparacion" /></div>

  {#if lados}
    <nav class="fila" aria-label={t("cmpr.pasos")} hidden={Boolean(lados.vistas || lados.guardada)}>
      {#each SECCIONES as s (s)}
        <Button
          variant="secondary"
          size="sm"
          aria-current={seccion === s ? "page" : undefined}
          disabled={(s === "correspondencias" && (!comparacionId || Boolean(lados.base))) || (s === "migracion" && preparada === 0)}
          onclick={() => (seccion = s)}>{t(`cmpr.seccion.${s}`)}</Button
        >
      {/each}
    </nav>
    {#key vuelta}
      <div hidden={seccion !== "comparacion"}>
        <Comparador
          {puertos}
          {proyectoId}
          origen={lados.origen}
          destino={lados.destino}
          base={lados.base}
          vistas={lados.vistas}
          guardada={lados.guardada}
          onGuardada={cargarGuardadas}
          elegirDestino={dialogos?.elegirDestino}
          visible={seccion === "comparacion"}
          onComparada={(id) => (comparacionId = id)}
          onPreparar={() => {
            preparada++;
            seccion = "migracion";
          }}
        />
      </div>
      {#if comparacionId && seccion === "correspondencias"}
        <Biblioteca {puertos} {proyectoId} {comparacionId} elegirArchivo={dialogos?.elegirArchivo} elegirDestino={dialogos?.elegirDestino} />
      {/if}
      {#if comparacionId && preparada > 0}
        {#key preparada}
          <div hidden={seccion !== "migracion"}>
            <Preparacion {puertos} {proyectoId} {comparacionId} motorInicial={lados.motor} elegirCarpeta={dialogos?.elegirCarpeta} {revisionModelos} />
          </div>
        {/key}
      {/if}
    {/key}
  {/if}
</div>

<style>
  .pantalla { display: grid; gap: var(--space-2); padding: var(--space-3); align-content: start; overflow: auto; height: 100%; box-sizing: border-box; }
  .fila { display: flex; gap: var(--space-2); align-items: end; flex-wrap: wrap; }
  label { display: grid; gap: var(--space-1); }
  .casilla { display: flex; align-items: center; }
  .fila[hidden] { display: none; }
  h3 { margin: 0; }
  ul { list-style: none; margin: 0; padding: 0; }
  .nota { margin: 0; color: var(--text-secondary); }
  .fila :global([aria-current="page"]) { font-weight: 600; border-color: var(--focus); }
</style>
