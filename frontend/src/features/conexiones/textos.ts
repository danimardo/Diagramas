// Textos de estado y de error de 013 (RF-123): cada clase de fallo tiene su
// texto y, si procede, su acción. Funciones puras para probarlas sin Svelte.
import { CATALOGOS, type ClaveTexto } from "../../shared/i18n/index.svelte";
import { CLASES_FALLO, type EstadoLectura } from "./estado.svelte";

type T = (clave: ClaveTexto, marcas?: Record<string, string | number>) => string;

export interface TextoEstado {
  texto: string;
  /** Acción propuesta, si la hay: revisar credenciales o introducirlas. */
  accion?: "credenciales";
  gravedad: "neutro" | "correcto" | "aviso" | "error";
}

export function textoDeEstado(t: T, e: EstadoLectura, parametros?: Record<string, string>): TextoEstado {
  switch (e.tipo) {
    case "sin-comprobar":
      return { texto: t("cx.estado.sinComprobar"), gravedad: "neutro" };
    case "correcta":
      return { texto: t("cx.estado.correcta"), gravedad: "correcto" };
    case "sin-credenciales":
      return { texto: t("cx.estado.sinCredenciales"), accion: "credenciales", gravedad: "aviso" };
    case "fallo": {
      const clase = (CLASES_FALLO as readonly string[]).includes(e.clase) ? e.clase : "desconocido";
      let texto = t(`cx.fallo.${clase}` as ClaveTexto, { controlador: parametros?.controlador ?? "", objeto: parametros?.objeto ?? "" });
      if (e.reintento) {
        const hora = new Date(e.reintento.proximo).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
        texto = t("cx.reintento", { fallo: texto.replace(/\.$/, ""), intento: e.reintento.intento, intentos: e.reintento.intentos, hora });
      }
      const accion = clase === "credenciales-rechazadas" || clase === "cuenta-bloqueada" ? "credenciales" : undefined;
      return { texto, ...(accion ? { accion } : {}), gravedad: "error" };
    }
  }
}

/** Texto de un código de error de la frontera; las clases de lectura usan el texto de estado. */
export function textoDeError(t: T, codigo: string, parametros?: Record<string, string>): string {
  if (codigo.startsWith("CON-") && !["CON-NO-VALIDA", "CON-NO-ENCONTRADA"].includes(codigo)) {
    const clase = codigo.slice(4).toLowerCase();
    if ((CLASES_FALLO as readonly string[]).includes(clase)) return textoDeEstado(t, { tipo: "fallo", clase }, parametros).texto;
  }
  const clave = `cx.error.${codigo}` as ClaveTexto;
  return clave in CATALOGOS.es ? t(clave) : t("cx.error.otro", { codigo });
}
