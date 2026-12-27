<script lang="ts">
  // UI-SCR-026 · Autorizar comprobaciones en producción (UI-DEC-017, RF-CONEX-03).
  // Muestra a qué se compromete la persona: conexión, entorno con icono y texto,
  // servidor y base, franjas, zona y las tres próximas ejecuciones en hora local
  // con fecha y zona. «Autorizar» queda deshabilitado hasta marcar la casilla.
  import Explica from "../ayuda/Explica.svelte";
  import { Button, Checkbox, Dialog } from "../../design-system";
  import type { Categoria, Conexion } from "../../shared/contratos-conexiones";
  import type { Proxima } from "../../shared/contratos-ingenieria";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { PuertosConexiones } from "../../shared/puertos-conexiones";
  import { codigoDe } from "./estado.svelte";
  import Insignia from "./Insignia.svelte";
  import { textoDeError } from "./textos";

  interface Props {
    open: boolean;
    conexion: Conexion | undefined;
    categoria: Categoria | undefined;
    proyectoId: string;
    /** Descripción de las franjas autorizadas (p. ej. «Cada 1440 min»). */
    franjas: string;
    /** Zona IANA de la conexión; vacía es la del equipo. */
    zona: string;
    proximas: Proxima[];
    puertos: PuertosConexiones;
    onAutorizada?: () => void;
  }

  let { open = $bindable(), conexion, categoria, proyectoId, franjas, zona, proximas, puertos, onAutorizada }: Props = $props();
  const t = usarTraductor().t;

  let acepto = $state(false);
  let error = $state<string | null>(null);
  let trabajando = $state(false);
  const zonaEquipo = Intl.DateTimeFormat().resolvedOptions().timeZone;

  $effect(() => {
    if (open) {
      acepto = false;
      error = null;
    }
  });

  async function autorizar() {
    if (!conexion?.id || !acepto) return;
    trabajando = true;
    try {
      await puertos.autorizar(proyectoId, conexion.id, franjas ? [franjas] : [], zona);
      open = false;
      onAutorizada?.();
    } catch (e) {
      error = codigoDe(e);
    } finally {
      trabajando = false;
    }
  }
</script>

<Dialog bind:open title={t("cx.aut.titulo")} closeLabel={t("comun.cancelar")} size="md">
  <form
    onsubmit={(e) => {
      e.preventDefault();
      void autorizar();
    }}
  >
    <div class="con-ayuda"><span class="texto">{t("ayuda.autorizacion.titulo")}</span><Explica de="autorizacion" /></div>
    <dl class="datos">
      <dt>{t("cx.aut.conexion")}</dt>
      <dd>{conexion?.nombre}</dd>
      <dt>{t("cx.aut.entorno")}</dt>
      <dd><Insignia {categoria} /></dd>
      <dt>{t("cx.aut.destino")}</dt>
      <dd>{conexion?.parametros.servidor ?? conexion?.parametros.ruta ?? conexion?.parametros.dsn ?? ""}{conexion?.parametros.base ? ` · ${conexion.parametros.base}` : ""}</dd>
      <dt>{t("cx.aut.franjas")}</dt>
      <dd>{franjas || t("cx.aut.sinFranjas")}</dd>
      <dt>{t("cx.aut.zona")}</dt>
      <dd>{zona || t("cx.aut.zonaEquipo", { zona: zonaEquipo })}</dd>
    </dl>
    <h3 class="subtitulo">{t("cx.aut.proximas")}</h3>
    {#if proximas.length > 0}
      <ol class="proximas" aria-label={t("cx.aut.proximas")}>
        {#each proximas.slice(0, 3) as p (p.instante)}
          <li>{t("cx.aut.proxima", { local: p.local, zonaLocal: p.zonaLocal })}</li>
        {/each}
      </ol>
    {:else}
      <p class="texto">{t("cx.aut.sinProximas")}</p>
    {/if}
    <Checkbox bind:checked={acepto} label={t("cx.aut.entiendo")} />
    {#if error}<p role="alert" class="error">{textoDeError(t, error)}</p>{/if}
    <div class="acciones">
      <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant="primary" disabled={!acepto || trabajando}>{t("cx.aut.autorizar")}</Button>
    </div>
  </form>
</Dialog>

<style>
  .datos {
    display: grid;
    grid-template-columns: max-content 1fr;
    gap: var(--space-1) var(--space-3);
    margin: 0 0 var(--space-3);
  }
  .datos dt {
    color: var(--text-secondary);
  }
  .datos dd {
    margin: 0;
  }
  .subtitulo {
    margin: 0 0 var(--space-2);
    font-size: var(--text-body-size);
  }
  .proximas {
    margin: 0 0 var(--space-3);
    padding-left: var(--space-5);
  }
  .texto {
    margin: 0 0 var(--space-3);
    color: var(--text-secondary);
  }
  .error {
    margin: var(--space-2) 0 0;
    color: var(--text-danger);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-4);
  }
</style>
