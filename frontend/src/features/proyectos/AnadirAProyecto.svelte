<script lang="ts">
  // UI-SCR-034 · Añadir al proyecto (RF-020c): documentos sueltos marcados,
  // su ruta relativa y un proyecto abierto o nuevo. No sobrescribe sin confirmar.
  import { untrack } from "svelte";
  import { Button, Checkbox, Dialog, FormField, Input, Select } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import CamposProyecto from "./CamposProyecto.svelte";
  import { textoError } from "./errores";
  import { rutaPropuesta, type Espacio } from "./espacio.svelte";

  interface Props {
    espacio: Espacio;
    onCerrar: () => void;
  }

  let { espacio, onCerrar }: Props = $props();
  const t = usarTraductor().t;
  const NUEVO = "nuevo";

  // Se fijan al abrir: lo que la persona marca y escribe no cambia por detrás.
  const filas = $state(
    untrack(() => {
      const sueltos = espacio.documentos.filter((d) => !d.proyectoId);
      const marcado = sueltos.some((d) => d.id === espacio.activo) ? espacio.activo : sueltos[0]?.id;
      return sueltos.map((d) => ({ id: d.id, etiqueta: espacio.etiqueta(d), marcado: d.id === marcado, ruta: rutaPropuesta(d) }));
    }),
  );
  const destinos = $derived(espacio.proyectos.filter((x) => !x.soloLectura && !x.ajeno && !x.copia));
  let destino = $state(untrack(() => espacio.proyectos.find((x) => !x.soloLectura && !x.ajeno && !x.copia)?.id ?? NUEVO));
  let nombre = $state("");
  let carpeta = $state("");
  let error = $state("");
  let existentes = $state<string[]>([]);
  let ocupado = $state(false);

  const marcadas = $derived(filas.filter((f) => f.marcado));
  const completo = $derived(marcadas.length > 0 && marcadas.every((f) => f.ruta.trim()) && (destino !== NUEVO || Boolean(nombre.trim() && carpeta.trim())));

  function olvidar() {
    error = "";
    existentes = [];
  }

  async function anadir() {
    if (ocupado || !completo) return;
    const confirmadas = existentes;
    ocupado = true;
    olvidar();
    try {
      // Creado el proyecto, un reintento lo usa: su carpeta ya no está vacía.
      if (destino === NUEVO) destino = (await espacio.crearProyecto(carpeta.trim(), nombre.trim())).id;
      await espacio.anadirAProyecto(
        destino,
        marcadas.map((f) => ({ documentoId: f.id, ruta: f.ruta.trim(), ...(confirmadas.includes(f.ruta.trim()) ? { sobrescribir: true } : {}) })),
      );
      onCerrar();
    } catch (e) {
      if (e instanceof FalloDominio && e.codigo === "PRY-DESTINO-EXISTE") {
        existentes = [...confirmadas, ...(e.parametros?.rutas?.split("|") ?? [])];
        error = t("anadir.existe", { rutas: e.parametros?.rutas?.split("|").join(", ") ?? "" });
      } else error = textoError(t, e);
    } finally {
      ocupado = false;
    }
  }
</script>

<Dialog open title={t("anadir.titulo")} closeLabel={t("comun.cancelar")} size="md" onClose={onCerrar}>
  <form
    class="formulario"
    onsubmit={(e) => {
      e.preventDefault();
      void anadir();
    }}
  >
    <fieldset class="documentos">
      <legend>{t("anadir.documentos")}</legend>
      {#each filas as f (f.id)}
        <Checkbox label={f.etiqueta} bind:checked={f.marcado} onchange={olvidar} />
        {#if f.marcado}
          <FormField label={t("anadir.ruta", { nombre: f.etiqueta })}>
            {#snippet children(campo)}
              <Input id={campo.id} bind:value={f.ruta} oninput={olvidar} autocomplete="off" spellcheck={false} />
            {/snippet}
          </FormField>
        {/if}
      {/each}
    </fieldset>
    <FormField label={t("anadir.destino")}>
      {#snippet children(campo)}
        <Select id={campo.id} bind:value={destino} onchange={olvidar}>
          {#each destinos as d (d.id)}
            <option value={d.id}>{d.nombre}</option>
          {/each}
          <option value={NUEVO}>{t("anadir.destinoNuevo")}</option>
        </Select>
      {/snippet}
    </FormField>
    {#if destino === NUEVO}
      <CamposProyecto bind:nombre bind:carpeta />
    {/if}
    <p class="nota">{t("anadir.nota")}</p>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="acciones">
      <Button variant="secondary" onclick={onCerrar}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant="primary" disabled={ocupado || !completo}>{t(existentes.length > 0 ? "anadir.sobrescribir" : "anadir.confirmar")}</Button>
    </div>
  </form>
</Dialog>

<style>
  .formulario {
    display: grid;
    gap: var(--space-3);
  }
  .documentos {
    display: grid;
    gap: var(--space-2);
    justify-items: start;
    margin: 0;
    padding: 0;
    border: 0;
    max-block-size: 30vh;
    overflow: auto;
  }
  .documentos :global(.gg-form-field) {
    justify-self: stretch;
  }
  .nota {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .error {
    margin: 0;
    color: var(--text-primary);
    font-weight: var(--text-label-weight);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
