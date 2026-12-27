<script lang="ts">
  // Preferencias › Almacenamiento › Cambios apartados (002 T099, RF-014): las
  // carpetas de <datos>/pendientes. Go valida qué se puede abrir o borrar; aquí
  // solo se pide confirmación. Nada se borra solo.
  import Explica from "../ayuda/Explica.svelte";
  import { onMount, tick } from "svelte";
  import { Alert, Button } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";
  import type { ApartadoDTO, ApartadosDTO } from "../../shared/contratos-espacio";
  import { tamanoLegible } from "./tamano";

  const i18n = usarTraductor();
  const t = i18n.t;
  const puerto = usarPuertosEspacio().almacenamiento;

  let datos = $state<ApartadosDTO | null>(null);
  let confirmando = $state<string | null>(null);
  let mensaje = $state<string | null>(null);
  let error = $state<string | null>(null);
  let ocupado = $state(false);
  let titulo = $state<HTMLHeadingElement>();
  let cancelar = $state<HTMLDivElement>();

  const CLAVES: Record<string, ClaveTexto> = {
    "ALM-APARTADO-NO-VALIDO": "alm.apartados.error.noValido",
    "ALM-APARTADO-EN-USO": "alm.apartados.error.enUso",
    "ALM-ABRIR-NO-DISPONIBLE": "alm.apartados.error.abrir",
  };

  const nombre = (c: ApartadoDTO) => c.proyecto || c.nombre;
  const fecha = (c: ApartadoDTO) =>
    c.fecha ? new Intl.DateTimeFormat(i18n.idioma, { dateStyle: "medium", timeStyle: "short" }).format(new Date(c.fecha)) : t("alm.apartados.sinFecha");

  async function hacer(f: () => Promise<void>) {
    if (ocupado) return;
    ocupado = true;
    error = mensaje = null;
    try {
      await f();
    } catch (e) {
      const codigo = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO";
      const clave = CLAVES[codigo];
      error = clave ? t(clave) : t("alm.error.otro", { codigo });
    } finally {
      ocupado = false;
    }
  }

  const cargar = async () => void (datos = await puerto!.apartados());
  onMount(() => {
    if (puerto) void hacer(cargar);
  });

  async function pedirEliminar(n: string) {
    confirmando = n;
    await tick();
    // El foco queda en «Cancelar»: borrar exige moverse y pulsar.
    cancelar?.querySelector("button")?.focus();
  }

  const eliminar = (c: ApartadoDTO) =>
    hacer(async () => {
      confirmando = null;
      try {
        await puerto!.eliminarApartado(c.nombre);
        mensaje = t("alm.apartados.hecho", { nombre: nombre(c) });
      } finally {
        await cargar();
        await tick();
        titulo?.focus(); // la fila ha desaparecido
      }
    });
</script>

<section aria-labelledby="alm-apartados">
  <div class="con-ayuda"><h3 id="alm-apartados" tabindex="-1" bind:this={titulo}>{t("alm.apartados.titulo")}</h3><Explica de="apartados" /></div>
  <p class="nota">{t("alm.apartados.nota")}</p>
  <div role="status">
    {#if mensaje}<Alert tone="success">{mensaje}</Alert>{/if}
  </div>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if datos && !datos.carpetas?.length}
    <p class="nota">{t("alm.apartados.vacio")}</p>
  {/if}
  <ul>
    {#each datos?.carpetas ?? [] as c (c.nombre)}
      <li>
        <strong>{nombre(c)}</strong>
        <span class="detalle">{fecha(c)} · {tamanoLegible(c.bytes, i18n.idioma)}</span>
        <span class="ruta">{c.ruta}</span>
        {#if confirmando === c.nombre}
          <p role="alert">{t("alm.apartados.pregunta", { nombre: nombre(c) })}</p>
          <div class="ordenes" bind:this={cancelar}>
            <Button variant="secondary" onclick={() => (confirmando = null)}>{t("comun.cancelar")}</Button>
            <Button variant="primary" disabled={ocupado} onclick={() => void eliminar(c)}>{t("alm.apartados.confirmar")}</Button>
          </div>
        {:else}
          <div class="ordenes">
            <Button
              variant="secondary"
              size="sm"
              disabled={!datos?.puedeAbrir || ocupado}
              aria-label={t("alm.apartados.abrirDe", { nombre: nombre(c) })}
              onclick={() => void hacer(() => puerto!.abrirApartado(c.nombre))}>{t("alm.apartados.abrir")}</Button
            >
            <Button
              variant="ghost"
              size="sm"
              disabled={ocupado}
              aria-label={t("alm.apartados.eliminarDe", { nombre: nombre(c) })}
              onclick={() => void pedirEliminar(c.nombre)}>{t("alm.apartados.eliminar")}</Button
            >
          </div>
        {/if}
      </li>
    {/each}
  </ul>
</section>

<style>
  h3 {
    margin: var(--space-3) 0 var(--space-2);
    font-size: var(--text-h6-size);
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: var(--space-3);
  }
  li {
    display: grid;
    gap: var(--space-1);
    justify-items: start;
  }
  .detalle,
  .nota,
  .ruta {
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .nota {
    margin: 0 0 var(--space-2);
  }
  .ruta {
    overflow-wrap: anywhere;
  }
  .ordenes {
    display: flex;
    gap: var(--space-2);
  }
  .error {
    color: var(--text-danger);
  }
</style>
