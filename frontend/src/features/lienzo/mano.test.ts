import { describe, expect, it } from "vitest";
import { espacioEsMano } from "./mano";

function montar() {
  document.body.innerHTML = `<div id="lienzo"><div id="fondo" tabindex="-1"></div></div><button id="boton">b</button><input id="campo"><div contenteditable="true"><span id="editor">x</span></div><div role="dialog"><div id="dialogo"></div></div>`;
  const el = (id: string) => document.getElementById(id)!;
  return { lienzo: el("lienzo"), el };
}

describe("RF-136 · Espacio como mano temporal", () => {
  it("actúa en el lienzo y sin foco", () => {
    const { lienzo, el } = montar();
    for (const o of [el("fondo"), document.body]) expect(espacioEsMano(o, { lienzo, punteroEncima: false, focoPorPuntero: false })).toBe(true);
  });
  it("no interfiere al escribir ni en diálogos, aunque el puntero esté sobre el lienzo", () => {
    const { lienzo, el } = montar();
    for (const id of ["campo", "editor", "dialogo"]) expect(espacioEsMano(el(id), { lienzo, punteroEncima: true, focoPorPuntero: true })).toBe(false);
  });
  it("un botón enfocado con teclado conserva el Espacio; pulsado con el ratón y con el puntero en el lienzo, no", () => {
    const { lienzo, el } = montar();
    expect(espacioEsMano(el("boton"), { lienzo, punteroEncima: true, focoPorPuntero: false })).toBe(false);
    expect(espacioEsMano(el("boton"), { lienzo, punteroEncima: false, focoPorPuntero: true })).toBe(false);
    expect(espacioEsMano(el("boton"), { lienzo, punteroEncima: true, focoPorPuntero: true })).toBe(true);
  });
});
