<script lang="ts">
  // Ayuda › Acerca de (001 T053, 016 T017). Producto, versión exacta, licencia
  // y accesos a Novedades y Licencias de terceros (UI-SCR-005, UI-SCR-025).
  // Todo llega incrustado en el binario: no usa la red (HU-016-B).
  import { Button, Dialog, TabPanel, Tabs } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { AcercaDe } from "../../shared/contratos-distribucion";
  import type { PuertosDistribucion } from "../../shared/puertos-distribucion";

  interface Props {
    open: boolean;
    version: string;
    /** Puertos de 016; sin ellos solo se muestra la versión. */
    puertos?: PuertosDistribucion | undefined;
    onDiagnostico?: (() => void) | undefined;
    onBuscarActualizaciones?: (() => void) | undefined;
  }

  let { open = $bindable(), version, puertos, onDiagnostico, onBuscarActualizaciones }: Props = $props();
  const t = usarTraductor().t;

  let datos = $state<AcercaDe | null>(null);
  let fallo = $state(false);
  let pestana = $state("informacion");

  $effect(() => {
    if (!open || !puertos || datos) return;
    fallo = false;
    puertos.acercaDe().then(
      (d) => (datos = d),
      () => (fallo = true),
    );
  });

  const pestanas = $derived([
    { value: "informacion", label: t("acerca.pestana.informacion") },
    { value: "novedades", label: t("acerca.pestana.novedades"), disabled: !datos },
    { value: "licencias", label: t("acerca.pestana.licencias"), disabled: !datos },
  ]);
</script>

<Dialog bind:open title={t("acerca.titulo")} closeLabel={t("acerca.cerrar")} size={puertos ? "lg" : "sm"}>
  {#if puertos}
    <Tabs items={pestanas} bind:value={pestana}>
      <TabPanel value="informacion">
        <div class="info">
          <p class="producto">{t("acerca.producto")}</p>
          <p class="version">{t("acerca.version", { version })}</p>
          <p class="version">{t("acerca.licencia", { licencia: datos?.licencia ?? "Apache-2.0" })}</p>
          {#if fallo}
            <p class="aviso" role="status">{t("acerca.error")}</p>
          {:else if !datos}
            <p class="version" role="status">{t("acerca.cargando")}</p>
          {/if}
          <div class="enlaces">
            {#if onBuscarActualizaciones}
              <Button variant="secondary" size="sm" onclick={onBuscarActualizaciones}>{t("acerca.buscarActualizaciones")}</Button>
            {/if}
            {#if onDiagnostico}
              <Button variant="secondary" size="sm" onclick={onDiagnostico}>{t("acerca.diagnostico")}</Button>
            {/if}
          </div>
        </div>
      </TabPanel>
      <TabPanel value="novedades">
        <div class="largo" tabindex="-1">
          {#each datos?.novedades ?? [] as n (n.version)}
            <section>
              <h3 class="novedad">{t("acerca.novedad", { version: n.version })}</h3>
              {#if n.fecha}<p class="fecha">{n.fecha}</p>{/if}
              <pre class="texto">{n.texto}</pre>
            </section>
          {:else}
            <p class="version">{t("acerca.sinNovedades")}</p>
          {/each}
        </div>
      </TabPanel>
      <TabPanel value="licencias">
        <div class="largo">
          {#if (datos?.licencias.length ?? 0) === 0}
            <p class="version">{t("acerca.sinLicencias")}</p>
          {:else}
            <p class="version">{t("acerca.licenciasTotal", { n: datos?.licencias.length ?? 0 })}</p>
            {#each datos?.licencias ?? [] as l (l.ecosistema + l.nombre + l.version)}
              <details>
                <summary>{t("acerca.componente", { nombre: l.nombre, version: l.version, licencia: l.licencia })}</summary>
                <pre class="texto">{l.texto ?? ""}</pre>
              </details>
            {/each}
          {/if}
        </div>
      </TabPanel>
    </Tabs>
  {:else}
    <p class="version">{t("acerca.version", { version })}</p>
  {/if}
  <div class="acciones">
    <Button variant="secondary" onclick={() => (open = false)}>{t("acerca.cerrar")}</Button>
  </div>
</Dialog>

<style>
  .info {
    display: grid;
    gap: var(--space-2);
    padding-top: var(--space-3);
  }
  .producto {
    margin: 0;
    font-weight: 600;
  }
  .version,
  .aviso {
    margin: 0;
    color: var(--text-secondary);
  }
  .enlaces {
    display: flex;
    gap: var(--space-2);
    margin-top: var(--space-2);
  }
  .largo {
    max-height: 50vh;
    overflow: auto;
    padding-top: var(--space-3);
  }
  .novedad {
    margin: var(--space-3) 0 var(--space-1);
    font-size: var(--text-body-size);
  }
  .fecha {
    margin: 0 0 var(--space-1);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .texto {
    margin: 0;
    white-space: pre-wrap;
    font-family: var(--font-mono, monospace);
    font-size: var(--text-body-sm-size);
  }
  summary {
    cursor: pointer;
    padding: var(--space-1) 0;
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    margin-top: var(--space-4);
  }
</style>
