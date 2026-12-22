<script lang="ts">
  // Barra de estado: entorno de la conexión activa con icono, etiqueta y
  // nombre (RF-CONEX-02). Cambia al cambiar de conexión y se distingue sin color.
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { EstadoConexiones } from "./estado.svelte";
  import Insignia from "./Insignia.svelte";

  interface Props {
    estado: EstadoConexiones;
  }

  let { estado }: Props = $props();
  const t = usarTraductor().t;
</script>

{#if estado.activa && estado.categoriaActiva}
  <span class="entorno" data-indicador="entorno" title={t("cx.activa", { nombre: estado.activa.nombre })}>
    <Insignia categoria={estado.categoriaActiva} />
    <span class="entorno__conexion">{estado.activa.nombre}</span>
  </span>
{/if}

<style>
  .entorno {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
  }
  .entorno__conexion {
    color: var(--text-secondary);
  }
</style>
