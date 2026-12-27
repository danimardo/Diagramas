<script lang="ts">
  // 003 · Contenedor del lienzo con los estados de la escena (UI-REG-006).
  // El dibujo es de 005: aquí solo viven el progreso desde 500 ms (UI-EST-001),
  // la etiqueta de vista obsoleta (UI-EST-004, RF-102) y la banda de escena
  // demasiado grande (RF-104). La escena anterior sigue visible e interactiva.
  import type { Snippet } from "svelte";
  import { Alert, Button, Icon } from "../../design-system";
  import type { EscenaDTO } from "../../shared/contratos-escena";
  import { componerDiagnostico } from "../../shared/diagnosticos/diagnosticos";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { aDiagnostico } from "./diagnostico";
  import type { VistaEscena } from "./escena.svelte";

  interface Props {
    vista: VistaEscena;
    /** Lleva al primer error del texto; el editor de 004 lo conectará. */
    onIrAlError: (rango: { desde: number; hasta: number }) => void;
    /** Modo de rendimiento de 017. Sin función, la acción se muestra inactiva. */
    onModoRendimiento?: (() => void) | undefined;
    /** Dibujo de la escena (005). Por defecto, un listado provisional. */
    escena?: Snippet<[EscenaDTO]> | undefined;
  }

  let { vista, onIrAlError, onModoRendimiento, escena }: Props = $props();
  const i18n = usarTraductor();
  const t = i18n.t;

  const tope = $derived(vista.diagnosticos.find((d) => d.codigo === "REN-TOPE-SUPERADO"));
  const textoTope = $derived(tope ? componerDiagnostico(i18n, aDiagnostico(tope)).texto : "");
</script>

<section class="lienzo" class:lienzo--obsoleta={vista.obsoleta} aria-label={t("escena.lienzo")} data-estado-escena={vista.obsoleta ? "UI-EST-004" : undefined}>
  {#if vista.progreso}
    <div class="lienzo__progreso" role="progressbar" aria-label={t("escena.progreso")} data-estado="UI-EST-001"></div>
  {/if}

  <!-- Región viva permanente: solo anuncia al aparecer o desaparecer la etiqueta, no en cada pulsación. -->
  <div class="lienzo__aviso" role="status">
    {#if vista.obsoleta}
      <button
        type="button"
        class="lienzo__obsoleta"
        title={t("escena.obsoletaIr")}
        disabled={!vista.primerError}
        onclick={() => vista.primerError && onIrAlError(vista.primerError)}
      >
        <Icon name="triangle-alert" />
        <span>{t("escena.obsoleta")}</span>
      </button>
    {/if}
  </div>

  {#if vista.demasiadoGrande}
    <div class="lienzo__banda" data-estado="RF-104">
      <Alert tone="warning" title={t("escena.grande.titulo")}>
        <p class="lienzo__texto">{textoTope}</p>
        <p class="lienzo__texto">{t("escena.grande.fuente")}</p>
        <Button variant="secondary" size="sm" disabled={!onModoRendimiento} aria-describedby="escena-rendimiento-nota" onclick={() => onModoRendimiento?.()}>
          {t("escena.grande.rendimiento")}
        </Button>
        {#if !onModoRendimiento}
          <p id="escena-rendimiento-nota" class="lienzo__nota">{t("escena.grande.noDisponible")}</p>
        {/if}
      </Alert>
    </div>
  {/if}

  {#if vista.escena}
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div class="lienzo__escena" class:lienzo__escena--dibujo={escena} role="region" tabindex="0" aria-label={t("escena.contenido", { elementos: vista.escena.elementos.length, relaciones: vista.escena.relaciones.length })}>
      {#if escena}
        {@render escena(vista.escena)}
      {:else if vista.escena.elementos.length === 0}
        <p class="lienzo__texto">{t("escena.sinElementos")}</p>
      {:else}
        <ul class="lienzo__lista">
          {#each vista.escena.elementos as e (e.id)}
            <li>{e.etiqueta ?? e.id}</li>
          {/each}
        </ul>
      {/if}
    </div>
  {/if}
</section>

<style>
  .lienzo {
    position: relative;
    display: flex;
    flex-direction: column;
    min-height: 0;
    height: 100%;
    background: var(--surface-raised);
  }
  .lienzo--obsoleta {
    box-shadow: inset 0 0 0 var(--focus-width) var(--status-warning);
  }
  .lienzo__progreso {
    position: absolute;
    inset: 0 0 auto 0;
    height: var(--space-1);
    overflow: hidden;
    background: var(--surface-sunken);
    z-index: 1;
  }
  .lienzo__progreso::after {
    content: "";
    display: block;
    height: 100%;
    width: 40%;
    background: var(--status-info);
    animation: lienzo-progreso var(--duration-slow) var(--easing-standard) infinite alternate;
  }
  :global([data-motion="off"]) .lienzo__progreso::after {
    animation: none;
    width: 100%;
  }
  @keyframes lienzo-progreso {
    from {
      transform: translateX(0);
    }
    to {
      transform: translateX(150%);
    }
  }
  /* La región viva no se oculta nunca: debe existir antes de cambiar para que se anuncie. */
  .lienzo__aviso:not(:empty) {
    padding: var(--space-1) var(--space-3);
  }
  .lienzo__obsoleta {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-1) var(--space-3);
    border: 1px solid var(--status-warning);
    border-radius: var(--radius-sm);
    background: var(--surface-sunken);
    color: var(--text-primary);
    font: inherit;
    cursor: pointer;
  }
  .lienzo__obsoleta:disabled {
    cursor: default;
  }
  .lienzo__obsoleta:focus-visible,
  .lienzo__escena:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: var(--focus-offset);
  }
  .lienzo__banda {
    padding: var(--space-2) var(--space-3);
  }
  .lienzo__texto {
    margin: 0 0 var(--space-2);
  }
  .lienzo__nota {
    margin: var(--space-2) 0 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .lienzo__escena {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: var(--space-3) var(--space-4);
  }
  /* El dibujo llena su panel: sin margen ni marco alrededor. */
  .lienzo__escena--dibujo {
    padding: 0;
    overflow: hidden;
  }
  .lienzo__escena--dibujo:focus-visible {
    outline-offset: calc(-1 * var(--focus-width));
  }
  .lienzo__lista {
    margin: 0;
    padding-left: var(--space-4);
  }
</style>
