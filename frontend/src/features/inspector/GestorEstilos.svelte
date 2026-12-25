<script lang="ts">
  // 005 · UI-DEC-010a: estilos con nombre del proyecto. Se edita una copia y
  // «Guardar» escribe el conjunto entero; Go lo valida.
  import { Alert, Button, Dialog } from "../../design-system";
  import type { EstiloDTO, EstilosDTO, ReglaEstiloDTO } from "../../shared/contratos-lienzo";
  import type { EscenaDTO } from "../../shared/contratos-escena";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { EstadoLienzo } from "../lienzo/estado.svelte";
  import { TOKENS_CATEGORIA } from "../lienzo/estilo";

  interface Props {
    open: boolean;
    estado: EstadoLienzo;
    escena: EscenaDTO | null;
    soloLectura?: boolean;
    onGuardado?: (c: EstilosDTO) => void;
  }
  let { open = $bindable(), estado, escena, soloLectura = false, onGuardado }: Props = $props();
  const t = usarTraductor().t;
  const PROPIEDADES = ["relleno", "borde", "texto", "grosor"] as const;

  let conjunto = $state<EstilosDTO | null>(null);
  let estilos = $state<EstiloDTO[]>([]);
  let reglas = $state<ReglaEstiloDTO[]>([]);
  let error = $state<string | null>(null);
  const bloqueado = $derived(soloLectura || !conjunto || conjunto.soloLectura);

  function textoError(codigo: string, p: Record<string, string> = {}): string {
    if (codigo === "CMP-COLOR-SIN-CONTRASTE") return t("inspector.error.contraste", { relacion: p["relacion"] ?? "", minimo: p["minimo"] ?? "3", tema: p["tema"] ?? "" });
    if (codigo === "CMP-COLOR-INVALIDO") return t("inspector.error.colorInvalido");
    if (codigo === "CMP-REVISION-OBSOLETA") return t("estilos.errorObsoleto");
    if (codigo === "CMP-ILEGIBLE") return t("estilos.errorIlegible");
    if (codigo === "CMP-SOLICITUD-NO-VALIDA" && p["campo"] === "nombre") return t("estilos.errorNombre");
    return t("estilos.errorOtro", { codigo });
  }

  $effect(() => {
    void estado.estilosEditables().then(
      (c) => {
        conjunto = c;
        estilos = c.estilos.map((e) => ({ ...e, propiedades: { ...e.propiedades } }));
        reglas = c.reglas.map((r) => ({ ...r }));
      },
      (e: unknown) => (error = textoError((e as { codigo?: string }).codigo ?? "APP-ERROR-DESCONOCIDO")),
    );
  });

  function nuevo() {
    estilos.push({ id: `est-${crypto.randomUUID().slice(0, 8)}`, nombre: "", propiedades: {} });
  }
  function borrar(id: string) {
    estilos = estilos.filter((e) => e.id !== id);
    reglas = reglas.filter((r) => r.estilo !== id);
  }
  function fijar(e: EstiloDTO, propiedad: string, valor: string) {
    if (valor.trim()) e.propiedades[propiedad] = valor.trim();
    else delete e.propiedades[propiedad];
  }

  async function guardar() {
    if (!conjunto) return;
    error = null;
    const copia = $state.snapshot({ estilos, reglas });
    const ok = await estado.guardarEstilos({ huella: conjunto.huella, ...copia }, escena);
    if (!ok) {
      error = textoError(estado.error?.codigo ?? "APP-ERROR-DESCONOCIDO", estado.error?.parametros);
      return;
    }
    const c = await estado.estilosEditables().catch(() => null);
    if (c) onGuardado?.(c);
    open = false;
  }
</script>

<Dialog bind:open title={t("estilos.titulo")} closeLabel={t("estilos.cerrar")} size="md">
  {#if conjunto}
    <p class="tenue">{t(conjunto.ambito === "proyecto" ? "estilos.proyecto" : "estilos.documento")}</p>
    {#if bloqueado}<Alert tone="info">{t("estilos.soloLectura")}</Alert>{/if}
  {/if}
  <datalist id="estilos-tokens">
    {#each TOKENS_CATEGORIA as tk (tk)}<option value={tk}></option>{/each}
  </datalist>
  <section aria-label={t("estilos.estilos")}>
    <h3>{t("estilos.estilos")}</h3>
    {#if estilos.length === 0}<p class="tenue">{t("estilos.vacio")}</p>{/if}
    <ul>
      {#each estilos as e, i (e.id)}
        <li class="fila">
          <input type="text" class="nombre" aria-label={t("estilos.nombreN", { n: i + 1 })} placeholder={t("estilos.nombre")} bind:value={e.nombre} disabled={bloqueado} maxlength="128" />
          {#each PROPIEDADES as p (p)}
            <label class="prop">
              <span>{t(`inspector.prop.${p}` as ClaveTexto)}</span>
              <input
                type="text"
                list={p === "grosor" ? undefined : "estilos-tokens"}
                aria-label={t("estilos.propN", { propiedad: t(`inspector.prop.${p}` as ClaveTexto), n: i + 1 })}
                value={e.propiedades[p] ?? ""}
                oninput={(ev) => fijar(e, p, ev.currentTarget.value)}
                disabled={bloqueado}
              />
            </label>
          {/each}
          {#if !bloqueado}
            <Button variant="ghost" size="sm" aria-label={t("estilos.borrar", { nombre: e.nombre })} onclick={() => borrar(e.id)}>{t("estilos.borrarCorto")}</Button>
          {/if}
        </li>
      {/each}
    </ul>
    {#if !bloqueado}<Button variant="secondary" size="sm" onclick={nuevo}>{t("estilos.nuevo")}</Button>{/if}
  </section>
  <div role="alert" class="error">{error ?? ""}</div>
  <div class="acciones">
    <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
    <Button variant="primary" disabled={bloqueado} onclick={() => void guardar()}>{t("estilos.guardar")}</Button>
  </div>
</Dialog>

<style>
  h3 {
    font-size: var(--text-body-size);
    margin: var(--space-3) 0 var(--space-2);
  }
  ul {
    list-style: none;
    margin: 0 0 var(--space-2);
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }
  .fila {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    align-items: flex-end;
  }
  .nombre {
    width: calc(var(--space-4) * 8);
  }
  .prop {
    display: flex;
    flex-direction: column;
    font-size: var(--text-body-sm-size);
  }
  .prop input {
    width: calc(var(--space-4) * 6);
  }
  .tenue {
    color: var(--text-secondary);
  }
  .error {
    color: var(--status-danger, var(--text-primary));
    min-height: var(--space-4);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
