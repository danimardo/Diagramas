// 005 · Traducción de los valores resueltos de Go a CSS. Un valor
// «token:<nombre>» es una variable del sistema de diseño; lo demás (un color
// libre ya validado en Go o un número) pasa tal cual.
import type { ValorResueltoDTO } from "../../shared/contratos-lienzo";
import type { EstiloElemento } from "./motor";

export const PREFIJO_TOKEN = "token:";

export function aCss(valor: string): string {
  return valor.startsWith(PREFIJO_TOKEN) ? `var(--${valor.slice(PREFIJO_TOKEN.length)})` : valor;
}

export function estiloDe(valores: readonly ValorResueltoDTO[]): EstiloElemento {
  const e: EstiloElemento = {};
  for (const v of valores) {
    if (v.propiedad === "relleno") e.relleno = aCss(v.valor);
    else if (v.propiedad === "borde") e.borde = aCss(v.valor);
    else if (v.propiedad === "texto") e.texto = aCss(v.valor);
    else if (v.propiedad === "tinta") {
      const [claro, oscuro] = v.valor.split("|");
      e.tinta = oscuro ? `light-dark(${claro}, ${oscuro})` : claro!;
    } else if (v.propiedad === "grosor") {
      const n = Number(v.valor);
      if (Number.isFinite(n) && n > 0 && n <= 16) e.grosor = n;
    }
  }
  const propio = (p: string) => valores.find((v) => v.propiedad === p && v.origen !== "tema" && v.origen !== "tipo")?.valor;
  const [borde, relleno] = [propio("borde"), propio("relleno")];
  const acento = borde ?? relleno;
  if (acento !== undefined) e.acento = aCss(acento);
  if (relleno !== undefined) e.rellenoPropio = aCss(relleno);
  return e;
}

/** Tokens de categoría que ofrece el selector de color (RF-043). */
export const TOKENS_CATEGORIA = Array.from({ length: 8 }, (_, i) => `${PREFIJO_TOKEN}cat-${i}`);
