<script lang="ts">
  // UI-DEC-007 · Actividad Buscar: consulta, modo, ámbito, opciones y resultados
  // agrupados por documento con recuento. Entrar busca; con una expresión no
  // válida el motivo se muestra bajo el campo y no se lanza nada (UI-TEST-018).
  import Explica from "../ayuda/Explica.svelte";
  import { Button, Checkbox, Icon, Input, Radio } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { AMBITOS_BUSQUEDA, MODOS_BUSQUEDA, type Coincidencia, type GrupoBusqueda } from "../../shared/contratos-editor";
  import { MAX_COINCIDENCIAS, type Busqueda } from "./estadoBusqueda.svelte";

  interface Props {
    busqueda: Busqueda;
    /** Documento activo: sin él, el ámbito «documento» no se puede usar. */
    documentoId?: string | undefined;
    /** Nombre visible de un documento de un grupo. */
    nombreDe: (g: GrupoBusqueda) => string;
    onIr: (g: GrupoBusqueda, c: Coincidencia) => void;
  }

  let { busqueda, documentoId, nombreDe, onIr }: Props = $props();
  const t = usarTraductor().t;
  let campo: HTMLInputElement | undefined = $state();

  export function enfocar(texto?: string): void {
    if (texto) {
      busqueda.texto = texto;
      busqueda.validar(documentoId);
    }
    campo?.focus();
    campo?.select();
  }

  const sinDocumento = $derived(busqueda.ambito === "documento" && !documentoId);
  const mensajeValidacion = $derived(busqueda.validacion ? t(`error.${busqueda.validacion}` as ClaveTexto) : "");
  const recuento = $derived(
    busqueda.grupos.length === 1 && busqueda.total === 1 ? t("buscar.recuentoUna") : t("buscar.recuento", { n: busqueda.truncado ? busqueda.encontrados : busqueda.total, m: busqueda.grupos.length }),
  );

  // Intro lanza la búsqueda sin depender del envío implícito del formulario, que
  // el navegador omitió a veces en las medidas de RNF-071 (causa desconocida).
  // Al anular la acción por omisión no hay un segundo envío.
  function alIntro(e: KeyboardEvent) {
    if (e.key === "Enter" && !e.isComposing) enviar(e);
  }

  function enviar(e: Event) {
    e.preventDefault();
    void busqueda.buscar(documentoId);
  }
</script>

