<script lang="ts">
  // Solo pruebas de componente: monta Acceso con traductor y puertos de 002.
  import Acceso from "./Acceso.svelte";
  import type { Espacio } from "./espacio.svelte";
  import type { ProyectoDTO } from "../../shared/contratos-espacio";
  import { crearTraductor, fijarTraductor } from "../../shared/i18n/index.svelte";
  import { fijarPuertosEspacio, type PuertosEspacio } from "../../shared/puertos-espacio";

  interface Props {
    puertos: PuertosEspacio;
    proyecto: ProyectoDTO;
    espacio: Espacio;
  }

  let { puertos, proyecto, espacio }: Props = $props();
  fijarTraductor(crearTraductor("es"));
  fijarPuertosEspacio((() => puertos)());
  let open = $state(true);
</script>

<Acceso bind:open {proyecto} {espacio} />
