// Textos legibles de los códigos estables de 015. Solo presentación: un código
// sin traducción se muestra tal cual.
import type { OperacionMig } from "../../shared/contratos-migraciones";
import type { ClaveTexto, Traductor } from "../../shared/i18n/index.svelte";
import { es } from "../../shared/i18n/locales/es";

type T = Traductor["t"];
export type Grupo = "op" | "motivo" | "bloqueo" | "sim" | "archivo" | "motor";

export function legible(t: T, grupo: Grupo, codigo: string, marcas?: Record<string, string>): string {
  const clave = `mig.cod.${grupo}.${codigo}`;
  return clave in es ? t(clave as ClaveTexto, marcas) : codigo;
}

/** «Crear tabla p.a» a partir del identificador de una operación. */
export function nombreOperacion(t: T, operaciones: readonly OperacionMig[], id: string): string {
  const o = operaciones.find((x) => x.id === id);
  return o ? `${legible(t, "op", o.tipo)} ${o.objeto}` : id;
}

/** Un bloqueo es «causa:detalle», o «simulacion:<código de simulación>». */
export function textoBloqueo(t: T, bloqueo: string): string {
  const corte = bloqueo.indexOf(":");
  const causa = corte < 0 ? bloqueo : bloqueo.slice(0, corte);
  const detalle = corte < 0 ? "" : bloqueo.slice(corte + 1);
  if (causa === "simulacion") return legible(t, "sim", detalle);
  const clave = `mig.cod.bloqueo.${causa}`;
  return clave in es ? t(clave as ClaveTexto, { tipo: detalle }) : bloqueo;
}
