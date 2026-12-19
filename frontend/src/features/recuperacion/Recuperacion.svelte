<script lang="ts">
  // UI-SCR-011 · Recuperación (UI-DEC-005, RF-090): cada archivo con su
  // estado verificado y solo las acciones verificables.
  import { onMount } from "svelte";
  import { Alert, Button } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { PendienteDTO } from "../../shared/contratos-espacio";
  import { FalloDominio } from "../../shared/puertos";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";
  import type { Espacio } from "../proyectos/espacio.svelte";

  interface Props {
    espacio: Espacio;
  }

  let { espacio }: Props = $props();
  const t = usarTraductor().t;
  const p = usarPuertosEspacio();
  let pendientes = $state<PendienteDTO[]>([]);
  let error = $state<string | null>(null);

  async function cargar() {
    pendientes = await espacio.comprobarRecuperacion();
  }

  async function resolver(op: PendienteDTO, accion: string) {
    error = null;
    try {
      await p.recuperacion.resolver(op.id, accion);
    } catch (e) {
      error = t("operacion.error", { codigo: e instanceof FalloDominio ? e.codigo : "APP-ERROR" });
    }
    await cargar();
    for (const d of espacio.documentos.filter((x) => x.proyectoId === op.proyectoId)) await espacio.abrirDocumento({ documentoId: d.id });
  }

  onMount(cargar);
</script>

<section class="recuperacion" aria-labelledby="recuperacion-titulo">
  <h1 id="recuperacion-titulo" class="titulo">{t("recuperacion.titulo")}</h1>
  <div role="status">{#if error}<Alert tone="danger">{error}</Alert>{/if}</div>
  {#if pendientes.length === 0}
    <p class="nota">{t("recuperacion.vacia")}</p>
  {/if}
  {#each pendientes as op (op.id)}
    <article class="operacion" aria-label={t("recuperacion.operacion", { tipo: op.tipo, fecha: op.creada })}>
      <h2 class="operacion__titulo">{t("recuperacion.operacion", { tipo: op.tipo, fecha: op.creada })}</h2>
      <ul class="elementos">
        {#each op.elementos as e (e.documentoId)}
          <li><span>{e.ruta}</span> <span class="nota">{t(`recuperacion.situacion.${e.situacion}` as ClaveTexto)}</span></li>
        {/each}
      </ul>
      <div class="acciones">
        {#each op.opciones as o (o)}
          <Button size="sm" variant={o === "manual" ? "secondary" : "primary"} onclick={() => resolver(op, o)}>{t(`recuperacion.${o}` as ClaveTexto)}</Button>
        {/each}
      </div>
    </article>
  {/each}
</section>

<style>
  .recuperacion {
    display: grid;
    gap: var(--space-4);
    padding: var(--space-6);
  }
  .titulo {
    margin: 0;
    font-size: var(--text-h2-size);
    font-weight: var(--text-h2-weight);
  }
  .operacion {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-3);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }
  .operacion__titulo {
    margin: 0;
    font-size: var(--text-body-size);
  }
  .elementos {
    margin: 0;
    padding-inline-start: var(--space-4);
  }
  .acciones {
    display: flex;
    gap: var(--space-2);
  }
  .nota {
    margin: 0;
    color: var(--text-secondary);
  }
</style>
