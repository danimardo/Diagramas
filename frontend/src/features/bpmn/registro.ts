// 008 · Tipos de nodo de BPMN en el lienzo de 005: los carriles, los
// participantes, los procesos y los subprocesos son contenedores; el resto se
// dibuja con una forma por familia (evento, tarea, compuerta) y con el nombre
// del tipo como subtítulo, para no depender solo del color.
import type { DiagnosticoDTO, EscenaDTO } from "../../shared/contratos-escena";
import { registrarTipoNodo, type FormaNodo } from "../lienzo/extensiones";

export const CODIGO_NO_SE_EJECUTA = "BPMN-NO-SE-EJECUTA";

export const CONTENEDORES = ["participante", "proceso", "carril", "subproceso"] as const;

/** Forma de cada tipo de la escena de `internal/languages/bpmn`. */
export const FORMAS: Readonly<Record<string, FormaNodo>> = {
  "evento-inicio": "circulo",
  "evento-fin": "circulo",
  "evento-intermedio": "circulo",
  "evento-borde": "circulo",
  tarea: "redondeada",
  "tarea-usuario": "redondeada",
  "tarea-servicio": "redondeada",
  "tarea-script": "redondeada",
  "tarea-envio": "redondeada",
  "tarea-recepcion": "redondeada",
  "tarea-manual": "redondeada",
  "tarea-regla": "redondeada",
  "actividad-llamada": "redondeada",
  "compuerta-exclusiva": "rombo",
  "compuerta-paralela": "rombo",
  "compuerta-inclusiva": "rombo",
  "compuerta-compleja": "rombo",
  "compuerta-eventos": "rombo",
};

/** Texto del tipo; si el catálogo no lo conoce se devuelve el valor de la escena. */
export function etiquetaTipo(tipo: string, t: (clave: string) => string): string {
  const clave = `bpmn.tipo.${tipo}`;
  const texto = t(clave);
  return texto === clave ? tipo : texto;
}

let registrado = false;
/** Registra los tipos una sola vez. El subtítulo con el tipo lo pone `traductor`. */
export function registrarBpmn(traductor?: (clave: string) => string): void {
  if (registrado && !traductor) return;
  registrado = true;
  for (const tipo of [...CONTENEDORES, "grupo"])
    registrarTipoNodo("bpmn", { tipo, contenedor: true, ancho: 400, alto: 160, describir: (el) => ({ titulo: el.etiqueta ?? "", ...(traductor ? { subtitulo: etiquetaTipo(tipo, traductor) } : {}) }) });
  // Los artefactos no tienen forma propia en FORMAS, pero sí nombre y tipo.
  for (const tipo of ["objeto-datos", "almacen-datos", "anotacion", "otro"])
    registrarTipoNodo("bpmn", { tipo, describir: (el) => ({ titulo: el.etiqueta ?? "", ...(traductor ? { subtitulo: etiquetaTipo(tipo, traductor) } : {}) }) });
  for (const [tipo, forma] of Object.entries(FORMAS)) {
    registrarTipoNodo("bpmn", {
      tipo,
      forma,
      ancho: forma === "circulo" ? 36 : forma === "rombo" ? 50 : 100,
      alto: forma === "circulo" ? 36 : forma === "rombo" ? 50 : 80,
      // RF-113b · Sin nombre no se escribe nada en el lienzo.
      describir: (el) => ({ titulo: el.etiqueta ?? "", ...(traductor ? { subtitulo: etiquetaTipo(tipo, traductor) } : {}) }),
    });
  }
}

/** Elemento más interno de la escena cuyo rango contiene el del diagnóstico. */
export function elementoDe(escena: EscenaDTO, d: DiagnosticoDTO): string | undefined {
  if (!d.rango) return undefined;
  let mejor: { id: string; ancho: number } | undefined;
  for (const e of escena.elementos) {
    if (!e.rango || e.rango.desde > d.rango.desde || e.rango.hasta < d.rango.hasta) continue;
    const ancho = e.rango.hasta - e.rango.desde;
    if (!mejor || ancho < mejor.ancho) mejor = { id: e.id, ancho };
  }
  return mejor?.id;
}

/**
 * Diagnósticos «No se ejecuta» por elemento de la escena: cada uno va al
 * elemento más interno cuyo rango contiene el del diagnóstico, no a los
 * contenedores que también lo contienen (RF-113).
 */
export function ejecutablesPorElemento(escena: EscenaDTO, diagnosticos: readonly DiagnosticoDTO[]): Map<string, DiagnosticoDTO[]> {
  const salida = new Map<string, DiagnosticoDTO[]>();  
  for (const d of diagnosticos) {
    if (d.codigo !== CODIGO_NO_SE_EJECUTA) continue;
    const id = elementoDe(escena, d);
    if (!id) continue;
    const lista = salida.get(id) ?? [];
    lista.push(d);
    salida.set(id, lista);
  }
  return salida;
}
