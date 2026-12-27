<script lang="ts">
  // 005 T012 · Contenido de la segunda ventana: el lienzo del documento activo
  // de la principal. Lee la última escena de Go; pedir otra cancelaría la de la
  // ventana principal.
  import { onMount, untrack } from "svelte";
  import { Button } from "../../design-system";
  import { resultadoEscenaDTO, type EscenaDTO } from "../../shared/contratos-escena";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { PuertosEscena } from "../../shared/puertos-escena";
  import { usarPuertosEdicion } from "../../shared/puertos-edicion";
  import type { PuertosIngenieria } from "../../shared/puertos-ingenieria";
  import { usarPuertosLienzo } from "../../shared/puertos-lienzo";
  import { usarPuertosModelo } from "../../shared/puertos-modelo";
  import type { PuertosVentanaLienzo } from "../../shared/puertos-ventana-lienzo";
  import { GestorDbml } from "../dbml/gestor.svelte";
  import DialogoDiferencias from "../edicion/DialogoDiferencias.svelte";
  import { EstadoEdicion } from "../edicion/edicion.svelte";
  import Cinta from "../cinta/Cinta.svelte";
  import LienzoDbml from "../dbml/LienzoDbml.svelte";
  import Lienzo from "../escena/Lienzo.svelte";
  import { GestorLienzo } from "../lienzo/gestor.svelte";
  import LienzoVisual from "../lienzo/LienzoVisual.svelte";
  import { ControlesLienzo } from "../lienzo/controles.svelte";
  import type { Lenguaje } from "../lienzo/extensiones";
  import type { GestorRendimiento } from "../rendimiento/rendimiento.svelte";
  import type { EnlaceLienzo } from "./enlace.svelte";

  interface Props {
    enlace: EnlaceLienzo;
    puertosEscena: PuertosEscena;
    puertosVentanaLienzo: PuertosVentanaLienzo;
    rendimiento: GestorRendimiento;
    /** 014 · Vistas de la base en el diagrama; ausente en el arnés aislado. */
    puertosIngenieria?: PuertosIngenieria | undefined;
  }
  let { enlace, puertosEscena, puertosVentanaLienzo, rendimiento, puertosIngenieria }: Props = $props();
  const t = usarTraductor().t;
  const controles = new ControlesLienzo();
  const lienzos = new GestorLienzo(usarPuertosLienzo()!);
  const puertosEdicion = usarPuertosEdicion();
  const edicion = puertosEdicion ? new EstadoEdicion(puertosEdicion) : null;
  const modelos = new GestorDbml(usarPuertosModelo()!, (() => puertosIngenieria?.inversa)());
  untrack(() => enlace.vincularModelos((id) => modelos.existente(id)));

  let escena = $state.raw<EscenaDTO | null>(null);
  const documentoId = $derived(enlace.estado.documentoId);
  const lenguaje = $derived(enlace.estado.lenguaje as Lenguaje);
  const visible = $derived(escena && escena.documentoId === documentoId ? escena : null);
  const lienzo = $derived(documentoId ? lienzos.de(documentoId) : null);
  const dbml = $derived(lienzo && lenguaje === "dbml" ? modelos.de(documentoId, lienzo.seleccion) : null);
  $effect(() => {
    const l = lienzo;
    untrack(() => enlace.vincular(l));
  });

  let turno = 0;
  async function leer(id: string) {
    const n = ++turno;
    try {
      const r = resultadoEscenaDTO.parse(await puertosVentanaLienzo.escena(id));
      if (n === turno && r.escena) {
        escena = r.escena;
        void rendimiento.consultar(id);
      }
    } catch {
      /* el documento se cerró: el siguiente estado lo retira */
    }
  }
  $effect(() => {
    const id = documentoId;
    if (id) untrack(() => void leer(id));
  });
  onMount(() => puertosEscena.alEscenaLista((e) => e.documentoId === documentoId && void leer(documentoId)));
</script>

<main class="ventana" data-ventana="lienzo" aria-label={t("ventanaLienzo.region")}>
  <header class="ventana__barra">
    <Button variant="secondary" size="sm" onclick={() => void enlace.cerrar()}>{t("ventanaLienzo.volver")}</Button>
  </header>
  {#if visible && lienzo}
    <Cinta {controles} lienzo={{ estado: lienzo, escena: dbml?.escenaVista ?? visible, lenguaje, soloLectura: enlace.estado.soloLectura, dbml: dbml ?? undefined }} />
  {/if}
  <div class="ventana__cuerpo">
    {#if visible && lienzo}
      {#key documentoId}
        <Lienzo
          vista={{ escena: visible, obsoleta: visible.estado === "obsoleta", progreso: false, actividad: "terminada", diagnosticos: [], primerError: null, demasiadoGrande: false, fallo: null }}
          onIrAlError={() => {}}
        >
          {#snippet escena(e)}
            {#if dbml}
              <LienzoDbml {dbml} estado={lienzo} escena={e} soloLectura={enlace.estado.soloLectura} {controles} />
            {:else}
              <LienzoVisual estado={lienzo} escena={e} {lenguaje} soloLectura={enlace.estado.soloLectura} {edicion} {controles} />
            {/if}
          {/snippet}
        </Lienzo>
      {/key}
    {:else}
      <p class="ventana__vacia" role="status">{t("ventanaLienzo.vacia")}</p>
    {/if}
  </div>
  {#if edicion}
    <DialogoDiferencias estado={edicion} nombreDe={() => t("ventanaLienzo.region")} />
  {/if}
</main>

<style>
  .ventana {
    display: flex;
    flex-direction: column;
    height: 100vh;
    background: var(--surface);
  }
  .ventana__barra {
    display: flex;
    justify-content: flex-end;
    padding: var(--space-1) var(--space-2);
    border-bottom: 1px solid var(--border);
  }
  .ventana__cuerpo {
    flex: 1;
    min-height: 0;
  }
  .ventana__vacia {
    padding: var(--space-4);
    color: var(--text-secondary);
  }
</style>
