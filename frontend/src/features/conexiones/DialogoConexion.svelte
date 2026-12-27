<script lang="ts">
  // UI-SCR-009 · Conexión: secciones General, Credenciales, Entorno,
  // Comprobaciones y Actividad. «Probar» guarda y lee solo el catálogo, con
  // progreso en línea y Cancelar. Un controlador ausente se nombra (RF-122).
  // Sacar una conexión de producción pide confirmación con los nombres de
  // ambas categorías (RF-124). La zona y el motor no admiten texto libre.
  import Explica from "../ayuda/Explica.svelte";
  import { tick } from "svelte";
  import { Button, Checkbox, Dialog, FormField, Input, Select, TabPanel, Tabs } from "../../design-system";
  import { MOTORES, type Autorizacion, type Conexion } from "../../shared/contratos-conexiones";
  import type { Proxima } from "../../shared/contratos-ingenieria";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { PuertosConexiones } from "../../shared/puertos-conexiones";
  import type { PuertosIngenieria } from "../../shared/puertos-ingenieria";
  import Programacion from "../ingenieria-inversa/Programacion.svelte";
  import ActividadConexion from "./ActividadConexion.svelte";
  import DialogoAutorizacion from "./DialogoAutorizacion.svelte";
  import DialogoCredenciales from "./DialogoCredenciales.svelte";
  import { codigoDe, type EstadoConexiones } from "./estado.svelte";
  import type { GuardaProduccion } from "./guarda.svelte";
  import Insignia from "./Insignia.svelte";
  import Suspension from "./Suspension.svelte";
  import { textoDeError, textoDeEstado } from "./textos";
  import { FalloDominio } from "../../shared/puertos";

  interface Props {
    open: boolean;
    estado: EstadoConexiones;
    puertos: PuertosConexiones;
    ingenieria?: PuertosIngenieria | undefined;
    /** Conexión que se edita; `null` crea una nueva. */
    conexion: Conexion | null;
    /** Sección inicial (p. ej. «comprobaciones» desde «Revisar y autorizar»). */
    seccion?: string;
    /** Aviso previo a conectar a producción (CA-CONEX-05). */
    guarda?: GuardaProduccion | undefined;
    onGuardada?: (c: Conexion) => void;
  }

  let { open = $bindable(), estado, puertos, ingenieria, conexion, seccion = "general", guarda, onGuardada }: Props = $props();
  const t = usarTraductor().t;

  /** Borrador del formulario: todo texto, para no arrastrar opcionales indefinidos. */
  interface Borrador {
    nombre: string;
    motor: string;
    servidor: string;
    puerto: string;
    instancia: string;
    base: string;
    ruta: string;
    dsn: string;
    controlador: string;
    usuario: string;
    autenticacion: string;
    categoriaId: string;
    carpeta: string;
    etiquetas: string;
    favorita: boolean;
    global: boolean;
    tls: string;
    reintentosActivos: boolean;
    /** Esperas en minutos separadas por comas (RF-CRED-03). */
    esperas: string;
  }

  const OPCION_TLS: Record<string, { clave: string; valores: string[] } | undefined> = {
    postgres: { clave: "sslmode", valores: ["disable", "prefer", "require", "verify-ca", "verify-full"] },
    sqlserver: { clave: "encrypt", valores: ["disable", "true", "strict"] },
    mysql: { clave: "tls", valores: ["false", "preferred", "true", "skip-verify"] },
    mariadb: { clave: "tls", valores: ["false", "preferred", "true", "skip-verify"] },
  };

  function desde(c: Conexion | null): Borrador {
    const p = c?.parametros ?? {};
    const op = OPCION_TLS[c?.motor ?? "postgres"];
    return {
      nombre: c?.nombre ?? "",
      motor: c?.motor ?? "postgres",
      servidor: p.servidor ?? "",
      puerto: p.puerto ? String(p.puerto) : "",
      instancia: p.instancia ?? "",
      base: p.base ?? "",
      ruta: p.ruta ?? "",
      dsn: p.dsn ?? "",
      controlador: p.controlador ?? "",
      usuario: p.usuario ?? "",
      autenticacion: p.autenticacion ?? "contrasena",
      categoriaId: c?.categoriaId ?? estado.categorias[0]?.id ?? "",
      carpeta: c?.carpeta ?? "",
      etiquetas: (c?.etiquetas ?? []).join(", "),
      favorita: c?.favorita ?? false,
      global: c ? c.ambito === "global" : !estado.proyectoId,
      tls: (op && p.opciones?.[op.clave]) || "",
      reintentosActivos: c?.reintentos?.activos ?? true,
      esperas: (c?.reintentos?.esperasMin ?? [1, 5, 15]).join(", "),
    };
  }

  let b = $state<Borrador>(desde(null));
  let guardada = $state<Conexion | null>(null);
  let pestana = $state("general");
  let error = $state<{ codigo: string; parametros?: Record<string, string> | undefined } | null>(null);
  let guardando = $state(false);
  let probando = $state(false);
  let resultadoPrueba = $state<{ ok: true; version: string; admitida: boolean } | { ok: false; codigo: string; parametros?: Record<string, string> | undefined } | null>(null);
  let secuenciaPrueba = 0;
  let confirmaSalida = $state(false);
  let invalidadas = $state(false);
  let pedirCredenciales = $state(false);
  let pedirAutorizacion = $state(false);
  let proximas = $state<Proxima[]>([]);
  let franjas = $state("");
  let zonaProg = $state("");
  let autorizacion = $state<Autorizacion | null>(null);
  let nombre = $state<HTMLInputElement | undefined>();

  $effect(() => {
    if (!open) return;
    // Cada apertura parte de la conexión indicada, sin arrastrar el borrador anterior.
    b = desde(conexion);
    guardada = conexion;
    pestana = seccion;
    error = null;
    resultadoPrueba = null;
    confirmaSalida = false;
    invalidadas = false;
    avisos = {};
    confirmaSinAviso = false;
    autorizacion = null;
    if (conexion?.id && estado.proyectoId && estado.esProduccion(conexion)) void leerAutorizacion(conexion.id);
    void tick().then(() => nombre?.focus());
  });

  async function leerAutorizacion(id: string) {
    try {
      autorizacion = await puertos.autorizacion(estado.proyectoId, id);
    } catch {
      autorizacion = null;
    }
  }

  const categoria = $derived(estado.categoria(b.categoriaId));

  /** Cambios sin guardar del aviso al conectar, por categoría. */
  let avisos = $state<Record<string, boolean>>({});
  let confirmaSinAviso = $state(false);
  /** PR-013-2: desmarcar el aviso de una categoría de producción se confirma. */
  const desactivaAviso = $derived(Boolean(categoria?.clase === "produccion" && categoria.avisoAlConectar && avisos[categoria.id ?? ""] === false));
  const afectadas = $derived([
    ...estado.conexiones.filter((c) => c.categoriaId === b.categoriaId && c.id !== guardada?.id).map((c) => ({ id: c.id ?? c.nombre, nombre: c.nombre })),
    ...(b.nombre.trim() ? [{ id: guardada?.id ?? "", nombre: b.nombre.trim() }] : []),
  ].sort((x, y) => x.nombre.localeCompare(y.nombre)));

  function cambiarAviso(v: boolean) {
    avisos[b.categoriaId] = v;
    confirmaSinAviso = false;
  }

  const esperasMin = $derived.by(() => {
    const partes = b.esperas.split(",").map((e) => e.trim());
    const valores = partes.map(Number);
    return partes.length <= 16 && partes.every((p) => /^\d+$/.test(p)) && valores.every((v) => v >= 1 && v <= 1440) ? valores : null;
  });

  const categoriaPrevia = $derived(guardada ? estado.categoria(guardada.categoriaId) : undefined);
  const saleDeProduccion = $derived(Boolean(guardada?.id && categoriaPrevia?.clase === "produccion" && categoria && categoria.clase !== "produccion"));
  const esProduccion = $derived(categoria?.clase === "produccion");
  const ES_ARCHIVO = $derived(b.motor === "sqlite");
  const ES_ODBC = $derived(b.motor === "odbc");
  const SIN_SERVIDOR = $derived(ES_ARCHIVO || ES_ODBC);

  function cambiarMotor(m: string) {
    b.motor = m;
    b.tls = "";
    b.autenticacion = m === "sqlite" ? "ninguna" : b.autenticacion === "windows" && m !== "sqlserver" && m !== "odbc" ? "contrasena" : b.autenticacion;
  }

  function construir(): Conexion {
    const opciones: Record<string, string> = {};
    const op = OPCION_TLS[b.motor];
    if (op && b.tls) opciones[op.clave] = b.tls;
    const parametros: Conexion["parametros"] = {};
    const texto = (k: "servidor" | "instancia" | "base" | "ruta" | "dsn" | "controlador" | "usuario", v: string) => {
      if (v.trim() !== "") parametros[k] = v.trim();
    };
    if (b.motor === "sqlite") texto("ruta", b.ruta);
    else {
      if (b.motor === "odbc") {
        texto("controlador", b.controlador);
        texto("dsn", b.dsn);
      } else texto("servidor", b.servidor);
      if (b.puerto !== "" && b.motor !== "odbc") parametros.puerto = Number(b.puerto);
      if (b.motor === "sqlserver") texto("instancia", b.instancia);
      texto("base", b.base);
      texto("usuario", b.usuario);
      parametros.autenticacion = b.autenticacion;
    }
    if (Object.keys(opciones).length) parametros.opciones = opciones;
    const x: Conexion = {
      ...(guardada?.id ? { id: guardada.id } : {}),
      nombre: b.nombre.trim(),
      ambito: b.global || !estado.proyectoId ? "global" : "proyecto",
      ...(!b.global && estado.proyectoId ? { proyectoId: estado.proyectoId } : {}),
      motor: b.motor,
      parametros,
      categoriaId: b.categoriaId,
      ...(b.carpeta.trim() ? { carpeta: b.carpeta.trim() } : {}),
      etiquetas: b.etiquetas.split(",").map((e) => e.trim()).filter(Boolean),
      ...(b.favorita ? { favorita: true } : {}),
      ...(guardada?.credencialRef ? { credencialRef: guardada.credencialRef } : {}),
      ...(guardada?.conectarS ? { conectarS: guardada.conectarS } : {}),
      ...(guardada?.catalogoS ? { catalogoS: guardada.catalogoS } : {}),
      ...(esperasMin ? { reintentos: { activos: b.reintentosActivos, esperasMin } } : {}),
    };
    if (saleDeProduccion && confirmaSalida && guardada?.id) x.confirmarSalida = guardada.id;
    return x;
  }

  async function guardar(): Promise<Conexion | null> {
    // «Probar» también guarda: sin confirmación no se cambia la categoría.
    if (desactivaAviso && !confirmaSinAviso) {
      pestana = "entorno";
      return null;
    }
    guardando = true;
    error = null;
    if (!esperasMin) {
      guardando = false;
      pestana = "comprobaciones";
      return null;
    }
    try {
      const cat = categoria;
      if (cat && cat.id && cat.id in avisos && avisos[cat.id] !== Boolean(cat.avisoAlConectar)) await puertos.guardarCategoria({ ...cat, avisoAlConectar: avisos[cat.id] === true });
      const g = await puertos.guardar(construir());
      guardada = g.conexion;
      b = desde(g.conexion);
      confirmaSalida = false;
      invalidadas = g.autorizacionInvalidada.length > 0;
      await estado.cargar(estado.proyectoId);
      onGuardada?.(g.conexion);
      return g.conexion;
    } catch (e) {
      error = { codigo: codigoDe(e), ...(e instanceof FalloDominio && e.parametros ? { parametros: e.parametros } : {}) };
      return null;
    } finally {
      guardando = false;
    }
  }

  async function guardarYCerrar() {
    if (await guardar()) open = false;
  }

  async function probar() {
    const g = await guardar();
    if (!g?.id) return;
    if (guarda && !(await guarda.pedir(g, estado.categoria(g.categoriaId)))) return;
    const secuencia = ++secuenciaPrueba;
    probando = true;
    resultadoPrueba = null;
    try {
      const info = await puertos.probar(g.id);
      if (secuencia !== secuenciaPrueba) return;
      resultadoPrueba = { ok: true, version: info.version, admitida: info.admitida };
      estado.anotarPrueba(g.id, null);
    } catch (e) {
      if (secuencia !== secuenciaPrueba) return;
      resultadoPrueba = { ok: false, codigo: codigoDe(e), ...(e instanceof FalloDominio && e.parametros ? { parametros: e.parametros } : {}) };
      estado.anotarPrueba(g.id, e);
      if (codigoDe(e) === "CON-PEDIR-CREDENCIALES") pedirCredenciales = true;
    } finally {
      if (secuencia === secuenciaPrueba) probando = false;
    }
  }

  /** Cancelar descarta el resultado: la lectura ya enviada termina por sus plazos. */
  function cancelarPrueba() {
    secuenciaPrueba++;
    probando = false;
    resultadoPrueba = null;
  }

  function descripcionFranja(d: { intervaloMinutos: number; alAbrir: boolean }): string {
    const partes: string[] = [];
    if (d.intervaloMinutos > 0) partes.push(t("cx.aut.cada", { minutos: d.intervaloMinutos }));
    if (d.alAbrir) partes.push(t("cx.aut.alAbrir"));
    return partes.join(" · ");
  }

  async function alProgramada(e: { proximas: Proxima[] }, d: { intervaloMinutos: number; zona: string; alAbrir: boolean }) {
    franjas = descripcionFranja(d);
    zonaProg = d.zona;
    proximas = e.proximas;
    if (!esProduccion || !guardada?.id) return;
    await leerAutorizacion(guardada.id);
    if (!autorizacion?.vigente) pedirAutorizacion = true;
  }

  /** «Revisar y autorizar»: reanuda la programación existente y abre UI-SCR-026 con sus próximas ejecuciones. */
  async function revisarYAutorizar() {
    if (!guardada?.id || !ingenieria) return;
    try {
      const e = await ingenieria.inversa.reanudar(estado.proyectoId, guardada.id);
      proximas = e.proximas;
      franjas ||= t("cx.aut.franjaProgramada");
      pedirAutorizacion = true;
    } catch {
      pestana = "comprobaciones";
      error = { codigo: "CON-SIN-PROGRAMACION" };
    }
  }

  const textoAutorizacion = $derived.by(() => {
    if (!esProduccion || !autorizacion) return null;
    if (autorizacion.vigente) return { clave: "cx.aut.estado.vigente", accion: false };
    if (autorizacion.motivo === "huella-cambiada") return { clave: "cx.aut.estado.cambio", accion: true };
    // La suspendida la presenta <Suspension>, con su reanudación.
    if (autorizacion.motivo === "suspendida") return null;
    return { clave: "cx.aut.estado.sin", accion: false };
  });

  const ITEMS = $derived([
    { value: "general", label: t("cx.sec.general") },
    { value: "credenciales", label: t("cx.sec.credenciales") },
    { value: "entorno", label: t("cx.sec.entorno") },
    { value: "comprobaciones", label: t("cx.sec.comprobaciones") },
    ...(guardada?.id ? [{ value: "actividad", label: t("cx.sec.actividad") }] : []),
  ]);
  const MOTOR_TEXTO = (m: string) => t(`cx.motor.${m}` as ClaveTexto);
