// 010 · Estado de la edición: aplicación inmediata, revisión previa,
// cancelar sin efectos, nombre duplicado y deshacer conjunto (RF-049, T013).
import { describe, expect, it } from "vitest";
import { FalloDominio } from "../../shared/puertos";
import { aplicacion, propuestaVacia, puertosEdicion } from "./dobles";
import { EstadoEdicion } from "./edicion.svelte";
import { textoErrorEdicion } from "./errores";

describe("EstadoEdicion", () => {
  it("una propuesta sin revisión se aplica al momento y deja el informe con su operación", async () => {
    const p = puertosEdicion();
    const e = new EstadoEdicion(p);
    const r = await e.renombrar("d1", "tabla:a", "b", "Renombrar a → b");
    expect(r.tipo).toBe("aplicado");
    expect(p.aplicar).toHaveBeenCalledWith("p1");
    expect(e.informe?.operacionId).toBe("op1");
    expect(e.revision).toBeNull();
  });

  it("una propuesta que exige revisión no se aplica hasta confirmar y cancelar la descarta", async () => {
    const p = puertosEdicion({ renombrar: () => Promise.resolve(propuestaVacia({ requiereRevision: true })) });
    const e = new EstadoEdicion(p);
    expect((await e.renombrar("d1", "tabla:a", "b", "T")).tipo).toBe("revision");
    expect(p.aplicar).not.toHaveBeenCalled();
    expect(e.revision?.titulo).toBe("T");
    await e.cancelar();
    expect(p.descartar).toHaveBeenCalledWith("p1");
    expect(e.revision).toBeNull();
  });

  it("Aplicar envía solo las ocurrencias elegidas", async () => {
    const p = puertosEdicion({ renombrar: () => Promise.resolve(propuestaVacia({ requiereRevision: true })) });
    const e = new EstadoEdicion(p);
    await e.renombrar("d1", "tabla:a", "b", "T");
    await e.aplicar([0, 2], undefined);
    expect(p.aplicar).toHaveBeenCalledWith("p1", { ocurrencias: [0, 2] });
    expect(e.revision).toBeNull();
  });

  it("un nombre duplicado devuelve el fallo y no abre revisión", async () => {
    const e = new EstadoEdicion(puertosEdicion({ renombrar: () => Promise.reject(new FalloDominio({ codigo: "EDI-NOMBRE-DUPLICADO" })) }));
    const r = await e.renombrar("d1", "tabla:a", "b", "T");
    expect(r).toEqual({ tipo: "fallo", fallo: expect.objectContaining({ codigo: "EDI-NOMBRE-DUPLICADO" }) });
    expect(e.revision).toBeNull();
  });

  it("una propuesta caducada cierra la revisión y avisa", async () => {
    const e = new EstadoEdicion(
      puertosEdicion({ renombrar: () => Promise.resolve(propuestaVacia({ requiereRevision: true })), aplicar: () => Promise.reject(new FalloDominio({ codigo: "EDI-PROPUESTA-CADUCADA" })) }),
    );
    await e.renombrar("d1", "tabla:a", "b", "T");
    await e.aplicar(undefined, undefined);
    expect(e.revision).toBeNull();
    expect(e.aviso).toMatchObject({ tipo: "error", fallo: { codigo: "EDI-PROPUESTA-CADUCADA" } });
  });

  it("deshacer en conjunto usa la operación y, si un documento cambió después, avisa y conserva el informe", async () => {
    const p = puertosEdicion();
    const e = new EstadoEdicion(p);
    await e.renombrar("d1", "tabla:a", "b", "T");
    expect(await e.deshacer()).toBe(true);
    expect(p.deshacerOperacion).toHaveBeenCalledWith("op1");
    expect(e.informe).toBeNull();

    const q = puertosEdicion({ deshacerOperacion: () => Promise.reject(new FalloDominio({ codigo: "HIS-GRUPO-DIVERGENTE", parametros: { documentoId: "d2" } })) });
    const f = new EstadoEdicion(q);
    await f.renombrar("d1", "tabla:a", "b", "T");
    expect(await f.deshacer()).toBe(false);
    expect(f.aviso).toMatchObject({ tipo: "error", fallo: { codigo: "HIS-GRUPO-DIVERGENTE", parametros: { documentoId: "d2" } } });
    expect(f.informe?.operacionId).toBe("op1");
  });

  it("una operación solo de complemento no abre revisión ni toca la fuente", async () => {
    const p = puertosEdicion({ proponer: () => Promise.resolve(propuestaVacia({ soloComplemento: true })) });
    const e = new EstadoEdicion(p);
    expect((await e.proponer({ tipo: "mover", documentoId: "d1", revision: 1 }, "Mover")).tipo).toBe("complemento");
    expect(p.aplicar).not.toHaveBeenCalled();
    expect(p.descartar).toHaveBeenCalled();
  });

  it("los grupos omitidos se informan por su identificador", async () => {
    const p = puertosEdicion({
      proponer: () => Promise.resolve(propuestaVacia({ requiereRevision: false })),
      aplicar: () => Promise.resolve(aplicacion({ grupos: [{ grupoId: "g1", estado: "aplicado" }, { grupoId: "g2", estado: "omitido", motivo: "solo-lectura" }] })),
    });
    const e = new EstadoEdicion(p);
    await e.proponer({ tipo: "borrar-tabla", documentoId: "d1", revision: 1 }, "T");
    expect(e.informe?.aplicados).toBe(1);
    expect(e.informe?.omitidos).toEqual([{ grupoId: "g2", documentos: [], motivo: "solo-lectura", codigo: undefined }]);
  });
});

// RF-055l de 006 · El rechazo por «records» tiene su propio texto.
describe("textoErrorEdicion", () => {
  it("explica que el borrado dejaría datos de ejemplo sin tabla o columna", () => {
    expect(textoErrorEdicion((k) => k, "EDI-NO-ADMITIDA", { motivo: "con-records" })).toBe("edicion.error.conRecords");
  });
});
