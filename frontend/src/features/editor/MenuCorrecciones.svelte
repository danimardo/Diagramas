<script lang="ts">
  // UI-DEC-008 · Menú de correcciones de la posición (icono del margen o Ctrl+.).
  // Una corrección individual se aplica al momento; «Corregir todos los de este
  // tipo» abre la vista previa con diferencias (UI-SCR-016). Teclado: flechas,
  // Entrar y Escape, que devuelve el foco al texto.
  import { onMount } from "svelte";
  import { flotar } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { Correccion } from "../../shared/contratos-editor";
  import { resumenCorreccion } from "./resumenCorreccion";

  export interface ItemMenu {
    correccion: Correccion;
    /** Línea (desde 1) donde actúa la corrección. */
    linea: number;
    /** Cuántas correcciones del mismo código hay en el documento. */
    delMismoTipo: number;
  }

  interface Props {
    items: ItemMenu[];
    x: number;
    y: number;
    onAplicar: (c: Correccion) => void;
    onTodos: (codigo: string) => void;
    onCerrar: () => void;
  }

  let { items, x, y, onAplicar, onTodos, onCerrar }: Props = $props();
  const t = usarTraductor().t;
  let raiz: HTMLDivElement | undefined = $state();

  const botones = () => [...(raiz?.querySelectorAll<HTMLButtonElement>("[role=menuitem]") ?? [])];

  onMount(() => {
    botones()[0]?.focus();
    const fuera = (e: PointerEvent) => {
      if (raiz && !raiz.contains(e.target as Node)) onCerrar();
    };
    document.addEventListener("pointerdown", fuera, true);
    return () => document.removeEventListener("pointerdown", fuera, true);
  });

  function teclear(e: KeyboardEvent) {
    const b = botones();
    const i = b.indexOf(document.activeElement as HTMLButtonElement);
    if (e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
      onCerrar();
    } else if (e.key === "ArrowDown") {
      e.preventDefault();
      b[(i + 1) % b.length]?.focus();
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      b[(i - 1 + b.length) % b.length]?.focus();
    } else if (e.key === "Home") {
      e.preventDefault();
      b[0]?.focus();
    } else if (e.key === "End") {
      e.preventDefault();
      b.at(-1)?.focus();
    } else if (e.key === "Tab") {
      e.preventDefault();
      onCerrar();
    }
  }
</script>

<div
  bind:this={raiz}
  class="menu-correcciones"
  role="menu"
  tabindex="-1"
  aria-label={t("correccion.menu")}
  use:flotar={{ ancla: () => ({ getBoundingClientRect: () => new DOMRect(x, y, 0, 0) }) }}
  onkeydown={teclear}
>
  {#if items.length === 0}
    <p class="menu-correcciones__vacio">{t("correccion.ninguna")}</p>
  {/if}
  {#each items as it (it.correccion.id)}
    <button type="button" role="menuitem" class="menu-correcciones__item" onclick={() => onAplicar(it.correccion)}>
      <span>{resumenCorreccion(it.correccion, t)}</span>
      <span class="menu-correcciones__linea">{t("correccion.linea", { n: it.linea })}</span>
    </button>
    {#if it.delMismoTipo > 1}
      <button type="button" role="menuitem" class="menu-correcciones__item menu-correcciones__item--todos" onclick={() => onTodos(it.correccion.diagnosticoCodigo)}>
        {t("correccion.todos")} ({it.delMismoTipo})
      </button>
    {/if}
  {/each}
</div>

<style>
  .menu-correcciones {
    display: grid;
    min-width: calc(var(--space-8) * 4);
    max-width: calc(var(--space-8) * 7);
    padding: var(--space-1);
    background: var(--surface-raised);
    color: var(--text-primary);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    box-shadow: var(--shadow-floating);
  }
  .menu-correcciones__item {
    display: flex;
    justify-content: space-between;
    gap: var(--space-3);
    padding: var(--space-2) var(--space-3);
    background: transparent;
    color: inherit;
    border: 0;
    border-radius: var(--radius-sm);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .menu-correcciones__item:hover,
  .menu-correcciones__item:focus-visible {
    background: var(--surface-accent-subtle);
  }
  .menu-correcciones__item:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: calc(var(--focus-width) * -1);
  }
  .menu-correcciones__item--todos {
    border-top: 1px solid var(--border-subtle);
  }
  .menu-correcciones__linea,
  .menu-correcciones__vacio {
    color: var(--text-secondary);
    font-size: var(--text-caption-size);
  }
  .menu-correcciones__vacio {
    margin: 0;
    padding: var(--space-2) var(--space-3);
  }
</style>
