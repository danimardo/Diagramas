// RF-092 y RF-093: de las preferencias y la apariencia de Windows a los
// atributos de <html> que leen los tokens (data-theme, data-effects, data-motion).
import type { AparienciaSistema, Preferencias } from "./contratos";

export interface Atributos {
  tema: "light" | "dark";
  /** null: vidrio completo; lite: opaco con forma; off: sólido y sin animación. */
  efectos: "lite" | "off" | null;
  movimiento: "off" | null;
}

export function calcularAtributos(
  p: Pick<Preferencias, "apariencia" | "efectos">,
  sistema: AparienciaSistema,
): Atributos {
  const oscuro = p.apariencia === "oscuro" || (p.apariencia === "sistema" && sistema.tema === "oscuro");
  let efectos: Atributos["efectos"] = null;
  let movimiento: Atributos["movimiento"] = null;
  if (p.efectos === "sin-efectos") {
    efectos = "off";
    movimiento = "off";
  } else if (p.efectos === "reducidos") {
    efectos = "lite";
    movimiento = "off";
  } else {
    if (!sistema.transparencia) efectos = "lite";
    if (sistema.movimientoReducido) movimiento = "off";
  }
  return { tema: oscuro ? "dark" : "light", efectos, movimiento };
}

export function aplicarAtributos(raiz: HTMLElement, a: Atributos): void {
  raiz.dataset.theme = a.tema;
  if (a.efectos) raiz.dataset.effects = a.efectos;
  else delete raiz.dataset.effects;
  if (a.movimiento) raiz.dataset.motion = a.movimiento;
  else delete raiz.dataset.motion;
}

/** 017 · En modo de rendimiento el vidrio pasa a opaco; el resto no cambia. */
export function conEfectosReducidos(a: Atributos, rendimiento: boolean): Atributos {
  return rendimiento && a.efectos === null ? { ...a, efectos: "lite" } : a;
}
