<script lang="ts">
  // Actividad Conexiones (UI-REG-003): lista con carpetas, favoritos, entorno
  // por icono, texto y color, y estado por clase de fallo (UI-DEC-017, RF-123).
  // La conexión elegida pasa a ser la activa y la barra de estado muestra su
  // entorno (RF-CONEX-02). Las credenciales solo se piden por acción de la
  // persona (RF-CRED-06): un aviso nunca abre un diálogo ni mueve el foco.
  import { onMount } from "svelte";
  import { Button, Dialog, Icon } from "../../design-system";
  import type { Conexion } from "../../shared/contratos-conexiones";
  import type { ResultadoImportacion } from "../../shared/contratos-ingenieria";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { PuertosConexiones } from "../../shared/puertos-conexiones";
  import type { PuertosIngenieria } from "../../shared/puertos-ingenieria";
  import Importacion from "../ingenieria-inversa/Importacion.svelte";
  import AvisoProduccion from "./AvisoProduccion.svelte";
  import DialogoCategorias from "./DialogoCategorias.svelte";
  import DialogoConexion from "./DialogoConexion.svelte";
  import DialogoCredenciales from "./DialogoCredenciales.svelte";
  import { codigoDe, type EstadoConexiones } from "./estado.svelte";
  import { GuardaProduccion } from "./guarda.svelte";
  import Insignia from "./Insignia.svelte";
  import { textoDeError, textoDeEstado } from "./textos";
  import { FalloDominio } from "../../shared/puertos";

  interface Props {
    estado: EstadoConexiones;
    puertos: PuertosConexiones;
    ingenieria?: PuertosIngenieria | undefined;
    /** Proyecto abierto; sin él solo hay biblioteca global. */
    proyectoId: string;
    /** Modo restringido (RF-130): conectar, probar e importar se deshabilitan con motivo. */
    restringido?: boolean;
    onImportado?: (r: ResultadoImportacion) => void;
  }

  let { estado, puertos, ingenieria, proyectoId, restringido = false, onImportado }: Props = $props();
  const t = usarTraductor().t;

  let editando = $state<Conexion | null>(null);
  let abrirEditor = $state(false);
  let seccion = $state("general");
  let credencialesDe = $state<Conexion | undefined>();
  let abrirCredenciales = $state(false);
  let suspendida = $state<Conexion | null>(null);
  let abrirSuspendida = $state(false);
  let borrando = $state<Conexion | null>(null);
  let abrirBorrado = $state(false);
  let abrirImportar = $state(false);
  let abrirCategorias = $state(false);
  let probando = $state<Record<string, boolean>>({});
  let parametrosFallo = $state<Record<string, Record<string, string>>>({});
  let errorAccion = $state<string | null>(null);
  const guarda = new GuardaProduccion();
  const avisar = (c: Conexion) => guarda.pedir(c, estado.categoria(c.categoriaId));
  /** «Comprobar ahora» en curso o su resumen, por conexión. */
  let comprobando = $state<Record<string, boolean>>({});
  let resumenes = $state<Record<string, string>>({});
  const turnos: Record<string, number> = {};

  onMount(() => estado.conectar());
  $effect(() => {
    void estado.cargar(proyectoId);
  });

  const ordenadas = $derived([...estado.conexiones].sort((a, b) => Number(Boolean(b.favorita)) - Number(Boolean(a.favorita)) || a.nombre.localeCompare(b.nombre)));
  const carpetas = $derived.by(() => {
    const m: Record<string, Conexion[]> = {};
    for (const c of ordenadas) (m[c.carpeta ?? ""] ??= []).push(c);
    return Object.entries(m).sort(([a], [b]) => (a === "" ? 1 : b === "" ? -1 : a.localeCompare(b)));
  });

  const motivoImportar = $derived.by(() => {
    if (restringido) return t("politica.motivo");
    if (!ingenieria) return t("cx.importar.noDisponible");
    if (!proyectoId) return t("cx.importar.sinProyecto");
    if (!estado.activa) return t("cx.importar.sinActiva");
    return null;
  });

  function nueva() {
    editando = null;
    seccion = "general";
    abrirEditor = true;
  }
  function editar(c: Conexion, s = "general") {
    editando = c;
    seccion = s;
    abrirEditor = true;
  }

  async function probar(c: Conexion, reutilizar = false) {
    if (!c.id) return;
    // Quien reutiliza las credenciales ya pasó el aviso al pedir la prueba.
    if (!reutilizar && !(await avisar(c))) return;
    probando[c.id] = true;
    errorAccion = null;
    try {
      await (reutilizar ? puertos.probarReutilizando(c.id) : puertos.probar(c.id));
      estado.anotarPrueba(c.id, null);
      delete parametrosFallo[c.id];
      delete resumenes[c.id];
    } catch (e) {
      anotarFallo(c, e);
    } finally {
      probando[c.id] = false;
      // Un reintento pendiente sigue ahí tras una prueba fallida.
      await estado.refrescar().catch(() => {});
    }
  }

  function anotarFallo(c: Conexion, e: unknown) {
    const id = c.id!;
    estado.anotarPrueba(id, e);
    if (e instanceof FalloDominio && e.parametros) parametrosFallo[id] = e.parametros;
    else delete parametrosFallo[id];
    // Sin credenciales es una petición de la persona, que ya pulsó el botón.
    if (codigoDe(e) === "CON-PEDIR-CREDENCIALES") pedirCredenciales(c);
    // No se reenvían sin que la persona lo confirme (RF-CRED-02).
    if (codigoDe(e) === "CON-CREDENCIALES-SUSPENDIDAS") {
      suspendida = c;
      abrirSuspendida = true;
    }
  }

  async function comprobar(c: Conexion) {
    const id = c.id;
    if (!id || !(await avisar(c))) return;
    const turno = (turnos[id] = (turnos[id] ?? 0) + 1);
    comprobando[id] = true;
    delete resumenes[id];
    errorAccion = null;
    try {
      const r = await puertos.comprobarAhora(proyectoId, id);
      if (turno !== turnos[id]) return;
      estado.anotarPrueba(id, null);
      resumenes[id] = !r.comparada ? t("cx.comprobar.sinImportacion") : t(r.parcial ? "cx.comprobar.parcial" : "cx.comprobar.hecha", { nuevos: r.nuevos });
    } catch (e) {
      if (turno !== turnos[id]) return;
      anotarFallo(c, e);
    } finally {
      if (turno === turnos[id]) {
        comprobando[id] = false;
        await estado.refrescar().catch(() => {});
      }
    }
  }

  /** Cancelar descarta el resultado: la lectura ya enviada termina por sus plazos. */
  function cancelarComprobacion(id: string) {
    turnos[id] = (turnos[id] ?? 0) + 1;
    comprobando[id] = false;
  }

  async function importar() {
    if (estado.activa && (await avisar(estado.activa))) abrirImportar = true;
  }

  function pedirCredenciales(c: Conexion) {
    credencialesDe = c;
    abrirCredenciales = true;
  }

  function reutilizarRechazadas() {
    abrirSuspendida = false;
    if (suspendida) void probar(suspendida, true);
  }

  function darOtras() {
    abrirSuspendida = false;
    if (suspendida) pedirCredenciales(suspendida);
  }

  async function borrar() {
    const c = borrando;
    abrirBorrado = false;
    if (!c?.id) return;
    try {
      await puertos.borrar(c.id);
      if (estado.activaId === c.id) estado.activar(null);
      await estado.cargar(proyectoId);
    } catch (e) {
      errorAccion = codigoDe(e);
    }
  }
