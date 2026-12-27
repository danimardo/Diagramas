<script lang="ts">
  // UI-SCR-004 · Preferencias: categorías a la izquierda y búsqueda (UI-DEC-004).
  // Cada ajuste se aplica y se guarda al cambiarlo; un valor rechazado se
  // explica junto al control y se conserva el anterior.
  import Explica from "../ayuda/Explica.svelte";
  import { onMount } from "svelte";
  import { Input, Radio, Select, Switch } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { EstadoVentana } from "../../shared/estado.svelte";
  import SeccionPlantUML from "../conversion/SeccionPlantUML.svelte";
  import type { EstadoReglas } from "../editor/reglas.svelte";
  import SeccionReglas from "./SeccionReglas.svelte";
  import SeccionAlmacenamiento from "./SeccionAlmacenamiento.svelte";
  import { AJUSTES, CATEGORIAS, buscar, type Ajuste, type Categoria } from "./ajustes";

  interface Props {
    estado: EstadoVentana;
    estrecha: boolean;
    /** Reglas de calidad (004); ausente en arneses sin editor. */
    reglas?: EstadoReglas | undefined;
    /** RF-008: sin protección no se puede cerrar en silencio. */
    almacenDegradado?: boolean;
    /** Categoría que pide quien abre Preferencias; se consume al aplicarla. */
    irA?: Categoria | undefined;
  }

  let { estado, estrecha, reglas, almacenDegradado = false, irA = $bindable() }: Props = $props();
  let reglasVisibles = $state(0);
  const i18n = usarTraductor();
  const t = i18n.t;

  let categoria = $state<Categoria>("general");
  let consulta = $state("");
  let buscador: HTMLInputElement | undefined = $state();

  const visibles = $derived(
    consulta.trim() ? buscar(consulta, t) : AJUSTES.filter((a) => a.categoria === categoria),
  );
  $effect(() => {
    if (!consulta.trim()) reglasVisibles = 0;
  });
  $effect(() => {
    if (!irA) return;
    categoria = irA;
    consulta = "";
    irA = undefined;
  });
  const textoCategoria = (c: Categoria) => t(CATEGORIAS.find((x) => x.id === c)!.texto);

  onMount(() => {
    buscador?.focus();
  });
</script>

