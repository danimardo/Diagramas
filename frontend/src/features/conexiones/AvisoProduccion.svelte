<script lang="ts">
  // Aviso previo a una conexión manual a producción: identifica la conexión y
  // el entorno antes de abrirla (CA-CONEX-05). Cerrar el diálogo es cancelar.
  import { Button, Dialog } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { GuardaProduccion } from "./guarda.svelte";
  import Insignia from "./Insignia.svelte";

  let { guarda }: { guarda: GuardaProduccion } = $props();
  const t = usarTraductor().t;

  const p = $derived(guarda.pendiente);
  const destino = $derived.by(() => {
    const x = p?.conexion.parametros;
    return [x?.servidor ?? x?.ruta ?? x?.dsn ?? x?.controlador, x?.base].filter(Boolean).join(" · ");
  });
</script>

<Dialog
  bind:open={
    () => p !== null,
    (abierto) => {
      if (!abierto) guarda.responder(false);
    }
  }
  title={t("cx.avisoPro.titulo")}
  closeLabel={t("comun.cancelar")}
  size="sm"
>
  <p>{t("cx.avisoPro.texto", { nombre: p?.conexion.nombre ?? "" })}</p>
  <p class="entorno"><Insignia categoria={p?.categoria} /> <span>{destino}</span></p>
  <div class="acciones">
    <Button variant="secondary" onclick={() => guarda.responder(false)}>{t("comun.cancelar")}</Button>
    <Button variant="primary" onclick={() => guarda.responder(true)}>{t("cx.avisoPro.conectar")}</Button>
  </div>
</Dialog>

<style>
  .entorno {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-2);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
