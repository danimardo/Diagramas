<script lang="ts">
  // Escenario «migraciones» (015): comparación y preparación reales con
  // puertos falsos programables desde window.__dobles.migraciones.
  import { onMount } from "svelte";
  import Comparador from "../features/comparacion/Comparador.svelte";
  import { crearDobles } from "../features/migraciones/dobles";
  import PantallaMigracion from "../features/migraciones/PantallaMigracion.svelte";
  import Preparacion from "../features/migraciones/Preparacion.svelte";

  const dobles = crearDobles();
  const params = new URLSearchParams(location.search);
  if (params.get("bloqueado") === "1") dobles.bloquearTodo();
  let vista = $state<"comparacion" | "migracion" | "pantalla">("comparacion");
  onMount(() => {
    (window as unknown as { __dobles: unknown }).__dobles = { migraciones: dobles };
  });
</script>

<div class="escenario">
  <nav aria-label="Vista">
    {#each ["comparacion", "migracion", "pantalla"] as const as v (v)}
      <button type="button" aria-pressed={vista === v} onclick={() => (vista = v)}>{v}</button>
    {/each}
  </nav>
  {#if vista === "comparacion"}
    <Comparador puertos={dobles.puertos} proyectoId="p1" origen={{ tipo: "vista", vistaId: "v1" }} destino={{ tipo: "vista", vistaId: "v2" }} onPreparar={() => (vista = "migracion")} />
  {:else if vista === "pantalla"}
    <PantallaMigracion
      puertos={dobles.puertos}
      proyectoId="p1"
      documentos={[{ id: "d1", nombre: "modelo.dbml" }, { id: "d2", nombre: "anterior.dbml" }]}
      conexiones={[{ id: "c1", nombre: "Ventas", motor: "mysql" }]}
      restringido={params.get("restringido") === "1"}
    />
  {:else}
    <Preparacion puertos={dobles.puertos} proyectoId="p1" comparacionId="cmp-1" ruta="/tmp/salida" />
  {/if}
</div>
