<script lang="ts">
  // Vista de texto provisional (decidida por delegación): permite editar y
  // probar 002 hasta que llegue el editor de código. Ctrl+Z y Ctrl+Y usan el
  // deshacer persistente de Go.
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { DocumentoAbierto, Espacio } from "./espacio.svelte";

  interface Props {
    espacio: Espacio;
    documento: DocumentoAbierto;
  }

  let { espacio, documento }: Props = $props();
  const t = usarTraductor().t;
  let area: HTMLTextAreaElement | undefined = $state();

  // Al montar, recupera la selección del documento (PAR-024).
  $effect(() => {
    const s = espacio.seleccion(documento.id);
    if (area && s) area.setSelectionRange(s.desde, s.hasta);
  });

  function recordar() {
    if (area) espacio.recordarSeleccion(documento.id, area.selectionStart, area.selectionEnd);
  }

  function teclear(e: KeyboardEvent) {
    if (!e.ctrlKey || e.altKey) return;
    const k = e.key.toLowerCase();
    if (k === "z" || k === "y") {
      e.preventDefault();
      void espacio.deshacer(documento.id, k === "y" || e.shiftKey);
    }
  }
</script>

<div class="vista">
  <textarea
    bind:this={area}
    class="vista__texto"
    onselect={recordar}
    onkeyup={recordar}
    onmouseup={recordar}
    onblur={recordar}
    aria-label={t("documento.texto", { nombre: documento.nombre })}
    readonly={documento.soloLectura}
    spellcheck={false}
    value={documento.texto}
    oninput={(e) => espacio.escribir(documento.id, e.currentTarget.value)}
    onkeydown={teclear}
  ></textarea>
  <p class="vista__nota">{t("documento.provisional")}</p>
</div>

<style>
  .vista {
    display: grid;
    grid-template-rows: 1fr auto;
    height: 100%;
    min-height: 0;
  }
  .vista__texto {
    width: 100%;
    height: 100%;
    resize: none;
    border: 0;
    padding: var(--space-4);
    background: transparent;
    color: var(--text-primary);
    font-family: var(--font-mono);
    font-size: var(--text-code-size);
    line-height: var(--text-code-leading);
  }
  .vista__texto:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: calc(var(--focus-width) * -1);
  }
  .vista__nota {
    margin: 0;
    padding: var(--space-1) var(--space-4);
    color: var(--text-secondary);
    font-size: var(--text-caption-size);
  }
</style>
