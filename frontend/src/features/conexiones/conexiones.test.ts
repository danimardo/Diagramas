// 013 T020/T021 a nivel de componente con puertos simulados: textos por clase
// de fallo (RF-123), estado de conexiones, indicador de avisos de 014 y el
// diálogo de autorización (UI-DEC-017).
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import { CATALOGOS, crearTraductor } from "../../shared/i18n/index.svelte";
import { FalloDominio } from "../../shared/puertos";
import { IndicadorAvisos } from "../ingenieria-inversa/indicador.svelte";
import { aviso, crearDobles } from "../ingenieria-inversa/dobles";
import DialogoAutorizacion from "./DialogoAutorizacion.svelte";
import PanelConexiones from "./PanelConexiones.svelte";
import { CATEGORIAS, conexion, crearDoblesConexiones } from "./dobles";
import { CLASES_FALLO, EstadoConexiones, colorSeguro, iconoDeCategoria } from "./estado.svelte";
import { textoDeError, textoDeEstado } from "./textos";

afterEach(() => document.body.replaceChildren());
const es = CATALOGOS.es;
const { t } = crearTraductor("es");

describe("textos por clase de fallo (RF-123)", () => {
  it.each(CLASES_FALLO)("la clase %s tiene un texto propio y no vacío", (clase) => {
    const e = textoDeEstado(t, { tipo: "fallo", clase }, { controlador: "ODBC Driver 18 for SQL Server", objeto: "ventas.facturas" });
    expect(e.texto.length).toBeGreaterThan(5);
    expect(e.gravedad).toBe("error");
  });

  it("nombra el controlador ausente y el objeto sin permiso", () => {
    expect(textoDeEstado(t, { tipo: "fallo", clase: "controlador" }, { controlador: "ODBC Driver 18 for SQL Server" }).texto).toContain("ODBC Driver 18 for SQL Server");
    expect(textoDeEstado(t, { tipo: "fallo", clase: "permisos" }, { objeto: "ventas.facturas" }).texto).toBe("Permiso insuficiente en ventas.facturas.");
  });

  it("las credenciales rechazadas y la cuenta bloqueada proponen revisar credenciales; la conectividad no", () => {
    expect(textoDeEstado(t, { tipo: "fallo", clase: "credenciales-rechazadas" }).accion).toBe("credenciales");
    expect(textoDeEstado(t, { tipo: "fallo", clase: "cuenta-bloqueada" }).accion).toBe("credenciales");
    expect(textoDeEstado(t, { tipo: "fallo", clase: "conectividad" }).accion).toBeUndefined();
    expect(textoDeEstado(t, { tipo: "sin-credenciales" }).accion).toBe("credenciales");
  });

  it("una clase desconocida cae en el texto genérico y un código sin texto no revela detalles", () => {
    expect(textoDeEstado(t, { tipo: "fallo", clase: "inventada" }).texto).toBe(es["cx.fallo.desconocido"]);
    expect(textoDeError(t, "XYZ-NADA")).toBe("No se pudo completar la acción (XYZ-NADA).");
    expect(textoDeError(t, "CON-PARAMETRO-PROHIBIDO")).toBe(es["cx.error.CON-PARAMETRO-PROHIBIDO"]);
    expect(textoDeError(t, "CON-TIEMPO-DE-ESPERA")).toBe(es["cx.fallo.tiempo-de-espera"]);
  });
});

describe("categorías de entorno", () => {
  it("los iconos de 013 se resuelven a iconos del sistema y un color solo se acepta si es hexadecimal", () => {
    expect(CATEGORIAS.map((c) => iconoDeCategoria(c.icono))).toEqual(["keyboard", "scale", "clock", "triangle-alert"]);
    expect(iconoDeCategoria("otro")).toBe("info");
    expect(colorSeguro("#1a2B3c")).toBe("#1a2B3c");
    expect(colorSeguro("red; background:url(x)")).toBeUndefined();
    expect(colorSeguro(undefined)).toBeUndefined();
  });
});

