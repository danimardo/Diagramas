// 005 · T012: divisiones, movimiento de vistas, maximizar y distribuciones
// guardadas (RF-017). La interfaz y las ventanas nativas se comprueban aparte.
import { describe, expect, it } from "vitest";
import { ANCHO_MINIMO, Disposicion, ladoDe, leerElegida, leerGuardadas, MAX_DISTRIBUCIONES, type Division } from "./disposicion.svelte";

describe("Disposicion", () => {
  it("RF-150 · empieza con el código a la izquierda y el lienzo a la derecha, al 50 %", () => {
    const d = new Disposicion();
    expect(d.raiz.tipo).toBe("division");
    expect((d.raiz as Division).direccion).toBe("horizontal");
    expect((d.raiz as Division).ratio).toBe(0.5);
    expect(d.paneles.map((p) => p.vistas)).toEqual([["codigo"], ["lienzo"]]);
  });

  it("dividir reorienta la división que separa código y lienzo", () => {
    const d = new Disposicion();
    expect(d.dividir("horizontal")).toBe(true);
    expect((d.raiz as Division).direccion).toBe("horizontal");
    d.dividir("vertical");
    expect((d.raiz as Division).direccion).toBe("vertical");
  });

  it("mover una vista a otro panel los junta como pestañas y colapsa la división; dividir los separa", () => {
    const d = new Disposicion();
    const destino = d.panelDe("codigo")!.id;
    expect(d.moverVista("lienzo", destino)).toBe(true);
    expect(d.raiz.tipo).toBe("panel");
    expect(d.paneles[0]?.vistas).toEqual(["codigo", "lienzo"]);
    expect(d.paneles[0]?.activa).toBe("lienzo");
    expect(d.moverVista("lienzo", destino)).toBe(false);
    expect(d.dividir("horizontal")).toBe(true);
    expect(d.paneles.map((p) => p.vistas)).toEqual([["codigo"], ["lienzo"]]);
    expect((d.raiz as Division).direccion).toBe("horizontal");
  });

  it("soltar una pestaña en un borde divide ese lado; en el centro, la junta", () => {
    expect([ladoDe(0.1, 0.5), ladoDe(0.9, 0.5), ladoDe(0.5, 0.1), ladoDe(0.5, 0.9), ladoDe(0.5, 0.5)]).toEqual(["izquierda", "derecha", "arriba", "abajo", "centro"]);
    const d = new Disposicion();
    expect(d.unir()).toBe(true);
    expect(d.unir()).toBe(false);
    const junto = d.paneles[0]!.id;
    expect(d.soltarEn("lienzo", junto, "centro")).toBe(false);
    expect(d.soltarEn("lienzo", junto, "izquierda")).toBe(true);
    expect((d.raiz as Division).direccion).toBe("horizontal");
    expect(d.paneles.map((p) => p.vistas)).toEqual([["lienzo"], ["codigo"]]);
    // Un panel con una sola vista no se divide consigo mismo.
    expect(d.soltarEn("lienzo", d.panelDe("lienzo")!.id, "abajo")).toBe(false);
    expect(d.soltarEn("lienzo", d.panelDe("codigo")!.id, "abajo")).toBe(true);
    expect((d.raiz as Division).direccion).toBe("vertical");
    expect(d.paneles.map((p) => p.vistas)).toEqual([["codigo"], ["lienzo"]]);
  });

  it("maximiza el panel enfocado y restaura; maximizar se limpia si el panel desaparece", () => {
    const d = new Disposicion();
    d.enfocado = d.panelDe("lienzo")!.id;
    d.alternarMaximizado();
    expect(d.maximizado).toBe(d.panelDe("lienzo")!.id);
    d.alternarMaximizado();
    expect(d.maximizado).toBeNull();
    d.alternarMaximizado();
    d.moverVista("lienzo", d.panelDe("codigo")!.id);
    expect(d.maximizado).toBeNull();
  });

  it("el ratio queda entre 0,1 y 0,9", () => {
    const d = new Disposicion();
    const id = d.raiz.id;
    d.ajustarRatio(id, 5);
    expect((d.raiz as Division).ratio).toBe(0.9);
    d.ajustarRatio(id, -1);
    expect((d.raiz as Division).ratio).toBe(0.1);
  });

  it("sacar el lienzo a otra ventana lo quita del área y traerlo lo devuelve en división", () => {
    const d = new Disposicion();
    expect(d.sacarAVentana("lienzo")).toBe(true);
    expect(d.externas).toEqual(["lienzo"]);
    expect(d.paneles.map((p) => p.vistas)).toEqual([["codigo"]]);
    expect(d.sacarAVentana("codigo")).toBe(false); // el área nunca queda vacía
    d.traerDeVentana("lienzo");
    expect(d.externas).toEqual([]);
    expect(d.paneles.flatMap((p) => p.vistas).sort()).toEqual(["codigo", "lienzo"]);
  });

  it("guarda, aplica, sustituye por nombre y borra distribuciones; restablecer vuelve a la inicial", () => {
    const d = new Disposicion();
    d.dividir("vertical");
    expect(d.guardar("  uno sobre otro ")).toBe(true);
    d.restablecer();
    expect((d.raiz as Division).direccion).toBe("horizontal");
    expect(d.aplicar("uno sobre otro")).toBe(true);
    expect((d.raiz as Division).direccion).toBe("vertical");
    expect(d.aplicar("no existe")).toBe(false);
    d.dividir("horizontal");
    d.guardar("uno sobre otro");
    expect(d.guardadas).toHaveLength(1);
    d.aplicar("uno sobre otro");
    expect((d.raiz as Division).direccion).toBe("horizontal");
    d.borrar("uno sobre otro");
    expect(d.guardadas).toEqual([]);
  });

  it("rechaza nombres vacíos o largos y respeta el máximo de distribuciones", () => {
    const d = new Disposicion();
    expect(d.guardar("   ")).toBe(false);
    expect(d.guardar("x".repeat(61))).toBe(false);
    for (let i = 0; i < MAX_DISTRIBUCIONES; i++) expect(d.guardar(`d${i}`)).toBe(true);
    expect(d.guardar("una más")).toBe(false);
    expect(d.guardar("d0")).toBe(true); // sustituir sí
  });

  it("serializa y lee solo lo válido (ilegible, otra versión, nodos inventados)", () => {
    const d = new Disposicion();
    d.guardar("a");
    const leidas = leerGuardadas(d.serializar());
    expect(leidas.map((g) => g.nombre)).toEqual(["a"]);
    expect(new Disposicion(leidas).aplicar("a")).toBe(true);
    expect(leerGuardadas(null)).toEqual([]);
    expect(leerGuardadas("{no")).toEqual([]);
    expect(leerGuardadas(JSON.stringify({ version: 2, guardadas: [] }))).toEqual([]);
    expect(leerGuardadas(JSON.stringify({ version: 1, guardadas: [{ nombre: "x", externas: [], raiz: { tipo: "panel", id: "p", vistas: ["otra"], activa: "otra" } }] }))).toEqual([]);
    expect(leerGuardadas("x".repeat(200_001))).toEqual([]);
  });
});

