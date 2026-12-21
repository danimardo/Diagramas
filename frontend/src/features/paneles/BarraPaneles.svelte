<script lang="ts">
  // 005 · Menú «Distribución» del área de documento (RF-017, UI-SPEC T4):
  // dividir, mover el lienzo a otra ventana, maximizar y distribuciones con
  // nombre. Todo se puede hacer con el teclado.
  import { Button } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import MenuBarra from "../lienzo/MenuBarra.svelte";
  import type { Disposicion } from "./disposicion.svelte";

  interface Props {
    disposicion: Disposicion;
    /** Abre el lienzo en otra ventana nativa. Sin función, la acción queda deshabilitada con su motivo. */
    onVentanaNueva?: (() => void) | undefined;
    /** El sistema no pudo abrir la ventana. */
    fallo?: boolean;
    onGuardado: () => void;
  }
  let { disposicion, onVentanaNueva, fallo = false, onGuardado }: Props = $props();
  const t = usarTraductor().t;
  let nombrando = $state(false);
  let nombre = $state("");

  const opciones = $derived([
    { id: "dividir:horizontal", texto: t("paneles.dividirDerecha") },
    { id: "dividir:vertical", texto: t("paneles.dividirAbajo") },
    { id: "unir", texto: t("paneles.unir"), deshabilitada: disposicion.paneles.length < 2, motivo: t("paneles.unirNoDisponible") },
    { id: "ventana", texto: t("paneles.ventanaNueva"), deshabilitada: !onVentanaNueva || disposicion.externas.includes("lienzo"), motivo: t(disposicion.externas.includes("lienzo") ? "paneles.lienzoExterno" : "paneles.ventanaNoDisponible") },
    { id: "maximizar", texto: disposicion.maximizado ? t("paneles.restaurar") : t("paneles.maximizar") },
    { id: "guardar", texto: t("paneles.guardar") },
    ...disposicion.guardadas.map((g) => ({ id: `usar:${g.nombre}`, texto: t("paneles.aplicar", { nombre: g.nombre }) })),
    { id: "restablecer", texto: t("paneles.restablecer") },
  ]);

  function elegir(id: string) {
    if (id.startsWith("dividir:")) disposicion.dividir(id.slice(8) as "horizontal" | "vertical");
    else if (id === "unir") disposicion.unir();
    else if (id === "ventana") onVentanaNueva?.();
    else if (id === "maximizar") disposicion.alternarMaximizado();
    else if (id === "guardar") nombrando = true;
    else if (id.startsWith("usar:")) disposicion.aplicar(id.slice(5));
    else if (id === "restablecer") disposicion.restablecer();
  }
  function guardar() {
    if (disposicion.guardar(nombre)) {
      nombrando = false;
      nombre = "";
      onGuardado();
    }
  }
</script>

<div class="paneles" role="toolbar" aria-label={t("paneles.menu")}>
  <MenuBarra id="paneles-menu" etiqueta={t("paneles.menu")} {opciones} onElegir={elegir} />
  {#if disposicion.externas.includes("lienzo")}
    <span class="paneles__externo" role="status">{t("paneles.lienzoExterno")}</span>
    <Button variant="secondary" size="sm" onclick={() => disposicion.traerDeVentana("lienzo")}>{t("paneles.traer")}</Button>
  {/if}
  {#if fallo}<span class="paneles__externo" role="alert">{t("paneles.ventanaFallo")}</span>{/if}
  {#if nombrando}
    <form
      class="paneles__nombre"
      onsubmit={(e) => {
        e.preventDefault();
        guardar();
      }}
    >
      <input type="text" aria-label={t("paneles.nombre")} maxlength="60" bind:value={nombre} />
      <Button variant="secondary" size="sm" type="submit" disabled={!nombre.trim()}>{t("paneles.guardarAccion")}</Button>
    </form>
  {/if}
</div>

<style>
  .paneles {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-1) var(--space-2);
  }
  .paneles__externo {
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .paneles__nombre {
    display: flex;
    gap: var(--space-1);
  }
</style>
