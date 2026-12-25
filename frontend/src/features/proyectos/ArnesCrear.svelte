<script lang="ts">
  // Solo pruebas de componente: monta los diálogos de crear y ampliar proyectos.
  import AnadirAProyecto from "./AnadirAProyecto.svelte";
  import ConvertirCarpeta from "./ConvertirCarpeta.svelte";
  import NuevoProyecto from "./NuevoProyecto.svelte";
  import type { Espacio } from "./espacio.svelte";
  import { crearTraductor, fijarTraductor } from "../../shared/i18n/index.svelte";
  import { fijarPuertosEspacio, type PuertosEspacio } from "../../shared/puertos-espacio";

  interface Props {
    puertos: PuertosEspacio;
    espacio: Espacio;
    dialogo: "nuevo" | "convertir" | "anadir";
    onHecho?: () => void;
  }

  let { puertos, espacio, dialogo, onHecho = () => {} }: Props = $props();
  fijarTraductor(crearTraductor("es"));
  fijarPuertosEspacio((() => puertos)());
  let open = $state(true);
</script>

{#if dialogo === "nuevo"}
  <NuevoProyecto bind:open {espacio} onCreado={onHecho} />
{:else if dialogo === "convertir" && espacio.conversion}
  <ConvertirCarpeta {espacio} conversion={espacio.conversion} onCreado={onHecho} />
{:else if dialogo === "anadir"}
  <AnadirAProyecto {espacio} onCerrar={onHecho} />
{/if}
