<script lang="ts">
  // UI-SCR-012 · Acceso del proyecto (RF-022): lectura y escritura separadas;
  // se recuerdan solo en este equipo. La escritura exige la lectura.
  import { Button, Checkbox, Dialog } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { ProyectoDTO } from "../../shared/contratos-espacio";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";
  import type { Espacio } from "./espacio.svelte";

  interface Props {
    open: boolean;
    proyecto: ProyectoDTO;
    espacio: Espacio;
  }

  let { open = $bindable(), proyecto, espacio }: Props = $props();
  const t = usarTraductor().t;
  const p = usarPuertosEspacio();
  let lectura = $state(false);
  let escritura = $state(false);
  // Hasta conocer los permisos actuales no se marca ni se aplica: aplicar el
  // estado inicial (todo desmarcado) revocaría la confianza (UI-TEST-009).
  let cargado = $state(false);
  // Solo una apertura nueva o un proyecto distinto releen los permisos: una
  // copia nueva del mismo proyecto no pisa lo que la persona ya marcó.
  const id = $derived(proyecto.id);
  let consulta = 0;

  $effect(() => {
    if (!open) return;
    const n = ++consulta;
    cargado = false;
    void p.proyectos.acceso(id).then(
      (a) => {
        if (n !== consulta) return;
        const r = a.recursos.find((x) => x.recurso === "proyecto");
        lectura = r?.lectura ?? false;
        escritura = r?.escritura ?? false;
        cargado = true;
      },
      () => {
        if (n !== consulta) return;
        lectura = false;
        escritura = false;
        cargado = true;
      },
    );
  });

  async function aplicar() {
    if (!cargado) return;
    await espacio.conceder(proyecto.id, "proyecto", lectura || escritura, escritura);
    open = false;
  }
</script>

<Dialog bind:open title={t("acceso.titulo", { nombre: proyecto.nombre })} closeLabel={t("comun.cancelar")} size="sm">
  <fieldset class="permisos" aria-busy={!cargado}>
    <legend>{t("acceso.recurso")}</legend>
    <Checkbox label={t("acceso.lectura")} bind:checked={lectura} disabled={!cargado || escritura} />
    <Checkbox label={t("acceso.escritura")} bind:checked={escritura} disabled={!cargado} />
  </fieldset>
  <p class="nota">{t("acceso.nota")}</p>
  {#snippet footer()}
    <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
    <Button variant="primary" disabled={!cargado} onclick={aplicar}>{t("acceso.aplicar")}</Button>
  {/snippet}
</Dialog>

<style>
  .permisos {
    display: grid;
    gap: var(--space-2);
    border: 0;
    margin: 0;
    padding: 0;
  }
  .nota {
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
</style>
