// 005 · Presentación de los valores resueltos de Go en el inspector (RF-044).
import type { ClaveTexto } from "../../shared/i18n/index.svelte";
import type { OrigenEstilo, ValorResueltoDTO } from "../../shared/contratos-lienzo";

/** Propiedades visuales que edita la sección Estilo. */
export const PROPIEDADES = ["relleno", "borde", "texto", "grosor"] as const;
export type PropiedadEstilo = (typeof PROPIEDADES)[number];

export const ETIQUETA_ORIGEN: Record<OrigenEstilo, ClaveTexto> = {
  vista: "inspector.origen.vista",
  manual: "inspector.origen.manual",
  regla: "inspector.origen.regla",
  estilo: "inspector.origen.estilo",
  tipo: "inspector.origen.tipo",
  tema: "inspector.origen.tema",
};

/** Un ajuste manual (de la vista o del modelo) se marca con un punto y se puede quitar. */
export function esAjuste(origen: OrigenEstilo): boolean {
  return origen === "manual" || origen === "vista";
}

export interface FilaEstilo {
  propiedad: PropiedadEstilo;
  /** undefined: los elementos tienen valores distintos («Varios»). */
  valor: string | undefined;
  origen: OrigenEstilo | undefined;
  referencia: string | undefined;
  /** Algún elemento tiene un ajuste que se puede quitar. */
  hayAjuste: boolean;
}

/**
 * Combina los valores de varios elementos: si coinciden valor y origen se
 * muestran; si no, «Varios» (UI-DEC-010).
 */
export function combinar(porElemento: ReadonlyMap<string, readonly ValorResueltoDTO[]>): FilaEstilo[] {
  return PROPIEDADES.map((p) => {
    const vs = [...porElemento.values()].map((v) => v.find((x) => x.propiedad === p));
    const primero = vs[0];
    const iguales = vs.length > 0 && vs.every((v) => v?.valor === primero?.valor && v?.origen === primero?.origen);
    return {
      propiedad: p,
      valor: iguales ? primero?.valor : undefined,
      origen: iguales ? primero?.origen : undefined,
      referencia: iguales ? primero?.referencia : undefined,
      hayAjuste: vs.some((v) => v && esAjuste(v.origen)),
    };
  });
}
