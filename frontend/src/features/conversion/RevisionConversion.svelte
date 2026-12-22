<script lang="ts">
  // 007 · Revisión de conversión (UI-SCR-019, UI-DEC-012): origen y resultado
  // lado a lado y, debajo, los avisos agrupados en perdidas y degradadas con
  // su construcción, su línea de origen y su efecto. El foco inicial está en
  // el primer aviso; las flechas recorren la lista y Entrar lleva la
  // atención a la línea de origen. Cancelar no crea nada ni toca la fuente.
  import { tick } from "svelte";
  import { Button, Icon } from "../../design-system";
  import type { DocumentoDTO } from "../../shared/contratos-espacio";
  import type { AvisoConversionDTO } from "../../shared/contratos-conversion";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { textoErrorConversion, textoEfecto } from "./textos";
  import type { EstadoConversion } from "./conversion.svelte";

  interface Props {
    estado: EstadoConversion;
    /** Se creó el documento convertido. */
    onCreado: (documento: DocumentoDTO) => void;
    onCancelar: () => void;
  }
  let { estado, onCreado, onCancelar }: Props = $props();
  const t = usarTraductor().t;

  const rev = $derived(estado.revision);
  const avisos = $derived(rev?.informe.avisos ?? []);
  const perdidas = $derived(avisos.filter((a) => a.estado === "perdida"));
  const degradadas = $derived(avisos.filter((a) => a.estado === "degradada"));
  const lineasOrigen = $derived(rev ? rev.origen.texto.split("\n") : []);
  const lineasResultado = $derived(rev ? rev.informe.textoResultado.replace(/\n$/, "").split("\n") : []);
  const nombreSintaxis = (s: string) => (s === "mermaid" ? t("conversion.destino.mermaid") : s === "plantuml" ? t("conversion.destino.plantuml") : s === "diagrams" ? t("conversion.destino.diagrams") : s);

  let seleccionado = $state<AvisoConversionDTO | null>(null);
  let raiz = $state<HTMLElement | undefined>();
  let origen = $state<HTMLElement | undefined>();

  // Foco inicial en el primer aviso al abrir la revisión.
  $effect(() => {
    if (!rev) return;
    void tick().then(() => raiz?.querySelector<HTMLElement>("[data-aviso]")?.focus());
  });

  function botones(): HTMLElement[] {
    return [...(raiz?.querySelectorAll<HTMLElement>("[data-aviso]") ?? [])];
  }
  function alTeclear(e: KeyboardEvent, a: AvisoConversionDTO) {
    const lista = botones();
    const i = lista.indexOf(e.currentTarget as HTMLElement);
    if (e.key === "ArrowDown") {
      e.preventDefault();
      lista[Math.min(i + 1, lista.length - 1)]?.focus();
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      lista[Math.max(i - 1, 0)]?.focus();
    } else if (e.key === "Enter") {
      e.preventDefault();
      irAOrigen(a);
    }
  }
  /** Resalta y enfoca la línea de origen del aviso. */
  function irAOrigen(a: AvisoConversionDTO) {
    seleccionado = a;
    void tick().then(() => {
      const li = origen?.querySelector<HTMLElement>(`[data-linea="${a.lineaOrigen}"]`);
      li?.scrollIntoView?.({ block: "nearest" });
      li?.focus();
    });
  }
  async function crear() {
    const r = await estado.crear();
    if (r.tipo === "creado") onCreado(r.documento);
  }
  const etiquetaAviso = (a: AvisoConversionDTO) =>
    t("conversion.aviso", { grupo: a.estado === "perdida" ? t("conversion.perdidas", { n: perdidas.length }) : t("conversion.degradadas", { n: degradadas.length }), construccion: a.construccion, linea: a.lineaOrigen, efecto: textoEfecto(t, a.efecto) });
</script>

