<script lang="ts">
  // Escenario «escena» (003): componentes reales de los estados de la escena
  // con puertos falsos programables desde window.__dobles.escena. La fuente es
  // un área de texto editable: cada pulsación pide una escena nueva, como la
  // ventana, y el dibujo se sustituye por el listado provisional del lienzo.
  import { onMount } from "svelte";
  import { EstadoEscena } from "../features/escena/escena.svelte";
  import Lienzo from "../features/escena/Lienzo.svelte";
  import PanelEscena from "../features/escena/PanelEscena.svelte";
  import { usarTraductor } from "../shared/i18n/index.svelte";
  import { crearDoblesEscena } from "./dobles-escena";

  const DOC = "doc-aislado";
  const t = usarTraductor().t;
  const dobles = crearDoblesEscena(DOC);
  const estado = new EstadoEscena(dobles.puertos);
  const vista = $derived(estado.de(DOC));
  let revision = 0;
  let area: HTMLTextAreaElement | undefined = $state();
  const irAlError: { desde: number; hasta: number }[] = [];

  function pedir() {
    revision += 1;
    void estado.solicitar({ documentoId: DOC, revision, lenguaje: "dbml" });
  }

  function ir(r: { desde: number; hasta: number }) {
    irAlError.push(r);
    area?.focus();
    area?.setSelectionRange(r.desde, r.hasta);
  }

  onMount(() => {
    // Superficie de las pruebas: solo existe en esta entrada.
    (window as unknown as { __dobles: unknown }).__dobles = { escena: { ...dobles, pedir, irAlError } };
    return () => estado.cerrar();
  });
</script>

<div class="escenario">
  <textarea bind:this={area} class="escenario__fuente" aria-label="Fuente del documento" oninput={pedir} spellcheck={false}>{"Table usuarios { id int }"}</textarea>
  <div class="escenario__lienzo">
    <Lienzo {vista} onIrAlError={ir} />
  </div>
  <section class="escenario__inferior" aria-label={t("region.panelInferior")}>
    <PanelEscena {vista} documentoId={DOC} lenguaje="dbml" onCancelar={() => void estado.cancelar(DOC)} onIrA={ir} />
  </section>
</div>

<style>
  .escenario {
    display: grid;
    grid-template-rows: auto calc(var(--space-16) * 3) calc(var(--space-16) * 3);
    gap: var(--space-2);
    padding: var(--space-3);
    background: var(--surface);
    color: var(--text-primary);
    min-height: 100vh;
    box-sizing: border-box;
  }
  .escenario__fuente {
    width: 100%;
    min-height: var(--space-10);
    background: var(--surface-raised);
    color: var(--text-primary);
    font-family: var(--font-mono);
  }
  .escenario__lienzo,
  .escenario__inferior {
    min-height: 0;
    overflow: hidden;
    border: 1px solid var(--border);
  }
</style>
