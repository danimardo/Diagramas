<script lang="ts">
  // 005 · Inspector, sección Estilo (UI-DEC-010 B): cada propiedad muestra su
  // valor y el origen; un ajuste manual lleva un punto y «Quitar ajuste»; con
  // varios elementos, las propiedades distintas muestran «Varios». Los colores
  // libres se validan en Go (RF-043) y el rechazo se explica aquí.
  import { Button } from "../../design-system";
  import type { EscenaDTO } from "../../shared/contratos-escena";
  import type { ValorResueltoDTO } from "../../shared/contratos-lienzo";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { EstadoLienzo } from "../lienzo/estado.svelte";
  import { TOKENS_CATEGORIA } from "../lienzo/estilo";
  import { combinar, esAjuste, ETIQUETA_ORIGEN, type FilaEstilo, type PropiedadEstilo } from "./origen";

  interface Props {
    estado: EstadoLienzo;
    escena: EscenaDTO | null;
    soloLectura?: boolean;
  }
  let { estado, escena, soloLectura = false }: Props = $props();
  const t = usarTraductor().t;

  const MAX = 50;
  let filas = $state<FilaEstilo[]>([]);
  let nombres = $state<string[]>([]);
  let borrador = $state<Partial<Record<PropiedadEstilo, string>>>({});
  let rechazo = $state<{ codigo: string; parametros?: Record<string, string> } | null>(null);

  const ids = $derived(estado.seleccion.ids.slice(0, MAX));
  const revision = $derived(estado.revisionVisual);
  // Una columna se dibuja con el estilo de su tabla (006 RF-055g).
  const soloColumnas = $derived(ids.length > 0 && ids.every((id) => escena?.elementos.find((e) => e.id === id)?.tipo === "columna"));

  $effect(() => {
    const lista = ids;
    void revision;
    if (lista.length === 0) {
      filas = [];
      nombres = [];
      return;
    }
    let vigente = true;
    void Promise.all(lista.map(async (id) => [id, await estado.valoresDe(id).catch(() => [] as ValorResueltoDTO[])] as const)).then((r) => {
      if (!vigente) return;
      filas = combinar(new Map(r));
      nombres = lista.map((id) => escena?.elementos.find((e) => e.id === id)?.etiqueta ?? id);
    });
    return () => {
      vigente = false;
    };
  });

  async function aplicar(propiedad: PropiedadEstilo, valor: string) {
    rechazo = null;
    const ok = await estado.aplicar(
      ids.map((id) => ({ tipo: "ajuste" as const, elementoId: id, propiedad, valor })),
      "estilo",
      escena,
    );
    if (!ok) rechazo = estado.error;
    else borrador = { ...borrador, [propiedad]: "" };
  }
  async function quitar(propiedad: PropiedadEstilo) {
    rechazo = null;
    for (const id of ids) await estado.quitarAjuste(id, propiedad, escena);
  }

  function textoRechazo(r: NonNullable<typeof rechazo>): string {
    if (r.codigo === "CMP-COLOR-SIN-CONTRASTE") return t("inspector.error.contraste", { relacion: r.parametros?.["relacion"] ?? "", minimo: r.parametros?.["minimo"] ?? "3", tema: r.parametros?.["tema"] ?? "" });
    if (r.codigo === "CMP-COLOR-INVALIDO") return t("inspector.error.colorInvalido");
    return t("inspector.error.otro", { codigo: r.codigo });
  }
  const esColor = (p: PropiedadEstilo) => p !== "grosor";
</script>

