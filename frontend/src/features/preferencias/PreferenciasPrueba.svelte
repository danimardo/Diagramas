<script lang="ts">
  // Solo para las pruebas: monta Preferencias con un traductor en contexto.
  import Preferencias from "./Preferencias.svelte";
  import { fijarPuertosEspacio, type PuertosEspacio } from "../../shared/puertos-espacio";
  import type { Categoria } from "./ajustes";
  import { crearTraductor, fijarTraductor } from "../../shared/i18n/index.svelte";
  import type { EstadoVentana } from "../../shared/estado.svelte";
  import type { EstadoReglas } from "../editor/reglas.svelte";

  let { estado, reglas, almacenDegradado = false, irA }: { estado: EstadoVentana; reglas?: EstadoReglas | undefined; almacenDegradado?: boolean; irA?: Categoria } = $props();
  fijarPuertosEspacio({} as PuertosEspacio);
  fijarTraductor(crearTraductor("es"));
</script>

<Preferencias {estado} {reglas} {almacenDegradado} {irA} estrecha={false} />
