<script lang="ts">
  // 005 RF-155 · Interrogación con la explicación de una o varias cosas. Con
  // varias, cada una lleva su nombre; el contenido añadido va al final.
  import type { Snippet } from "svelte";
  import { Toggletip } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";

  import type { IdAyuda } from "./ids";

  interface Props {
    de: IdAyuda | readonly IdAyuda[];
    /** Nombre del conjunto cuando se explican varias cosas. */
    grupo?: string | undefined;
    children?: Snippet | undefined;
  }
  let { de, grupo, children }: Props = $props();
  const t = usarTraductor().t;
  const ids = $derived(typeof de === "string" ? [de] : de);
  const tema = $derived(grupo ?? t(`ayuda.${ids[0]!}.titulo`));
</script>

<Toggletip nombre={t("ayuda.sobre", { tema })}>
  {#each ids as id (id)}
    <span class="explica" data-ayuda={id}>
      {#if ids.length > 1}<strong class="explica__titulo">{t(`ayuda.${id}.titulo`)}</strong>{/if}
      {t(`ayuda.${id}.texto`)}
    </span>
  {/each}
  {@render children?.()}
</Toggletip>

<style>
  .explica {
    display: block;
  }
  .explica + .explica {
    margin-top: var(--space-3);
  }
  .explica__titulo {
    display: block;
  }
</style>