describe("estado de conexiones", () => {
  it("carga la biblioteca, cambia la conexión activa y su entorno y lee la autorización de producción", async () => {
    const d = crearDoblesConexiones();
    d.conexiones = [conexion({ id: "a", categoriaId: "desarrollo" }), conexion({ id: "b", nombre: "Pro", categoriaId: "produccion" })];
    const e = new EstadoConexiones(d.puertos);
    await e.cargar("p1");
    expect(e.conexiones).toHaveLength(2);
    expect(e.categoriaActiva).toBeUndefined();
    e.activar("a");
    expect(e.categoriaActiva?.etiqueta).toBe("DES");
    e.activar("b");
    expect(e.categoriaActiva?.etiqueta).toBe("PRO");
    expect(e.autorizaciones["b"]?.motivo).toBe("sin-autorizacion");
    expect(e.autorizaciones["a"]).toBeUndefined();
    // Sin proyecto no hay autorizaciones que leer.
    await e.cargar("");
    expect(e.autorizaciones).toEqual({});
  });

  it("un aviso de credenciales ausentes solo anota el estado y dar credenciales lo limpia", async () => {
    const d = crearDoblesConexiones();
    d.conexiones = [conexion({ id: "a" })];
    const e = new EstadoConexiones(d.puertos);
    await e.cargar("p1");
    const liberar = e.conectar();
    d.emitirAviso({ conexionId: "a", codigo: "CON-SIN-CREDENCIALES" });
    expect(e.lectura("a")).toEqual({ tipo: "sin-credenciales" });
    e.anotarCredenciales("a");
    expect(e.lectura("a")).toEqual({ tipo: "sin-comprobar" });
    d.emitirEstado({ conexionId: "a", resultado: "fallo", claseFallo: "tiempo-de-espera" });
    expect(e.lectura("a")).toEqual({ tipo: "fallo", clase: "tiempo-de-espera" });
    d.emitirEstado({ conexionId: "a", resultado: "exito" });
    expect(e.lectura("a")).toEqual({ tipo: "correcta" });
    liberar();
    d.emitirEstado({ conexionId: "a", resultado: "fallo", claseFallo: "tls" });
    expect(e.lectura("a")).toEqual({ tipo: "correcta" });
  });

  it("anotarPrueba traduce el código de la frontera a la clase de fallo", async () => {
    const e = new EstadoConexiones(crearDoblesConexiones().puertos);
    e.anotarPrueba("a", new FalloDominio({ codigo: "CON-CREDENCIALES-RECHAZADAS" }));
    expect(e.lectura("a")).toEqual({ tipo: "fallo", clase: "credenciales-rechazadas" });
    e.anotarPrueba("a", new FalloDominio({ codigo: "CON-PEDIR-CREDENCIALES" }));
    expect(e.lectura("a")).toEqual({ tipo: "sin-credenciales" });
    e.anotarPrueba("a", null);
    expect(e.lectura("a")).toEqual({ tipo: "correcta" });
  });
});

describe("indicador de avisos de 014", () => {
  it("lee los pendientes al montar y se actualiza con avisos:cambio", async () => {
    const d = crearDobles();
    d.avisos = [aviso({ id: "a1" }), aviso({ id: "a2", importancia: "baja" })];
    const ind = new IndicadorAvisos(d.puertos);
    const liberar = ind.conectar();
    await ind.leer("p1");
    expect(ind.total("p1")).toBe(2);
    expect(ind.altas["p1"]).toBe(1);
    d.reaparecer("a1"); // emite avisos:cambio con proyectos vacíos
    expect(ind.total("p1")).toBe(0);
    liberar();
  });
});

describe("autorización de producción (UI-SCR-026, UI-TEST-066)", () => {
  const montar = (extra: Record<string, unknown> = {}) => {
    const d = crearDoblesConexiones();
    d.conexiones = [conexion({ id: "b", nombre: "Pro", categoriaId: "produccion" })];
    const props = {
      open: true,
      conexion: d.conexiones[0],
      categoria: CATEGORIAS[3],
      proyectoId: "p1",
      franjas: "Cada 60 min",
      zona: "",
      proximas: [0, 1, 2, 3].map((i) => ({ instante: `2026-12-21T1${i}:00:00Z`, local: `2026-12-21 1${i}:00`, zonaLocal: "Europe/Madrid", zonaConexion: "" })),
      puertos: d.puertos,
      ...extra,
    };
    render(Proveedor, { props: { componente: DialogoAutorizacion, props } as never });
    return d;
  };

  it("«Autorizar» está deshabilitado hasta marcar la casilla y muestra solo las tres próximas con fecha y zona", async () => {
    const d = montar();
    const autorizar = (await screen.findByRole("button", { name: es["cx.aut.autorizar"] })) as HTMLButtonElement;
    expect(autorizar.disabled).toBe(true);
    const items = screen.getAllByRole("listitem");
    expect(items).toHaveLength(3);
    expect(items[0]?.textContent).toBe("2026-12-21 10:00 · Europe/Madrid");
    await fireEvent.click(screen.getByRole("checkbox", { name: es["cx.aut.entiendo"] }));
    expect(autorizar.disabled).toBe(false);
    await fireEvent.click(autorizar);
    await waitFor(() => expect(d.autorizaciones["b"]?.vigente).toBe(true));
    expect(d.autorizaciones["b"]?.horarios).toEqual(["Cada 60 min"]);
  });

  it("el error de la frontera se muestra con texto y no autoriza", async () => {
    const d = montar();
    d.puertos.autorizar = async () => {
      throw new FalloDominio({ codigo: "CON-NO-VALIDA", parametros: { campo: "zona" } });
    };
    await fireEvent.click(await screen.findByRole("checkbox", { name: es["cx.aut.entiendo"] }));
    await fireEvent.click(screen.getByRole("button", { name: es["cx.aut.autorizar"] }));
    expect((await screen.findByRole("alert")).textContent).toBe(es["cx.error.CON-NO-VALIDA"]);
    expect(d.autorizaciones["b"]).toBeUndefined();
  });
});

