<script lang="ts">
  // Ayuda › Diagnóstico (016 T015): visor de registros (UI-SCR-023) y paquete
  // de diagnóstico con vista previa (UI-SCR-024). No existe acción de envío.
  import { Button, Checkbox, Dialog, Input } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { NIVELES_REGISTRO, type NivelRegistro, type Paquete, type Registros } from "../../shared/contratos-distribucion";
  import type { PuertosDistribucion } from "../../shared/puertos-distribucion";
  import { FalloDominio } from "../../shared/puertos";

  interface Props {
    open: boolean;
    puertos: PuertosDistribucion["diagnostico"];
  }

  let { open = $bindable(), puertos }: Props = $props();
  const t = usarTraductor().t;
  const TAMANO = 50;

  const niveles = $state<Record<NivelRegistro, boolean>>({ DEBUG: false, INFO: false, WARN: false, ERROR: false });
  let codigo = $state("");
  let pagina = $state(0);
  let datos = $state<Registros | null>(null);
  let paquete = $state<Paquete | null>(null);
  let error = $state<string | null>(null);
  let guardado = $state(false);
  let cargado = false;

  const paginas = $derived(Math.max(1, Math.ceil((datos?.total ?? 0) / TAMANO)));

  async function cargar() {
    error = null;
    try {
      const sel = NIVELES_REGISTRO.filter((n) => niveles[n]);
      datos = await puertos.registros({ niveles: sel, codigo: codigo.trim(), pagina, tamano: TAMANO });
    } catch (e) {
      error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
    }
  }

  $effect(() => {
    if (open && !cargado) {
      cargado = true;
      void cargar();
    }
  });

  function filtrar(e: SubmitEvent) {
    e.preventDefault();
    pagina = 0;
    void cargar();
  }

  function irA(p: number) {
    pagina = p;
    void cargar();
  }

  async function crearPaquete() {
    error = null;
    guardado = false;
    try {
      paquete = await puertos.vistaPrevia();
    } catch (e) {
      error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
    }
  }

  async function guardar() {
    error = null;
    try {
      guardado = await puertos.guardarPaquete();
    } catch (e) {
      error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
    }
  }
</script>

<Dialog bind:open title={t("diag.titulo")} closeLabel={t("acerca.cerrar")} size="lg">
  <h3 class="seccion">{t("diag.registros")}</h3>
  <form role="search" class="filtros" onsubmit={filtrar}>
    <fieldset class="niveles">
      <legend>{t("diag.niveles")}</legend>
      {#each NIVELES_REGISTRO as n (n)}
        <Checkbox label={n} bind:checked={niveles[n]} size="sm" />
      {/each}
    </fieldset>
    <label class="codigo">
      <span>{t("diag.codigo")}</span>
      <Input bind:value={codigo} size="sm" maxlength={32} />
    </label>
    <Button type="submit" variant="secondary" size="sm">{t("diag.filtrar")}</Button>
  </form>

  {#if error}
    <p class="aviso" role="alert">{t("diag.error", { codigo: error })}</p>
  {/if}

  {#if datos && datos.entradas.length === 0}
    <p class="tenue" role="status">{t("diag.vacio")}</p>
  {:else if datos}
    <div class="tabla">
      <table>
        <thead>
          <tr>
            <th scope="col">{t("diag.col.instante")}</th>
            <th scope="col">{t("diag.col.nivel")}</th>
            <th scope="col">{t("diag.col.codigo")}</th>
            <th scope="col">{t("diag.col.campos")}</th>
          </tr>
        </thead>
        <tbody>
          {#each datos.entradas as e, i (i)}
            <tr>
              <td>{e.instante}</td>
              <td>{e.nivel}</td>
              <td><code>{e.codigo}</code></td>
              <td>{Object.entries(e.campos).map(([k, v]) => `${k}=${v}`).join(" · ")}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <div class="paginacion">
      <Button variant="ghost" size="sm" disabled={pagina === 0} onclick={() => irA(pagina - 1)}>{t("diag.anterior")}</Button>
      <span class="tenue" role="status">{t("diag.pagina", { pagina: pagina + 1, paginas, total: datos.total })}</span>
      <Button variant="ghost" size="sm" disabled={pagina + 1 >= paginas} onclick={() => irA(pagina + 1)}>{t("diag.siguiente")}</Button>
    </div>
  {/if}

  <div class="acciones">
    <Button variant="secondary" onclick={crearPaquete}>{t("diag.crearPaquete")}</Button>
  </div>

  {#if paquete}
    <section class="paquete" aria-label={t("diag.paquete")}>
      <h3 class="seccion">{t("diag.paquete")}</h3>
      <p class="tenue">{t("diag.paqueteAyuda")}</p>
      {#each paquete.archivos as a (a.nombre)}
        <details open={a.nombre === "resumen.json"}>
          <summary>{a.nombre}</summary>
          <pre class="texto">{a.contenido}</pre>
        </details>
      {/each}
      <div class="acciones">
        {#if guardado}<span class="tenue" role="status">{t("diag.guardado")}</span>{/if}
        <Button onclick={guardar}>{t("diag.guardarEn")}</Button>
      </div>
    </section>
  {/if}
</Dialog>

<style>
  .seccion {
    margin: var(--space-2) 0;
    font-size: var(--text-body-size);
  }
  .filtros {
    display: flex;
    flex-wrap: wrap;
    align-items: end;
    gap: var(--space-3);
  }
  .niveles {
    display: flex;
    gap: var(--space-2);
    border: 0;
    margin: 0;
    padding: 0;
  }
  .niveles legend,
  .codigo span {
    font-size: var(--text-body-sm-size);
    color: var(--text-secondary);
  }
  .codigo {
    display: grid;
    gap: var(--space-1);
  }
  .tabla {
    max-height: 40vh;
    overflow: auto;
    margin-top: var(--space-3);
  }
  table {
    width: 100%;
    border-collapse: collapse;
    font-size: var(--text-body-sm-size);
  }
  th,
  td {
    text-align: left;
    padding: var(--space-1) var(--space-2);
    border-bottom: 1px solid var(--border-subtle);
    vertical-align: top;
  }
  .paginacion,
  .acciones {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-3);
  }
  .tenue,
  .aviso {
    margin: var(--space-2) 0 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .texto {
    margin: 0;
    max-height: 30vh;
    overflow: auto;
    white-space: pre-wrap;
    font-family: var(--font-mono, monospace);
    font-size: var(--text-body-sm-size);
  }
</style>
