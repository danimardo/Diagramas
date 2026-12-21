<script lang="ts">
  // Solo pruebas de componente: monta un componente de 011 con traductor y el
  // puerto de diálogos de 002.
  import type { Component } from "svelte";
  import { crearTraductor, fijarTraductor } from "../../shared/i18n/index.svelte";
  import { fijarPuertosEspacio, type PuertosEspacio } from "../../shared/puertos-espacio";

  interface Props {
    // eslint-disable-next-line @typescript-eslint/no-explicit-any -- cualquier componente de 011
    componente: Component<any>;
    props: Record<string, unknown>;
  }

  let { componente: Montado, props }: Props = $props();
  fijarTraductor(crearTraductor("es"));
  const sinDialogos = { dialogos: { elegirArchivo: async () => null, elegirCarpeta: async () => null, elegirDestino: async () => null } };
  fijarPuertosEspacio(sinDialogos as unknown as PuertosEspacio);
  let open = $state(true);
</script>

<Montado bind:open {...props} />
