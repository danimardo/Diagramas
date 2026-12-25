// 010 T023 · Con BPMN DI, mover y redimensionar escriben en el archivo: se
// confirma la primera vez por documento y se deshace junto.
import { describe, expect, it, vi } from "vitest";
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { ComplementoDTO } from "../../shared/contratos-lienzo";
import type { PuertosLienzo } from "../../shared/puertos-lienzo";
import { propuestaVacia, puertosEdicion } from "../edicion/dobles";
import { EstadoEdicion } from "../edicion/edicion.svelte";
import { EstadoLienzo } from "./estado.svelte";

const escena = {
  documentoId: "d1", revision: 4, estado: "vigente", motor: { nombre: "bpmn", version: "1" },
  elementos: [
    { id: "nodo:A", tipo: "tarea", geometria: { x: 10, y: 20, ancho: 100, alto: 80 } },
    { id: "nodo:B", tipo: "tarea", geometria: { x: 200, y: 20, ancho: 100, alto: 80 } },
  ],
  relaciones: [], limites: { x: 0, y: 0, ancho: 300, alto: 100 },
} as EscenaDTO;

function lienzo(complemento: ComplementoDTO["elementos"] = []) {
  let rev = 0;
  const puertos = {
    obtener: vi.fn(() => Promise.resolve({ documentoId: "d1", revisionVisual: rev, elementos: complemento, reglas: [], estilos: [] })),
    aplicar: vi.fn(() => Promise.resolve({ revisionVisual: ++rev })),
    resolver: vi.fn(() => Promise.resolve([])),
    deshacer: vi.fn(() => Promise.resolve({ revisionVisual: ++rev })),
    rehacer: vi.fn(() => Promise.resolve({ revisionVisual: ++rev })),
  } as unknown as PuertosLienzo;
  return { puertos, estado: new EstadoLienzo(puertos, "d1") };
}

const conDI = (extra: Parameters<typeof propuestaVacia>[0] = {}) => vi.fn(() => Promise.resolve(propuestaVacia({ operacion: "mover", requiereRevision: true, ...extra })));
const movA = [{ id: "nodo:A", x: 50, y: 20 }];

describe("geometría en el archivo", () => {
  async function montar(pe: ReturnType<typeof puertosEdicion>, complemento?: ComplementoDTO["elementos"]) {
    const l = lienzo(complemento);
    const edicion = new EstadoEdicion(pe);
    l.estado.escritor = edicion.escritorDe("d1", "Escribir");
    await l.estado.cargar(escena);
    return { ...l, edicion };
  }

  it("la primera vez muestra el cambio y no escribe hasta confirmar; después aplica directamente", async () => {
    const pe = puertosEdicion({ proponer: conDI() });
    const { estado, edicion, puertos } = await montar(pe);
    const primero = estado.mover(movA, escena);
    await vi.waitFor(() => expect(edicion.revision?.titulo).toBe("Escribir"));
    expect(pe.proponer).toHaveBeenCalledWith({ tipo: "mover", documentoId: "d1", revision: 4, geometrias: [{ elementoId: "nodo:A", x: 50, y: 20, ancho: 100, alto: 80 }] });
    expect(pe.aplicar).not.toHaveBeenCalled();
    await edicion.aplicar(undefined, undefined);
    expect(await primero).toBe(true);
    await estado.mover([{ id: "nodo:A", x: 60, y: 20 }], escena);
    expect(edicion.revision).toBeNull();
    expect(pe.aplicar).toHaveBeenCalledTimes(2);
    expect(puertos.aplicar).not.toHaveBeenCalled();
  });

  it("cancelar no escribe nada y la próxima vez vuelve a preguntar", async () => {
    const pe = puertosEdicion({ proponer: conDI() });
    const { estado, edicion, puertos } = await montar(pe);
    const r = estado.mover(movA, escena);
    await vi.waitFor(() => expect(edicion.revision).not.toBeNull());
    await edicion.cancelar();
    expect(await r).toBe(false);
    expect(pe.aplicar).not.toHaveBeenCalled();
    expect(puertos.aplicar).not.toHaveBeenCalled();
    void estado.mover(movA, escena);
    await vi.waitFor(() => expect(edicion.revision).not.toBeNull());
  });

  it("lo que no tiene forma va al complemento y deja de taparse lo escrito; deshacer revierte ambos", async () => {
    const pe = puertosEdicion({ proponer: conDI({ sinForma: ["nodo:B"] }) });
    const { estado, edicion, puertos } = await montar(pe, [{ id: "nodo:A", x: 1, y: 2, fijado: false, ajustes: {} }]);
    const r = estado.mover([...movA, { id: "nodo:B", x: 300, y: 20 }], escena);
    await vi.waitFor(() => expect(edicion.revision).not.toBeNull());
    await edicion.aplicar(undefined, undefined);
    await r;
    expect(puertos.aplicar).toHaveBeenCalledWith(expect.objectContaining({ cambios: [{ tipo: "quitar-geometria", elementoId: "nodo:A" }, { tipo: "posicion", elementoId: "nodo:B", x: 300, y: 20 }] }));
    expect(await estado.deshacer(escena)).toBe(true);
    expect(pe.deshacerOperacion).toHaveBeenCalledWith("op1");
    expect(puertos.deshacer).toHaveBeenCalledTimes(1);
    expect(await estado.rehacer(escena)).toBe(true);
    expect(pe.aplicar).toHaveBeenCalledTimes(2);
  });

  it("sin DI, el movimiento va solo al complemento", async () => {
    const pe = puertosEdicion({ proponer: vi.fn(() => Promise.resolve(propuestaVacia({ soloComplemento: true, sinForma: ["nodo:A"] }))) });
    const { estado, puertos } = await montar(pe);
    expect(await estado.mover(movA, escena)).toBe(true);
    expect(puertos.aplicar).toHaveBeenCalledWith(expect.objectContaining({ cambios: [{ tipo: "posicion", elementoId: "nodo:A", x: 50, y: 20 }] }));
    expect(pe.aplicar).not.toHaveBeenCalled();
    await estado.deshacer(escena);
    expect(puertos.deshacer).toHaveBeenCalledTimes(1);
    expect(pe.deshacerOperacion).not.toHaveBeenCalled();
  });
});
