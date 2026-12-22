<script lang="ts">
  // Biblioteca de correspondencias (015 T015, UI-SCR-031, RF-062e a RF-062g).
  // Un conjunto se aplica en dos pasos: primero se ve su efecto y sus
  // conflictos; nada cambia hasta confirmarlo. Publicar una excepción es
  // siempre una acción aparte (RF-ACL-068).
  import { Button, Checkbox, Input, Select } from "../../design-system";
  import type { AplicacionConjunto, Conjunto, PeticionCorrespondencias, ResultadoCorrespondencias } from "../../shared/contratos-migraciones";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import type { PuertosMigraciones } from "../../shared/puertos-migraciones";

  interface Props {
    puertos: PuertosMigraciones;
    proyectoId: string;
    comparacionId: string;
    /** Diálogos del sistema; sin ellos la ruta se escribe. */
    elegirArchivo?: (() => Promise<string | null>) | undefined;
    elegirDestino?: ((nombre: string) => Promise<string | null>) | undefined;
  }
  let { puertos, proyectoId, comparacionId, elegirArchivo, elegirDestino }: Props = $props();
  const t = usarTraductor().t;

  let conjuntos = $state<Conjunto[]>([]);
  let confirmadas = $state(0);
  let nombre = $state("");
  let ubicacion = $state("proyecto");
  let ruta = $state("");
  let vista = $state<{ id: string; r: AplicacionConjunto } | null>(null);
  let elegidos = $state<string[]>([]);
  let cambios = $state<string[]>([]);
  let excepcion = $state<{ id: string; origen: string; destino: string } | null>(null);
  let eliminar = $state<string | null>(null);
  let aviso = $state("");
  let error = $state<string | null>(null);

  const alternar = (lista: string[], x: string) => (lista.includes(x) ? lista.filter((y) => y !== x) : [...lista, x]);
  const claveCambio = (c: Conjunto, origen: string) => `${c.id}|${origen}`;

  function recibir(r: ResultadoCorrespondencias) {
    conjuntos = r.conjuntos;
    confirmadas = r.propuestas.filter((p) => p.estado === "confirmada").length;
  }
  async function hacer(f: () => Promise<string>) {
    error = null;
    aviso = "";
    try {
      aviso = await f();
    } catch (e) {
      error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
    }
  }
  async function pedir(x: Omit<PeticionCorrespondencias, "proyectoId" | "comparacionId">) {
    const r = await puertos.comparacion.correspondencias({ proyectoId, comparacionId, ...x });
    recibir(r);
    return r;
  }
  $effect(() => {
    void hacer(async () => {
      await pedir({ accion: "listar" });
      return "";
    });
  });

  const guardar = () =>
    hacer(async () => {
      const n = nombre.trim();
      await pedir({ accion: "guardar", nombre: n, ubicacion });
      nombre = "";
      return t("bib.guardado", { nombre: n });
    });
  const verEfecto = (c: Conjunto) =>
    hacer(async () => {
      elegidos = [];
      const r = await pedir({ accion: "aplicar", conjuntoId: c.id, simular: true });
      vista = r.aplicacion ? { id: c.id, r: r.aplicacion } : null;
      return "";
    });
  const aplicar = (c: Conjunto) =>
    hacer(async () => {
      const r = await pedir({ accion: "aplicar", conjuntoId: c.id, origenes: elegidos });
      vista = null;
      return t("bib.aplicado", { n: String(r.aplicacion?.aplicadas.length ?? 0) });
    });
  const incorporar = (c: Conjunto, modo: "copia" | "vinculo") =>
    hacer(async () => {
      await puertos.comparacion.vincular(proyectoId, c.id, modo);
      await pedir({ accion: "listar" });
      return t(modo === "copia" ? "bib.copiado" : "bib.vinculado", { nombre: c.nombre });
    });
  const elegidosDe = (c: Conjunto) => c.cambios.map((x) => x.origen).filter((o) => cambios.includes(claveCambio(c, o)));
  const aceptar = (c: Conjunto) =>
    hacer(async () => {
      await puertos.comparacion.vincular(proyectoId, c.id, "aceptar", elegidosDe(c));
      cambios = [];
      await pedir({ accion: "listar" });
      return t("bib.actualizado", { nombre: c.nombre });
    });
  const excepcionar = () =>
    hacer(async () => {
      if (!excepcion) return "";
      await pedir({ accion: "excepcionar", conjuntoId: excepcion.id, origen: excepcion.origen, destino: excepcion.destino.trim() });
      excepcion = null;
      return t("bib.excepcionGuardada");
    });
  const publicar = (c: Conjunto, origen: string) =>
    hacer(async () => {
      await puertos.comparacion.publicar(proyectoId, c.id, origen);
      await pedir({ accion: "listar" });
      return t("bib.publicada", { origen });
    });
  const borrar = (c: Conjunto) =>
    hacer(async () => {
      eliminar = null;
      await pedir({ accion: "eliminar", conjuntoId: c.id });
      return t("bib.eliminado", { nombre: c.nombre });
    });
  const exportar = (c: Conjunto) =>
    hacer(async () => {
      const r = elegirDestino ? await elegirDestino(`${c.nombre}.json`) : ruta.trim();
      if (!r) return "";
      await puertos.comparacion.exportar(proyectoId, c.id, r);
      return t("bib.exportado", { ruta: r });
    });
  const importar = () =>
    hacer(async () => {
      const r = elegirArchivo ? await elegirArchivo() : ruta.trim();
      if (!r) return "";
      const c = await puertos.comparacion.importar(proyectoId, comparacionId, r, ubicacion);
      await pedir({ accion: "listar" });
      return t("bib.importado", { nombre: c.nombre, n: String(c.correspondencias.filter((x) => x.estado === "pendiente").length) });
    });
