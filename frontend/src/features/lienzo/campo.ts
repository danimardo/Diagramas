// 006 RF-054b y RF-054e · Lo común de una tabla en el lienzo y en la vista
// estructurada: icono de cada familia y marca, texto accesible de un campo y
// traducción a CSS del color que decide Go.
import type { NombreIcono } from "../../design-system/icons/catalog";
import type { FamiliaCampo } from "../../shared/contratos-escena";
import type { Traductor } from "../../shared/i18n/index.svelte";
import type { CampoNodo } from "./extensiones";

export const ICONO_FAMILIA: Record<FamiliaCampo, NombreIcono> = {
  numero: "hash",
  texto: "type",
  fecha: "clock",
  logico: "toggle-left",
  enumeracion: "list",
  json: "braces",
  binario: "binary",
  identificador: "id-card",
  otro: "circle-dashed",
  metodo: "play",
};

/** Palabra de cada símbolo de visibilidad UML. */
const VISIBILIDAD = { "+": "publico", "-": "privado", "#": "protegido", "~": "paquete" } as const;
/** El símbolo que se ve, con el signo menos tipográfico. */
export const simboloVisibilidad = (v: string) => (v === "-" ? "−" : v);

export const MARCAS = [
  { marca: "pk", icono: "key-round" },
  { marca: "fk", icono: "link" },
  { marca: "unico", icono: "fingerprint" },
  { marca: "indice", icono: "zap" },
] as const satisfies readonly { marca: keyof CampoNodo; icono: NombreIcono }[];

/** Nombre accesible de una fila: los iconos nunca son la única señal. */
export function describirCampo(c: CampoNodo, t: Traductor["t"]): string {
  const partes = [c.nombre];
  const visible = VISIBILIDAD[c.visibilidad as keyof typeof VISIBILIDAD];
  if (visible) partes.push(t(`campo.visibilidad.${visible}`));
  if (c.estatico) partes.push(t("campo.estatico"));
  if (c.abstracto) partes.push(t("campo.abstracto"));
  if (c.tipo) partes.push(c.tipo);
  partes.push(t(`campo.familia.${c.familia}`));
  if (c.tipo && !c.sinNulos) partes.push(t(c.nulable ? "campo.nulable" : "campo.noNulable"));
  for (const { marca } of MARCAS) if (c[marca]) partes.push(t(`campo.${marca}`));
  if (c.extra) partes.push(c.extra);
  return partes.join(", ");
}

/** «cat-N», «neutro» o el color de la fuente, que trae un valor por tema. */
export function colorCss(color: string | undefined, oscuro?: string): string | undefined {
  if (!color) return undefined;
  if (color === "neutro") return "var(--text-secondary)";
  if (/^cat-[0-7]$/.test(color)) return `var(--${color})`;
  const hex = /^#[0-9A-Fa-f]{6}$/;
  if (!hex.test(color)) return undefined;
  return oscuro && hex.test(oscuro) ? `light-dark(${color}, ${oscuro})` : color;
}
