<script lang="ts">
  // 014 RF-058 · UI-DEC-024: avisa de que la importación del documento conserva
  // las definiciones SQL completas y permite retirarlas, con confirmación. No
  // consulta la base: funciona sin conexión.
  import { Button, Dialog } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import type { PuertosIngenieria } from "../../shared/puertos-ingenieria";

  interface Props {
    puertos: PuertosIngenieria;
    documentoId: string;
  }

  let { puertos, documentoId }: Props = $props();
  const t = usarTraductor().t;

  let cantidad = $state(0);
  let retiradas = $state(false);
  let confirmar = $state(false);
  let error = $state<string | null>(null);

  const codigo = (e: unknown) => (e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO");
  // Un documento que no viene de una importación no tiene nada que mostrar.
  const SIN_NADA = ["RI-SIN-IMPORTACION", "RI-NO-DISPONIBLE"];

  $effect(() => {
    const id = documentoId;
    cantidad = 0;
    retiradas = false;
    confirmar = false;
    error = null;
    void puertos.inversa
      .definiciones(id)
      .then((d) => {
        if (id === documentoId) cantidad = d.conservadas ? d.cantidad : 0;
      })
      .catch((e) => {
        if (id === documentoId && !SIN_NADA.includes(codigo(e))) error = codigo(e);
      });
  });

  async function retirar() {
    confirmar = false;
    error = null;
    const id = documentoId;
    try {
      const d = await puertos.inversa.retirarDefiniciones(id);
      if (id !== documentoId) return;
      cantidad = d.conservadas ? d.cantidad : 0;
      retiradas = !d.conservadas;
    } catch (e) {
      if (id === documentoId) error = codigo(e);
    }
  }
</script>

{#if cantidad > 0 || retiradas || error}
  <section class="definiciones" aria-label={t("ing.def.titulo")}>
    <h3>{t("ing.def.titulo")}</h3>
    {#if cantidad > 0}
      <p>{t("ing.def.conservadas", { n: cantidad })}</p>
      <Button variant="secondary" onclick={() => (confirmar = true)}>{t("ing.def.retirar")}</Button>
    {/if}
    {#if retiradas}<p role="status">{t("ing.def.retiradas")}</p>{/if}
    {#if error}<p role="alert">{t("av.error", { codigo: error })}</p>{/if}
  </section>
{/if}

<Dialog bind:open={confirmar} title={t("ing.def.confirmar.titulo")} closeLabel={t("comun.cancelar")} size="sm">
  <p>{t("ing.def.confirmar.texto")}</p>
  <div class="acciones">
    <Button variant="secondary" onclick={() => (confirmar = false)}>{t("comun.cancelar")}</Button>
    <Button variant="primary" onclick={retirar}>{t("ing.def.confirmar")}</Button>
  </div>
</Dialog>

<style>
  .definiciones {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-3);
    font-size: var(--text-body-size);
    justify-items: start;
  }
  h3,
  p {
    margin: 0;
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-4);
  }
</style>
