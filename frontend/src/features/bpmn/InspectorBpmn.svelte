<script lang="ts">
  // 008 · Inspector de BPMN (UI-REG-008): el tipo del elemento por su nombre y,
  // cuando contiene un script, una condición, una expresión o una importación,
  // la etiqueta «No se ejecuta» (RF-113). Es información: nada de esto se
  // ejecuta ni se carga y el texto se conserva al guardar.
  import type { DiagnosticoDTO, EscenaDTO } from "../../shared/contratos-escena";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { Seleccion } from "../lienzo/seleccion.svelte";
  import { CODIGO_NO_SE_EJECUTA, ejecutablesPorElemento, elementoDe, etiquetaTipo } from "./registro";

  interface Props {
    escena: EscenaDTO | null;
    diagnosticos: readonly DiagnosticoDTO[];
    seleccion: Seleccion;
  }
  let { escena, diagnosticos, seleccion }: Props = $props();
  const t = usarTraductor().t;
  const traducir = (clave: string) => t(clave as ClaveTexto);

  const porElemento = $derived(escena ? ejecutablesPorElemento(escena, diagnosticos) : new Map<string, DiagnosticoDTO[]>());  
  const elemento = $derived(seleccion.ids.length === 1 ? escena?.elementos.find((e) => e.id === seleccion.ids[0]) : undefined);
  const propios = $derived(elemento ? (porElemento.get(elemento.id) ?? []) : []);
  // Todo el contenido ejecutable del documento, también el que no cuelga de un elemento (una importación).
  const todos = $derived(
    diagnosticos
      .filter((d) => d.codigo === CODIGO_NO_SE_EJECUTA)
      .map((d) => {
        const id = escena ? elementoDe(escena, d) : undefined;
        return { d, nombre: (id ? escena?.elementos.find((e) => e.id === id)?.etiqueta : undefined) ?? d.parametros?.["elemento"] ?? "" };
      }),
  );
  const tipoEjecutable = (d: DiagnosticoDTO) => {
    const tipo = d.parametros?.["tipo"] ?? "";
    return traducir(`bpmn.ejec.${["script", "expresion", "importacion", "manejador", "url-javascript"].includes(tipo) ? tipo : "otro"}`);
  };
</script>

{#if elemento || todos.length > 0}
  <section class="ibpmn" aria-label={t("bpmn.panel")} data-seccion="bpmn">
    <h2 class="ibpmn__titulo">{t("bpmn.panel")}</h2>
    {#if elemento}
      <p class="ibpmn__tipo" data-testid="tipo-bpmn">{t("bpmn.inspector.tipo", { tipo: etiquetaTipo(elemento.tipo, traducir) })}</p>
      {#each propios as d, i (i)}
        <div class="ibpmn__aviso" role="note" data-estado="no-se-ejecuta">
          <strong>{t("bpmn.noSeEjecuta")}</strong>
          <span>{t("bpmn.noSeEjecuta.explica", { tipo: tipoEjecutable(d) })}</span>
        </div>
      {/each}
    {/if}
    {#if todos.length > 0}
      <section aria-label={t("bpmn.ejec.titulo")} data-bloque="ejecutables">
        <h3>{t("bpmn.ejec.titulo")}</h3>
        <ul class="ibpmn__lista">
          {#each todos as x, i (i)}
            <li><strong>{t("bpmn.noSeEjecuta")}</strong> · {t("bpmn.ejec.fila", { elemento: x.nombre, tipo: tipoEjecutable(x.d) })}</li>
          {/each}
        </ul>
      </section>
    {/if}
  </section>
{/if}

<style>
  .ibpmn {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-2);
    border-top: 1px solid var(--border);
  }
  .ibpmn__titulo {
    margin: 0;
    font-size: var(--text-body-size);
  }
  h3 {
    margin: 0 0 var(--space-1);
    font-size: var(--text-body-sm-size);
    color: var(--text-secondary);
  }
  .ibpmn__tipo {
    margin: 0;
  }
  .ibpmn__aviso {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    padding: var(--space-1) var(--space-2);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }
  .ibpmn__lista {
    margin: 0;
    padding-left: var(--space-4);
  }
</style>