</script>

<div class="panel">
  <div class="acciones">
    <Button variant="primary" size="sm" onclick={nueva}>
      <Icon name="plus" />{t("cx.nueva")}
    </Button>
    <Button variant="secondary" size="sm" disabled={motivoImportar !== null} aria-describedby={motivoImportar ? "cx-importar-motivo" : undefined} onclick={importar}>
      <Icon name="download" />{t("cx.importar")}
    </Button>
    <Button variant="secondary" size="sm" onclick={() => (abrirCategorias = true)}>
      <Icon name="settings" />{t("cx.cat.titulo")}
    </Button>
  </div>
  {#if motivoImportar}<p id="cx-importar-motivo" class="texto">{motivoImportar}</p>{/if}
  {#if !proyectoId}<p id="cx-sin-proyecto" class="texto">{t("cx.sinProyecto")}</p>{/if}
  {#if estado.error}<p role="alert" class="error">{textoDeError(t, estado.error)}</p>{/if}
  {#if errorAccion}<p role="alert" class="error">{textoDeError(t, errorAccion)}</p>{/if}

  {#if estado.cargado && estado.conexiones.length === 0}
    <p class="texto" data-estado="vacio">{t("cx.vacio")}</p>
  {/if}

  {#each carpetas as [carpeta, items] (carpeta)}
    <section class="grupo" aria-label={carpeta === "" ? t("cx.sinCarpeta") : carpeta}>
      <h3 class="grupo__titulo"><Icon name="folder" />{carpeta === "" ? t("cx.sinCarpeta") : carpeta}</h3>
      <ul class="lista" aria-label={t("cx.lista")}>
        {#each items as c (c.id)}
          {@const id = c.id ?? ""}
          {@const cat = estado.categoria(c.categoriaId)}
          {@const est = textoDeEstado(t, estado.lectura(id), parametrosFallo[id])}
          {@const aut = estado.autorizaciones[id]}
          <li class="fila" data-conexion={c.nombre} data-activa={estado.activaId === id}>
            <button type="button" class="fila__nombre" aria-pressed={estado.activaId === id} onclick={() => estado.activar(estado.activaId === id ? null : id)}>
              {#if c.favorita}<span class="favorita" aria-label={t("cx.favorita")}><Icon name="star" /></span>{/if}
              <span class="nombre">{c.nombre}</span>
              <Insignia categoria={cat} compacta />
              <span class="meta">{t(`cx.motor.${c.motor}` as ClaveTexto)} · {c.ambito === "global" ? t("cx.ambito.global") : t("cx.ambito.proyecto")}</span>
            </button>
            <p class="estado" role="status" data-gravedad={est.gravedad}>
              {est.texto}
              {#if est.accion === "credenciales"}
                <Button variant="secondary" size="sm" onclick={() => pedirCredenciales(c)}>
                  {estado.lectura(id).tipo === "fallo" ? t("cx.accion.revisarCredenciales") : t("cx.accion.introducirCredenciales")}
                </Button>
              {/if}
            </p>
            {#if aut && !aut.vigente && aut.motivo && aut.motivo !== "sin-autorizacion"}
              <p class="estado" role="status" data-gravedad="aviso" data-estado-autorizacion={aut.motivo}>
                {aut.motivo === "huella-cambiada" ? t("cx.aut.estado.cambio") : t("cx.aut.estado.suspendida")}
                <Button variant="secondary" size="sm" onclick={() => editar(c, "comprobaciones")}>{aut.motivo === "suspendida" ? t("cx.aut.gestionar") : t("cx.aut.revisar")}</Button>
              </p>
            {/if}
            {#if comprobando[id] || estado.enCurso[id]}
              <p class="estado" role="status" data-gravedad="neutro">
                <span id={`cx-en-curso-${id}`}>{t("cx.comprobar.enCurso")}</span>
                {#if comprobando[id]}
                  <Button variant="secondary" size="sm" onclick={() => cancelarComprobacion(id)}>{t("comun.cancelar")}</Button>
                {/if}
              </p>
            {:else if resumenes[id]}
              <p class="estado" role="status" data-gravedad="neutro">{resumenes[id]}</p>
            {/if}
            <div class="fila__acciones">
              <Button variant="secondary" size="sm" disabled={restringido || probando[id]} aria-label={t("cx.accion.probar", { nombre: c.nombre })} onclick={() => probar(c)}>
                <Icon name={probando[id] ? "loader-circle" : "play"} />{probando[id] ? t("cx.probando") : t("cx.probar")}
              </Button>
              <Button
                variant="secondary"
                size="sm"
                disabled={restringido || !proyectoId || probando[id] || comprobando[id] || estado.enCurso[id]}
                aria-label={t("cx.accion.comprobar", { nombre: c.nombre })}
                aria-describedby={restringido ? "cx-importar-motivo" : !proyectoId ? "cx-sin-proyecto" : estado.enCurso[id] ? `cx-en-curso-${id}` : undefined}
                onclick={() => comprobar(c)}
              >
                <Icon name={comprobando[id] || estado.enCurso[id] ? "loader-circle" : "refresh-cw"} />{t("cx.comprobar")}
              </Button>
              <Button variant="secondary" size="sm" aria-label={t("cx.accion.editar", { nombre: c.nombre })} onclick={() => editar(c)}><Icon name="pencil" />{t("cx.editar")}</Button>
              <Button variant="secondary" size="sm" aria-label={t("cx.accion.credenciales", { nombre: c.nombre })} onclick={() => pedirCredenciales(c)}><Icon name="key" />{t("cx.credenciales")}</Button>
              <Button
                variant="secondary"
                size="sm"
                aria-label={t("cx.accion.borrar", { nombre: c.nombre })}
                onclick={() => {
                  borrando = c;
                  abrirBorrado = true;
                }}><Icon name="trash-2" />{t("cx.borrar")}</Button
              >
            </div>
          </li>
        {/each}
      </ul>
    </section>
  {/each}
</div>

<DialogoConexion bind:open={abrirEditor} {estado} {puertos} {ingenieria} {guarda} conexion={editando} {seccion} onGuardada={(c) => c.id && estado.activaId === null && estado.activar(c.id)} />
<DialogoCredenciales bind:open={abrirCredenciales} conexion={credencialesDe} {puertos} onDadas={(id) => estado.anotarCredenciales(id)} />

<DialogoCategorias bind:open={abrirCategorias} {estado} {puertos} />
<AvisoProduccion {guarda} />

<Dialog bind:open={abrirSuspendida} title={t("cx.susp.titulo", { nombre: suspendida?.nombre ?? "" })} closeLabel={t("comun.cancelar")} size="sm">
  <p class="texto">{t("cx.susp.texto")}</p>
  <div class="acciones acciones--fin">
    <Button variant="secondary" onclick={() => (abrirSuspendida = false)}>{t("comun.cancelar")}</Button>
    <Button variant="secondary" onclick={reutilizarRechazadas}>{t("cx.susp.reutilizar")}</Button>
    <Button variant="primary" onclick={darOtras}>{t("cx.susp.otras")}</Button>
  </div>
</Dialog>

<Dialog bind:open={abrirBorrado} title={t("cx.borrar.titulo", { nombre: borrando?.nombre ?? "" })} closeLabel={t("comun.cancelar")} size="sm">
  <p class="texto">{t("cx.borrar.texto")}</p>
  <div class="acciones acciones--fin">
    <Button variant="secondary" onclick={() => (abrirBorrado = false)}>{t("comun.cancelar")}</Button>
    <Button variant="primary" onclick={borrar}>{t("cx.borrar")}</Button>
  </div>
</Dialog>

{#if ingenieria && estado.activa?.id}
  <Dialog bind:open={abrirImportar} title={t("ing.titulo")} closeLabel={t("comun.cancelar")} size="lg">
    <Importacion
      puertos={ingenieria}
      {proyectoId}
      conexionId={estado.activa.id}
      onImportado={(r) => {
        abrirImportar = false;
        onImportado?.(r);
      }}
    />
  </Dialog>
{/if}

<style>
  .panel {
    padding: var(--space-3) var(--space-4);
    display: grid;
    gap: var(--space-2);
  }
  .acciones {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }
  .acciones--fin {
    justify-content: flex-end;
  }
  .texto {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .error {
    margin: 0;
    color: var(--text-danger);
  }
  .grupo__titulo {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    margin: var(--space-2) 0 var(--space-1);
    font-size: var(--text-body-sm-size);
    color: var(--text-secondary);
  }
  .lista {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: var(--space-2);
  }
  .fila {
    display: grid;
    gap: var(--space-1);
    padding: var(--space-2);
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-sm);
  }
  .fila[data-activa="true"] {
    border-color: var(--border-strong);
    background: var(--surface-accent-subtle);
  }
  .fila__nombre {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-2);
    padding: 0;
    border: 0;
    background: transparent;
    color: inherit;
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .fila__nombre:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: var(--focus-offset);
  }
  .nombre {
    font-weight: var(--text-overline-weight);
  }
  .meta {
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .estado {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-2);
    margin: 0;
    font-size: var(--text-body-sm-size);
  }
  .estado[data-gravedad="error"] {
    color: var(--text-danger);
  }
  .estado[data-gravedad="aviso"] {
    color: var(--text-warning);
  }
  .estado[data-gravedad="correcto"] {
    color: var(--text-success);
  }
  .estado[data-gravedad="neutro"] {
    color: var(--text-secondary);
  }
  .fila__acciones {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
  }
</style>
