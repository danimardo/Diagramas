<script lang="ts">
  // UI-SCR-027 · Credenciales. Solo se abre por acción de la persona (RF-CRED-06).
  // «Solo esta sesión» empieza seleccionado y «Guardar en el almacén de Windows»
  // desmarcado. Si el almacén rechaza guardar, esa opción queda deshabilitada
  // con su motivo y el secreto sigue solo en la sesión. El secreto no se
  // muestra, no se registra y se vacía al cerrar.
  import { Button, Dialog, Input, Radio } from "../../design-system";
  import type { Conexion } from "../../shared/contratos-conexiones";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { PuertosConexiones } from "../../shared/puertos-conexiones";
  import { codigoDe } from "./estado.svelte";
  import { textoDeError } from "./textos";
  import { FalloDominio } from "../../shared/puertos";

  interface Props {
    open: boolean;
    conexion: Conexion | undefined;
    puertos: PuertosConexiones;
    onDadas?: (conexionId: string) => void;
  }

  let { open = $bindable(), conexion, puertos, onDadas }: Props = $props();
  const t = usarTraductor().t;

  let secreto = $state("");
  let guardar = $state(false);
  let almacenNoDisponible = $state(false);
  let error = $state<string | null>(null);
  let trabajando = $state(false);
  let campo = $state<HTMLInputElement | undefined>();

  $effect(() => {
    if (open) {
      secreto = "";
      guardar = false;
      error = null;
    } else {
      secreto = "";
    }
  });

  async function dar() {
    if (!conexion?.id || secreto === "") return;
    trabajando = true;
    error = null;
    try {
      await puertos.credenciales(conexion.id, secreto, guardar);
      onDadas?.(conexion.id);
      open = false;
    } catch (e) {
      const codigo = codigoDe(e);
      if (codigo === "CRED-ALMACEN-NO-DISPONIBLE") {
        // El secreto quedó en la sesión: se anuncia y se deja de ofrecer el almacén.
        almacenNoDisponible = true;
        guardar = false;
        onDadas?.(conexion.id);
        error = "CRED-ALMACEN-NO-DISPONIBLE";
      } else error = e instanceof FalloDominio ? codigo : "APP-ERROR-DESCONOCIDO";
    } finally {
      secreto = "";
      trabajando = false;
    }
  }
</script>

<Dialog bind:open title={t("cx.cred.titulo", { nombre: conexion?.nombre ?? "" })} closeLabel={t("comun.cancelar")} size="sm">
  <form
    onsubmit={(e) => {
      e.preventDefault();
      void dar();
    }}
  >
    <p class="texto">{t("cx.cred.ayuda")}</p>
    {#if conexion?.parametros.usuario}<p class="texto">{t("cx.cred.usuario", { usuario: conexion.parametros.usuario })}</p>{/if}
    <label class="campo">
      <span>{t("cx.cred.secreto")}</span>
      <Input bind:ref={campo} type="password" bind:value={secreto} autocomplete="off" spellcheck={false} required />
    </label>
    <fieldset class="opciones">
      <legend>{t("cx.cred.donde")}</legend>
      <Radio name="cred-donde" value="sesion" label={t("cx.cred.sesion")} checked={!guardar} onchange={() => (guardar = false)} />
      <Radio name="cred-donde" value="almacen" label={t("cx.cred.almacen")} checked={guardar} disabled={almacenNoDisponible} onchange={() => (guardar = true)} aria-describedby={almacenNoDisponible ? "cred-motivo" : undefined} />
      {#if almacenNoDisponible}<p id="cred-motivo" class="texto">{t("cx.cred.almacenNoDisponible")}</p>{/if}
    </fieldset>
    {#if error}<p role="alert" class="error">{textoDeError(t, error)}</p>{/if}
    <div class="acciones">
      <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant="primary" disabled={trabajando || secreto === ""}>{t("cx.cred.dar")}</Button>
    </div>
  </form>
</Dialog>

<style>
  .texto {
    margin: 0 0 var(--space-2);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .campo {
    display: grid;
    gap: var(--space-1);
    margin-bottom: var(--space-3);
  }
  .opciones {
    display: grid;
    gap: var(--space-2);
    border: 0;
    margin: 0;
    padding: 0;
  }
  .opciones legend {
    margin-bottom: var(--space-2);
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
