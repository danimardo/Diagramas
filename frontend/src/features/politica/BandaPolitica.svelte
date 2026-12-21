<script lang="ts">
  // Banda de la política de versión mínima (016 T011, RF-ACL-073, RF-130,
  // UI-EST-012): con trabajo en curso avisa de que se puede terminar o
  // cancelar; después, modo restringido persistente. Avisos en texto plano.
  import { Alert } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { EstadoDistribucion } from "../actualizacion/distribucion.svelte";

  interface Props {
    estado: EstadoDistribucion;
  }

  let { estado }: Props = $props();
  const t = usarTraductor().t;
  const politica = $derived(estado.politica);
</script>

{#if politica?.modo === "restringido"}
  {#if politica.enCurso > 0}
    <Alert tone="warning">{t("politica.enCurso", { minima: politica.minima ?? "" })}</Alert>
  {:else}
    <div data-estado="UI-EST-012">
      <Alert tone="danger" title={t("politica.restringido.titulo")}>
        {t("politica.restringido.texto", { version: politica.version, minima: politica.minima ?? "" })}
      </Alert>
    </div>
  {/if}
{/if}
{#each politica?.avisos ?? [] as a, i (i)}
  <Alert tone={a.tipo === "seguridad" ? "warning" : "info"} title={t(a.tipo === "seguridad" ? "politica.aviso.seguridad" : "politica.aviso.incompatibilidad")}>{a.texto}</Alert>
{/each}
