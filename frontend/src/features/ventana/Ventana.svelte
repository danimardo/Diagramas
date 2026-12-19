<script lang="ts">
  // Ventana base (T038): regiones del contrato visual (docs/ui/arquitectura-visual.md),
  // estado vacío UI-EST-002, banda de avisos e indicador de depuración (LOG-002).
  import { onMount } from "svelte";
  import { Alert, Button, Icon, type NombreIcono } from "../../design-system";
  import { usarGestorFoco } from "../../shared/focus";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { EstadoVentana } from "../../shared/estado.svelte";
  import Preferencias from "../preferencias/Preferencias.svelte";

  interface Props {
    estado: EstadoVentana;
  }

  let { estado }: Props = $props();
  const i18n = usarTraductor();
  const t = i18n.t;
  const foco = usarGestorFoco();

  type Actividad = "explorador" | "buscar" | "estructura" | "conexiones" | "cambios";
  const ACTIVIDADES: ReadonlyArray<{ id: Actividad; icono: NombreIcono; texto: ClaveTexto }> = [
    { id: "explorador", icono: "files", texto: "actividad.explorador" },
    { id: "buscar", icono: "search", texto: "actividad.buscar" },
    { id: "estructura", icono: "list-tree", texto: "actividad.estructura" },
    { id: "conexiones", icono: "database", texto: "actividad.conexiones" },
    { id: "cambios", icono: "git-compare", texto: "actividad.cambios" },
  ];

  // Por debajo de 1280 px el inspector y el panel lateral se pliegan (UI-DEC-003).
  const ANCHO_PLEGADO = 1280;
  let estrecha = $state(false);
  let actividad = $state<Actividad>("explorador");
  let lateralAbierto = $state(true);
  let preferenciasAbierta = $state(false);
  let devolverFoco: (() => void) | null = null;

  // En 001 no hay selección: el inspector existe plegado hasta que una vista lo use.
  let inspectorAbierto = $state(false);
  const lateralVisible = $derived(lateralAbierto);
  const inspectorVisible = $derived(inspectorAbierto && !estrecha);

  function elegirActividad(id: Actividad) {
    if (actividad === id && lateralVisible) {
      lateralAbierto = false;
      return;
    }
    actividad = id;
    lateralAbierto = true;
  }

  function abrirPreferencias() {
    if (!preferenciasAbierta) devolverFoco = foco.recordarOrigen();
    preferenciasAbierta = true;
  }

  function cerrarPreferencias() {
    preferenciasAbierta = false;
    const devolver = devolverFoco;
    devolverFoco = null;
    queueMicrotask(() => (devolver ? devolver() : foco.enfocarRegion("actividades")));
  }

  function alTeclear(e: KeyboardEvent) {
    if (e.ctrlKey && !e.shiftKey && !e.altKey && e.key === ",") {
      e.preventDefault();
      abrirPreferencias();
    }
  }

  function region(node: HTMLElement, p: { id: string; orden: number }) {
    return { destroy: foco.registrarRegion(p.id, node, p.orden) };
  }

  onMount(() => {
    const mq = window.matchMedia(`(max-width: ${ANCHO_PLEGADO - 0.02}px)`);
    const actualizar = () => {
      estrecha = mq.matches;
      if (estrecha) lateralAbierto = false;
    };
    actualizar();
    mq.addEventListener("change", actualizar);
    foco.enfocarRegion("actividades");
    return () => mq.removeEventListener("change", actualizar);
  });
</script>

<svelte:window onkeydown={alTeclear} />

<div
  class="ds-workbench"
  class:ds-workbench--sin-lateral={!lateralVisible}
  class:ds-workbench--sin-inspector={!inspectorVisible}
  class:ds-workbench--sin-inferior={true}
  data-region-contrato="ventana"
