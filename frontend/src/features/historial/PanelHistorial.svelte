<script lang="ts">
  // 010 · Pestaña Historial del panel inferior (UI-SCR-020, UI-DEC-013). Lista
  // cronológica del documento activo con la posición actual marcada con una
  // marca y con texto. Elegir una entrada previsualiza ese estado sin cambiar
  // el documento («Previsualización del historial»); Restaurar lo aplica y
  // Escape vuelve al actual. El estado abandonado queda como versión
  // recuperable (RF-012).
  import Explica from "../ayuda/Explica.svelte";
  import { Button } from "../../design-system";
  import type { EntradaHistorialDTO } from "../../shared/contratos-edicion";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { nombreOperacion, textoErrorEdicion } from "../edicion/errores";
  import { ETIQUETA_GUARDADO, type EstadoHistorial } from "./historial.svelte";

  interface Props {
    estado: EstadoHistorial;
    documentoId: string;
    /** Revisión vigente del documento: al cambiar se recarga la lista. */
    revision: number;
    soloLectura?: boolean;
    /** Estado de guardado: al guardar aparece la versión nueva. */
    estadoDocumento?: string;
    /** Envía los cambios pendientes del editor antes de crear un punto. */
    antesDeCrear?: () => Promise<unknown>;
  }
  let { estado, documentoId, revision, soloLectura = false, estadoDocumento = "", antesDeCrear }: Props = $props();
  const i18n = usarTraductor();
  const t = i18n.t;

  let anterior = "";
  $effect(() => {
    const id = documentoId;
    void revision;
    void estadoDocumento;
    if (anterior !== id) {
      estado.reiniciar();
      anterior = id;
    }
    void estado.cargar(id);
  });

  function hora(instante: string | undefined): string {
    if (!instante) return "—";
    const d = new Date(instante);
    return Number.isNaN(d.getTime()) ? "—" : d.toLocaleTimeString(i18n.idioma, { hour: "2-digit", minute: "2-digit", second: "2-digit" });
  }
  const origen = (o: string) =>
    o === "codigo" ? t("historial.origen.codigo") : o === "lienzo" ? t("historial.origen.lienzo") : o === "refactor" ? t("historial.origen.refactor") : o;
  /** La descripción es el código de la operación («renombrar», «restaurar»…): se muestra con su nombre. */
  function descripcion(e: EntradaHistorialDTO): string {
    if (e.descripcion === "restaurar") return t("historial.desc.restaurar");
    if (e.descripcion) return nombreOperacion(t, e.descripcion) ?? e.descripcion;
    return e.origen === "codigo" ? t("historial.desc.codigo") : e.grupo;
  }

  function descripcionPunto(clase: string, etiqueta: string | undefined): string {
    if (etiqueta === ETIQUETA_GUARDADO) return t("historial.guardado");
    if (etiqueta) return t("historial.abandonado");
    return clase === "manual" ? t("historial.puntoManual") : t("historial.automatico");
  }

  function alTeclear(ev: KeyboardEvent) {
    if (ev.key === "Escape" && estado.previa) {
      ev.stopPropagation();
      estado.salirDePrevia();
    }
  }
  async function restaurar() {
    await estado.restaurar(documentoId);
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div class="historial" role="region" aria-label={t("historial.region")} onkeydown={alTeclear}>
  {#if estado.fallo}
    <p class="historial__error" role="alert" data-codigo={estado.fallo}>{textoErrorEdicion(t, estado.fallo)}</p>
  {/if}
  <div class="historial__estado" role="status">
    {#if estado.restaurado}{t("historial.restaurado")}{/if}
    {#if estado.creado}{t("historial.puntoCreado")}{/if}
  </div>
  <div class="historial__acciones">
    <Button variant="secondary" size="sm" onclick={() => void estado.crearPunto(documentoId, antesDeCrear)}>{t("historial.crearPunto")}</Button>
    <Explica de="historial" />
  </div>
  {#if estado.previa}
    <section class="historial__previa" aria-label={t("historial.previa")} data-testid="historial-previa">
      <p class="historial__etiqueta"><strong>{t("historial.previa")}</strong> · {estado.previa.titulo} · {t("historial.previa.escape")}</p>
      <textarea class="historial__texto" readonly rows="6" aria-label={t("historial.previa.texto")} value={estado.previa.texto}></textarea>
      <div class="historial__acciones">
        <Button variant="primary" size="sm" disabled={soloLectura} onclick={() => void restaurar()}>{t("historial.restaurar")}</Button>
        <Button variant="secondary" size="sm" onclick={() => estado.salirDePrevia()}>{t("historial.volver")}</Button>
        {#if soloLectura}<span class="historial__motivo">{t("historial.soloLectura")}</span>{/if}
      </div>
    </section>
  {/if}
  {#if estado.entradas.length === 0 && !estado.cargando}
    <p class="historial__vacio">{t("historial.vacio")}</p>
  {:else}
    <ul class="historial__lista" aria-label={t("historial.lista")}>
      {#each estado.entradas as e, i (`${e.grupo}-${i}`)}
        {@const motivoId = `historial-motivo-${i}`}
        <li class="historial__entrada" data-actual={e.actual} data-disponible={e.disponible} data-deshecha={e.deshecha} data-origen={e.origen}>
          <span class="historial__marca" aria-hidden="true">{e.actual ? "●" : e.deshecha ? "○" : "·"}</span>
          <time class="historial__hora">{hora(e.instante)}</time>
          <span class="historial__origen">{origen(e.origen)}</span>
          <span class="historial__descripcion">{descripcion(e)}</span>
          {#if e.actual}<span class="historial__tag">{t("historial.actual")}</span>{/if}
          {#if e.deshecha}<span class="historial__tag">{t("historial.deshecha")}</span>{/if}
          {#if !e.disponible}
            <span class="historial__motivo" id={motivoId}>{t("historial.noDisponible")}</span>
          {:else if !e.puntoId}
            <span class="historial__motivo" id={motivoId}>{t("historial.soloVisual")}</span>
          {:else}
            {@const puntoId = e.puntoId}
            <Button variant="secondary" size="sm" aria-label={t("historial.previsualizarEntrada", { hora: hora(e.instante), descripcion: descripcion(e) })} onclick={() => void estado.previsualizar(puntoId, `${hora(e.instante)} ${descripcion(e)}`)}>
              {t("historial.previsualizar")}
            </Button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
  {#if estado.recuperables.length > 0}
    <section aria-labelledby="historial-recuperables">
      <h3 id="historial-recuperables" class="historial__titulo">{t("historial.recuperables")}</h3>
      <ul class="historial__lista" aria-label={t("historial.recuperables")} data-testid="historial-recuperables">
        {#each estado.recuperables as p (p.id)}
          <li class="historial__entrada" data-clase={p.clase}>
            <time class="historial__hora">{hora(p.creado)}</time>
            <span class="historial__descripcion">{descripcionPunto(p.clase, p.etiqueta)}</span>
            <Button variant="secondary" size="sm" aria-label={t("historial.previsualizarEntrada", { hora: hora(p.creado), descripcion: descripcionPunto(p.clase, p.etiqueta) })} onclick={() => void estado.previsualizar(p.id, `${hora(p.creado)} ${descripcionPunto(p.clase, p.etiqueta)}`)}>
              {t("historial.previsualizar")}
            </Button>
          </li>
        {/each}
      </ul>
    </section>
  {/if}
</div>

<style>
  .historial {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-3) var(--space-4);
    overflow: auto;
    height: 100%;
    box-sizing: border-box;
    align-content: start;
  }
  .historial__lista {
    margin: 0;
    padding: 0;
    list-style: none;
    display: grid;
    gap: var(--space-1);
  }
  .historial__entrada {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
  .historial__entrada[data-disponible="false"] {
    color: var(--text-disabled);
  }
  .historial__entrada[data-actual="true"] .historial__descripcion {
    font-weight: 600;
  }
  .historial__marca {
    inline-size: var(--space-3);
    text-align: center;
  }
  .historial__hora,
  .historial__origen,
  .historial__tag,
  .historial__motivo,
  .historial__vacio {
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .historial__entrada[data-disponible="false"] .historial__motivo {
    color: var(--text-disabled);
  }
  .historial__titulo {
    margin: 0 0 var(--space-1);
    font-size: var(--text-overline-size);
    font-weight: var(--text-overline-weight);
    text-transform: uppercase;
    color: var(--text-secondary);
  }
  .historial__previa {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-2);
    border: 1px solid var(--border);
    background: var(--surface-sunken);
  }
  .historial__etiqueta {
    margin: 0;
  }
  .historial__texto {
    margin: 0;
    max-block-size: 30vh;
    overflow: auto;
    font-family: var(--font-mono);
    font-size: var(--text-code-size);
    white-space: pre;
    inline-size: 100%;
    box-sizing: border-box;
    resize: vertical;
  }
  .historial__texto:focus-visible {
    outline: var(--focus-width) solid var(--focus);
  }
  .historial__acciones {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    align-items: center;
  }
  .historial__error {
    margin: 0;
    color: var(--text-danger);
  }
</style>