describe("credenciales suspendidas (RF-CRED-02)", () => {
  it("«Probar» no las reenvía: pide confirmación y solo entonces las reutiliza", async () => {
    const d = crearDoblesConexiones();
    d.conexiones = [conexion({ id: "a" })];
    d.fallos["a"] = { codigo: "CON-CREDENCIALES-SUSPENDIDAS" };
    const estado = new EstadoConexiones(d.puertos);
    await estado.cargar("p1");
    render(Proveedor, { props: { componente: PanelConexiones, props: { estado, puertos: d.puertos, proyectoId: "p1" } } });
    await fireEvent.click(screen.getByRole("button", { name: es["cx.accion.probar"].replace("{nombre}", "Ventas") }));
    const usar = await screen.findByRole("button", { name: es["cx.susp.reutilizar"] });
    expect(d.reutilizadas).toEqual([]);
    await fireEvent.click(usar);
    await waitFor(() => expect(d.reutilizadas).toEqual(["a"]));
    await waitFor(() => expect(screen.getByText(es["cx.estado.correcta"])).toBeTruthy());
  });
});

const nombreDe = (clave: keyof typeof es, nombre: string) => es[clave].replace("{nombre}", nombre);

async function montarPanel(preparar: (d: ReturnType<typeof crearDoblesConexiones>) => void, proyectoId = "p1") {
  const d = crearDoblesConexiones();
  preparar(d);
  const estado = new EstadoConexiones(d.puertos);
  await estado.cargar(proyectoId);
  render(Proveedor, { props: { componente: PanelConexiones, props: { estado, puertos: d.puertos, proyectoId } } });
  return { d, estado };
}

