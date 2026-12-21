<script lang="ts">
  // UI-SCR-028 · Importación de catálogo (014 T016): selección jerárquica
  // esquema › objeto con dependencias y recuento en vivo (UI-DEC-018). Un
  // esquema sin permiso no se puede marcar y explica por qué. Las
  // definiciones completas empiezan sin conservar (RF-058).
  import { Button } from "../../design-system";
  import type { Arbol, PerfilImportacion, Propuesta, ResultadoImportacion } from "../../shared/contratos-ingenieria";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import type { PuertosIngenieria } from "../../shared/puertos-ingenieria";

  interface Props {
    puertos: PuertosIngenieria;
    proyectoId: string;
    conexionId: string;
    onImportado?: (r: ResultadoImportacion) => void;
  }

  let { puertos, proyectoId, conexionId, onImportado }: Props = $props();
  const t = usarTraductor().t;

  let arbol = $state<Arbol | null>(null);
  let propuesta = $state<Propuesta | null>(null);
  let esquemas = $state<Record<string, boolean>>({});
  let excluidos = $state<Record<string, boolean>>({});
  let sentido = $state<"" | "ascendente" | "descendente" | "ambas">("");
  let profundidad = $state(0);
  let conservar = $state(false);
  let error = $state<string | null>(null);
  let cargando = $state(true);
  let importado = $state<string | null>(null);
  let secuencia = 0;

  const perfil = $derived<PerfilImportacion>({
    esquemas: Object.keys(esquemas).filter((e) => esquemas[e]),
    exclusiones: Object.keys(excluidos).filter((o) => excluidos[o]),
    sentido,
    profundidad: sentido ? profundidad : 0,
  });

  function codigo(e: unknown): string {
    return e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
  }

  $effect(() => {
    void (async () => {
      try {
        const a = await puertos.inversa.explorar(proyectoId, conexionId);
        esquemas = Object.fromEntries(a.esquemas.map((e) => [e.esquema, e.estado === "legible"]));
        arbol = a;
      } catch (e) {
        error = codigo(e);
      } finally {
        cargando = false;
      }
    })();
  });

  $effect(() => {
    if (!arbol) return;
    const actual = ++secuencia;
    const p = $state.snapshot(perfil);
    void puertos.inversa
      .proponer(proyectoId, conexionId, p)
      .then((r) => {
        if (actual === secuencia) {
          propuesta = r;
          error = null;
        }
      })
      .catch((e) => {
        if (actual === secuencia) {
          propuesta = null;
          error = codigo(e);
        }
      });
  });

  async function importar() {
    if (!propuesta) return;
    try {
      const r = await puertos.inversa.confirmar(propuesta.propuestaId, conservar);
      importado = r.documento.nombre;
      onImportado?.(r);
    } catch (e) {
      error = codigo(e);
    }
  }
</script>

<section class="importacion" aria-label={t("ing.titulo")}>
  <h2>{t("ing.titulo")}</h2>
  {#if cargando}
    <p>{t("ing.cargando")}</p>
  {/if}
  {#if arbol}
    <fieldset class="arbol">
      <legend>{t("ing.esquemas")}</legend>
      {#each arbol.esquemas as e (e.esquema)}
        {@const legible = e.estado === "legible"}
        <div class="esquema">
          <label>
            <input type="checkbox" disabled={!legible} bind:checked={esquemas[e.esquema]} />
            {e.esquema}
          </label>
          {#if !legible}
            <span class="aviso"><strong>{t("ing.noLeido")}</strong> <span>{t("ing.sinPermiso")}</span></span>
          {/if}
          {#each e.categorias as c (c.categoria)}
            <ul class="objetos" aria-label={`${e.esquema} · ${c.categoria}`}>
              {#each c.objetos as o (o.id)}
                <li>
                  <label>
                    <input type="checkbox" disabled={!esquemas[e.esquema]} checked={!excluidos[o.id]} onchange={(ev) => (excluidos[o.id] = !ev.currentTarget.checked)} />
                    {o.nombre}
                  </label>
                </li>
              {/each}
            </ul>
          {/each}
        </div>
      {/each}
    </fieldset>

    <fieldset class="dependencias">
      <legend>{t("ing.dep.titulo")}</legend>
      <label>
        {t("ing.dep.sentido")}
        <select bind:value={sentido}>
          <option value="">{t("ing.dep.ninguna")}</option>
          <option value="ascendente">{t("ing.dep.ascendente")}</option>
          <option value="descendente">{t("ing.dep.descendente")}</option>
          <option value="ambas">{t("ing.dep.ambas")}</option>
        </select>
      </label>
      <label>
        {t("ing.dep.profundidad")}
        <input type="number" min="0" max="8" disabled={!sentido} bind:value={profundidad} />
      </label>
    </fieldset>

    {#if propuesta}
      <p role="status">{t("ing.recuento", { objetos: propuesta.objetos.length, dependencias: propuesta.dependencias.length })}</p>
    {/if}

    <label class="definiciones">
      <input type="checkbox" bind:checked={conservar} />
      {t("ing.definiciones")}
    </label>
    <p class="aviso">{t("ing.definiciones.aviso")}</p>

    <Button onclick={importar} disabled={!propuesta}>{t("ing.importar")}</Button>
  {/if}
  {#if error}
    <p role="alert">{t("ing.error", { codigo: error })}</p>
  {/if}
  {#if importado}
    <p role="status">{t("ing.importado", { nombre: importado })}</p>
  {/if}
</section>

<style>
  .importacion {
    display: grid;
    gap: var(--space-3);
    padding: var(--space-3);
    font-size: var(--text-body-size);
  }
  fieldset {
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-md, 6px);
    padding: var(--space-2) var(--space-3);
  }
  .objetos {
    list-style: none;
    margin: var(--space-1) 0 var(--space-1) var(--space-4);
    padding: 0;
  }
  .aviso {
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .dependencias {
    display: flex;
    gap: var(--space-4);
  }
</style>
