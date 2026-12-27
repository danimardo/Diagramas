<script lang="ts">
  // 013 T036 (RF-CONEX-02a, UI-DEC-026) · Categorías de entorno: crear,
  // personalizar y borrar las que no estén en uso. La clase solo se elige al
  // crear (RF-124); Go decide si una categoría se puede borrar.
  import Explica from "../ayuda/Explica.svelte";
  import { Button, Checkbox, Dialog, FormField, Input, Select } from "../../design-system";
  import type { Categoria } from "../../shared/contratos-conexiones";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { PuertosConexiones } from "../../shared/puertos-conexiones";
  import { codigoDe, colorSeguro, type EstadoConexiones } from "./estado.svelte";
  import Insignia from "./Insignia.svelte";
  import { textoDeError } from "./textos";

  interface Props {
    open: boolean;
    estado: EstadoConexiones;
    puertos: PuertosConexiones;
  }
  let { open = $bindable(), estado, puertos }: Props = $props();
  const t = usarTraductor().t;

  const ICONOS = ["", "codigo", "matraz", "reloj", "alerta"];

  /** Borrador: color e icono siempre texto, aunque la categoría no los tenga. */
  type Borrador = Categoria & { color: string; icono: string };
  let edicion = $state<Borrador | null>(null);
  let borrando = $state<Categoria | null>(null);
  let error = $state<string | null>(null);
  let ocupado = $state(false);

  $effect(() => {
    if (open) return;
    edicion = null;
    borrando = null;
    error = null;
  });

  const colorValido = $derived(!edicion?.color || colorSeguro(edicion.color) !== undefined);
  const valida = $derived(Boolean(edicion?.nombre.trim() && edicion.etiqueta.trim() && colorValido));

  function editar(c: Categoria | null) {
    error = null;
    borrando = null;
    edicion = c ? { ...c, color: c.color ?? "", icono: c.icono ?? "", avisoAlConectar: c.avisoAlConectar ?? false } : { nombre: "", etiqueta: "", color: "", icono: "", avisoAlConectar: false, clase: "no-produccion" };
  }

  async function hacer(f: () => Promise<unknown>): Promise<boolean> {
    ocupado = true;
    error = null;
    try {
      await f();
      await estado.cargar(estado.proyectoId);
      return true;
    } catch (e) {
      error = codigoDe(e);
      return false;
    } finally {
      ocupado = false;
    }
  }

  async function guardar() {
    const c = edicion;
    if (!c || !valida) return;
    const x: Categoria = { ...c, nombre: c.nombre.trim(), etiqueta: c.etiqueta.trim() };
    if (await hacer(() => puertos.guardarCategoria(x))) edicion = null;
  }

  async function borrar() {
    const c = borrando;
    borrando = null;
    if (c?.id) await hacer(() => puertos.borrarCategoria(c.id!));
  }
</script>

<Dialog bind:open title={t("cx.cat.titulo")} closeLabel={t("comun.cancelar")} size="md">
  <div class="cat">
    <div class="con-ayuda"><span class="texto">{t("ayuda.entornos.titulo")}</span><Explica de="entornos" /></div>
    {#if error}<p role="alert" class="error">{textoDeError(t, error)}</p>{/if}
    {#if edicion}
      <FormField label={t("cx.cat.nombre")}>
        {#snippet children({ id })}<Input {id} bind:value={edicion!.nombre} maxlength={200} />{/snippet}
      </FormField>
      <FormField label={t("cx.cat.etiqueta")}>
        {#snippet children({ id })}<Input {id} bind:value={edicion!.etiqueta} maxlength={16} />{/snippet}
      </FormField>
      <FormField label={t("cx.cat.color")}>
        {#snippet children({ id })}<Input {id} bind:value={edicion!.color} maxlength={7} />{/snippet}
      </FormField>
      {#if !colorValido}<p class="error">{t("cx.cat.colorNoValido")}</p>{/if}
      <FormField label={t("cx.cat.icono")}>
        {#snippet children({ id })}
          <Select {id} bind:value={edicion!.icono}>
            {#each ICONOS as i (i)}<option value={i}>{t(`cx.cat.icono.${i || "info"}` as ClaveTexto)}</option>{/each}
          </Select>
        {/snippet}
      </FormField>
      {#if edicion.id}
        <p class="texto">{t("cx.cat.clase")}: {t(`cx.cat.clase.${edicion.clase}` as ClaveTexto)}</p>
      {:else}
        <FormField label={t("cx.cat.clase")}>
          {#snippet children({ id })}
            <Select {id} bind:value={edicion!.clase}>
              <option value="no-produccion">{t("cx.cat.clase.no-produccion")}</option>
              <option value="produccion">{t("cx.cat.clase.produccion")}</option>
            </Select>
          {/snippet}
        </FormField>
      {/if}
      {#if edicion.clase === "produccion"}
        <Checkbox bind:checked={() => Boolean(edicion?.avisoAlConectar), (v) => edicion && (edicion.avisoAlConectar = v)} label={t("cx.cat.aviso")} />
      {/if}
      <div><Insignia categoria={edicion} /></div>
      <div class="acciones">
        <Button variant="secondary" onclick={() => (edicion = null)}>{t("comun.cancelar")}</Button>
        <Button variant="primary" disabled={!valida || ocupado} onclick={guardar}>{t("cx.cat.guardar")}</Button>
      </div>
    {:else}
      <ul class="lista" aria-label={t("cx.cat.titulo")}>
        {#each estado.categorias as c (c.id)}
          <li data-categoria={c.id}>
            <Insignia categoria={c} />
            <span class="texto">{t(`cx.cat.clase.${c.clase}` as ClaveTexto)}</span>
            <span class="acciones">
              <Button variant="secondary" size="sm" aria-label={t("cx.cat.editarNombre", { nombre: c.nombre })} onclick={() => editar(c)}>{t("cx.editar")}</Button>
              <Button variant="secondary" size="sm" disabled={ocupado} aria-label={t("cx.cat.borrarNombre", { nombre: c.nombre })} onclick={() => ((borrando = c), (error = null))}>{t("cx.borrar")}</Button>
            </span>
            {#if borrando?.id === c.id}
              <div class="confirmar" role="group" aria-label={t("cx.cat.confirmar", { nombre: c.nombre })}>
                <span>{t("cx.cat.confirmar", { nombre: c.nombre })}</span>
                <Button variant="secondary" size="sm" onclick={() => (borrando = null)}>{t("comun.cancelar")}</Button>
                <Button variant="primary" size="sm" onclick={borrar}>{t("cx.borrar")}</Button>
              </div>
            {/if}
          </li>
        {/each}
      </ul>
      <div class="acciones">
        <Button variant="primary" onclick={() => editar(null)}>{t("cx.cat.nueva")}</Button>
      </div>
    {/if}
  </div>
</Dialog>

<style>
  .cat {
    display: grid;
    gap: var(--space-2);
  }
  .lista {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: var(--space-2);
  }
  li,
  .acciones,
  .confirmar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
  li .acciones {
    margin-left: auto;
  }
  .texto {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .error {
    margin: 0;
    color: var(--text-danger);
  }
</style>
