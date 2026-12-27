<script lang="ts">
  // 002 T098 (RF-082): qué referencias de ingeniería no han entrado en una copia
  // y por qué. Lo demás sí está en ella.
  import Explica from "../ayuda/Explica.svelte";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { OmitidoDTO } from "../../shared/contratos-espacio";

  let { archivos }: { archivos: OmitidoDTO[] } = $props();
  const t = usarTraductor().t;
</script>

<div class="con-ayuda"><p>{t("copia.omitidos.texto")}</p><Explica de="omitidas" /></div>
<ul>
  {#each archivos as a (a.ruta)}
    <li>{t(a.motivo === "referencia-ilegible" ? "copia.omitido.ilegible" : "copia.omitido.sinAcceso", { ruta: a.ruta })}</li>
  {/each}
</ul>
