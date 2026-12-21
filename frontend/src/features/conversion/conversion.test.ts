// 007 · Estado y revisión de la conversión (UI-SCR-019): UI-TEST-035, 036 y 039
// a nivel de componente; los recorridos completos están en secuencias.spec.ts.
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { describe, expect, it, vi } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import type { InformeConversionDTO } from "../../shared/contratos-conversion";
import type { DocumentoDTO } from "../../shared/contratos-espacio";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosConversion } from "../../shared/puertos-conversion";
import { EstadoConversion } from "./conversion.svelte";
import RevisionConversion from "./RevisionConversion.svelte";
import { destinosConversionDeTipo } from "./textos";

const informe = (avisos: InformeConversionDTO["avisos"]): InformeConversionDTO => ({ origen: "plantuml", destino: "mermaid", avisos, textoResultado: "sequenceDiagram\n  A->>B: hola\n", huella: "h1" });
const AVISOS: InformeConversionDTO["avisos"] = [
  { construccion: "Divisor «== Pago ==»", lineaOrigen: 3, estado: "perdida", efecto: "SEQ-CNV-DIVISOR-PERDIDO" },
  { construccion: "group Validación", lineaOrigen: 2, estado: "degradada", efecto: "SEQ-CNV-GRUPO-SIN-MARCO" },
];
const nuevo: DocumentoDTO = { id: "n1", nombre: "pedido.mmd", tipo: "mermaid", revision: 1, texto: "", estado: "modificado", soloLectura: false };
const origen = { id: "d1", nombre: "pedido.puml", revision: 4, texto: "@startuml\ngroup Validación\n== Pago ==\nA -> B: hola\n@enduml" };

function puertos(extra: Partial<PuertosConversion> = {}): PuertosConversion {
  return {
    previsualizar: vi.fn(() => Promise.resolve(informe(AVISOS))),
    crear: vi.fn(() => Promise.resolve(nuevo)),
    motor: { estado: () => Promise.resolve({ estado: "no-configurado" as const }), configurar: () => Promise.reject(new Error("no")) },
    ...extra,
  };
}

describe("EstadoConversion", () => {
  it("sin avisos crea el documento al momento y sin huella", async () => {
    const p = puertos({ previsualizar: vi.fn(() => Promise.resolve(informe([]))) });
    const e = new EstadoConversion(p);
    expect(await e.iniciar(origen, "mermaid")).toEqual({ tipo: "creado", documento: nuevo });
    expect(p.crear).toHaveBeenCalledWith("d1", 4, "mermaid");
    expect(e.revision).toBeNull();
  });

  it("con avisos abre la revisión y no crea nada hasta confirmar; Crear envía la huella aceptada", async () => {
    const p = puertos();
    const e = new EstadoConversion(p);
    expect((await e.iniciar(origen, "mermaid")).tipo).toBe("revision");
    expect(p.crear).not.toHaveBeenCalled();
    expect((await e.crear()).tipo).toBe("creado");
    expect(p.crear).toHaveBeenCalledWith("d1", 4, "mermaid", "h1");
    expect(e.revision).toBeNull();
  });

  it("cancelar no crea nada; un origen con errores devuelve el código y no abre revisión", async () => {
    const p = puertos();
    const e = new EstadoConversion(p);
    await e.iniciar(origen, "mermaid");
    e.cancelar();
    expect(e.revision).toBeNull();
    expect(p.crear).not.toHaveBeenCalled();
    const f = new EstadoConversion(puertos({ previsualizar: () => Promise.reject(new FalloDominio({ codigo: "SEQ-ORIGEN-CON-ERRORES" })) }));
    expect(await f.iniciar(origen, "mermaid")).toEqual({ tipo: "fallo", codigo: "SEQ-ORIGEN-CON-ERRORES" });
    expect(f.revision).toBeNull();
  });
});

async function montar(p = puertos()) {
  const estado = new EstadoConversion(p);
  await estado.iniciar(origen, "mermaid");
  const onCreado = vi.fn();
  const onCancelar = vi.fn();
  render(Proveedor, { props: { componente: RevisionConversion, props: { estado, onCreado, onCancelar } } });
  return { estado, p, onCreado, onCancelar };
}

describe("RevisionConversion", () => {
  it("UI-TEST-035: lista cada aviso con su línea en grupos de perdidas y degradadas; Cancelar no crea", async () => {
    const { p, onCancelar } = await montar();
    const lista = await screen.findAllByRole("list", { name: "Avisos de la conversión" });
    expect(lista).toHaveLength(2);
    expect(screen.getByRole("heading", { name: /Perdidas \(1\)/ })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: /Degradadas \(1\)/ })).toBeInTheDocument();
    expect(screen.getByText("línea 3")).toBeInTheDocument();
    expect(screen.getByText("línea 2")).toBeInTheDocument();
    expect(screen.getByText("2 avisos · La fuente no se modifica")).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Cancelar" }));
    expect(onCancelar).toHaveBeenCalled();
    expect(p.crear).not.toHaveBeenCalled();
  });

  it("UI-TEST-039: el foco inicial está en el primer aviso, las flechas recorren y cada aviso anuncia grupo, construcción y línea", async () => {
    await montar();
    const avisos = await screen.findAllByRole("button", { name: /línea \d/ });
    await waitFor(() => expect(avisos[0]).toHaveFocus());
    expect(avisos[0]).toHaveAccessibleName("Perdidas (1): Divisor «== Pago ==», línea 3. El divisor no se representa.");
    await fireEvent.keyDown(avisos[0]!, { key: "ArrowDown" });
    expect(avisos[1]).toHaveFocus();
    // Entrar lleva la atención a la línea de origen y la marca.
    await fireEvent.keyDown(avisos[1]!, { key: "Enter" });
    const linea = within(screen.getByTestId("conversion-origen")).getByText("group Validación").closest("li")!;
    await waitFor(() => expect(linea).toHaveFocus());
    expect(linea).toHaveAttribute("aria-current", "true");
  });

  it("Crear documento convertido crea con la huella y avisa", async () => {
    const { p, onCreado } = await montar();
    await fireEvent.click(await screen.findByRole("button", { name: "Crear documento convertido" }));
    await waitFor(() => expect(onCreado).toHaveBeenCalledWith(nuevo));
    expect(p.crear).toHaveBeenCalledWith("d1", 4, "mermaid", "h1");
  });

  it("un rechazo por pérdidas sin confirmar se explica y la revisión sigue abierta", async () => {
    const { estado } = await montar(puertos({ crear: () => Promise.reject(new FalloDominio({ codigo: "CNV-PERDIDAS-SIN-CONFIRMAR" })) }));
    await fireEvent.click(await screen.findByRole("button", { name: "Crear documento convertido" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Las pérdidas no se confirmaron");
    expect(estado.revision).not.toBeNull();
  });
});

describe("destinosConversionDeTipo (RF-108)", () => {
  it("ofrece las otras dos sintaxis para cada tipo de secuencias, incluido diagrams (.seq)", () => {
    expect(destinosConversionDeTipo("diagrams")).toEqual(["mermaid", "plantuml"]);
    expect(destinosConversionDeTipo("plantuml")).toEqual(["mermaid", "diagrams"]);
    expect(destinosConversionDeTipo("mermaid")).toEqual(["plantuml", "diagrams"]);
  });
  it("no ofrece nada para los demás tipos", () => {
    expect(destinosConversionDeTipo("dbml")).toEqual([]);
    expect(destinosConversionDeTipo("bpmn")).toEqual([]);
    expect(destinosConversionDeTipo(undefined)).toEqual([]);
  });
});
