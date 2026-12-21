<script lang="ts">
  // Escenario «migraciones» (015): comparación y preparación reales con
  // puertos falsos programables desde window.__dobles.migraciones.
  import { onMount } from "svelte";
  import Comparador from "../features/comparacion/Comparador.svelte";
  import { crearDobles } from "../features/migraciones/dobles";
  import Preparacion from "../features/migraciones/Preparacion.svelte";

  const dobles = crearDobles();
  const params = new URLSearchParams(location.search);
  if (params.get("bloqueado") === "1") dobles.bloquearTodo();
  let vista = $state<"comparacion" | "migracion">("comparacion");
  onMount(() => {
    (window as unknown as { __dobles: unknown }).__dobles = { migraciones: dobles };
  });
</script>

<div class="escenario">
  <nav aria-label="Vista">
    {#each ["comparacion", "migracion"] as const as v (v)}
      <button type="button" aria-pressed={vista === v} onclick={() => (vista = v)}>{v}</button>
    {/each}
  </nav>
  {#if vista === "comparacion"}
    <Comparador puertos={dobles.puertos} proyectoId="p1" origen={{ tipo: "vista", vistaId: "v1" }} destino={{ tipo: "vista", vistaId: "v2" }} onPreparar={() => (vista = "migracion")} />
  {:else}
    <Preparacion puertos={dobles.puertos} proyectoId="p1" comparacionId="cmp-1" ruta="/tmp/salida" />
  {/if}
</div>
