<script lang="ts">
  // UI-SCR-016 · Vista previa de correcciones: una corrección colectiva muestra
  // sus diferencias y una casilla por cambio (RF-051). Nada se aplica hasta
  // «Aplicar seleccionadas», y se aplica como un solo paso de deshacer.
  import { Button, Checkbox, Dialog } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { Correccion } from "../../shared/contratos-editor";
  import { resumenCorreccion } from "./resumenCorreccion";

  interface Props {
    open: boolean;
    correcciones: Correccion[];
    /** Línea de cada corrección por identificador. */
    lineas: Record<string, number>;
    onAplicar: (ids: string[]) => void;
    onCerrar: () => void;
  }

  let { open = $bindable(), correcciones, lineas, onAplicar, onCerrar }: Props = $props();
  const t = usarTraductor().t;
  let marcadas = $state<Record<string, boolean>>({});

  $effect(() => {
    // Todas marcadas al abrir; la persona desmarca las que no quiere.
    if (open) marcadas = Object.fromEntries(correcciones.map((c) => [c.id, true]));
  });

  const elegidas = $derived(correcciones.filter((c) => marcadas[c.id]).map((c) => c.id));
  const caracteres = (s: string) => s.replace(/\n/g, "↵");
</script>

<Dialog bind:open title={t("correccion.vista.titulo")} closeLabel={t("correccion.vista.cancelar")} size="lg" onClose={onCerrar}>
  <p class="descripcion">{t("correccion.vista.descripcion")}</p>
  <ul class="cambios" aria-label={t("correccion.vista.titulo")}>
    {#each correcciones as c (c.id)}
      <li class="cambio">
        <Checkbox
          checked={marcadas[c.id] ?? false}
          onchange={(e) => (marcadas[c.id] = e.currentTarget.checked)}
          label={t("correccion.vista.casilla", { resumen: `${resumenCorreccion(c, t)} · ${t("correccion.linea", { n: lineas[c.id] ?? 1 })}` })}
        />
        {#each c.diferencias as d (d.desde)}
          <pre class="diferencia" data-diferencia><del class="diferencia__antes">{caracteres(d.antes)}</del><ins class="diferencia__despues">{caracteres(d.despues)}</ins></pre>
        {/each}
      </li>
    {/each}
  </ul>
  {#snippet footer()}
    <Button variant="secondary" onclick={onCerrar}>{t("correccion.vista.cancelar")}</Button>
    <Button variant="primary" disabled={elegidas.length === 0} onclick={() => onAplicar(elegidas)}>{t("correccion.vista.aplicar")}</Button>
  {/snippet}
</Dialog>

<style>
  .descripcion {
    margin: 0 0 var(--space-3);
    color: var(--text-secondary);
  }
  .cambios {
    display: grid;
    gap: var(--space-3);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .diferencia {
    margin: var(--space-1) 0 0 var(--space-6);
    font-family: var(--font-mono);
    font-size: var(--text-code-size);
    white-space: pre-wrap;
  }
  /* Eliminado y añadido se distinguen por tachado y subrayado, no solo por color (DS-002). */
  .diferencia__antes {
    color: var(--text-danger);
    text-decoration: line-through;
  }
  .diferencia__despues {
    color: var(--text-success);
    text-decoration: underline;
  }
</style>
