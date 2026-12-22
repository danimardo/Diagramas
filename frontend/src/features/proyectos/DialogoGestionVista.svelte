<script lang="ts">
  // 014 · UI-DEC-021: renombrar una vista guardada o confirmar su borrado (RF-061c).
  // Se monta al pedir la acción y se desmonta al cerrar.
  import { Button, Dialog } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";

  interface Props {
    accion: "renombrar" | "borrar";
    nombre: string;
    soloLectura: boolean;
    /** Hace la acción; `nombre` es el nuevo, ya recortado. */
    onConfirmar: (nombre: string) => Promise<void>;
    onCerrar: () => void;
  }
  let { accion, nombre, soloLectura, onConfirmar, onCerrar }: Props = $props();
  const t = usarTraductor().t;

  const CONOCIDOS: Record<string, ClaveTexto> = {
    "DBML-VISTA-NOMBRE-VACIO": "explorador.vista.error.vacio",
    "DBML-VISTA-DESCONOCIDA": "explorador.vista.error.desconocida",
    "DOC-SOLO-LECTURA": "explorador.vista.error.soloLectura",
    "POL-RESTRINGIDO": "explorador.vista.error.restringido",
  };

  // svelte-ignore state_referenced_locally
  let nuevo = $state(nombre);
  let codigo = $state("");
  let ocupado = $state(false);
  let campo = $state<HTMLInputElement>();
  let cuerpo = $state<HTMLElement>();

  const mensaje = $derived.by(() => {
    if (soloLectura) return t("explorador.vista.error.soloLectura");
    if (codigo === "") return "";
    const clave = CONOCIDOS[codigo];
    return clave ? t(clave) : t("explorador.vista.error.otro", { codigo });
  });

  // El diálogo enfoca su botón de cerrar al abrir; aquí el foco va al nombre o a «Cancelar».
  $effect(() => {
    const id = setTimeout(() => {
      if (accion === "renombrar") campo?.select();
      (accion === "renombrar" ? campo : cuerpo?.querySelector<HTMLElement>("[data-cancelar]"))?.focus();
    });
    return () => clearTimeout(id);
  });

  async function confirmar() {
    if (ocupado || soloLectura) return;
    const limpio = nuevo.trim();
    if (accion === "renombrar" && limpio === "") {
      codigo = "DBML-VISTA-NOMBRE-VACIO";
      return;
    }
    ocupado = true;
    codigo = "";
    try {
      await onConfirmar(limpio);
      onCerrar();
    } catch (e) {
      codigo = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
    } finally {
      ocupado = false;
    }
  }
</script>

<Dialog open title={t(accion === "renombrar" ? "explorador.vista.renombrar.titulo" : "explorador.vista.borrar.titulo")} closeLabel={t("explorador.vista.cerrar")} onClose={onCerrar} size="sm">
  <form
    bind:this={cuerpo}
    onsubmit={(e) => {
      e.preventDefault();
      void confirmar();
    }}
  >
    {#if accion === "renombrar"}
      <label class="campo">
        <span>{t("dbml.dialogo.nombre")}</span>
        <input type="text" bind:this={campo} bind:value={nuevo} maxlength="128" />
      </label>
    {:else}
      <p>{t("explorador.vista.borrar.pregunta", { nombre })}</p>
    {/if}
    {#if mensaje}<p class="error" role="alert">{mensaje}</p>{/if}
    <div class="acciones">
      <Button variant="secondary" data-cancelar onclick={onCerrar}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant={accion === "borrar" ? "danger" : "primary"} disabled={ocupado || soloLectura}>
        {t(accion === "renombrar" ? "explorador.vista.renombrar.confirmar" : "explorador.vista.borrar.confirmar")}
      </Button>
    </div>
  </form>
</Dialog>

<style>
  .campo {
    display: grid;
    gap: var(--space-1);
  }
  .error {
    color: var(--text-primary);
    font-weight: var(--text-label-weight);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-4);
  }
</style>