</script>

<section class="biblioteca" aria-label={t("bib.titulo")}>
  <h2>{t("bib.titulo")}</h2>
  <div class="fila">
    <label>{t("bib.ubicacion")}
      <Select bind:value={ubicacion}>
        <option value="proyecto">{t("bib.ubicacion.proyecto")}</option>
        <option value="biblioteca">{t("bib.ubicacion.biblioteca")}</option>
      </Select>
    </label>
    <label>{t("bib.nombre")}<Input bind:value={nombre} maxlength={200} /></label>
    <Button variant="secondary" onclick={guardar} disabled={!nombre.trim() || confirmadas === 0}>{t("bib.guardar", { n: String(confirmadas) })}</Button>
    {#if !elegirArchivo}<label>{t("bib.ruta")}<Input bind:value={ruta} /></label>{/if}
    <Button variant="secondary" onclick={importar}>{t("bib.importar")}</Button>
  </div>
  <p role="status" class="meta">{aviso}</p>
  {#if error}<p role="alert">{t("mig.error", { codigo: error })}</p>{/if}

  {#if conjuntos.length === 0}
    <p>{t("bib.vacia")}</p>
  {:else}
    <ul class="conjuntos" aria-label={t("bib.conjuntos")}>
      {#each conjuntos as c (c.id)}
        <li data-conjunto={c.id}>
          <h3>{c.nombre}</h3>
          <p class="meta">
            {t(`bib.ubicacion.${c.ubicacion}`)}{c.ubicacion === "proyecto" ? ` · ${t(`bib.modo.${c.modo}` as ClaveTexto)}` : ""} · {t("bib.version", { n: String(c.version) })}
          </p>
          <ul>
            {#each c.correspondencias as k (k.origen.nombre)}
              {@const x = c.excepciones.find((e) => e.origen.nombre === k.origen.nombre)}
              <li>
                {k.origen.nombre} → {x ? x.destino.nombre : k.destino.nombre}
                {#if k.estado === "pendiente"}<span class="marca">{t("cmpr.pendiente")}</span>{/if}
                {#if x}
                  <span class="marca">{t("bib.excepcion", { destino: k.destino.nombre })}</span>
                  <Button variant="secondary" size="sm" onclick={() => publicar(c, k.origen.nombre)}>{t("bib.publicar")}</Button>
                {/if}
                {#if c.modo === "vinculo" && c.ubicacion === "proyecto"}
                  <Button variant="secondary" size="sm" onclick={() => (excepcion = { id: c.id, origen: k.origen.nombre, destino: x?.destino.nombre ?? k.destino.nombre })}>{t("bib.cambiarAqui")}</Button>
                {/if}
              </li>
            {/each}
          </ul>
          {#if excepcion?.id === c.id}
            <div class="fila">
              <label>{t("bib.nuevoDestino", { origen: excepcion.origen })}<Input bind:value={excepcion.destino} /></label>
              <Button variant="secondary" onclick={excepcionar} disabled={!excepcion.destino.trim()}>{t("bib.guardarExcepcion")}</Button>
              <Button variant="secondary" onclick={() => (excepcion = null)}>{t("comun.cancelar")}</Button>
            </div>
          {/if}
          {#if c.cambios.length > 0}
            <fieldset>
              <legend>{t("bib.cambios")}</legend>
              {#each c.cambios as x (x.origen)}
                <Checkbox
                  checked={cambios.includes(claveCambio(c, x.origen))}
                  onchange={() => (cambios = alternar(cambios, claveCambio(c, x.origen)))}
                  label={`${x.origen}: ${x.actual || "—"} → ${x.nuevo || "—"}${x.conflicto ? `. ${t("bib.conflicto")}` : ""}`}
                />
              {/each}
              <Button variant="secondary" onclick={() => aceptar(c)} disabled={elegidosDe(c).length === 0}>{t("bib.aceptar")}</Button>
            </fieldset>
          {/if}
          {#if vista?.id === c.id}
            <div class="efecto" role="group" aria-label={t("bib.efecto")}>
              <p>{t("bib.efecto.resumen", { n: String(vista.r.aplicadas.length), p: String(vista.r.pendientes.length) })}</p>
              {#if vista.r.pendientes.length > 0}<p>{t("bib.efecto.pendientes", { lista: vista.r.pendientes.join(", ") })}</p>{/if}
              {#each vista.r.conflictos as x (x.origen)}
                <Checkbox checked={elegidos.includes(x.origen)} onchange={() => (elegidos = alternar(elegidos, x.origen))} label={t("bib.efecto.conflicto", { origen: x.origen, actual: x.actual, nuevo: x.nuevo })} />
              {/each}
              <div class="fila">
                <Button onclick={() => aplicar(c)}>{t("bib.aplicarAhora")}</Button>
                <Button variant="secondary" onclick={() => (vista = null)}>{t("comun.cancelar")}</Button>
              </div>
            </div>
          {/if}
          <div class="fila">
            <Button variant="secondary" size="sm" onclick={() => verEfecto(c)}>{t("bib.aplicar")}</Button>
            {#if c.ubicacion === "biblioteca"}
              <Button variant="secondary" size="sm" onclick={() => incorporar(c, "vinculo")}>{t("bib.vincular")}</Button>
              <Button variant="secondary" size="sm" onclick={() => incorporar(c, "copia")}>{t("bib.copiar")}</Button>
            {/if}
            <Button variant="secondary" size="sm" onclick={() => exportar(c)}>{t("bib.exportar")}</Button>
            {#if eliminar === c.id}
              <span role="alert">{t("bib.eliminar.confirmar", { nombre: c.nombre })}</span>
              <Button variant="secondary" size="sm" onclick={() => borrar(c)}>{t("bib.eliminar.si")}</Button>
              <Button variant="secondary" size="sm" onclick={() => (eliminar = null)}>{t("comun.cancelar")}</Button>
            {:else}
              <Button variant="secondary" size="sm" onclick={() => (eliminar = c.id)}>{t("bib.eliminar")}</Button>
            {/if}
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .biblioteca { display: grid; gap: var(--space-2); padding: var(--space-3); font-size: var(--text-body-size); }
  .fila { display: flex; gap: var(--space-2); align-items: end; flex-wrap: wrap; }
  label { display: grid; gap: var(--space-1); }
  ul { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--space-2); }
  .conjuntos > li { display: grid; gap: var(--space-2); padding: var(--space-3); border: 1px solid var(--border-subtle); border-radius: var(--radius-md); }
  h2, h3, p { margin: 0; }
  fieldset, .efecto { display: grid; gap: var(--space-2); justify-items: start; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: var(--space-2); }
  .meta { color: var(--text-secondary); }
  .marca { border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: 0 var(--space-1); font-size: var(--text-body-sm-size); }
</style>