</script>

<Dialog bind:open title={guardada?.id ? t("cx.dlg.editar", { nombre: guardada.nombre }) : t("cx.dlg.nueva")} closeLabel={t("comun.cancelar")} size="lg">
  <form
    class="formulario"
    onsubmit={(e) => {
      e.preventDefault();
      void guardarYCerrar();
    }}
  >
    <Tabs items={ITEMS} bind:value={pestana}>
      <TabPanel value="general">
        <div class="rejilla">
          <FormField label={t("cx.campo.nombre")} required error={error?.parametros?.campo === "nombre" ? t("cx.error.CON-NO-VALIDA") : undefined}>
            {#snippet children({ id, describedBy })}
              <Input {id} bind:ref={nombre} bind:value={b.nombre} aria-describedby={describedBy} required maxlength={256} />
            {/snippet}
          </FormField>
          <FormField label={t("cx.campo.motor")}>
            {#snippet children({ id })}
              <Select {id} value={b.motor} onchange={(e) => cambiarMotor(e.currentTarget.value)}>
                {#each MOTORES as m (m)}<option value={m}>{MOTOR_TEXTO(m)}</option>{/each}
              </Select>
            {/snippet}
          </FormField>
          {#if ES_ARCHIVO}
            <FormField label={t("cx.campo.ruta")} description={t("cx.campo.rutaAyuda")} required>
              {#snippet children({ id, describedBy })}
                <Input {id} bind:value={b.ruta} aria-describedby={describedBy} required />
              {/snippet}
            </FormField>
          {:else if ES_ODBC}
            <FormField label={t("cx.campo.controlador")}>
              {#snippet children({ id })}
                <Input {id} bind:value={b.controlador} placeholder="ODBC Driver 18 for SQL Server" />
              {/snippet}
            </FormField>
            <FormField label={t("cx.campo.dsn")}>
              {#snippet children({ id })}
                <Input {id} bind:value={b.dsn} />
              {/snippet}
            </FormField>
          {/if}
          {#if !SIN_SERVIDOR}
            <FormField label={t("cx.campo.servidor")} required>
              {#snippet children({ id })}
                <Input {id} bind:value={b.servidor} required />
              {/snippet}
            </FormField>
            <FormField label={t("cx.campo.puerto")}>
              {#snippet children({ id })}
                <Input {id} inputmode="numeric" pattern="[0-9]*" maxlength={5} bind:value={b.puerto} />
              {/snippet}
            </FormField>
            {#if b.motor === "sqlserver"}
              <FormField label={t("cx.campo.instancia")}>
                {#snippet children({ id })}
                  <Input {id} bind:value={b.instancia} />
                {/snippet}
              </FormField>
            {/if}
          {/if}
          {#if !ES_ARCHIVO}
            <FormField label={t("cx.campo.base")}>
              {#snippet children({ id })}
                <Input {id} bind:value={b.base} />
              {/snippet}
            </FormField>
            <FormField label={t("cx.campo.autenticacion")}>
              {#snippet children({ id })}
                <Select {id} bind:value={b.autenticacion}>
                  <option value="contrasena">{t("cx.auth.contrasena")}</option>
                  {#if b.motor === "sqlserver" || b.motor === "odbc"}<option value="windows">{t("cx.auth.windows")}</option>{/if}
                  <option value="ninguna">{t("cx.auth.ninguna")}</option>
                </Select>
              {/snippet}
            </FormField>
            <FormField label={t("cx.campo.usuario")}>
              {#snippet children({ id })}
                <Input {id} bind:value={b.usuario} autocomplete="off" />
              {/snippet}
            </FormField>
          {/if}
          {#if OPCION_TLS[b.motor]}
            <FormField label={t("cx.campo.tls")}>
              {#snippet children({ id })}
                <Select {id} bind:value={b.tls}>
                  <option value="">{t("cx.campo.tlsPredeterminado")}</option>
                  {#each OPCION_TLS[b.motor]?.valores ?? [] as v (v)}<option value={v}>{v}</option>{/each}
                </Select>
              {/snippet}
            </FormField>
          {/if}
        </div>
        <div class="prueba" aria-live="polite">
          <Button variant="secondary" onclick={probar} disabled={probando || guardando}>{t("cx.probar")}</Button>
          {#if probando}
            <span role="status">{t("cx.probando")}</span>
            <Button variant="secondary" onclick={cancelarPrueba}>{t("comun.cancelar")}</Button>
          {:else if resultadoPrueba?.ok}
            <span role="status" class="prueba__ok">{t("cx.prueba.ok", { version: resultadoPrueba.version })}{resultadoPrueba.admitida ? "" : ` · ${t("cx.prueba.noAdmitida")}`}</span>
          {:else if resultadoPrueba}
            {@const r = resultadoPrueba}
            <span role="alert" class="prueba__fallo">{textoDeError(t, r.codigo, r.parametros)}</span>
            {#if r.codigo === "CON-PEDIR-CREDENCIALES" || r.codigo === "CON-CREDENCIALES-SUSPENDIDAS" || textoDeEstado(t, { tipo: "fallo", clase: r.codigo.slice(4).toLowerCase() }).accion}
              <Button variant="secondary" onclick={() => (pedirCredenciales = true)}>{t("cx.accion.revisarCredenciales")}</Button>
            {/if}
          {/if}
        </div>
      </TabPanel>

      <TabPanel value="credenciales">
        <p class="texto">{t("cx.sec.credenciales.ayuda")}</p>
        <p class="texto">{guardada?.credencialRef ? t("cx.cred.enAlmacen") : t("cx.cred.noGuardadas")}</p>
        <Button variant="secondary" onclick={() => (pedirCredenciales = true)} disabled={!guardada?.id}>{t("cx.accion.introducirCredenciales")}</Button>
        {#if !guardada?.id}<p class="texto">{t("cx.cred.guardaPrimero")}</p>{/if}
      </TabPanel>

      <TabPanel value="entorno">
        <div class="rejilla">
          <FormField label={t("cx.campo.categoria")}>
            {#snippet children({ id })}
              <Select {id} bind:value={b.categoriaId}>
                {#each estado.categorias as c (c.id)}<option value={c.id}>{c.etiqueta} · {c.nombre}</option>{/each}
              </Select>
            {/snippet}
          </FormField>
          <div class="entorno con-ayuda"><Insignia {categoria} /><Explica de="entornos" /></div>
          {#if categoria?.clase === "produccion"}
            <Checkbox bind:checked={() => avisos[b.categoriaId] ?? Boolean(categoria?.avisoAlConectar), cambiarAviso} label={t("cx.campo.avisoAlConectar", { categoria: categoria.nombre })} />
          {/if}
          <FormField label={t("cx.campo.carpeta")}>
            {#snippet children({ id })}
              <Input {id} bind:value={b.carpeta} maxlength={256} />
            {/snippet}
          </FormField>
          <FormField label={t("cx.campo.etiquetas")} description={t("cx.campo.etiquetasAyuda")}>
            {#snippet children({ id, describedBy })}
              <Input {id} bind:value={b.etiquetas} aria-describedby={describedBy} />
            {/snippet}
          </FormField>
        </div>
        <Checkbox bind:checked={b.favorita} label={t("cx.campo.favorita")} />
        <Checkbox bind:checked={b.global} disabled={!estado.proyectoId} label={t("cx.campo.global")} />
        {#if !estado.proyectoId}<p class="texto">{t("cx.campo.globalSinProyecto")}</p>{/if}
        {#if desactivaAviso && categoria}
          <div class="confirmacion" role="group" aria-label={t("cx.sinAviso.titulo")}>
            <p>{t("cx.sinAviso.texto", { categoria: categoria.nombre })}</p>
            <ul>
              {#each afectadas as a (a.id)}<li>{a.nombre}</li>{/each}
            </ul>
            <p>{t("cx.sinAviso.otros")}</p>
            <Checkbox bind:checked={confirmaSinAviso} label={t("cx.sinAviso.confirmo")} />
          </div>
        {/if}
        {#if saleDeProduccion}
          <div class="confirmacion" role="group" aria-label={t("cx.salida.titulo")}>
            <p>{t("cx.salida.texto", { de: categoriaPrevia?.nombre ?? "", a: categoria?.nombre ?? "" })}</p>
            <Checkbox bind:checked={confirmaSalida} label={t("cx.salida.confirmo")} />
          </div>
        {/if}
      </TabPanel>

      <TabPanel value="comprobaciones">
        <fieldset class="reintentos">
          <legend>{t("cx.reintentos.titulo")}</legend>
          <Checkbox bind:checked={b.reintentosActivos} label={t("cx.reintentos.activos")} />
          <FormField label={t("cx.reintentos.esperas")} description={t("cx.reintentos.ayuda")} error={esperasMin ? undefined : t("cx.reintentos.noValidas")}>
            {#snippet children({ id, describedBy })}
              <Input {id} bind:value={b.esperas} aria-describedby={describedBy} inputmode="numeric" />
            {/snippet}
          </FormField>
        </fieldset>
        {#if !estado.proyectoId}
          <p class="texto">{t("cx.comp.sinProyecto")}</p>
        {:else if !guardada?.id}
          <p class="texto">{t("cx.comp.guardaPrimero")}</p>
        {:else if !ingenieria}
          <p class="texto">{t("cx.comp.noDisponible")}</p>
        {:else}
          {#if textoAutorizacion}
            <p class="autorizacion" role="status" data-estado-autorizacion={autorizacion?.motivo ?? "vigente"}>
              {t(textoAutorizacion.clave as ClaveTexto)}
              {#if textoAutorizacion.accion}
                <Button variant="secondary" size="sm" onclick={revisarYAutorizar}>{t("cx.aut.revisar")}</Button>
              {/if}
            </p>
          {/if}
          {#if esProduccion && autorizacion && (autorizacion.vigente || autorizacion.motivo === "suspendida")}
            <Suspension {puertos} {autorizacion} onCambio={async (a) => {
              autorizacion = a;
              await estado.cargarAutorizaciones();
            }} />
          {/if}
          <Programacion puertos={ingenieria} proyectoId={estado.proyectoId} conexionId={guardada.id} produccion={esProduccion} onProgramada={alProgramada} />
        {/if}
      </TabPanel>

      {#if guardada?.id}
        <TabPanel value="actividad">
          <ActividadConexion {puertos} conexionId={guardada.id} />
        </TabPanel>
      {/if}
    </Tabs>

    {#if invalidadas}
      <p role="status" class="aviso">{t("cx.aut.invalidada")}</p>
    {/if}
    {#if error}
      <p role="alert" class="error">{textoDeError(t, error.codigo, error.parametros)}</p>
    {/if}
    <div class="acciones">
      <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
      <Button type="submit" variant="primary" disabled={guardando || !esperasMin || (saleDeProduccion && !confirmaSalida) || (desactivaAviso && !confirmaSinAviso)}>{t("cx.guardar")}</Button>
    </div>
  </form>
</Dialog>

<DialogoCredenciales bind:open={pedirCredenciales} conexion={guardada ?? undefined} {puertos} onDadas={(id) => estado.anotarCredenciales(id)} />
<DialogoAutorizacion
  bind:open={pedirAutorizacion}
  conexion={guardada ?? undefined}
  {categoria}
  proyectoId={estado.proyectoId}
  {franjas}
  zona={zonaProg}
  {proximas}
  {puertos}
  onAutorizada={async () => {
    if (guardada?.id) await leerAutorizacion(guardada.id);
    await estado.cargarAutorizaciones();
  }}
/>

<style>
  .formulario {
    display: grid;
    gap: var(--space-3);
  }
  .rejilla {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--space-3);
    margin-bottom: var(--space-3);
  }
  .reintentos {
    display: grid;
    gap: var(--space-2);
    margin: 0 0 var(--space-3);
    padding: var(--space-3);
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-sm);
  }
  .entorno {
    display: flex;
    align-items: end;
  }
  .prueba {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-2);
  }
  .prueba__ok {
    color: var(--text-success);
  }
  .prueba__fallo,
  .error {
    color: var(--text-danger);
  }
  .error,
  .aviso {
    margin: 0;
  }
  .aviso {
    color: var(--text-warning);
  }
  .texto {
    margin: 0 0 var(--space-2);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .autorizacion {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: 0 0 var(--space-2);
    color: var(--text-warning);
  }
  .confirmacion {
    margin-top: var(--space-3);
    padding: var(--space-3);
    border: 1px solid var(--status-warning);
    border-radius: var(--radius-sm);
  }
  .confirmacion p {
    margin: 0 0 var(--space-2);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
