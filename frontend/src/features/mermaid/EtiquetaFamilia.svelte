<script lang="ts">
  // 009 · Etiqueta de familia junto al nombre del documento (UI-REG-005,
  // RF-114): «Mermaid · Diagrama de flujo». La información emergente dice qué
  // edición gráfica admite la familia (RF-116). Solo texto, sin color.
  import type { DiagnosticoDTO } from "../../shared/contratos-escena";
  import type { CapacidadDTO } from "../../shared/contratos-mermaid";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { usarPuertosMermaid } from "../../shared/puertos-mermaid";
  import { familiaDe, resumenCapacidades } from "./familia";

  interface Props {
    documentoId: string;
    /** Cambia cuando el documento se vuelve a analizar. */
    revision: number | null;
    diagnosticos: readonly DiagnosticoDTO[];
  }
  let { documentoId, revision, diagnosticos }: Props = $props();
  const t = usarTraductor().t;
  const puertos = usarPuertosMermaid();

  let capacidades = $state<CapacidadDTO[]>([]);
  $effect(() => {
    const id = documentoId;
    void revision;
    void diagnosticos;
    if (!puertos) return;
    let vigente = true;
    puertos.capacidades(id).then(
      (c) => {
        if (vigente) capacidades = c;
      },
      () => {
        if (vigente) capacidades = [];
      },
    );
    return () => {
      vigente = false;
    };
  });

  const familia = $derived(familiaDe(capacidades, diagnosticos));
  const nombre = (id: string) => t(`mermaid.familia.${id}.nombre` as ClaveTexto);
  const texto = $derived(
    !familia
      ? ""
      : familia.tipo === "admitida"
        ? t("mermaid.familia.etiqueta", { familia: nombre(familia.id) })
        : familia.tipo === "excluida"
          ? t("mermaid.familia.excluida", { familia: nombre(familia.id) })
          : t("mermaid.familia.desconocida"),
  );
  const ayuda = $derived.by(() => {
    if (!familia || familia.tipo !== "admitida") return undefined;
    const r = resumenCapacidades(capacidades);
    if (r.admitidas.length === 0) return t("mermaid.familia.solo");
    const ninguna = t("mermaid.familia.ninguna");
    return t("mermaid.familia.capacidades", { admitidas: r.admitidas.join(", ") || ninguna, noAdmitidas: r.noAdmitidas.join(", ") || ninguna });
  });
</script>

{#if texto}
  <span class="familia" data-testid="familia-mermaid" data-familia={familia?.tipo === "desconocida" ? "" : (familia as { id: string } | null)?.id} title={ayuda}>{texto}</span>
{/if}

<style>
  .familia {
    padding: 0 var(--space-2);
    font-size: var(--text-body-sm-size);
    color: var(--text-secondary);
    white-space: nowrap;
  }
</style>