>
  <nav class="ds-workbench__actividades ds-glass-inline" aria-label={t("region.actividades")} use:region={{ id: "actividades", orden: 1 }} data-region="UI-REG-002">
    <div class="ds-activitybar">
      {#each ACTIVIDADES as a (a.id)}
        <button
          type="button"
          class="ds-activitybar__boton"
          aria-pressed={lateralVisible && actividad === a.id}
          aria-label={t(a.texto)}
          title={t(a.texto)}
          onclick={() => elegirActividad(a.id)}
        >
          <Icon name={a.icono} />
        </button>
      {/each}
      <div class="ds-activitybar__fin">
        <button
          type="button"
          class="ds-activitybar__boton"
          aria-pressed={preferenciasAbierta}
          aria-label={t("actividad.preferencias")}
          title={`${t("actividad.preferencias")} (Ctrl+,)`}
          aria-keyshortcuts="Control+Comma"
          onclick={abrirPreferencias}
        >
          <Icon name="settings" />
        </button>
      </div>
    </div>
  </nav>

  <aside
    class="ds-workbench__lateral ds-glass-inline"
    aria-label={t("region.panelLateral")}
    hidden={!lateralVisible}
    use:region={{ id: "lateral", orden: 2 }}
    data-region="UI-REG-003"
  >
    <div class="panel">
      <h2 class="panel__titulo">{t(ACTIVIDADES.find((a) => a.id === actividad)!.texto)}</h2>
      <p class="panel__texto">{actividad === "explorador" ? t("panel.sinProyectos") : t("panel.noDisponible")}</p>
    </div>
  </aside>

  <div class="ds-workbench__avisos" data-region="UI-REG-011" role="region" aria-label={t("region.avisos")} hidden={!estado.ilegibles && estado.registro !== "suspendido"}>
    {#if estado.ilegibles}
      <Alert tone="warning" title={t("aviso.ilegibles.titulo")}>
        <p class="aviso__texto">{t("aviso.ilegibles.texto")}</p>
        <Button variant="secondary" size="sm" onclick={() => estado.restablecer()}>{t("aviso.ilegibles.accion")}</Button>
      </Alert>
    {/if}
    {#if estado.registro === "suspendido"}
      <Alert tone="warning" title={t("aviso.registro.titulo")}>{t("aviso.registro.texto")}</Alert>
    {/if}
  </div>

  <div class="ds-workbench__pestanas ds-glass-inline" data-region="UI-REG-004" hidden={!preferenciasAbierta} use:region={{ id: "pestanas", orden: 3 }}>
    <div class="ds-doctabs" role="tablist" aria-label={t("region.pestanas")}>
      {#if preferenciasAbierta}
        <div class="ds-doctab" role="presentation">
          <button type="button" class="ds-doctab__nombre" role="tab" id="pestana-preferencias" aria-selected="true" aria-controls="documento">
            {t("pref.titulo")}
          </button>
          <button type="button" class="ds-doctab__cerrar" aria-label={t("pestana.cerrar", { nombre: t("pref.titulo") })} onclick={cerrarPreferencias}>
            <Icon name="x" />
          </button>
        </div>
      {/if}
    </div>
  </div>

  <main
    id="documento"
    class="ds-workbench__documento"
    aria-label={t("region.documento")}
    use:region={{ id: "documento", orden: 4 }}
    data-region="UI-REG-006"
    role={preferenciasAbierta ? "tabpanel" : undefined}
    aria-labelledby={preferenciasAbierta ? "pestana-preferencias" : undefined}
  >
    {#if preferenciasAbierta}
      <Preferencias {estado} {estrecha} />
    {:else}
      <div class="ds-vacio" data-estado="UI-EST-002">
        <h1 class="vacio__titulo">{t("vacio.titulo")}</h1>
        <div class="ds-vacio__acciones">
          <Button variant="secondary" disabled aria-describedby="vacio-motivo">{t("vacio.bienvenida")}</Button>
          <Button variant="secondary" disabled aria-describedby="vacio-motivo">{t("vacio.abrir")}</Button>
          <Button variant="secondary" disabled aria-describedby="vacio-motivo">{t("vacio.paleta")}</Button>
        </div>
        <p id="vacio-motivo" class="vacio__nota">{t("vacio.noDisponible")}</p>
        <p class="vacio__nota">{t("vacio.ayudaPaleta")}</p>
      </div>
    {/if}
  </main>

  <aside class="ds-workbench__inspector ds-glass-inline" aria-label={t("region.inspector")} hidden={!inspectorVisible} data-region="UI-REG-008">
    <p class="panel__texto">{t("inspector.vacio")}</p>
  </aside>

  <section class="ds-workbench__inferior ds-glass-inline" aria-label={t("region.panelInferior")} hidden data-region="UI-REG-009">
    <p class="panel__texto">{t("inferior.vacio")}</p>
  </section>

  <footer class="ds-workbench__estado" aria-label={t("region.estado")} use:region={{ id: "estado", orden: 5 }} data-region="UI-REG-010">
    <div class="ds-workbench__estado-fin" role="status">
      {#if estado.registro === "suspendido"}
        <span class="estado__indicador"><Icon name="triangle-alert" />{t("estado.registroSuspendido")}</span>
      {/if}
      {#if estado.depuracion}
        <span class="estado__indicador" title={t("estado.depuracionAyuda")} data-indicador="depuracion">
          <Icon name="info" />{t("estado.depuracion")}
        </span>
      {/if}
    </div>
  </footer>
</div>

<style>
  .panel {
    padding: var(--space-3) var(--space-4);
  }
  .panel__titulo {
    margin: 0 0 var(--space-3);
    font-size: var(--text-overline-size);
    font-weight: var(--text-overline-weight);
    text-transform: uppercase;
    color: var(--text-secondary);
  }
  .panel__texto {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .aviso__texto {
    margin: 0 0 var(--space-2);
  }
  .vacio__titulo {
    margin: 0;
    font-size: var(--text-h2-size);
    line-height: var(--text-h2-leading);
    font-weight: var(--text-h2-weight);
  }
  .vacio__nota {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .estado__indicador {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
  }
</style>
