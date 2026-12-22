<script lang="ts">
  // Solo pruebas de componente: monta el explorador con traductor y dobles.
  import Explorador from "./Explorador.svelte";
  import type { Espacio } from "./espacio.svelte";
  import type { EstadoVistasExplorador } from "./vistas-explorador.svelte";
  import type { GestionVistas } from "./gestion-vistas";
  import { crearTraductor, fijarTraductor } from "../../shared/i18n/index.svelte";

  interface Props {
    espacio: Espacio;
    vistas: EstadoVistasExplorador;
    gestion: GestionVistas;
  }

  let { espacio, vistas, gestion }: Props = $props();
  fijarTraductor(crearTraductor("es"));
  const nada = () => {};
</script>

<Explorador {espacio} {vistas} {gestion} onAbrir={nada} onAcceso={nada} onPropiedades={nada} onRelocalizar={nada} />
