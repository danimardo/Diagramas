<script lang="ts">
  // Solo para las pruebas: monta Preferencias con un traductor en contexto.
  import Preferencias from "./Preferencias.svelte";
  import { crearTraductor, fijarTraductor } from "../../shared/i18n/index.svelte";
  import type { EstadoVentana } from "../../shared/estado.svelte";
  import type { EstadoReglas } from "../editor/reglas.svelte";

  let { estado, reglas, almacenDegradado = false }: { estado: EstadoVentana; reglas?: EstadoReglas | undefined; almacenDegradado?: boolean } = $props();
  fijarTraductor(crearTraductor("es"));
</script>

<Preferencias {estado} {reglas} {almacenDegradado} estrecha={false} />
