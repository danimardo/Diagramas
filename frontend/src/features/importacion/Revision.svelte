<script lang="ts">
  // Revisión de importación (UI-SCR-022, T4): propuesta con casillas, errores
  // por línea y sentencias sin interpretar. Un dialecto ambiguo se pregunta
  // antes de revisar; Cancelar no crea nada y «Crear documento» importa solo
  // lo elegido. Ninguna acción ejecuta SQL ni abre conexiones.
  import { Alert, Button, Checkbox, Dialog, FormField, Input, Select } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import { razon } from "../exportacion/razon";
  import type { PropuestaImportacionDTO } from "../../shared/contratos-intercambio";
  import type { PuertosIntercambio } from "../../shared/puertos-intercambio";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";

  interface Props {
    open: boolean;
    puertos: PuertosIntercambio["importacion"];
    /** El modo restringido (RF-130) deshabilita la importación con su motivo. */
    restringido?: boolean;
    onCreado: (documentoId: string) => void;
  }

  let { open = $bindable(), puertos, restringido = false, onCreado }: Props = $props();
  const i18n = usarTraductor();
  const t = i18n.t;
  const dialogos = usarPuertosEspacio().dialogos;

  let ruta = $state("");
  let dialecto = $state("");
  let candidatos = $state<string[]>([]);
  let propuesta = $state<PropuestaImportacionDTO | null>(null);
  const elegidos = $state<Record<string, boolean>>({});
  let error = $state<string | null>(null);
  let trabajando = $state(false);
  let creado = $state<string | null>(null);

  $effect(() => {
    if (!open) return;
    return () => {
      ruta = "";
      dialecto = "";
      candidatos = [];
      propuesta = null;
      error = null;
      creado = null;
    };
  });

  async function examinar() {
    const r = await dialogos.elegirArchivo();
    if (r) ruta = r;
  }

  function texto(e: unknown): string {
    return razon(i18n, e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO");
  }

  async function revisar(conDialecto?: string) {
    if (!ruta.trim()) return;
    error = null;
    creado = null;
    trabajando = true;
    try {
      const p = await puertos.analizar(ruta.trim(), conDialecto);
      propuesta = p;
      candidatos = [];
      for (const k of Object.keys(elegidos)) delete elegidos[k];
      for (const o of p.objetos) elegidos[o.id] = o.seleccionado;
    } catch (e) {
      propuesta = null;
      if (e instanceof FalloDominio && e.codigo === "IMP-DIALECTO-AMBIGUO") {
        candidatos = (e.parametros?.["candidatos"] ?? "").split(",").filter(Boolean);
        dialecto = candidatos[0] ?? "";
      } else {
        error = texto(e);
      }
    } finally {
      trabajando = false;
    }
  }

  const seleccion = $derived((propuesta?.objetos ?? []).filter((o) => elegidos[o.id]).map((o) => o.id));

  async function crear() {
    if (!propuesta || seleccion.length === 0) return;
    trabajando = true;
    error = null;
    try {
      const d = await puertos.confirmar(propuesta.propuestaId, seleccion);
      creado = d.nombre;
      propuesta = null;
      onCreado(d.id);
      open = false;
    } catch (e) {
      error = texto(e);
    } finally {
      trabajando = false;
    }
  }
</script>

<Dialog bind:open title={t("ix.importar.titulo")} closeLabel={t("acerca.cerrar")} size="lg">
  {#if restringido}
    <Alert tone="warning">{t("ix.importar.restringido")}</Alert>
  {:else}
    <form
      onsubmit={(e) => {
        e.preventDefault();
        void revisar();
      }}
    >
      <FormField label={t("ix.importar.archivo")}>
        {#snippet children(campo)}
          <div class="ruta">
            <Input id={campo.id} bind:value={ruta} autocomplete="off" spellcheck={false} />
            <Button variant="secondary" onclick={examinar}>{t("ix.examinar")}</Button>
            <Button type="submit" variant="primary" disabled={!ruta.trim() || trabajando}>{t("ix.importar.revisar")}</Button>
          </div>
        {/snippet}
      </FormField>
    </form>

    {#if candidatos.length > 0}
      <section class="ambiguo">
        <p role="status">{t("ix.importar.ambiguo")}</p>
        <FormField label={t("ix.importar.dialecto")}>
          {#snippet children(campo)}
            <Select id={campo.id} bind:value={dialecto}>
              {#each candidatos as c (c)}<option value={c}>{c}</option>{/each}
            </Select>
          {/snippet}
        </FormField>
        <Button variant="primary" onclick={() => void revisar(dialecto)}>{t("ix.importar.reanalizar")}</Button>
      </section>
    {/if}

    {#if error}<p class="aviso" role="alert">{t("ix.importar.fallo", { motivo: error })}</p>{/if}

    {#if propuesta}
      <div class="rejilla">
        <section aria-label={t("ix.importar.objetos")}>
          <h3 class="seccion">{t("ix.importar.objetos")}</h3>
          {#if propuesta.objetos.length === 0}
            <p class="tenue" role="status">{t("ix.importar.sinObjetos")}</p>
          {:else}
            <ul class="objetos">
              {#each propuesta.objetos as o (o.id)}
                <li>
                  <Checkbox label={`${o.tipo} · ${o.etiqueta}`} checked={Boolean(elegidos[o.id])} onchange={(e) => (elegidos[o.id] = e.currentTarget.checked)} />
                  {#if o.perdidas.length}<span class="tenue">{t("ix.importar.perdidas", { lista: o.perdidas.join(", ") })}</span>{/if}
                </li>
              {/each}
            </ul>
          {/if}
        </section>
        <section aria-label={t("ix.importar.errores")}>
          {#if propuesta.errores.length}
            <h3 class="seccion">{t("ix.importar.errores")}</h3>
            <ul class="incidencias">
              {#each propuesta.errores as x, i (i)}
                <li role="alert">{#if x.linea}<strong>{t("ix.importar.linea", { linea: x.linea })}</strong> · {/if}{razon(i18n, x.codigo)}</li>
              {/each}
            </ul>
          {/if}
          {#if propuesta.avisos.length}
            <h3 class="seccion">{t("ix.importar.avisos")}</h3>
            <ul class="incidencias">
              {#each propuesta.avisos as x, i (i)}
                <li>{#if x.linea}<strong>{t("ix.importar.linea", { linea: x.linea })}</strong> · {/if}{razon(i18n, x.codigo)}</li>
              {/each}
            </ul>
          {/if}
          {#if propuesta.sentenciasNoInterpretadas.length}
            <h3 class="seccion">{t("ix.importar.noInterpretadas")}</h3>
            <ul class="incidencias">
              {#each propuesta.sentenciasNoInterpretadas as s (s.linea)}
                <li><strong>{t("ix.importar.linea", { linea: s.linea })}</strong> · <code>{s.texto}</code></li>
              {/each}
            </ul>
          {/if}
        </section>
      </div>
      {#if seleccion.length === 0}<p class="tenue" role="status">{t("ix.importar.sinSeleccion")}</p>{/if}
    {/if}
    {#if creado}<p role="status">{t("ix.importar.creado", { nombre: creado })}</p>{/if}

    <div class="acciones">
      <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
      <Button variant="primary" disabled={!propuesta || seleccion.length === 0 || trabajando} onclick={() => void crear()}>{t("ix.importar.crear")}</Button>
    </div>
  {/if}
</Dialog>

<style>
  .ruta {
    display: flex;
    gap: var(--space-2);
  }
  .rejilla {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--space-4);
    margin-top: var(--space-3);
  }
  .seccion {
    margin: var(--space-3) 0 var(--space-1);
    font-size: var(--text-body-sm-size);
  }
  .objetos,
  .incidencias {
    list-style: none;
    padding: 0;
    margin: 0;
    max-height: 40vh;
    overflow: auto;
  }
  .incidencias li {
    margin-bottom: var(--space-1);
  }
  .ambiguo {
    margin-top: var(--space-3);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-4);
  }
  .aviso {
    color: var(--text-danger);
  }
  .tenue {
    color: var(--text-secondary);
  }
</style>
