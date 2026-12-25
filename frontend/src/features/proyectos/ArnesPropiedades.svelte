<script lang="ts">
  // Solo pruebas de componente: monta Propiedades con traductor y puertos de 002.
  import Propiedades from "./Propiedades.svelte";
  import type { ProyectoDTO } from "../../shared/contratos-espacio";
  import { crearTraductor, fijarTraductor } from "../../shared/i18n/index.svelte";
  import { fijarPuertosEspacio, type PuertosEspacio } from "../../shared/puertos-espacio";

  interface Props {
    puertos: PuertosEspacio;
    proyecto: ProyectoDTO;
    onConvertir: (destino: string, incluirDefiniciones: boolean) => Promise<void>;
  }

  let { puertos, proyecto, onConvertir }: Props = $props();
  fijarTraductor(crearTraductor("es"));
  fijarPuertosEspacio((() => puertos)());
</script>

<Propiedades {proyecto} {onConvertir} />