{#if rev}
  <div class="rev" bind:this={raiz} data-pantalla="UI-SCR-019" role="region" aria-label={t("conversion.titulo", { origen: rev.origen.nombre, destino: nombreSintaxis(rev.destino) })}>
    <div class="rev__lados">
      <section class="rev__lado" aria-label={t("conversion.textoOrigen")}>
        <h2 class="rev__titulo">{t("conversion.origen", { sintaxis: nombreSintaxis(rev.informe.origen) })}</h2>
        <ol class="rev__texto" bind:this={origen} data-testid="conversion-origen">
          {#each lineasOrigen as linea, i (i)}
            <li value={i + 1} tabindex="-1" data-linea={i + 1} data-resaltada={seleccionado?.lineaOrigen === i + 1} aria-current={seleccionado?.lineaOrigen === i + 1 ? "true" : undefined}>
              <code>{linea}</code>
            </li>
          {/each}
        </ol>
      </section>
      <section class="rev__lado" aria-label={t("conversion.textoResultado")}>
        <h2 class="rev__titulo">{t("conversion.resultado", { sintaxis: nombreSintaxis(rev.destino) })}</h2>
        <ol class="rev__texto" data-testid="conversion-resultado">
          {#each lineasResultado as linea, i (i)}
            <li value={i + 1}><code>{linea}</code></li>
          {/each}
        </ol>
      </section>
    </div>
    <p class="rev__resumen" role="status">{t("conversion.resumen", { n: avisos.length })}</p>
    {#snippet grupo(titulo: string, lista: AvisoConversionDTO[], icono: "circle-x" | "triangle-alert")}
      {#if lista.length > 0}
        <section aria-label={titulo}>
          <h3 class="rev__grupo"><Icon name={icono} /> {titulo}</h3>
          <ul class="rev__avisos" aria-label={t("conversion.listaAvisos")}>
            {#each lista as a, i (`${a.construccion}-${a.lineaOrigen}-${i}`)}
              <li>
                <button type="button" class="rev__aviso" data-aviso data-estado={a.estado} aria-label={etiquetaAviso(a)} onclick={() => irAOrigen(a)} onkeydown={(e) => alTeclear(e, a)}>
                  <span class="rev__construccion">{a.construccion}</span>
                  <span class="rev__linea">{t("conversion.linea", { n: a.lineaOrigen })}</span>
                  <span class="rev__efecto">{textoEfecto(t, a.efecto)}</span>
                </button>
              </li>
            {/each}
          </ul>
        </section>
      {/if}
    {/snippet}
    {@render grupo(t("conversion.perdidas", { n: perdidas.length }), perdidas, "circle-x")}
    {@render grupo(t("conversion.degradadas", { n: degradadas.length }), degradadas, "triangle-alert")}
    {#if estado.error}
      <p class="rev__error" role="alert" data-codigo={estado.error.codigo}>{textoErrorConversion(t, estado.error.codigo)}</p>
    {/if}
    <div class="rev__acciones">
      <Button variant="secondary" onclick={onCancelar}>{t("conversion.cancelar")}</Button>
      <Button variant="primary" disabled={estado.ocupado} onclick={() => void crear()}>{t("conversion.crear")}</Button>
    </div>
  </div>
{/if}

<style>
  .rev {
    display: grid;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-4);
    overflow: auto;
    block-size: 100%;
    box-sizing: border-box;
    align-content: start;
  }
  .rev__lados {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--space-3);
  }
  .rev__titulo,
  .rev__grupo {
    margin: 0 0 var(--space-1);
    font-size: var(--text-overline-size);
    font-weight: var(--text-overline-weight);
    text-transform: uppercase;
    color: var(--text-secondary);
  }
  .rev__texto {
    margin: 0;
    padding: var(--space-2) var(--space-2) var(--space-2) var(--space-6);
    max-block-size: 30vh;
    overflow: auto;
    border: 1px solid var(--border);
    background: var(--surface-sunken);
    font-family: var(--font-mono);
    font-size: var(--text-code-size);
  }
  .rev__texto li[data-resaltada="true"] {
    background: var(--surface-accent-subtle);
    outline: 1px solid var(--indicator-accent);
  }
  .rev__texto li:focus-visible {
    outline: var(--focus-width) solid var(--focus);
  }
  .rev__resumen {
    margin: 0;
    color: var(--text-secondary);
  }
  .rev__avisos {
    margin: 0;
    padding: 0;
    list-style: none;
    display: grid;
    gap: var(--space-1);
  }
  .rev__aviso {
    display: grid;
    grid-template-columns: 1fr auto 2fr;
    gap: var(--space-3);
    inline-size: 100%;
    padding: var(--space-1) var(--space-2);
    border: 0;
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .rev__aviso:hover {
    background: var(--surface-sunken);
  }
  .rev__aviso:focus-visible {
    outline: var(--focus-width) solid var(--focus);
  }
  .rev__linea,
  .rev__efecto {
    color: var(--text-secondary);
  }
  .rev__error {
    margin: 0;
    color: var(--text-danger);
  }
  .rev__acciones {
    display: flex;
    gap: var(--space-2);
    justify-content: flex-end;
  }
</style>