describe("aviso antes de conectar a producción (RF-CONEX-02, CA-CONEX-04 y 05)", () => {
  const produccion = (d: ReturnType<typeof crearDoblesConexiones>) => {
    d.conexiones = [conexion({ id: "b", nombre: "Pro", categoriaId: "produccion" })];
  };

  it("identifica conexión y entorno antes de abrirla; cancelar no conecta y aceptar sí", async () => {
    const { d } = await montarPanel(produccion);
    const probar = screen.getByRole("button", { name: nombreDe("cx.accion.probar", "Pro") });
    await fireEvent.click(probar);
    const aviso = await screen.findByRole("dialog", { name: es["cx.avisoPro.titulo"] });
    expect(aviso.textContent).toContain("Pro");
    expect(aviso.textContent).toContain("Producción");
    expect(aviso.textContent).toContain("db.local");
    expect(d.probadas).toEqual([]);
    await fireEvent.click(within(aviso).getAllByRole("button", { name: es["comun.cancelar"] }).at(-1)!);
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(d.probadas).toEqual([]);
    await fireEvent.click(probar);
    await fireEvent.click(await screen.findByRole("button", { name: es["cx.avisoPro.conectar"] }));
    await waitFor(() => expect(d.probadas).toEqual(["b"]));
  });

  it("con el aviso desactivado, o fuera de producción, conecta sin preguntar", async () => {
    const { d } = await montarPanel((x) => {
      x.categorias = x.categorias.map((c) => ({ ...c, avisoAlConectar: c.id === "desarrollo" }));
      x.conexiones = [conexion({ id: "a", nombre: "Des" }), conexion({ id: "b", nombre: "Pro", categoriaId: "produccion" })];
    });
    await fireEvent.click(screen.getByRole("button", { name: nombreDe("cx.accion.probar", "Des") }));
    await fireEvent.click(screen.getByRole("button", { name: nombreDe("cx.accion.probar", "Pro") }));
    await waitFor(() => expect(d.probadas).toEqual(["a", "b"]));
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("«Comprobar ahora» también avisa", async () => {
    const { d } = await montarPanel(produccion);
    await fireEvent.click(screen.getByRole("button", { name: nombreDe("cx.accion.comprobar", "Pro") }));
    await screen.findByRole("dialog", { name: es["cx.avisoPro.titulo"] });
    expect(d.comprobadas).toEqual([]);
    await fireEvent.click(screen.getByRole("button", { name: es["cx.avisoPro.conectar"] }));
    await waitFor(() => expect(d.comprobadas).toEqual(["b"]));
  });

  it("desactivar el aviso desde la sección Entorno personaliza la categoría", async () => {
    const { d } = await montarPanel(produccion);
    await fireEvent.click(screen.getByRole("button", { name: nombreDe("cx.accion.editar", "Pro") }));
    await fireEvent.click(await screen.findByRole("tab", { name: es["cx.sec.entorno"] }));
    const casilla = screen.getByRole("checkbox", { name: es["cx.campo.avisoAlConectar"].replace("{categoria}", "Producción") });
    await fireEvent.click(casilla);
    await fireEvent.click(screen.getByRole("checkbox", { name: es["cx.sinAviso.confirmo"] }));
    await fireEvent.click(screen.getByRole("button", { name: es["cx.guardar"] }));
    await waitFor(() => expect(d.categorias.find((c) => c.id === "produccion")?.avisoAlConectar).toBe(false));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await fireEvent.click(screen.getByRole("button", { name: nombreDe("cx.accion.probar", "Pro") }));
    await waitFor(() => expect(d.probadas).toEqual(["b"]));
  });

  it("al desmarcar el aviso lista las conexiones afectadas y no guarda ni prueba sin confirmar (PR-013-2)", async () => {
    const { d } = await montarPanel((x) => {
      x.conexiones = [
        conexion({ id: "b", nombre: "Pro", categoriaId: "produccion" }),
        conexion({ id: "c", nombre: "Pro réplica", categoriaId: "produccion" }),
        conexion({ id: "a", nombre: "Des" }),
      ];
    });
    await fireEvent.click(screen.getByRole("button", { name: nombreDe("cx.accion.editar", "Pro") }));
    await fireEvent.click(await screen.findByRole("tab", { name: es["cx.sec.entorno"] }));
    const casilla = screen.getByRole("checkbox", { name: es["cx.campo.avisoAlConectar"].replace("{categoria}", "Producción") });
    expect(screen.queryByRole("group", { name: es["cx.sinAviso.titulo"] })).toBeNull();
    await fireEvent.click(casilla);
    const grupo = screen.getByRole("group", { name: es["cx.sinAviso.titulo"] });
    expect(within(grupo).getAllByRole("listitem").map((li) => li.textContent)).toEqual(["Pro", "Pro réplica"]);
    const guardar = screen.getByRole("button", { name: es["cx.guardar"] }) as HTMLButtonElement;
    expect(guardar.disabled).toBe(true);
    await fireEvent.click(screen.getByRole("tab", { name: es["cx.sec.general"] }));
    await fireEvent.click(screen.getByRole("button", { name: es["cx.probar"] }));
    await screen.findByRole("group", { name: es["cx.sinAviso.titulo"] });
    expect(d.categorias.find((c) => c.id === "produccion")?.avisoAlConectar).toBe(true);
    expect(d.probadas).toEqual([]);
    // Recuperación: volver a marcar retira la confirmación y permite guardar.
    await fireEvent.click(screen.getByRole("checkbox", { name: es["cx.campo.avisoAlConectar"].replace("{categoria}", "Producción") }));
    expect(screen.queryByRole("group", { name: es["cx.sinAviso.titulo"] })).toBeNull();
    expect((screen.getByRole("button", { name: es["cx.guardar"] }) as HTMLButtonElement).disabled).toBe(false);
  });
});

describe("estado de reintentos y suspensión (013 T032)", () => {
  const proximo = "2026-12-21T10:42:00Z";
  const hora = new Date(proximo).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });

  it("muestra «reintento 2 de 3 a las HH:MM»", () => {
    const e = textoDeEstado(t, { tipo: "fallo", clase: "conectividad", reintento: { intento: 2, intentos: 3, proximo } });
    expect(e.texto).toBe(`Sin conexión · reintento 2 de 3 a las ${hora}`);
  });

  it("al abrir enseña la suspensión y el reintento pendiente sin pulsar «Probar»", async () => {
    const { d } = await montarPanel((x) => {
      x.conexiones = [conexion({ id: "a", nombre: "Uno" }), conexion({ id: "c", nombre: "Dos" })];
      x.estados = [
        { conexionId: "a", resultado: "fallo", claseFallo: "credenciales-rechazadas", suspendida: true },
        { conexionId: "c", resultado: "fallo", claseFallo: "conectividad", intento: 1, intentos: 3, proximo },
      ];
    });
    await waitFor(() => expect(screen.getByText(es["cx.fallo.credenciales-rechazadas"])).toBeTruthy());
    expect(screen.getByRole("button", { name: es["cx.accion.revisarCredenciales"] })).toBeTruthy();
    expect(screen.getByText(`Sin conexión · reintento 1 de 3 a las ${hora}`)).toBeTruthy();
    expect(d.probadas).toEqual([]);
  });
});

