<script lang="ts">
  // UI-SCR-014 · Propiedades del proyecto: formato (RF-096) y copias (RF-081 a RF-083).
  import Explica from "../ayuda/Explica.svelte";
  import { onMount } from "svelte";
  import { Alert, Button, Checkbox } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { CopiaDTO, OmitidoDTO, ProyectoDTO } from "../../shared/contratos-espacio";
  import { FalloDominio } from "../../shared/puertos";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";
  import ArchivosOmitidos from "./ArchivosOmitidos.svelte";
  import CopiasAutomaticas from "./CopiasAutomaticas.svelte";
  import DialogoCopia, { type DatosCopia } from "./DialogoCopia.svelte";
  import DialogoRuta from "./DialogoRuta.svelte";

  interface Props {
    proyecto: ProyectoDTO;
    onConvertir: (destino: string, incluirDefiniciones: boolean) => Promise<void>;
  }

  let { proyecto, onConvertir }: Props = $props();
  const t = usarTraductor().t;
  const p = usarPuertosEspacio();
  let copias = $state<CopiaDTO[]>([]);
  let mensaje = $state<string | null>(null);
  let aviso = $state<string | null>(null);
  let error = $state<string | null>(null);
  let omitidos = $state<OmitidoDTO[]>([]);
  let pedirDestino = $state(false);
  let restaurando = $state<CopiaDTO | null>(null);
  let pedirRestaurar = $state(false);
  let pedirRestaurarCifrada = $state(false);
  let verificando = $state<CopiaDTO | null>(null);
  let pedirClave = $state(false);
  let pedirConversion = $state(false);
  // Desmarcada por omisión: el paquete es para compartir (014 RF-058).
  let incluirDefiniciones = $state(false);
  // RF-082: elección guardada para las copias; hasta leerla no se cambia.
  let enCopias = $state(false);
  let leidaEnCopias = $state(false);
  const hayVinculados = $derived(proyecto.documentos.some((d) => d.vinculado));

  async function cargar() {
    copias = await p.copias.listar(proyecto.id).catch(() => []);
  }

  async function hacer(f: () => Promise<unknown>, ok: string) {
    mensaje = aviso = error = null;
    omitidos = [];
    try {
      await f();
      mensaje = ok;
      await cargar();
    } catch (e) {
      const codigo = e instanceof FalloDominio ? e.codigo : "APP-ERROR";
      if (codigo === "PRY-CON-CAMBIOS") error = t("propiedades.conCambios");
      else if (codigo === "RI-REFERENCIA-ILEGIBLE") error = t("propiedades.referenciaIlegible");
      else error = t("operacion.error", { codigo });
      return false;
    }
    return true;
  }

  async function fijarEnCopias() {
    const valor = enCopias;
    if (!(await hacer(() => p.copias.fijarDefiniciones(proyecto.id, valor), t("automaticas.guardados")))) enCopias = !valor;
  }

  async function crear({ destino, contrasena, incluirVinculados }: DatosCopia) {
    let dependencias = 0;
    await hacer(async () => {
      const c = await p.copias.crear(proyecto.id, destino, contrasena !== "", contrasena, incluirVinculados);
      dependencias = c.dependencias ?? 0;
      omitidos = c.omitidos ?? [];
    }, t("guardado.guardado"));
    if (dependencias) aviso = t("propiedades.dependencias", { n: dependencias });
  }

  function verificar(c: CopiaDTO, contrasena?: string) {
    return hacer(() => p.copias.verificar(c.id, contrasena), t("propiedades.verificada"));
  }

  onMount(cargar);

  const proyectoId = $derived(proyecto.id);
  $effect(() => {
    const id = proyectoId;
    leidaEnCopias = enCopias = false;
    void p.copias.ajustes(id).then(
      (a) => {
        if (id !== proyectoId) return;
        enCopias = a.incluirDefiniciones;
        leidaEnCopias = true;
      },
      () => {},
    );
  });
</script>

