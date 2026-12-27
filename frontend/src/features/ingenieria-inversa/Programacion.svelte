<script lang="ts">
  // Comprobaciones programadas de una conexión (RF-059b, RF-ACL-061): las
  // próximas ejecuciones se muestran en hora local con fecha y zona.
  import Explica from "../ayuda/Explica.svelte";
  import { Button } from "../../design-system";
  import type { ProgramacionEstado } from "../../shared/contratos-ingenieria";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import type { PuertosIngenieria } from "../../shared/puertos-ingenieria";

  interface Props {
    puertos: PuertosIngenieria;
    proyectoId: string;
    conexionId: string;
    /** Clase de producción: las comprobaciones exigen autorización explícita (013, UI-DEC-017). */
    produccion?: boolean;
    /** Se llama tras programar, con el estado y los datos programados. */
    onProgramada?: (estado: ProgramacionEstado, datos: { intervaloMinutos: number; zona: string; alAbrir: boolean }) => void;
  }

  let { puertos, proyectoId, conexionId, produccion = false, onProgramada }: Props = $props();
  const t = usarTraductor().t;

  let intervalo = $state("60");
  let zona = $state("");
  let alAbrir = $state(false);
  let estado = $state<ProgramacionEstado | null>(null);
  let error = $state<string | null>(null);

  async function ejecutar(accion: () => Promise<ProgramacionEstado>, programada = false) {
    try {
      estado = await accion();
      error = null;
      if (programada) onProgramada?.(estado, { intervaloMinutos: Number(intervalo) || 0, zona: zona.trim(), alAbrir });
    } catch (e) {
      error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
    }
  }

  const programar = () =>
    ejecutar(() => puertos.inversa.programar(proyectoId, conexionId, { intervaloMinutos: Number(intervalo) || 0, zona: zona.trim(), alAbrir, produccion }), true);
</script>

<section class="programacion" aria-label={t("ing.prog.titulo")}>
  <div class="con-ayuda"><h3>{t("ing.prog.titulo")}</h3><Explica de="programacion" /></div>
  <label>
    {t("ing.prog.intervalo")}
    <input type="number" min="15" max="10080" bind:value={intervalo} />
  </label>
  <label>
    {t("ing.prog.zona")}
    <input type="text" placeholder="Europe/Madrid" bind:value={zona} />
  </label>
  <label>
    <input type="checkbox" bind:checked={alAbrir} />
    {t("ing.prog.alAbrir")}
  </label>
  <div class="acciones">
    <Button onclick={programar}>{t("ing.prog.guardar")}</Button>
    {#if estado}
      {#if estado.pausada}
        <Button variant="secondary" onclick={() => ejecutar(() => puertos.inversa.reanudar(proyectoId, conexionId))}>{t("ing.prog.reanudar")}</Button>
      {:else}
        <Button variant="secondary" onclick={() => ejecutar(() => puertos.inversa.pausar(proyectoId, conexionId))}>{t("ing.prog.pausar")}</Button>
      {/if}
    {/if}
  </div>
  {#if estado}
    {#if estado.pausada}<p role="status">{t("ing.prog.pausada")}</p>{/if}
    {#if estado.detenidaPorZona}<p role="alert">{t("ing.prog.zonaDetenida")}</p>{/if}
    <h4>{t("ing.prog.proximas")}</h4>
    <ul>
      {#each estado.proximas as p (p.instante)}
        <li>{t("ing.prog.proxima", { local: p.local, zonaLocal: p.zonaLocal, zonaConexion: p.zonaConexion })}</li>
      {/each}
    </ul>
  {/if}
  {#if error}<p role="alert">{t("ing.prog.error", { codigo: error })}</p>{/if}
</section>

<style>
  .programacion {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-3);
    font-size: var(--text-body-size);
  }
  .acciones {
    display: flex;
    gap: var(--space-2);
  }
</style>