<section class="buscar" aria-label={t("buscar.region")} data-buscar>
  <form onsubmit={enviar} class="buscar__form">
    <Input
      bind:ref={campo}
      type="search"
      aria-label={t("buscar.consulta")}
      placeholder={t("buscar.consulta")}
      bind:value={busqueda.texto}
      state={busqueda.validacion ? "error" : "default"}
      aria-invalid={busqueda.validacion ? "true" : "false"}
      aria-describedby={busqueda.validacion ? "buscar-validacion" : undefined}
      oninput={() => busqueda.validar(documentoId)}
      onkeydown={alIntro}
    />
    {#if busqueda.validacion}
      <p id="buscar-validacion" class="buscar__validacion" role="alert">{mensajeValidacion}</p>
    {/if}

    <fieldset class="buscar__grupo">
      <legend>{t("buscar.modo")}</legend>
      {#each MODOS_BUSQUEDA as m (m)}
        <Radio name="buscar-modo" value={m} label={t(`buscar.modo.${m}` as ClaveTexto)} checked={busqueda.modo === m} onchange={() => (busqueda.modo = m)} />
      {/each}
    </fieldset>

    <fieldset class="buscar__grupo">
      <legend>{t("buscar.ambito")}</legend>
      {#each AMBITOS_BUSQUEDA as a (a)}
        <Radio
          name="buscar-ambito"
          value={a}
          label={t(`buscar.ambito.${a}` as ClaveTexto)}
          checked={busqueda.ambito === a}
          onchange={() => {
            busqueda.ambito = a;
            busqueda.validar(documentoId);
          }}
        />
      {/each}
    </fieldset>

    <div class="buscar__opciones">
      <Checkbox bind:checked={busqueda.exacta} label={t("buscar.exacta")} />
      <Checkbox bind:checked={busqueda.mayusculas} label={t("buscar.mayusculas")} />
      <Checkbox bind:checked={busqueda.regex} label={t("buscar.regex")} onchange={() => busqueda.validar(documentoId)} />
      <Checkbox bind:checked={busqueda.soloTablas} label={`${t("buscar.tipo")}: ${t("buscar.tipo.tabla")}`} />
    </div>

    {#if sinDocumento}
      <p class="buscar__nota">{t("buscar.sinDocumento")}</p>
    {/if}

    <div class="buscar__acciones">
      <Button type="submit" variant="primary" disabled={busqueda.texto === "" || Boolean(busqueda.validacion) || sinDocumento}>{t("buscar.buscar")}</Button>
      <Explica de="busqueda" />
      {#if busqueda.estado === "buscando"}
        <Button variant="secondary" onclick={() => void busqueda.cancelar()}>{t("buscar.cancelar")}</Button>
      {/if}
    </div>
  </form>

  <div class="buscar__estado" role="status" aria-live="polite">
    {#if busqueda.estado === "buscando"}
      <p>{t("buscar.buscando", { n: busqueda.encontrados })}</p>
    {:else if busqueda.estado === "cancelada"}
      <p>{t("buscar.cancelada")}</p>
    {:else if busqueda.estado === "fallida"}
      <p class="buscar__fallo">{t("buscar.fallo", { codigo: busqueda.fallo ?? "APP-ERROR" })}</p>
    {:else if busqueda.estado === "completa" || busqueda.estado === "parcial"}
      {#if busqueda.total === 0}
        <p>{t("buscar.sinResultados")}</p>
      {:else}
        <p>{recuento}</p>
      {/if}
      {#if busqueda.estado === "parcial"}<p class="buscar__aviso">{t("buscar.parcial")}</p>{/if}
      {#if busqueda.truncado}<p class="buscar__aviso">{t("buscar.truncado", { n: MAX_COINCIDENCIAS })}</p>{/if}
    {:else if busqueda.texto === ""}
      <p class="buscar__nota">{t("buscar.vacia")}</p>
    {/if}
  </div>

  {#if busqueda.grupos.length > 0}
    <ul class="buscar__resultados" aria-label={t("buscar.region")}>
      {#each busqueda.grupos as g (g.documentoId)}
        <li class="buscar__documento">
          <p class="buscar__titulo"><Icon name="file" />{t("buscar.grupo", { documento: nombreDe(g), n: g.coincidencias.length })}</p>
          <ul class="buscar__coincidencias">
            {#each g.coincidencias as c (c.rango.desde)}
              <li>
                <button type="button" class="buscar__coincidencia" aria-label={t("buscar.abrir", { documento: nombreDe(g), contexto: c.contexto })} onclick={() => onIr(g, c)}>
                  {c.contexto}
                </button>
              </li>
            {/each}
          </ul>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .buscar {
    display: grid;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-4);
  }
  .buscar__form,
  .buscar__grupo,
  .buscar__opciones {
    display: grid;
    gap: var(--space-2);
  }
  .buscar__grupo {
    margin: 0;
    padding: 0;
    border: 0;
  }
  .buscar__grupo legend {
    margin-bottom: var(--space-1);
    color: var(--text-secondary);
    font-size: var(--text-caption-size);
  }
  .buscar__acciones {
    display: flex;
    gap: var(--space-2);
  }
  .buscar__validacion,
  .buscar__fallo {
    margin: 0;
    color: var(--text-danger);
    font-size: var(--text-caption-size);
  }
  .buscar__nota,
  .buscar__aviso,
  .buscar__estado p {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .buscar__resultados,
  .buscar__coincidencias {
    display: grid;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .buscar__titulo {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    margin: var(--space-2) 0 var(--space-1);
    font-weight: 600;
  }
  .buscar__coincidencia {
    display: block;
    width: 100%;
    padding: var(--space-1) var(--space-2);
    overflow: hidden;
    background: transparent;
    color: var(--text-primary);
    border: 0;
    border-radius: var(--radius-sm);
    font: inherit;
    font-family: var(--font-mono);
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
  }
  .buscar__coincidencia:hover {
    background: var(--surface-accent-subtle);
  }
  .buscar__coincidencia:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: calc(var(--focus-width) * -1);
  }
</style>
