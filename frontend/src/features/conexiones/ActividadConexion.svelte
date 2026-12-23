<script lang="ts">
  // Panel Datos: actividad de lectura de una conexión (LOG-004). Una entrada
  // por lectura, sin credenciales, cadenas de conexión ni datos de las tablas.
  import type { Lectura } from "../../shared/contratos-conexiones";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { PuertosConexiones } from "../../shared/puertos-conexiones";
  import { CLASES_FALLO, codigoDe } from "./estado.svelte";
  import { textoDeError } from "./textos";

  interface Props {
    puertos: PuertosConexiones;
    conexionId: string;
  }

  let { puertos, conexionId }: Props = $props();
  const t = usarTraductor().t;

  let lecturas = $state<Lectura[] | null>(null);
  let error = $state<string | null>(null);

  $effect(() => {
    const id = conexionId;
    lecturas = null;
    error = null;
    void puertos
      .actividad(id)
      .then((l) => (lecturas = l))
      .catch((e) => (error = codigoDe(e)));
  });

  const fecha = (iso: string) => {
    const d = new Date(iso);
    return Number.isNaN(d.getTime()) ? iso : d.toLocaleString();
  };
  const resultado = (l: Lectura) => {
    if (l.resultado === "exito") return t("cx.act.exito");
    const clase = l.claseFallo && (CLASES_FALLO as readonly string[]).includes(l.claseFallo) ? l.claseFallo : "desconocido";
    return `${l.resultado === "cancelada" ? t("cx.act.cancelada") : t("cx.act.fallo")} · ${t(`cx.fallo.${clase}` as ClaveTexto, { controlador: "", objeto: "" })}`;
  };
</script>

<section aria-label={t("cx.act.titulo")}>
  <p class="nota">{t("cx.act.nota")}</p>
  {#if error}
    <p role="alert">{textoDeError(t, error)}</p>
  {:else if lecturas === null}
    <p role="status">{t("cx.cargando")}</p>
  {:else if lecturas.length === 0}
    <p>{t("cx.act.vacia")}</p>
  {:else}
    <table class="tabla">
      <caption class="solo-lectores">{t("cx.act.titulo")}</caption>
      <thead>
        <tr>
          <th scope="col">{t("cx.act.cuando")}</th>
          <th scope="col">{t("cx.act.origen")}</th>
          <th scope="col">{t("cx.act.resultado")}</th>
          <th scope="col">{t("cx.act.noLeidas")}</th>
        </tr>
      </thead>
      <tbody>
        {#each lecturas as l (l.id)}
          <tr>
            <td>{fecha(l.inicio)}</td>
            <td>{t(`cx.act.origen.${l.origen}` as ClaveTexto)}</td>
            <td>{resultado(l)}</td>
            <td>{l.partesNoLeidas.length}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</section>

<style>
  .nota {
    margin: 0 0 var(--space-2);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .tabla {
    width: 100%;
    border-collapse: collapse;
    font-size: var(--text-body-sm-size);
  }
  .tabla th,
  .tabla td {
    padding: var(--space-1) var(--space-2);
    border-bottom: 1px solid var(--border-subtle);
    text-align: left;
  }
  .solo-lectores {
    position: absolute;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
</style>
