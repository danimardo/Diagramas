<script lang="ts">
  // 005 T012 · Raíz de la segunda ventana (/?ventana=lienzo): solo el lienzo del
  // documento activo de la principal (RF-017). No edita texto ni pide escenas.
  import { onMount } from "svelte";
  import { fijarAyudasSistema } from "./design-system";
  import VentanaLienzo from "./features/paneles/VentanaLienzo.svelte";
  import { EnlaceLienzo } from "./features/paneles/enlace.svelte";
  import { fijarRendimiento, GestorRendimiento } from "./features/rendimiento/rendimiento.svelte";
  import { aplicarAtributos, conEfectosReducidos } from "./shared/apariencia";
  import { crearEstado } from "./shared/estado.svelte";
  import { crearGestorFoco, fijarGestorFoco } from "./shared/focus";
  import { crearTraductor, fijarTraductor } from "./shared/i18n/index.svelte";
  import { fijarPuertos, type Puertos } from "./shared/puertos";
  import type { PuertosEscena } from "./shared/puertos-escena";
  import { fijarPuertosLienzo, type PuertosLienzo } from "./shared/puertos-lienzo";
  import { fijarPuertosModelo, type PuertosModelo } from "./shared/puertos-modelo";
  import type { PuertosRendimiento } from "./shared/puertos-rendimiento";
  import type { PuertosVentanaLienzo } from "./shared/puertos-ventana-lienzo";
  import type { PuertosIngenieria } from "./shared/puertos-ingenieria";

  interface Props {
    puertos: Puertos;
    puertosEscena: PuertosEscena;
    puertosLienzo: PuertosLienzo;
    puertosModelo: PuertosModelo;
    puertosRendimiento: PuertosRendimiento;
    puertosVentanaLienzo: PuertosVentanaLienzo;
    /** 014 · Vistas de la base en el diagrama. */
    puertosIngenieria?: PuertosIngenieria | undefined;
  }
  let props: Props = $props();
  // Los puertos no cambian durante la vida de la ventana.
  const { puertos, puertosEscena, puertosLienzo, puertosModelo, puertosRendimiento, puertosVentanaLienzo, puertosIngenieria } = (() => props)();
  fijarPuertos(puertos);
  fijarPuertosLienzo(puertosLienzo);
  fijarPuertosModelo(puertosModelo);
  const rendimiento = new GestorRendimiento(puertosRendimiento);
  fijarRendimiento(rendimiento);
  const enlace = new EnlaceLienzo(puertosVentanaLienzo, "lienzo");
  const estado = crearEstado(puertos);
  const i18n = crearTraductor("es");
  fijarTraductor(i18n);
  fijarAyudasSistema(() => ({ cerrarDialogo: i18n.t("tip.cerrarDialogo"), cerrarAviso: i18n.t("tip.cerrarAviso") }));
  const foco = crearGestorFoco(document);
  fijarGestorFoco(foco);

  $effect(() => {
    i18n.fijar(estado.idioma);
    document.documentElement.lang = estado.idioma;
    document.title = i18n.t("paneles.ventanaTitulo");
  });
  $effect(() => aplicarAtributos(document.documentElement, conEfectosReducidos(estado.atributos, rendimiento.de(enlace.estado.documentoId).activo)));

  onMount(() => {
    foco.conectar();
    const recargar = () => void estado.cargar(); // las preferencias se cambian en la principal
    window.addEventListener("focus", recargar);
    const liberar = [enlace.conectar(), rendimiento.conectar(), puertos.sistema.alCambiarApariencia(recargar)];
    recargar();
    return () => {
      window.removeEventListener("focus", recargar);
      liberar.forEach((f) => f());
      foco.desconectar();
    };
  });
</script>

{#if estado.cargado}
  <VentanaLienzo {enlace} {puertosEscena} {puertosVentanaLienzo} {rendimiento} {puertosIngenieria} />
{/if}