<section class="insp" aria-label={t("inspector.estilo")} data-seccion="estilo">
  <h2 class="insp__titulo">{t("inspector.estilo")}</h2>
  {#if ids.length === 0}
    <p class="insp__vacio">{t("inspector.vacio")}</p>
  {:else if soloColumnas}
    <p class="insp__vacio">{t("inspector.columna")}</p>
  {:else}
    <p class="insp__sel" data-testid="inspector-seleccion">
      {ids.length === 1 ? nombres[0] : t("inspector.varios.elementos", { n: ids.length })}
    </p>
    <ul class="insp__lista">
      {#each filas as f (f.propiedad)}
        <li class="insp__fila" data-propiedad={f.propiedad} data-origen={f.origen ?? "varios"}>
          <span class="insp__nombre">{t(`inspector.prop.${f.propiedad}` as ClaveTexto)}</span>
          <span class="insp__valor" data-testid={`valor-${f.propiedad}`}>
            {#if f.valor === undefined}{t("inspector.varios")}{:else}{f.valor}{/if}
          </span>
          <span class="insp__origen" data-testid={`origen-${f.propiedad}`}>
            {#if f.origen}
              {#if esAjuste(f.origen)}<span class="insp__punto" aria-hidden="true"></span>{/if}
              {t(ETIQUETA_ORIGEN[f.origen])}{f.referencia ? ` · ${f.referencia}` : ""}
            {:else}
              {t("inspector.varios")}
            {/if}
          </span>
          {#if !soloLectura}
            <span class="insp__acciones">
              {#if esColor(f.propiedad)}
                <select
                  aria-label={t("inspector.token", { propiedad: t(`inspector.prop.${f.propiedad}` as ClaveTexto) })}
                  onchange={(e) => {
                    const v = e.currentTarget.value;
                    e.currentTarget.value = "";
                    if (v) void aplicar(f.propiedad, v);
                  }}
                >
                  <option value="">{t("inspector.token.elegir")}</option>
                  {#each TOKENS_CATEGORIA as tk (tk)}<option value={tk}>{tk.slice(6)}</option>{/each}
                </select>
              {/if}
              <input
                type="text"
                class="insp__libre"
                inputmode={f.propiedad === "grosor" ? "numeric" : "text"}
                placeholder={f.propiedad === "grosor" ? "1" : "#RRGGBB"}
                aria-label={t("inspector.libre", { propiedad: t(`inspector.prop.${f.propiedad}` as ClaveTexto) })}
                value={borrador[f.propiedad] ?? ""}
                oninput={(e) => (borrador = { ...borrador, [f.propiedad]: e.currentTarget.value })}
                onkeydown={(e) => {
                  if (e.key === "Enter" && borrador[f.propiedad]) void aplicar(f.propiedad, borrador[f.propiedad]!);
                }}
              />
              <Button variant="secondary" size="sm" disabled={!borrador[f.propiedad]} onclick={() => void aplicar(f.propiedad, borrador[f.propiedad]!)}>{t("inspector.aplicar")}</Button>
              {#if f.hayAjuste}
                <Button variant="secondary" size="sm" onclick={() => void quitar(f.propiedad)}>{t("inspector.quitarAjuste")}</Button>
              {/if}
            </span>
          {/if}
        </li>
      {/each}
    </ul>
    <div role="alert" class="insp__error">
      {#if rechazo}<span data-estado="color-rechazado" data-codigo={rechazo.codigo}>{textoRechazo(rechazo)}</span>{/if}
    </div>
  {/if}
</section>

<style>
  .insp {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-2);
  }
  .insp__titulo {
    margin: 0;
    font-size: var(--text-body-size);
  }
  .insp__lista {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }
  .insp__fila {
    display: grid;
    grid-template-columns: calc(var(--space-4) * 5) 1fr;
    gap: 0 var(--space-2);
    align-items: baseline;
  }
  .insp__nombre {
    font-weight: 600;
  }
  .insp__origen {
    grid-column: 2;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .insp__acciones {
    grid-column: 1 / -1;
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
    align-items: center;
  }
  .insp__libre {
    width: calc(var(--space-4) * 6);
  }
  .insp__punto {
    display: inline-block;
    width: var(--space-2);
    height: var(--space-2);
    border-radius: 50%;
    background: var(--focus);
    margin-right: var(--space-1);
  }
  .insp__error {
    min-height: var(--space-5);
    color: var(--status-danger, var(--text-primary));
  }
  .insp__vacio {
    margin: 0;
    color: var(--text-secondary);
  }
</style>
