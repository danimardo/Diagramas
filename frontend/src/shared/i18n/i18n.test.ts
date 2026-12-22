// T036 · RF-069: cuatro lenguas completas, detección inicial y cambio sin recargar.
import { describe, expect, it } from "vitest";
import { CATALOGOS, crearTraductor, resolverIdioma } from "./index.svelte";
import { es } from "./locales/es";

const marcas = (t: string) => [...t.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();

describe("catálogos", () => {
  it.each(Object.entries(CATALOGOS))("%s tiene las claves de es, sin vacíos y con las mismas marcas", (_l, catalogo) => {
    expect(Object.keys(catalogo).sort()).toEqual(Object.keys(es).sort());
    for (const [clave, texto] of Object.entries(catalogo)) {
      expect(texto.trim(), clave).not.toBe("");
      expect(marcas(texto), clave).toEqual(marcas(es[clave as keyof typeof es]));
    }
  });
});

describe("resolverIdioma", () => {
  it("usa la preferencia explícita", () => {
    expect(resolverIdioma("fr", "en")).toBe("fr");
  });
  it("con sistema usa el idioma del sistema si está admitido", () => {
    expect(resolverIdioma("sistema", "pt")).toBe("pt");
  });
  it("con un idioma del sistema no admitido arranca en español", () => {
    expect(resolverIdioma("sistema", "de")).toBe("es");
    expect(resolverIdioma("sistema", "")).toBe("es");
  });
});

describe("traductor", () => {
  it("traduce, sustituye marcas y cambia de idioma al momento", () => {
    const t = crearTraductor("es");
    expect(t.t("pestana.cerrar", { nombre: "ventas.dbml" })).toBe("Cerrar ventas.dbml");
    t.fijar("en");
    expect(t.idioma).toBe("en");
    expect(t.t("pestana.cerrar", { nombre: "ventas.dbml" })).toBe("Close ventas.dbml");
  });
  it("traduce un código de error y usa el genérico si no lo conoce", () => {
    const t = crearTraductor("es");
    expect(t.error("PRF-SOLO-LECTURA")).toBe(es["error.PRF-SOLO-LECTURA"]);
    expect(t.error("XYZ-NADA")).toBe(es["error.APP-ERROR-DESCONOCIDO"]);
  });
});
