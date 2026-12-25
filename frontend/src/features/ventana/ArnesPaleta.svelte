<script lang="ts">
  // Solo pruebas de componente: monta la paleta abierta con traductor.
  import { crearTraductor, fijarTraductor } from "../../shared/i18n/index.svelte";
  import PaletaOrdenes from "./PaletaOrdenes.svelte";

  let { motivos, onElegir }: { motivos: Partial<Record<string, string>>; onElegir: (accion: string) => void } = $props();
  fijarTraductor(crearTraductor("es"));
  let open = $state(true);
</script>

<PaletaOrdenes bind:open {motivos} {onElegir} />