describe("«Comprobar ahora» (RF-CRED-05)", () => {
  const una = (d: ReturnType<typeof crearDoblesConexiones>) => {
    d.conexiones = [conexion({ id: "a", nombre: "Uno" })];
  };
  const boton = () => screen.getByRole("button", { name: nombreDe("cx.accion.comprobar", "Uno") }) as HTMLButtonElement;

  it("comprueba y resume el resultado", async () => {
    const { d } = await montarPanel(una);
    await fireEvent.click(boton());
    await waitFor(() => expect(screen.getByText(es["cx.comprobar.hecha"].replace("{nuevos}", "2"))).toBeTruthy());
    expect(d.comprobadas).toEqual(["a"]);
  });

  it("se deshabilita con motivo mientras hay una lectura en curso o sin proyecto", async () => {
    const { d, estado } = await montarPanel(una);
    estado.conectar();
    d.emitirEstado({ conexionId: "a", resultado: "", enCurso: true });
    await waitFor(() => expect(boton().disabled).toBe(true));
    expect(screen.getByText(es["cx.comprobar.enCurso"])).toBeTruthy();
    d.emitirEstado({ conexionId: "a", resultado: "exito" });
    await waitFor(() => expect(boton().disabled).toBe(false));
    document.body.replaceChildren();
    await montarPanel(una, "");
    expect(boton().disabled).toBe(true);
  });

  it("un fallo muestra su estado y unas credenciales que faltan se piden", async () => {
    const { d } = await montarPanel(una);
    d.fallos["a"] = { codigo: "CON-PEDIR-CREDENCIALES" };
    await fireEvent.click(boton());
    await screen.findByRole("dialog", { name: nombreDe("cx.cred.titulo", "Uno") });
  });
});

describe("reintentos en el diálogo (RF-CRED-03)", () => {
  const abrir = async () => {
    const x = await montarPanel((d) => {
      d.conexiones = [conexion({ id: "a", nombre: "Uno", reintentos: { activos: true, esperasMin: [1, 5, 15] } })];
    });
    await fireEvent.click(screen.getByRole("button", { name: nombreDe("cx.accion.editar", "Uno") }));
    await fireEvent.click(await screen.findByRole("tab", { name: es["cx.sec.comprobaciones"] }));
    return x;
  };
  const esperas = () => screen.getByLabelText(es["cx.reintentos.esperas"]) as HTMLInputElement;
  const guardar = () => screen.getByRole("button", { name: es["cx.guardar"] }) as HTMLButtonElement;

  it("guarda las esperas escritas y permite desactivarlos", async () => {
    const { d } = await abrir();
    expect(esperas().value).toBe("1, 5, 15");
    await fireEvent.input(esperas(), { target: { value: "2, 6" } });
    await fireEvent.click(screen.getByRole("checkbox", { name: es["cx.reintentos.activos"] }));
    await fireEvent.click(guardar());
    await waitFor(() => expect(d.guardados.at(-1)?.reintentos).toEqual({ activos: false, esperasMin: [2, 6] }));
  });

  it("una espera fuera de rango se explica y no deja guardar", async () => {
    const { d } = await abrir();
    for (const malo of ["0", "1441", "uno", "", Array(17).fill("1").join(",")]) {
      await fireEvent.input(esperas(), { target: { value: malo } });
      expect(guardar().disabled).toBe(true);
    }
    expect(screen.getByText(es["cx.reintentos.noValidas"])).toBeTruthy();
    expect(d.guardados).toEqual([]);
  });
});