<div class="preferencias" class:preferencias--estrecha={estrecha}>
  <div class="preferencias__busqueda" role="search">
    <Input
      bind:ref={buscador}
      type="search"
      bind:value={consulta}
      aria-label={t("pref.buscar")}
      placeholder={t("pref.buscarEjemplo")}
    />
  </div>

  {#if estrecha}
    <div class="preferencias__selector">
      <Select aria-label={t("pref.categorias")} value={categoria} onchange={(e) => (categoria = e.currentTarget.value as Categoria)}>
        {#each CATEGORIAS as c (c.id)}
          <option value={c.id}>{t(c.texto)}</option>
        {/each}
      </Select>
    </div>
  {:else}
    <nav class="preferencias__categorias" aria-label={t("pref.categorias")}>
      <ul>
        {#each CATEGORIAS as c (c.id)}
          <li>
            <button
              type="button"
              class="preferencias__categoria"
              aria-current={!consulta.trim() && categoria === c.id ? "true" : undefined}
              onclick={() => {
                categoria = c.id;
                consulta = "";
              }}>{t(c.texto)}</button
            >
          </li>
        {/each}
      </ul>
    </nav>
  {/if}

  <section class="preferencias__contenido" aria-labelledby="pref-encabezado">
    <div class="con-ayuda">
      <h2 id="pref-encabezado" class="preferencias__titulo">
        {consulta.trim() ? t("pref.titulo") : textoCategoria(categoria)}
      </h2>
      {#if !consulta.trim() && categoria === "guardado"}<Explica de="guardado" />{/if}
    </div>
    <p class="preferencias__nota" aria-live="polite">
      {#if consulta.trim()}
        {visibles.length + reglasVisibles === 0
          ? t("pref.sinResultados", { texto: consulta.trim() })
          : t("pref.resultados", { cantidad: visibles.length + reglasVisibles, texto: consulta.trim() })}
      {:else if estado.ilegibles}
        {t("pref.soloLectura")}
      {:else}
        {t("pref.alMomento")}
      {/if}
    </p>

    {#each visibles as a (a.clave)}
      {@render ajuste(a)}
    {/each}
    {#if reglas && (consulta.trim() || categoria === "editor")}
      <SeccionReglas {reglas} {consulta} deshabilitado={estado.ilegibles} bind:visibles={reglasVisibles} />
    {/if}
    {#if !consulta.trim() && categoria === "editor"}
      <SeccionPlantUML />
    {/if}
    {#if !consulta.trim() && categoria === "almacenamiento"}
      <SeccionAlmacenamiento />
    {/if}
  </section>
</div>

{#snippet ajuste(a: Ajuste)}
  {@const error = estado.errores[a.clave]}
  {@const idAyuda = `pref-${a.clave}-ayuda`}
  {@const idError = `pref-${a.clave}-error`}
  <div class="preferencias__ajuste" data-ajuste={a.clave}>
    {#if a.control === "selector"}
      <label class="preferencias__etiqueta" for="pref-{a.clave}">{t(a.etiqueta)}</label>
      {#if consulta.trim()}<span class="preferencias__categoria-de">{textoCategoria(a.categoria)}</span>{/if}
      <Select
        id="pref-{a.clave}"
        value={estado.preferencias[a.clave]}
        state={error ? "error" : "default"}
        disabled={estado.ilegibles}
        aria-describedby={error ? `${idAyuda} ${idError}` : idAyuda}
        aria-invalid={error ? "true" : undefined}
        onchange={(e) => estado.cambiar(a.clave, e.currentTarget.value)}
      >
        {#each a.opciones as o (o.valor)}
          <option value={o.valor}>{t(o.texto)}</option>
        {/each}
      </Select>
    {:else if a.control === "interruptor"}
      {#if consulta.trim()}<span class="preferencias__categoria-de">{textoCategoria(a.categoria)}</span>{/if}
      <Switch
        id="pref-{a.clave}"
        label={t(a.etiqueta)}
        checked={estado.preferencias[a.clave] === "activado"}
        state={error ? "error" : "default"}
        disabled={estado.ilegibles}
        aria-describedby={error ? `${idAyuda} ${idError}` : idAyuda}
        aria-invalid={error ? "true" : undefined}
        onchange={(e) => estado.cambiar(a.clave, e.currentTarget.checked ? "activado" : "desactivado")}
      />
    {:else}
      {@const sinProteccion = a.clave === "cierre" && almacenDegradado}
      <fieldset class="preferencias__grupo" aria-describedby={error ? `${idAyuda} ${idError}` : idAyuda} disabled={estado.ilegibles || sinProteccion}>
        <legend class="preferencias__etiqueta">{t(a.etiqueta)}</legend>
        {#if consulta.trim()}<span class="preferencias__categoria-de">{textoCategoria(a.categoria)}</span>{/if}
        <div class="preferencias__opciones">
          {#each a.opciones as o (o.valor)}
            <Radio
              name="pref-{a.clave}"
              value={o.valor}
              checked={estado.preferencias[a.clave] === o.valor}
              state={error ? "error" : "default"}
              label={t(o.texto)}
              onchange={() => estado.cambiar(a.clave, o.valor)}
            />
          {/each}
        </div>
      </fieldset>
    {/if}
    <p id={idAyuda} class="preferencias__ayuda">{t(a.ayuda)}{#if a.clave === "cierre" && almacenDegradado}<span class="preferencias__motivo">{t("pref.cierre.degradado")}</span>{/if}</p>
    {#if error}
      <p id={idError} class="preferencias__error" role="alert">{i18n.error(error)}</p>
    {/if}
  </div>
{/snippet}

<style>
  .preferencias {
    display: grid;
    grid-template-columns: var(--layout-lateral) minmax(0, 1fr);
    grid-template-rows: auto minmax(0, 1fr);
    grid-template-areas: "buscar buscar" "categorias contenido";
    height: 100%;
    background: var(--canvas);
  }
  .preferencias--estrecha {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto auto minmax(0, 1fr);
    grid-template-areas: "buscar" "selector" "contenido";
  }
  .preferencias__busqueda {
    grid-area: buscar;
    padding: var(--space-4) var(--space-6);
    border-bottom: 1px solid var(--border);
  }
  .preferencias__selector {
    grid-area: selector;
    padding: var(--space-3) var(--space-6) 0;
  }
  .preferencias__categorias {
    grid-area: categorias;
    padding: var(--space-3);
    border-right: 1px solid var(--border);
    overflow: auto;
  }
  .preferencias__categorias ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .preferencias__categoria {
    display: block;
    width: 100%;
    padding: var(--space-2) var(--space-3);
    border: 0;
    border-radius: var(--radius-md);
    background: transparent;
    color: var(--text-secondary);
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .preferencias__categoria:hover {
    background: var(--surface-sunken);
    color: var(--text-primary);
  }
  .preferencias__categoria[aria-current="true"] {
    background: var(--surface-accent-subtle);
    color: var(--text-primary);
    box-shadow: inset var(--indicator-thickness) 0 0 var(--indicator-accent);
  }
  .preferencias__contenido {
    grid-area: contenido;
    padding: var(--space-6);
    overflow: auto;
    max-width: var(--overlay-width-lg);
  }
  .preferencias__titulo {
    margin: 0 0 var(--space-1);
    font-size: var(--text-h3-size);
    line-height: var(--text-h3-leading);
    font-weight: var(--text-h3-weight);
  }
  .preferencias__nota {
    margin: 0 0 var(--space-6);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .preferencias__ajuste {
    margin-bottom: var(--space-6);
  }
  .preferencias__grupo {
    border: 0;
    margin: 0;
    padding: 0;
    min-width: 0;
  }
  .preferencias__etiqueta {
    display: block;
    margin-bottom: var(--space-2);
    padding: 0;
    font-weight: var(--text-label-weight);
  }
  .preferencias__categoria-de {
    display: block;
    margin-bottom: var(--space-2);
    color: var(--text-secondary);
    font-size: var(--text-caption-size);
  }
  .preferencias__opciones {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2) var(--space-6);
  }
  .preferencias__ayuda {
    margin: var(--space-2) 0 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .preferencias__motivo {
    display: block;
  }
  .preferencias__error {
    margin: var(--space-2) 0 0;
    color: var(--text-danger);
    font-size: var(--text-body-sm-size);
  }
</style>
