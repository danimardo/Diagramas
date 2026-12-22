<script lang="ts">
  // Escenario «ingenieria» (014): componentes reales de importación,
  // programación, comparación y centro de avisos con puertos falsos
  // programables desde window.__dobles.ingenieria.
  import { onMount } from "svelte";
  import CentroAvisos from "../features/avisos/CentroAvisos.svelte";
  import { aviso, crearDobles } from "../features/ingenieria-inversa/dobles";
  import Comparacion from "../features/ingenieria-inversa/Comparacion.svelte";
  import Importacion from "../features/ingenieria-inversa/Importacion.svelte";
  import Programacion from "../features/ingenieria-inversa/Programacion.svelte";

  const dobles = crearDobles();
  dobles.avisos = [aviso()];
  dobles.comparacion = {
    diferencias: [{ id: "d1", tipo: "baja", objeto: "columna:ventas.pedidos.importe", elementoTipo: "columna" }],
    noLeidas: ["esquema:auditoria"],
    pendientes: ["tabla:auditoria.registro"],
  };
  let vista = $state<"importacion" | "comparacion" | "avisos">("importacion");

  onMount(() => {
    (window as unknown as { __dobles: unknown }).__dobles = { ingenieria: dobles };
  });
</script>

<div class="escenario">
  <nav aria-label="Vista">
    {#each ["importacion", "comparacion", "avisos"] as const as v (v)}
      <button type="button" aria-pressed={vista === v} onclick={() => (vista = v)}>{v}</button>
    {/each}
  </nav>
  {#if vista === "importacion"}
    <Importacion puertos={dobles.puertos} proyectoId="p1" conexionId="c1" />
    <Programacion puertos={dobles.puertos} proyectoId="p1" conexionId="c1" />
  {:else if vista === "comparacion"}
    <Comparacion puertos={dobles.puertos} documentoId="doc-1" revision={1} />
  {:else}
    <CentroAvisos puertos={dobles.puertos} proyectoId="p1" onVerComparacion={() => (vista = "comparacion")} />
  {/if}
</div>
