// 005 · T012: divisiones, movimiento de vistas, maximizar y distribuciones
// guardadas (RF-017). La interfaz y las ventanas nativas se comprueban aparte.
import { describe, expect, it } from "vitest";
import { Disposicion, ladoDe, leerGuardadas, MAX_DISTRIBUCIONES, type Division } from "./disposicion.svelte";

describe("Disposicion", () => {
  it("empieza con el código arriba y el lienzo debajo, como en 003", () => {
    const d = new Disposicion();
    expect(d.raiz.tipo).toBe("division");
    expect((d.raiz as Division).direccion).toBe("vertical");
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
    d.dividir("horizontal");
    expect(d.guardar("  lado a lado ")).toBe(true);
    d.restablecer();
    expect((d.raiz as Division).direccion).toBe("vertical");
    expect(d.aplicar("lado a lado")).toBe(true);
    expect((d.raiz as Division).direccion).toBe("horizontal");
    expect(d.aplicar("no existe")).toBe(false);
    d.dividir("vertical");
    d.guardar("lado a lado");
    expect(d.guardadas).toHaveLength(1);
    d.aplicar("lado a lado");
    expect((d.raiz as Division).direccion).toBe("vertical");
    d.borrar("lado a lado");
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

// La barra flotante del área está arriba a la derecha: con el lienzo en esa
// esquina pasa a ocupar su propia fila para no tapar sus controles.
describe("panel de la esquina superior derecha", () => {
  it("es el código en la inicial y el lienzo al dividir a la derecha o maximizarlo", () => {
    const d = new Disposicion();
    expect(d.esquina?.activa).toBe("codigo");
    d.dividir("horizontal");
    expect(d.esquina?.activa).toBe("lienzo");
    d.restablecer();
    d.maximizado = d.panelDe("lienzo")!.id;
    expect(d.esquina?.activa).toBe("lienzo");
  });
});
