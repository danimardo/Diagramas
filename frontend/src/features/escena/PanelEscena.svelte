<script module lang="ts">
  /** 017 · Problemas que se dibujan de una vez: miles de elementos del DOM frenan todo el lienzo. */
  export const LOTE_PROBLEMAS = 100;
</script>

<script lang="ts">
  // 003 · Actividad y Problemas de la escena (UI-REG-009): línea «Cancelado»
  // sin modal (UI-EST-009) y errores del motor como diagnóstico con código
  // estable (UI-EST-003, RF-101). Un fallo de adaptador se muestra igual.
  import Explica from "../ayuda/Explica.svelte";
  import { Button, Icon, Tooltip } from "../../design-system";
  import { componerDiagnostico, type Diagnostico } from "../../shared/diagnosticos/diagnosticos";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { aDiagnostico } from "./diagnostico";
  import type { VistaEscena } from "./escena.svelte";

  interface Props {
    vista: VistaEscena;
    documentoId: string;
    /** Lenguaje de la solicitud, para los parámetros del fallo de adaptador. */
    lenguaje?: string | undefined;
    /** 004 · Reglas desactivadas: sus diagnósticos no se listan (RF-050). */
    inactivas?: ReadonlySet<string> | undefined;
    onCancelar: () => void;
    onIrA: (rango: { desde: number; hasta: number }) => void;
  }

  let { vista, documentoId, lenguaje, inactivas, onCancelar, onIrA }: Props = $props();
  const i18n = usarTraductor();
  const t = i18n.t;

  const TEXTO_ACTIVIDAD: Partial<Record<VistaEscena["actividad"], ClaveTexto>> = {
    "en-curso": "escena.act.enCurso",
    terminada: "escena.act.terminada",
    cancelado: "escena.act.cancelado",
    fallida: "escena.act.fallida",
  };

  let visibles = $state(LOTE_PROBLEMAS);
  const todos = $derived.by(() => {
    const lista: Diagnostico[] = vista.diagnosticos.filter((d) => !inactivas?.has(d.codigo)).map(aDiagnostico);
    if (vista.fallo) {
      lista.push({ codigo: vista.fallo, gravedad: "error", clase: "semantica", documentoId, parametros: lenguaje ? { lenguaje } : {} });
    }
    return lista;
  });
  // Solo se componen y dibujan los visibles; el botón añade otro lote.
  const problemas = $derived(todos.slice(0, visibles).map((d) => ({ d, c: componerDiagnostico(i18n, d) })));
  const restantes = $derived(Math.max(0, todos.length - visibles));
  const claveActividad = $derived(TEXTO_ACTIVIDAD[vista.actividad]);
</script>

<div class="escena-panel" role="region" aria-label={t("escena.panel.region")}>
  <section aria-labelledby="escena-actividad">
    <h3 id="escena-actividad" class="escena-panel__titulo">{t("escena.panel.actividad")}</h3>
    <!-- Región viva: el cambio de estado se anuncia sin modal ni foco robado. -->
    <div class="escena-panel__linea" role="status" data-actividad={vista.actividad}>
      {#if claveActividad}
        <span>{t(claveActividad)}</span>
      {/if}
    </div>
    {#if vista.actividad === "en-curso"}
      <Button variant="secondary" size="sm" onclick={onCancelar}>{t("escena.act.cancelar")}</Button>
    {/if}
  </section>
  <section aria-labelledby="escena-problemas">
    <div class="con-ayuda"><h3 id="escena-problemas" class="escena-panel__titulo">{t("escena.panel.problemas")}</h3><Explica de="problemas" /></div>
    {#if todos.length === 0}
      <p class="escena-panel__vacio">{t("escena.problemas.vacio")}</p>
    {:else}
      <ul class="escena-panel__lista" aria-label={t("escena.panel.problemas")}>
        {#each problemas as { d, c }, i (`${d.codigo}-${i}`)}
          <li class="escena-panel__problema" data-codigo={d.codigo} data-gravedad={d.gravedad}>
            <Icon name={d.gravedad === "error" ? "circle-x" : d.gravedad === "advertencia" ? "triangle-alert" : "info"} />
            <span class="escena-panel__gravedad">{c.gravedad}</span>
            <code class="escena-panel__codigo">{c.codigo}</code>
            <span>{c.texto}</span>
            {#if d.rango}
              {@const rango = d.rango}
              <Tooltip nombre={t("escena.problema.ir", { codigo: d.codigo })}>
                {#snippet children(globo)}
                  <button type="button" class="escena-panel__ir" aria-label={t("escena.problema.ir", { codigo: d.codigo })} {...globo} onclick={() => onIrA(rango)}>
                    <Icon name="arrow-right" />
                  </button>
                {/snippet}
              </Tooltip>
            {/if}
          </li>
        {/each}
      </ul>
      {#if restantes > 0}
        <Button variant="secondary" size="sm" onclick={() => (visibles += LOTE_PROBLEMAS)}>{t("escena.problemas.mas", { n: restantes })}</Button>
      {/if}
    {/if}
  </section>
</div>

<style>
  .escena-panel {
    display: grid;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-4);
    overflow: auto;
    height: 100%;
    box-sizing: border-box;
  }
  .escena-panel__titulo {
    margin: 0 0 var(--space-1);
    font-size: var(--text-overline-size);
    font-weight: var(--text-overline-weight);
    text-transform: uppercase;
    color: var(--text-secondary);
  }
  .escena-panel__linea {
    min-height: var(--space-4);
  }
  .escena-panel__vacio {
    margin: 0;
    color: var(--text-secondary);
  }
  .escena-panel__lista {
    margin: 0;
    padding: 0;
    list-style: none;
    display: grid;
    gap: var(--space-1);
  }
  .escena-panel__problema {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
  .escena-panel__codigo {
    font-family: var(--font-mono);
    font-size: var(--text-code-size);
  }
  .escena-panel__gravedad {
    color: var(--text-secondary);
  }
  .escena-panel__ir {
    display: inline-flex;
    padding: var(--space-1);
    border: 0;
    background: transparent;
    color: inherit;
    cursor: pointer;
  }
  .escena-panel__ir:focus-visible {
    outline: var(--focus-width) solid var(--focus);
  }
</style>
