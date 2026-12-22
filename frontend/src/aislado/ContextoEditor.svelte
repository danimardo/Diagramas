<script lang="ts">
  // Contexto mínimo para montar el editor real fuera de la ventana: traductor,
  // puertos de 002 y de 004 y el espacio de trabajo con un documento abierto.
  // Lo usan la entrada de pruebas aisladas y las pruebas de componente.
  import { onMount } from "svelte";
  import Editor from "../features/editor/Editor.svelte";
  import { crearEspacio, type DocumentoAbierto, type Espacio } from "../features/proyectos/espacio.svelte";
  import type { DiagnosticoDTO } from "../shared/contratos-escena";
  import type { Idioma } from "../shared/contratos";
  import { crearTraductor, fijarTraductor } from "../shared/i18n/index.svelte";
  import { fijarPuertosEditor, type PuertosEditor } from "../shared/puertos-editor";
  import { fijarPuertosEspacio, type PuertosEspacio } from "../shared/puertos-espacio";

  interface Props {
    idioma?: Idioma;
    puertosEspacio: PuertosEspacio;
    puertosEditor: PuertosEditor;
    documentoId: string;
    diagnosticos?: DiagnosticoDTO[];
    revisionDiagnosticos?: number | null;
    inactivas?: ReadonlySet<string> | undefined;
    /** Entrega el espacio y el editor a quien monta el contexto (pruebas). */
    alListo?: (x: { espacio: Espacio; editor: Editor }) => void;
  }

  let { idioma = "es", puertosEspacio, puertosEditor, documentoId, diagnosticos = [], revisionDiagnosticos = null, inactivas, alListo }: Props = $props();

  const i18n = crearTraductor((() => idioma)());
  fijarTraductor(i18n);
  $effect(() => i18n.fijar(idioma));
  fijarPuertosEspacio((() => puertosEspacio)());
  fijarPuertosEditor((() => puertosEditor)());
  const espacio = crearEspacio((() => puertosEspacio)());
  let documento = $state<DocumentoAbierto | undefined>();
  let editor: Editor | undefined = $state();

  onMount(() => {
    const liberar = espacio.conectar();
    void espacio.abrirDocumento({ documentoId }).then((d) => {
      if (d) documento = espacio.documento(d.id);
    });
    return liberar;
  });

  $effect(() => {
    if (editor && documento) alListo?.({ espacio, editor });
  });
</script>

{#if documento}
  <Editor bind:this={editor} {espacio} {documento} {diagnosticos} {revisionDiagnosticos} {inactivas} />
{/if}
