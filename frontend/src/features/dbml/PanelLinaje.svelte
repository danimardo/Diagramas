<script lang="ts">
  // 014 T031 (RF-057b) · Linaje ya calculado de la tabla, vista o columna
  // seleccionada: enlaces por nivel con su transformación. No lee la base.
  import { Button } from "../../design-system";
  import type { SentidoLinaje } from "../../shared/contratos-ingenieria";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { EstadoDbml } from "./estado.svelte";

  let { dbml, elemento }: { dbml: EstadoDbml; elemento: string } = $props();
  const t = usarTraductor().t;

  let sentido = $state<SentidoLinaje>("ascendente");
  let profundidad = $state(-1);
  const SENTIDOS: SentidoLinaje[] = ["ascendente", "descendente", "ambas"];
  const TRANSFORMACIONES = ["proyeccion", "agregacion", "conversion", "filtro", "union", "indeterminado"];

  const nombre = (id: string) => id.slice(id.indexOf(":") + 1);
  const transformacion = (x: string) => (TRANSFORMACIONES.includes(x) ? t(`dbml.linaje.${x}` as ClaveTexto) : x);
  const niveles = $derived.by(() => {
    const g = dbml.linaje?.grafo;
    if (!g) return [];
    const nivel = new Map(g.nodos.map((n) => [n.id, n.nivel]));
    const porNivel = new Map<number, typeof g.aristas>(); // eslint-disable-line svelte/prefer-svelte-reactivity -- valor puro
    for (const a of g.aristas) {
      const n = Math.max(nivel.get(a.origen) ?? 0, nivel.get(a.destino) ?? 0);
      porNivel.set(n, [...(porNivel.get(n) ?? []), a]);
    }
    return [...porNivel].sort(([a], [b]) => a - b);
  });
</script>

<section aria-label={t("dbml.linaje.titulo")} data-bloque="linaje">
  <h3>{t("dbml.linaje.titulo")}: {nombre(elemento)}</h3>
  <label>
    <span>{t("dbml.explorar.direccion")}</span>
    <select aria-label={t("dbml.linaje.direccion")} bind:value={sentido}>
      {#each SENTIDOS as s (s)}<option value={s}>{t(`dbml.dir.${s}` as ClaveTexto)}</option>{/each}
    </select>
  </label>
  <label>
    <span>{t("dbml.explorar.profundidad")}</span>
    <select aria-label={t("dbml.linaje.profundidad")} bind:value={profundidad}>
      <option value={-1}>{t("dbml.linaje.completa")}</option>
      {#each [1, 2, 3, 4, 5, 6, 7, 8, 9, 10] as n (n)}<option value={n}>{n}</option>{/each}
    </select>
  </label>
  <Button variant="secondary" size="sm" onclick={() => void dbml.verLinaje(elemento, sentido, profundidad)}>{t("dbml.linaje.ver")}</Button>
  {#if dbml.linaje}
    <Button variant="secondary" size="sm" onclick={() => dbml.cerrarLinaje()}>{t("dbml.linaje.cerrar")}</Button>
  {/if}

  <div role="status">
    {#if dbml.errorLinaje}
      {t("dbml.error", { codigo: dbml.errorLinaje.codigo })}
    {:else if dbml.linaje && niveles.length === 0}
      {t("dbml.linaje.vacio")}
    {:else if dbml.linaje}
      {t("dbml.linaje.de", { nombre: nombre(dbml.linaje.objeto), n: dbml.linaje.grafo.aristas.length })}
    {/if}
  </div>
  {#each niveles as [n, aristas] (n)}
    <h4>{t("dbml.linaje.nivel", { n })}</h4>
    <ul>
      {#each aristas as a (`${a.origen} ${a.destino} ${a.transformacion}`)}
        <li data-transformacion={a.transformacion}>{nombre(a.origen)} → {nombre(a.destino)} · {transformacion(a.transformacion)}{a.transformacion === "indeterminado" ? ` ${t("dbml.linaje.incierto")}` : ""}</li>
      {/each}
    </ul>
  {/each}
</section>

<style>
  section {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }
  h3,
  h4 {
    margin: 0;
    font-size: var(--text-body-sm-size);
    color: var(--text-secondary);
  }
  ul {
    margin: 0;
    padding-left: var(--space-3);
    font-size: var(--text-body-sm-size);
    overflow-wrap: anywhere;
  }
</style>
