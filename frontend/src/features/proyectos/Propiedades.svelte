<script lang="ts">
  // UI-SCR-014 · Propiedades del proyecto: copias (RF-081 a RF-083).
  import { onMount } from "svelte";
  import { Alert, Button } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { CopiaDTO, ProyectoDTO } from "../../shared/contratos-espacio";
  import { FalloDominio } from "../../shared/puertos";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";
  import DialogoRuta from "./DialogoRuta.svelte";

  interface Props {
    proyecto: ProyectoDTO;
  }

  let { proyecto }: Props = $props();
  const t = usarTraductor().t;
  const p = usarPuertosEspacio();
  let copias = $state<CopiaDTO[]>([]);
  let mensaje = $state<string | null>(null);
  let error = $state<string | null>(null);
  let pedirDestino = $state(false);
  let restaurando = $state<CopiaDTO | null>(null);
  let pedirRestaurar = $state(false);

  async function cargar() {
    copias = await p.copias.listar(proyecto.id).catch(() => []);
  }

  async function hacer(f: () => Promise<unknown>, ok: string) {
    mensaje = error = null;
    try {
      await f();
      mensaje = ok;
      await cargar();
    } catch (e) {
      error = t("operacion.error", { codigo: e instanceof FalloDominio ? e.codigo : "APP-ERROR" });
    }
  }

  onMount(cargar);
</script>

<section class="propiedades" aria-labelledby="propiedades-titulo">
  <h1 id="propiedades-titulo" class="titulo">{t("propiedades.titulo", { nombre: proyecto.nombre })}</h1>
  <h2 class="subtitulo">{t("propiedades.copias")}</h2>
  <div role="status">
    {#if mensaje}<Alert tone="success">{mensaje}</Alert>{/if}
    {#if error}<Alert tone="danger">{error}</Alert>{/if}
  </div>
  <div><Button variant="secondary" onclick={() => (pedirDestino = true)}>{t("propiedades.crearCopia")}</Button></div>
  {#if copias.length === 0}
    <p class="nota">{t("propiedades.sinCopias")}</p>
  {:else}
    <ul class="copias">
      {#each copias as c (c.id)}
        <li class="copia">
          <span title={c.ruta}>{c.creada}</span>
          <span class="nota">{c.estado}</span>
          <Button size="sm" variant="ghost" onclick={() => hacer(() => p.copias.verificar(c.id), t("propiedades.verificada"))}>{t("propiedades.verificar")}</Button>
          <Button
            size="sm"
            variant="ghost"
            onclick={() => {
              restaurando = c;
              pedirRestaurar = true;
            }}>{t("propiedades.restaurar")}</Button
          >
        </li>
      {/each}
    </ul>
  {/if}
</section>

<DialogoRuta
  bind:open={pedirDestino}
  titulo={t("ruta.tituloCarpeta")}
  modo="carpeta"
  onAceptar={(r) => hacer(() => p.copias.crear(proyecto.id, r), t("guardado.guardado"))}
/>
<DialogoRuta
  bind:open={pedirRestaurar}
  titulo={t("ruta.tituloDestino")}
  modo="carpeta"
  onAceptar={(r) => restaurando && hacer(() => p.copias.restaurar(restaurando!.id, r), t("propiedades.restaurada"))}
/>

<style>
  .propiedades {
    display: grid;
    gap: var(--space-4);
    padding: var(--space-6);
  }
  .titulo {
    margin: 0;
    font-size: var(--text-h2-size);
    font-weight: var(--text-h2-weight);
  }
  .subtitulo {
    margin: 0;
    font-size: var(--text-overline-size);
    font-weight: var(--text-overline-weight);
    text-transform: uppercase;
    color: var(--text-secondary);
  }
  .copias {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: var(--space-1);
  }
  .copia {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .nota {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
</style>
