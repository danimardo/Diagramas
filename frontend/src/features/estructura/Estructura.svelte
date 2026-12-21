<script lang="ts">
  // 005 · Actividad Estructura (RF-105): árbol de elementos y relaciones,
  // operable solo con teclado (flechas, Inicio, Fin, Intro) y legible por un
  // lector de pantalla. Seleccionar aquí selecciona en el lienzo y a la inversa.
  import { tick } from "svelte";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { EscenaDTO } from "../../shared/contratos-escena";
  import type { Seleccion } from "../lienzo/seleccion.svelte";
  import { CLAVE_CARDINALIDAD, construirEstructura } from "./modelo";

  interface Props {
    escena: EscenaDTO | null;
    seleccion: Seleccion;
  }
  let { escena, seleccion }: Props = $props();
  const t = usarTraductor().t;

  const elementos = $derived(escena ? construirEstructura(escena) : []);
  let abiertos = $state<Record<string, boolean>>({});
  let arbol = $state<HTMLElement>();

  function textoRelacion(r: { origen: string; destino: string; cardinalidad: string | undefined }): string {
    const clave = r.cardinalidad ? CLAVE_CARDINALIDAD[r.cardinalidad] : undefined;
    const card = clave ? t(clave) : (r.cardinalidad ?? t("estructura.card.sinDato"));
    return t("estructura.relacion", { origen: r.origen, destino: r.destino, cardinalidad: card });
  }

  // Los hijos de un elemento plegado no se pintan, así que todos los treeitem del DOM son visibles.
  const visibles = () => [...(arbol?.querySelectorAll<HTMLElement>('[role="treeitem"]') ?? [])];

  async function alTeclear(e: KeyboardEvent, id: string, esElemento: boolean) {
    const items = visibles();
    const i = items.indexOf(e.currentTarget as HTMLElement);
    const ir = (j: number) => {
      const el = items[Math.max(0, Math.min(items.length - 1, j))];
      el?.focus();
    };
    if (e.key === "ArrowDown") {
      e.preventDefault();
      ir(i + 1);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      ir(i - 1);
    } else if (e.key === "Home") {
      e.preventDefault();
      ir(0);
    } else if (e.key === "End") {
      e.preventDefault();
      ir(items.length - 1);
    } else if (e.key === "ArrowRight" && esElemento) {
      e.preventDefault();
      if (!abiertos[id]) abiertos[id] = true;
      else {
        await tick();
        ir(i + 1);
      }
    } else if (e.key === "ArrowLeft" && esElemento && abiertos[id]) {
      e.preventDefault();
      abiertos[id] = false;
    } else if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      elegir(id, e.ctrlKey);
    }
  }

  function elegir(id: string, suma = false) {
    if (suma) seleccion.alternar(id);
    else seleccion.fijar([id]);
    seleccion.pedirRevelar(id);
  }
</script>

<div class="est" data-testid="estructura">
  {#if elementos.length === 0}
    <p class="est__vacio">{t("estructura.vacio")}</p>
  {:else}
    <ul role="tree" aria-label={t("estructura.arbol")} bind:this={arbol} class="est__arbol">
      {#each elementos as el, n (el.id)}
        <li role="none">
          <div
            role="treeitem"
            tabindex={n === 0 ? 0 : -1}
            aria-selected={seleccion.tiene(el.id)}
            aria-expanded={el.relaciones.length > 0 ? Boolean(abiertos[el.id]) : undefined}
            aria-level="1"
            aria-posinset={n + 1}
            aria-setsize={elementos.length}
            class="est__item"
            data-id={el.id}
            onkeydown={(e) => void alTeclear(e, el.id, true)}
            onclick={() => elegir(el.id)}
          >
            {t("estructura.elemento", { tipo: el.tipo, nombre: el.etiqueta, n: el.relaciones.length })}
          </div>
          {#if el.relaciones.length > 0 && abiertos[el.id]}
            <ul role="group">
              {#each el.relaciones as r, k (r.id)}
                <li role="none">
                  <div
                    role="treeitem"
                    tabindex="-1"
                    aria-selected={seleccion.tiene(r.id)}
                    aria-level="2"
                    aria-posinset={k + 1}
                    aria-setsize={el.relaciones.length}
                    class="est__item est__item--rel"
                    data-id={r.id}
                    data-tipo="relacion"
                    onkeydown={(e) => void alTeclear(e, r.id, false)}
                    onclick={() => elegir(r.id)}
                  >
                    {textoRelacion(r)}
                  </div>
                </li>
              {/each}
            </ul>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .est {
    min-height: 0;
    overflow: auto;
  }
  .est__arbol,
  .est__arbol ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .est__arbol ul {
    padding-left: var(--space-4);
  }
  .est__item {
    padding: var(--space-1) var(--space-2);
    border-radius: var(--radius-sm);
    cursor: pointer;
  }
  .est__item[aria-selected="true"] {
    background: var(--surface-sunken);
    font-weight: 600;
  }
  .est__item:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: -2px;
  }
  .est__vacio {
    margin: 0;
    color: var(--text-secondary);
  }
</style>
