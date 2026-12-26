import { describe, expect, it } from "vitest";
import { marcaDe } from "./marca";
import type { DocumentoAbierto } from "../proyectos/espacio.svelte";

const base: DocumentoAbierto = { id: "d", nombre: "a", tipo: "dbml", revision: 0, texto: "", estado: "limpio", soloLectura: false };

describe("marca de estado", () => {
  it("sigue la prioridad del ui-spec", () => {
    expect(marcaDe(base)).toEqual({ icono: null, texto: null, punto: false });
    expect(marcaDe({ ...base, estado: "modificado" }).punto).toBe(true);
    expect(marcaDe({ ...base, soloLectura: true }).icono).toBe("lock");
    expect(marcaDe({ ...base, estado: "modificado", soloLectura: true }).texto).toBe("pestana.modificado");
    // 016 RF-130: por debajo de la mínima el candado no oculta los cambios pendientes.
    expect(marcaDe({ ...base, estado: "modificado", soloLectura: true, motivo: "politica" })).toEqual({ icono: "lock", texto: "pestana.modificado", punto: true });
    expect(marcaDe({ ...base, estado: "en-conflicto", error: "X" }).texto).toBe("pestana.conflicto");
    expect(marcaDe({ ...base, estado: "modificado", error: "DOC-SIN-ESPACIO" }).icono).toBe("circle-alert");
  });
});
