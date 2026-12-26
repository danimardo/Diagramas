<script lang="ts">
  // «Actualizar el modelo» (015 RF-060b): enseña antes y después de cada
  // cambio y lo que queda a mano, y solo escribe al confirmar. Qué se escribe
  // lo decide Go.
  import { tick } from "svelte";
  import { Button } from "../../design-system";
  import type { PropuestaModelo } from "../../shared/contratos-migraciones";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import type { PuertosMigraciones } from "../../shared/puertos-migraciones";

  interface Props {
    puertos: PuertosMigraciones;
    comparacionId: string;
    /** El modelo cambió (o volvió atrás): la comparación ya no le corresponde. */
    onActualizada: () => void;
    onRecomparar: () => void;
  }
  let { puertos, comparacionId, onActualizada, onRecomparar }: Props = $props();
  const t = usarTraductor().t;

  let propuesta = $state<PropuestaModelo | null>(null);
  let operacion = $state<string | null>(null);
  let cambiado = $state(false);
  let aviso = $state("");
  let error = $state<string | null>(null);
  let ocupado = $state(false);
  let titulo = $state<HTMLElement | undefined>();
  let zona = $state<HTMLElement | undefined>();

  const CONOCIDOS = ["CMP-MODELO-CERRADO", "CMP-MODELO-CAMBIADO", "CMP-MODELO-CON-ERRORES", "DOC-SOLO-LECTURA", "DOC-CONFLICTO", "EDI-PROPUESTA-CADUCADA", "HIS-GRUPO-DIVERGENTE", "POL-RESTRINGIDO"];

  async function hacer(f: () => Promise<void>) {
    error = null;
    aviso = "";
    ocupado = true;
    let hecho = false;
    try {
      await f();
      hecho = true;
    } catch (e) {
      error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
    } finally {
      ocupado = false;
    }
    return hecho;
  }
  /** El foco vuelve al primer botón, ya habilitado. */
  const enfocar = async () => {
    await tick();
    zona?.querySelector<HTMLElement>("button")?.focus();
  };
  const proponer = () =>
    hacer(async () => {
      propuesta = await puertos.comparacion.proponerModelo(comparacionId);
      await tick();
      titulo?.focus();
    });
  async function cancelar() {
    const id = propuesta?.propuestaId;
    propuesta = null;
    if (id) await hacer(() => puertos.comparacion.descartarModelo(id));
    await enfocar();
  }
  async function aplicar() {
    const ok = await hacer(async () => {
      if (!propuesta?.propuestaId) return;
      operacion = (await puertos.comparacion.aplicarModelo(propuesta.propuestaId)).operacionId;
      propuesta = null;
      cambiado = true;
      aviso = t("cmpr.modelo.hecho");
      onActualizada();
    });
    if (ok) await enfocar();
  }
  async function deshacer() {
    const ok = await hacer(async () => {
      if (!operacion) return;
      await puertos.comparacion.deshacerModelo(operacion);
      operacion = null;
      aviso = t("cmpr.modelo.deshecho");
    });
    if (ok) await enfocar();
  }
  const rotulo = (c: { objeto: string; aspecto?: string | undefined }) => (c.aspecto ? `${c.objeto} · ${c.aspecto}` : c.objeto);
</script>

<div class="actualizar" bind:this={zona}>
  {#if cambiado}
    <div class="acciones">
      {#if operacion}<Button variant="secondary" disabled={ocupado} onclick={deshacer}>{t("cmpr.modelo.deshacer")}</Button>{/if}
      <Button variant="secondary" disabled={ocupado} onclick={onRecomparar}>{t("cmpr.modelo.recomparar")}</Button>
    </div>
  {:else if !propuesta}
    <div class="acciones">
      <Button variant="secondary" disabled={ocupado} onclick={proponer}>{t("cmpr.modelo.actualizar")}</Button>
    </div>
  {:else}
    <section aria-labelledby="cmpr-modelo">
      <h3 id="cmpr-modelo" tabindex="-1" bind:this={titulo}>{t("cmpr.modelo.cambios")}</h3>
      {#if propuesta.cambios.length === 0}<p>{t("cmpr.modelo.nada")}</p>{/if}
      <ul aria-label={t("cmpr.modelo.cambios")}>
        {#each propuesta.cambios as c (c.id + (c.aspecto ?? ""))}
          <li>
            <strong>{rotulo(c)}</strong>
            <dl>
              <dt>{t("cmpr.modelo.antes")}</dt>
              <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
              <dd><pre tabindex="0">{c.antes || t("cmpr.modelo.sinTexto")}</pre></dd>
              <dt>{t("cmpr.modelo.despues")}</dt>
              <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
              <dd><pre tabindex="0">{c.despues || t("cmpr.modelo.sinTexto")}</pre></dd>
            </dl>
          </li>
        {/each}
      </ul>
      {#if propuesta.manuales.length}
        <h4 id="cmpr-modelo-manual">{t("cmpr.modelo.manual", { n: String(propuesta.manuales.length) })}</h4>
        <ul aria-labelledby="cmpr-modelo-manual">
          {#each propuesta.manuales as c (c.id + c.objeto + c.motivo)}
            <li>{rotulo(c)} — {t(`cmpr.modelo.motivo.${c.motivo}` as "cmpr.modelo.motivo.renombrado")}</li>
          {/each}
        </ul>
      {/if}
      <div class="acciones">
        {#if propuesta.propuestaId}<Button disabled={ocupado} onclick={aplicar}>{t("cmpr.modelo.aplicar")}</Button>{/if}
        <Button variant="secondary" disabled={ocupado} onclick={cancelar}>{t("cmpr.modelo.cancelar")}</Button>
      </div>
    </section>
  {/if}
  <p role="status" aria-label={t("cmpr.modelo.estado")}>{aviso}</p>
  {#if error}<p role="alert">{CONOCIDOS.includes(error) ? t(`cmpr.modelo.error.${error}` as "cmpr.modelo.error.DOC-CONFLICTO") : t("mig.error", { codigo: error })}</p>{/if}
</div>

<style>
  .actualizar { display: grid; gap: var(--space-2); }
  .acciones { display: flex; gap: var(--space-2); flex-wrap: wrap; }
  h3, h4, p { margin: var(--space-1) 0; }
  ul { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--space-2); }
  dl { display: grid; grid-template-columns: max-content minmax(0, 1fr); gap: var(--space-1) var(--space-2); margin: 0; }
  dd { margin: 0; }
  pre { margin: 0; overflow: auto; max-height: 20vh; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: var(--space-1); }
  h3:focus-visible, pre:focus-visible { outline: var(--focus-width) solid var(--focus); outline-offset: var(--focus-offset); }
</style>
