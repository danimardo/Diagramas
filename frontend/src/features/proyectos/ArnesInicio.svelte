<script lang="ts">
  // Solo pruebas de componente: monta Inicio y el diálogo Nuevo documento.
  import Inicio from "./Inicio.svelte";
  import NuevoDocumento from "./NuevoDocumento.svelte";
  import type { Espacio } from "./espacio.svelte";
  import { crearTraductor, fijarTraductor } from "../../shared/i18n/index.svelte";
  import type { TipoDocumento } from "../../shared/contratos-espacio";

  interface Props {
    espacio: Espacio;
    onCrear?: (tipo: TipoDocumento, conEjemplo: boolean) => void;
  }

  let { espacio, onCrear = () => {} }: Props = $props();
  fijarTraductor(crearTraductor("es"));
  const nada = () => {};
  let open = $state(false);
  let tipo = $state<TipoDocumento | undefined>();
</script>

<Inicio
  {espacio}
  onNuevo={(x) => {
    tipo = x;
    open = true;
  }}
  onNuevoProyecto={nada}
  onAbrirArchivo={nada}
  onAbrirCarpeta={nada}
  onRelocalizar={nada}
/>
<NuevoDocumento bind:open {tipo} {onCrear} />
