<script lang="ts">
  // Solo pruebas de componente: monta la sección con traductor y puerto.
  import { crearTraductor, fijarTraductor } from "../../shared/i18n/index.svelte";
  import { fijarPuertosEspacio, type PuertosEspacio } from "../../shared/puertos-espacio";
  import SeccionAlmacenamiento from "./SeccionAlmacenamiento.svelte";

  let { puertos }: { puertos: PuertosEspacio } = $props();
  fijarTraductor(crearTraductor("es"));
  // svelte-ignore state_referenced_locally
  fijarPuertosEspacio(puertos);
</script>

<SeccionAlmacenamiento />
