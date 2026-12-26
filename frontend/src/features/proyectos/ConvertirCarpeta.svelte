<script lang="ts">
  // UI-SCR-033 · Convertir carpeta (RF-020b): muestra antes qué entra y qué se
  // queda fuera. Cancelar no escribe nada.
  import { untrack } from "svelte";
  import { Button, Checkbox, Dialog, FormField, Input } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { textoError } from "./errores";
  import type { ConversionCarpeta, Espacio } from "./espacio.svelte";

  interface Props {
    espacio: Espacio;
    conversion: ConversionCarpeta;
    onCreado: () => void;
  }

  let { espacio, conversion, onCreado }: Props = $props();
  const t = usarTraductor().t;
  let nombre = $state(untrack(() => conversion.inventario.nombre));
  let error = $state("");
  // Desmarcadas: sin concesión el proyecto se abre restringido (RF-022).
  let lectura = $state(false);
  let escritura = $state(false);
  let ocupado = $state(false);
  let campo = $state<HTMLInputElement | undefined>();
  const uid = $props.id();

  $effect(() => {
    if (!campo) return;
    const c = campo;
    const h = setTimeout(() => c.focus(), 0);
    return () => clearTimeout(h);
  });

  async function convertir() {
    if (ocupado || !nombre.trim()) return;
    ocupado = true;
    error = "";
    try {
      await espacio.convertirCarpeta(nombre.trim(), { lectura: lectura || escritura, escritura });
      onCreado();
    } catch (e) {
      error = textoError(t, e);
    } finally {
      ocupado = false;
    }
  }
</script>

<Dialog open title={t("convertir.titulo")} closeLabel={t("comun.cancelar")} size="md" onClose={() => espacio.cancelarConversion()}>
  <form
    class="formulario"
    onsubmit={(e) => {
      e.preventDefault();
      void convertir();
    }}
  >
    <p class="texto">{t("convertir.texto", { ruta: conversion.ruta })}</p>
    <FormField label={t("crear.nombre")}>
      {#snippet children(c)}
        <Input bind:ref={campo} id={c.id} bind:value={nombre} maxlength={255} autocomplete="off" />
      {/snippet}
    </FormField>
    <h3 id={`${uid}-incluidos`} class="subtitulo">{t("convertir.incluidos", { n: conversion.inventario.documentos.length })}</h3>
    <!-- svelte-ignore a11y_no_noninteractive_tabindex (la lista se desplaza y el teclado debe alcanzarla) -->
    <ul class="lista" aria-labelledby={`${uid}-incluidos`} tabindex="0">
      {#each conversion.inventario.documentos as d (d.ruta)}
        <li>{d.ruta}</li>
      {/each}
    </ul>
    {#if conversion.inventario.omitidos.length > 0}
      <h3 id={`${uid}-omitidos`} class="subtitulo">{t("convertir.omitidos", { n: conversion.inventario.omitidos.length })}</h3>
      <!-- svelte-ignore a11y_no_noninteractive_tabindex (la lista se desplaza y el teclado debe alcanzarla) -->
      <ul class="lista" aria-labelledby={`${uid}-omitidos`} tabindex="0">
        {#each conversion.inventario.omitidos as o (o.ruta)}
          <li>{o.ruta}: {t(`omitido.${o.motivo}` as ClaveTexto)}</li>
        {/each}
      </ul>
    {/if}
    <fieldset class="permisos">
      <legend class="subtitulo">{t("acceso.recurso")}</legend>
      <!-- La escritura exige la lectura, como en «Revisar acceso…». -->
      <Checkbox label={t("convertir.concederLectura")} checked={lectura || escritura} disabled={escritura} onchange={(e) => (lectura = e.currentTarget.checked)} />
      <Checkbox label={t("convertir.concederEscritura")} bind:checked={escritura} />
    </fieldset>
    <p class="texto">{t("acceso.nota")}</p>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="acciones">
      <Button variant="secondary" onclick={() => espacio.cancelarConversion()}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant="primary" disabled={ocupado || !nombre.trim()}>{t("convertir.confirmar")}</Button>
    </div>
  </form>
</Dialog>

<style>
  .formulario {
    display: grid;
    gap: var(--space-3);
  }
  .texto,
  .subtitulo {
    margin: 0;
  }
  .subtitulo {
    font-size: var(--text-body-size);
    font-weight: var(--text-label-weight);
  }
  .permisos {
    display: grid;
    gap: var(--space-2);
    border: 0;
    margin: 0;
    padding: 0;
  }
  .lista {
    margin: 0;
    padding: var(--space-2) var(--space-5);
    max-block-size: 20vh;
    overflow: auto;
    overflow-wrap: anywhere;
    background: var(--surface-sunken);
    border-radius: var(--radius-sm);
  }
  .lista:focus-visible {
    outline: var(--focus-width) solid var(--focus);
  }
  .error {
    margin: 0;
    color: var(--text-primary);
    font-weight: var(--text-label-weight);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
