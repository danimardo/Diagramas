<script lang="ts">
  // Paleta de órdenes (Ctrl+Mayús+P; 002 T048, RF-013 y RF-094): las órdenes
  // del menú con su atajo, búsqueda, recientes arriba y las no disponibles
  // atenuadas con su motivo. Patrón combobox con lista: el foco se queda en el
  // campo y la opción activa se anuncia con aria-activedescendant.
  import { tick } from "svelte";
  import { Dialog } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { ORDENES, filtrarOrdenes, recientes, recordarOrden, type Orden } from "./paleta";

  interface Props {
    open: boolean;
    /** Motivo por el que cada acción no está disponible ahora. */
    motivos: Partial<Record<string, string>>;
    onElegir: (accion: string) => void;
  }

  let { open = $bindable(), motivos, onElegir }: Props = $props();
  const t = usarTraductor().t;
  const uid = $props.id();

  let busqueda = $state("");
  let activa = $state(0);
  let usadas = $state<string[]>([]);
  let campo = $state<HTMLInputElement>();

  const visibles = $derived(filtrarOrdenes(ORDENES, busqueda, usadas, (o) => t(o.clave)));
  const idDe = (o: Orden) => `${uid}-${o.accion}`;

  $effect(() => {
    if (!open) return;
    busqueda = "";
    activa = 0;
    usadas = recientes();
  });
  // El diálogo enfoca su primer botón; el foco de la paleta es el campo.
  $effect(() => {
    if (!open || !campo) return;
    const c = campo;
    const h = setTimeout(() => c.focus(), 0);
    return () => clearTimeout(h);
  });

  async function elegir(o: Orden | undefined) {
    if (!o || motivos[o.accion]) return;
    recordarOrden(o.accion);
    open = false;
    // Primero el foco vuelve a donde estaba; la orden actúa desde ahí.
    await tick();
    onElegir(o.accion);
  }

  async function mover(a: number) {
    if (visibles.length === 0) return;
    activa = (a + visibles.length) % visibles.length;
    await tick();
    const o = visibles[activa];
    if (o) document.getElementById(idDe(o))?.scrollIntoView?.({ block: "nearest" });
  }

  function alTeclear(e: KeyboardEvent) {
    const destino = { ArrowDown: activa + 1, ArrowUp: activa - 1, Home: 0, End: visibles.length - 1 }[e.key];
    if (destino !== undefined) {
      e.preventDefault();
      void mover(destino);
    } else if (e.key === "Enter") {
      e.preventDefault();
      void elegir(visibles[activa]);
    }
  }
</script>

<Dialog bind:open title={t("vacio.paleta")} closeLabel={t("acerca.cerrar")} size="md">
  <input
    bind:this={campo}
    class="campo"
    type="text"
    role="combobox"
    aria-label={t("paleta.buscar")}
    aria-expanded="true"
    aria-controls={`${uid}-lista`}
    aria-autocomplete="list"
    aria-activedescendant={visibles[activa] ? idDe(visibles[activa]!) : undefined}
    placeholder={t("paleta.buscar")}
    autocomplete="off"
    spellcheck="false"
    value={busqueda}
    oninput={(e) => {
      busqueda = e.currentTarget.value;
      activa = 0;
    }}
    onkeydown={alTeclear}
  />
  <p class="cuenta" role="status">{visibles.length === 0 ? t("paleta.sinResultados") : t("paleta.resultados", { n: visibles.length })}</p>
  <!-- El teclado lo atiende el campo, que es quien tiene el foco. -->
  <ul id={`${uid}-lista`} class="lista" role="listbox" aria-label={t("vacio.paleta")}>
    {#each visibles as o, i (o.accion)}
      {@const motivo = motivos[o.accion]}
      <!-- svelte-ignore a11y_click_events_have_key_events -->
      <li
        id={idDe(o)}
        class="orden"
        class:orden--activa={i === activa}
        role="option"
        aria-selected={i === activa}
        aria-disabled={motivo ? "true" : undefined}
        onclick={() => void elegir(o)}
        onpointermove={() => (activa = i)}
      >
        <span class="orden__nombre">{t(o.clave)}</span>
        {#if usadas.includes(o.accion)}<span class="orden__nota">{t("paleta.reciente")}</span>{/if}
        {#if o.atajo}<kbd class="orden__atajo">{o.atajo}</kbd>{/if}
        {#if motivo}<span class="orden__motivo">{motivo}</span>{/if}
      </li>
    {/each}
  </ul>
</Dialog>

<style>
  .campo {
    box-sizing: border-box;
    width: 100%;
    padding: var(--space-2) var(--space-3);
    font: inherit;
    color: var(--text-primary);
    background: transparent;
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
  }
  .cuenta {
    margin: var(--space-2) 0;
    font-size: var(--text-body-sm-size);
  }
  .lista {
    list-style: none;
    margin: 0;
    padding: 0;
    max-height: 45vh;
    overflow: auto;
  }
  .orden {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-3);
    cursor: pointer;
    color: var(--text-primary);
    border: 1px solid transparent;
  }
  .orden--activa {
    border-color: var(--border);
    background: var(--surface-sunken);
  }
  .orden[aria-disabled="true"] {
    cursor: default;
    color: var(--text-secondary);
  }
  .orden__nombre {
    flex: 1;
  }
  .orden__nota,
  .orden__motivo {
    font-size: var(--text-caption-size);
    color: var(--text-secondary);
  }
  .orden__motivo {
    flex-basis: 100%;
  }
  .orden__atajo {
    font-family: var(--font-mono);
    font-size: var(--text-caption-size);
  }
</style>
