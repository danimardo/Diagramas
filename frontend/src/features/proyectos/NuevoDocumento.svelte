<script lang="ts">
  // UI-SCR-010 · Nuevo documento (RF-020, RF-020d): elegir lenguaje y empezar
  // con un ejemplo o en blanco; Entrar crea «Sin título N».
  import { Button, Dialog, Icon } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { TIPOS_DOCUMENTO, type TipoDocumento } from "../../shared/contratos-espacio";
  import Dibujo from "./Dibujo.svelte";
  import { COLOR_LENGUAJE } from "./lenguajes";

  interface Props {
    open: boolean;
    /** Lenguaje con el que se abre; sin él, el último elegido. */
    tipo?: TipoDocumento | undefined;
    onCrear: (tipo: TipoDocumento, conEjemplo: boolean) => void;
  }

  let { open = $bindable(), tipo, onCrear }: Props = $props();
  const t = usarTraductor().t;
  const uid = $props.id();
  // Se recuerdan durante la sesión (UI-spec T2).
  let elegido = $state<TipoDocumento>("dbml");
  let conEjemplo = $state(true);
  let formulario: HTMLFormElement | undefined = $state();

  $effect(() => {
    if (!open) return;
    if (tipo) elegido = tipo;
    queueMicrotask(() => formulario?.querySelector<HTMLElement>("input:checked")?.focus());
  });

  function crear() {
    open = false;
    onCrear(elegido, conEjemplo);
  }
</script>

{#snippet marca()}
  <span class="marca"><Icon name="check" size="0.875rem" /></span>
{/snippet}

<Dialog bind:open title={t("nuevo.titulo")} closeLabel={t("comun.cancelar")} size="lg">
  <form
    bind:this={formulario}
    onsubmit={(e) => {
      e.preventDefault();
      crear();
    }}
  >
    <p class="intro">{t("nuevo.intro")}</p>
    <fieldset>
      <legend class="oculto">{t("nuevo.tipo")}</legend>
      <div class="lenguajes">
        {#each TIPOS_DOCUMENTO as x (x)}
          <label class="opcion" style:--ficha={COLOR_LENGUAJE[x]}>
            <input type="radio" name={`${uid}-tipo`} value={x} checked={elegido === x} aria-labelledby={`${uid}-${x}`} aria-describedby={`${uid}-${x}-texto`} onchange={() => (elegido = x)} />
            <span class="portada"><Dibujo nombre={x} ancho={80} />{@render marca()}</span>
            <span class="cuerpo">
              <span class="nombre" id={`${uid}-${x}`}>{t(`tipo.${x}`)}</span>
              <span class="texto" id={`${uid}-${x}-texto`}>{t(`tipo.${x}.texto`)}</span>
            </span>
          </label>
        {/each}
      </div>
    </fieldset>
    <fieldset>
      <legend class="leyenda">{t("nuevo.empezar")}</legend>
      <div class="comienzos">
        {#each [true, false] as x (x)}
          {@const clave = x ? "ejemplo" : "blanco"}
          <label class="opcion">
            <input type="radio" name={`${uid}-comienzo`} value={clave} checked={conEjemplo === x} aria-labelledby={`${uid}-${clave}`} aria-describedby={`${uid}-${clave}-texto`} onchange={() => (conEjemplo = x)} />
            <span class="cuerpo">
              <span class="nombre" id={`${uid}-${clave}`}>{t(`nuevo.${clave}`)}</span>
              <span class="texto" id={`${uid}-${clave}-texto`}>{t(`nuevo.${clave}.texto`)}</span>
            </span>
            {@render marca()}
          </label>
        {/each}
      </div>
    </fieldset>
    <div class="acciones">
      <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant="primary">{t("nuevo.crear")}</Button>
    </div>
  </form>
</Dialog>

<style>
  .intro {
    margin: 0 0 var(--space-3);
  }
  fieldset {
    border: 0;
    margin: 0 0 var(--space-4);
    padding: 0;
    min-width: 0;
  }
  .leyenda {
    padding: 0;
    margin-bottom: var(--space-2);
    color: var(--text-primary);
    font-weight: var(--text-h5-weight);
  }
  .oculto {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  .lenguajes {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(calc(var(--space-16) * 2), 1fr));
    gap: var(--space-3);
  }
  .comienzos {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(calc(var(--space-8) * 7), 1fr));
    gap: var(--space-3);
  }
  .opcion {
    position: relative;
    display: flex;
    flex-direction: column;
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--surface-raised);
    cursor: pointer;
  }
  .opcion:hover {
    border-color: var(--border-strong);
  }
  .opcion:has(input:checked) {
    border-color: var(--surface-button-primary);
    box-shadow: 0 0 0 var(--focus-width) var(--surface-button-primary);
  }
  .opcion:has(input:focus-visible) {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: var(--space-1);
  }
  .opcion input {
    position: absolute;
    opacity: 0;
    pointer-events: none;
  }
  .portada {
    display: grid;
    place-items: center;
    padding: var(--space-3) 0;
    border-radius: calc(var(--radius-lg) - 1px) calc(var(--radius-lg) - 1px) 0 0;
    background: var(--ficha);
    color: var(--cat-text);
  }
  .cuerpo {
    display: grid;
    gap: var(--space-1);
    padding: var(--space-3);
  }
  .nombre {
    color: var(--text-primary);
    font-weight: var(--text-h5-weight);
  }
  .texto {
    font-size: var(--text-body-sm-size);
  }
  .marca {
    position: absolute;
    top: var(--space-1);
    right: var(--space-1);
    display: none;
    place-items: center;
    width: var(--space-5);
    height: var(--space-5);
    border-radius: var(--radius-full);
    background: var(--surface-button-primary);
    color: var(--color-on-primary);
    box-shadow: 0 0 0 var(--focus-width) var(--surface-raised);
  }
  .opcion:has(input:checked) .marca {
    display: grid;
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
