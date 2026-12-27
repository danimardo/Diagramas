// 006 · UI-TEST-120 y UI-TEST-121: la fila de un campo dice con texto lo que
// sus iconos enseñan, y el color de la tabla sigue la precedencia de RF-054e.
import { describe, expect, it } from "vitest";
import { crearTraductor } from "../../shared/i18n/index.svelte";
import { colorCss, describirCampo } from "./campo";
import { estiloDe } from "./estilo";

const t = crearTraductor("es").t;

describe("nombre accesible de un campo (RF-054b)", () => {
  it("reúne nombre, tipo, familia, nulabilidad y marcas", () => {
    expect(describirCampo({ id: "x", nombre: "cliente_id", familia: "numero", tipo: "bigint", nulable: true, fk: true, indice: true }, t)).toBe(
      "cliente_id, bigint, número, admite nulos, clave foránea, con índice",
    );
    expect(describirCampo({ id: "x", nombre: "id", familia: "identificador", tipo: "uuid", pk: true, unico: true }, t)).toBe(
      "id, uuid, identificador, no admite nulos, clave primaria, único",
    );
  });
  it("sin tipo no habla de nulos", () => {
    expect(describirCampo({ id: "x", nombre: "a", familia: "texto" }, t)).toBe("a, texto");
  });
});

describe("color de una tabla (RF-054e)", () => {
  it("traduce tokens, neutro y colores de la fuente por tema", () => {
    expect(colorCss("cat-3")).toBe("var(--cat-3)");
    expect(colorCss("neutro")).toBe("var(--text-secondary)");
    expect(colorCss("#112233", "#AABBCC")).toBe("light-dark(#112233, #AABBCC)");
    expect(colorCss(undefined)).toBeUndefined();
    expect(colorCss("url(x)")).toBeUndefined();
  });
  it("solo un ajuste o una regla cambian el color automático, no el tema", () => {
    const tema = [
      { propiedad: "relleno", valor: "token:surface-raised", origen: "tema" as const, referencia: "" },
      { propiedad: "borde", valor: "token:border", origen: "tema" as const, referencia: "" },
    ];
    expect(estiloDe(tema)).not.toHaveProperty("acento");
    expect(estiloDe([{ propiedad: "relleno", valor: "token:cat-2", origen: "manual" as const, referencia: "" }]).acento).toBe("var(--cat-2)");
    expect(
      estiloDe([
        { propiedad: "relleno", valor: "token:cat-2", origen: "manual" as const, referencia: "" },
        { propiedad: "borde", valor: "token:cat-4", origen: "regla" as const, referencia: "r" },
      ]).acento,
    ).toBe("var(--cat-4)");
  });
});
