<script module lang="ts">
  import type { ClaveTexto } from "../../shared/i18n/index.svelte";

  /** Lenguajes cuyo adaptador publica reglas de calidad. */
  const LENGUAJES_CON_REGLAS = ["dbml", "secuencias"] as const;

  const claveRegla = (codigo: string) => `regla.${codigo}` as ClaveTexto;
</script>

<script lang="ts">
  // 004 · Preferencias › Editor (UI-DEC-004, RF-050): activa o desactiva cada
  // regla de calidad. Se guarda al momento; un rechazo se explica y la regla
  // queda como estaba.
  import { onMount } from "svelte";
  import { Switch } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import type { EstadoReglas } from "../editor/reglas.svelte";

  interface Props {
    reglas: EstadoReglas;
    /** Con texto, solo las reglas cuyo nombre o código lo contienen. */
    consulta?: string;
    deshabilitado?: boolean;
    /** Cuántas reglas se ven, para el recuento de la búsqueda. */
    visibles?: number;
  }
  let { reglas, consulta = "", deshabilitado = false, visibles = $bindable(0) }: Props = $props();
  const i18n = usarTraductor();
  const t = i18n.t;

  let fallo = $state<{ codigo: string; regla: string } | null>(null);

  const normalizar = (s: string) => s.normalize("NFD").replace(/\p{Diacritic}/gu, "").toLocaleLowerCase();
  const grupos = $derived.by(() => {
    const q = normalizar(consulta.trim());
    return LENGUAJES_CON_REGLAS.map((lenguaje) => ({
      lenguaje,
      reglas: reglas.reglas(lenguaje).filter((r) => !q || normalizar(`${t(claveRegla(r.codigo))} ${r.codigo}`).includes(q)),
    })).filter((g) => g.reglas.length > 0);
  });
  $effect(() => {
    visibles = grupos.reduce((n, g) => n + g.reglas.length, 0);
  });

  onMount(() => {
    for (const l of LENGUAJES_CON_REGLAS) void reglas.cargar(l);
  });

  async function cambiar(lenguaje: string, codigo: string, control: HTMLInputElement) {
    const activa = control.checked;
    fallo = null;
    try {
      await reglas.activar(lenguaje, codigo, activa);
    } catch (e) {
      control.checked = !activa;
      fallo = { codigo: e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO", regla: codigo };
    }
  }
</script>

{#if grupos.length > 0}
  <section class="reglas" aria-labelledby="pref-reglas-titulo">
    <h3 id="pref-reglas-titulo" class="reglas__titulo">{t("pref.reglas")}</h3>
    <p class="reglas__ayuda">{t("pref.reglas.ayuda")}</p>
    {#each grupos as g (g.lenguaje)}
      <div class="reglas__grupo" role="group" aria-label={t(`pref.reglas.${g.lenguaje}` as ClaveTexto)}>
        {#each g.reglas as r (r.codigo)}
          <div class="reglas__regla" data-regla={r.codigo}>
            <Switch
              id="regla-{r.codigo}"
              label={t(claveRegla(r.codigo))}
              checked={r.activa}
              disabled={deshabilitado || !r.desactivable}
              onchange={(e) => void cambiar(g.lenguaje, r.codigo, e.currentTarget)}
            />
            {#if fallo?.regla === r.codigo}
              <p class="reglas__error" role="alert">{i18n.error(fallo.codigo)}</p>
            {/if}
          </div>
        {/each}
      </div>
    {/each}
  </section>
{/if}

<style>
  .reglas {
    margin-bottom: var(--space-6);
  }
  .reglas__titulo {
    margin: 0 0 var(--space-1);
    font-size: var(--text-label-size);
    font-weight: var(--text-label-weight);
  }
  .reglas__ayuda {
    margin: 0 0 var(--space-3);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .reglas__grupo {
    margin-bottom: var(--space-3);
  }
  .reglas__regla {
    margin-bottom: var(--space-2);
  }
  .reglas__error {
    margin: var(--space-1) 0 0;
    color: var(--text-danger);
    font-size: var(--text-body-sm-size);
  }
</style>