<section class="propiedades" aria-labelledby="propiedades-titulo">
  <h1 id="propiedades-titulo" class="titulo">{t("propiedades.titulo", { nombre: proyecto.nombre })}</h1>
  <div role="status">
    {#if mensaje}<Alert tone="success">{mensaje}</Alert>{/if}
    {#if aviso}<Alert tone="warning">{aviso}</Alert>{/if}
    {#if omitidos.length}<Alert tone="warning" title={t("copia.omitidos.titulo", { nombre: proyecto.nombre })}><ArchivosOmitidos archivos={omitidos} /></Alert>{/if}
    {#if error}<Alert tone="danger">{error}</Alert>{/if}
  </div>
  <h2 class="subtitulo">{t("propiedades.formato")}</h2>
  <p class="nota">{t(proyecto.paquete ? "propiedades.esPaquete" : "propiedades.esCarpeta")}</p>
  {#if !proyecto.paquete}
    <Checkbox label={t("ix.definiciones")} bind:checked={incluirDefiniciones} disabled={proyecto.copia} />
    <p class="nota">{t("ix.definiciones.paquete")}</p>
  {/if}
  <div>
    <Button variant="secondary" disabled={proyecto.copia} onclick={() => (pedirConversion = true)}>
      {t(proyecto.paquete ? "propiedades.aCarpeta" : "propiedades.aPaquete")}
    </Button>
  </div>
  <div class="con-ayuda"><h2 class="subtitulo">{t("propiedades.copias")}</h2><Explica de="copias" /></div>
  <Checkbox label={t("propiedades.definicionesCopias")} bind:checked={enCopias} onchange={fijarEnCopias} disabled={proyecto.copia || !leidaEnCopias} />
  <p class="nota">{t("propiedades.definicionesCopiasNota")}</p>
  <div><Button variant="secondary" onclick={() => (pedirDestino = true)}>{t("propiedades.crearCopia")}</Button></div>
  {#if copias.length === 0}
    <p class="nota">{t("propiedades.sinCopias")}</p>
  {:else}
    <ul class="copias">
      {#each copias as c (c.id)}
        <li class="copia">
          <span title={c.ruta}>{c.creada}</span>
          <span class="nota">{c.estado}</span>
          {#if c.cifrada}<span class="nota">{t("propiedades.cifrada")}</span>{/if}
          <Button
            size="sm"
            variant="ghost"
            onclick={() => {
              if (!c.cifrada) return void verificar(c);
              verificando = c;
              pedirClave = true;
            }}>{t("propiedades.verificar")}</Button
          >
          <Button
            size="sm"
            variant="ghost"
            onclick={() => {
              restaurando = c;
              if (c.cifrada) pedirRestaurarCifrada = true;
              else pedirRestaurar = true;
            }}>{t("propiedades.restaurar")}</Button
          >
        </li>
      {/each}
    </ul>
  {/if}
  <div class="con-ayuda"><h2 class="subtitulo">{t("propiedades.automaticas")}</h2><Explica de="automaticas" /></div>
  {#key proyecto.id}
    <CopiasAutomaticas proyectoId={proyecto.id} bloqueado={proyecto.copia} />
  {/key}
</section>

<DialogoCopia bind:open={pedirDestino} modo="crear" {hayVinculados} onAceptar={crear} />
<DialogoCopia bind:open={pedirClave} modo="verificar" onAceptar={(d) => verificando && verificar(verificando, d.contrasena)} />
<DialogoCopia
  bind:open={pedirRestaurarCifrada}
  modo="restaurar"
  onAceptar={(d) => restaurando && hacer(() => p.copias.restaurar(restaurando!.id, d.destino, d.contrasena), t("propiedades.restaurada"))}
/>
<DialogoRuta
  bind:open={pedirConversion}
  titulo={t("ruta.tituloDestino")}
  modo="destino"
  nombre={proyecto.paquete ? proyecto.nombre : `${proyecto.nombre}.diagramas`}
  onAceptar={(r) => {
    const definiciones = incluirDefiniciones;
    incluirDefiniciones = false;
    void hacer(() => onConvertir(r, definiciones), t("propiedades.convertido"));
  }}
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
