<script lang="ts">
  // Solo para las pruebas: monta Preferencias con un traductor en contexto.
  import Preferencias from "./Preferencias.svelte";
  import { crearTraductor, fijarTraductor } from "../../shared/i18n/index.svelte";
  import type { EstadoVentana } from "../../shared/estado.svelte";

  let { estado }: { estado: EstadoVentana } = $props();
  fijarTraductor(crearTraductor("es"));
</script>

<Preferencias {estado} estrecha={false} />
