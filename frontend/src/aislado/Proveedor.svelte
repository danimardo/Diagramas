<script lang="ts">
  // Contexto mínimo (traductor) para montar componentes reales fuera de la
  // ventana: lo usan la entrada de pruebas aisladas y las pruebas de componente.
  import type { Component } from "svelte";
  import type { Idioma } from "../shared/contratos";
  import { crearTraductor, fijarTraductor } from "../shared/i18n/index.svelte";

  interface Props {
    idioma?: Idioma;
    // eslint-disable-next-line @typescript-eslint/no-explicit-any -- cualquier componente real con sus propios props
    componente: Component<any>;
    props?: Record<string, unknown>;
  }

  let { idioma = "es", componente: Montado, props = {} }: Props = $props();
  const i18n = crearTraductor((() => idioma)());
  fijarTraductor(i18n);
  $effect(() => i18n.fijar(idioma));
</script>

<Montado {...props} />