// RF-150 · Sin elección propia manda el ancho de la ventana; con ella, la persona.
describe("RF-150 · división inicial y distribución elegida", () => {
  it("por debajo del mínimo del contrato visual queda en pestañas y vuelve a dividirse al ensanchar", () => {
    const d = new Disposicion();
    d.fijarAncho(ANCHO_MINIMO - 1);
    expect(d.paneles.map((p) => p.vistas)).toEqual([["codigo", "lienzo"]]);
    d.fijarAncho(ANCHO_MINIMO);
    expect((d.raiz as Division).direccion).toBe("horizontal");
  });

  it("una distribución elegida no cambia con el ancho y se recuerda en otra sesión", () => {
    const d = new Disposicion();
    expect(d.unir()).toBe(true);
    d.fijarAncho(2000);
    expect(d.raiz.tipo).toBe("panel");
    const otra = new Disposicion(leerGuardadas(d.serializar()), leerElegida(d.serializar()));
    otra.fijarAncho(2000);
    expect(otra.raiz.tipo).toBe("panel");
  });

  it("sin haber elegido no se guarda ninguna, y restablecer olvida la elección", () => {
    const d = new Disposicion();
    d.alternarMaximizado();
    d.activar(d.panelDe("lienzo")!.id, "lienzo");
    expect(leerElegida(d.serializar())).toBeNull();
    d.dividir("vertical");
    expect(leerElegida(d.serializar())).not.toBeNull();
    d.restablecer();
    expect(leerElegida(d.serializar())).toBeNull();
    expect((d.raiz as Division).direccion).toBe("horizontal");
  });

  it("volver de la otra ventana repone la división inicial si nunca eligió", () => {
    const d = new Disposicion();
    d.sacarAVentana("lienzo");
    d.traerDeVentana("lienzo");
    expect(d.paneles.map((p) => p.vistas)).toEqual([["codigo"], ["lienzo"]]);
    expect(leerElegida(d.serializar())).toBeNull();
  });

  it("una elección ilegible, sin una de las vistas o de otra versión se ignora", () => {
    expect(leerElegida(null)).toBeNull();
    expect(leerElegida("{no")).toBeNull();
    expect(leerElegida(JSON.stringify({ version: 2, actual: { tipo: "panel", id: "p", vistas: ["codigo", "lienzo"], activa: "codigo" } }))).toBeNull();
    expect(leerElegida(JSON.stringify({ version: 1, actual: { tipo: "panel", id: "p", vistas: ["codigo"], activa: "codigo" } }))).toBeNull();
  });
});
