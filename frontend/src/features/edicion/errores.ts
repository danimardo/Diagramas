// 010 · Texto de los códigos de dominio de la edición y del historial.
import type { ClaveTexto, Traductor } from "../../shared/i18n/index.svelte";

const CODIGOS = new Set([
  "EDI-NO-ADMITIDA",
  "EDI-ESCENA-OBSOLETA",
  "EDI-AMBIGUA",
  "EDI-NOMBRE-DUPLICADO",
  "EDI-PROPUESTA-CADUCADA",
  "EDI-PROPUESTA-DESCONOCIDA",
  "EDI-NO-VALIDA",
  "EDI-VERIFICACION-FALLIDA",
  "EDI-REQUIERE-CONFIRMACION",
  "HIS-GRUPO-DIVERGENTE",
  "DOC-SIN-HISTORIAL",
  "DOC-SOLO-LECTURA",
  "DOC-CONFLICTO",
  "DOC-REVISION-OBSOLETA",
  "DOC-SIN-PERMISO",
  "POL-RESTRINGIDO",
]);

/** Texto del código; los desconocidos se muestran con su código estable. */
export function textoErrorEdicion(t: Traductor["t"], codigo: string, parametros?: Record<string, string>): string {
  if (codigo === "EDI-NO-ADMITIDA" && parametros?.["motivo"] === "parcial-sin-columnas") return t("edicion.error.parcialSinColumnas");
  if (codigo === "EDI-NO-ADMITIDA" && parametros?.["motivo"] === "tabla-sin-columnas") return t("edicion.error.tablaSinColumnas");
  if (codigo === "EDI-NO-ADMITIDA" && parametros?.["motivo"] === "con-records") return t("edicion.error.conRecords");
  if (CODIGOS.has(codigo)) return t(`edicion.error.${codigo}` as ClaveTexto, { documento: parametros?.["documentoId"] ?? "", motivo: parametros?.["motivo"] ?? "" });
  return t("edicion.error.otro", { codigo });
}

const MOTIVOS: Record<string, ClaveTexto> = {
  homonimo: "edicion.motivo.homonimo",
  "otro-simbolo": "edicion.motivo.otroSimbolo",
  "otro-lenguaje": "edicion.motivo.otroLenguaje",
  "comentario-o-cadena": "edicion.motivo.comentario",
  "solo-lectura": "edicion.motivo.soloLectura",
  conflicto: "edicion.motivo.conflicto",
};

/** Texto del motivo de una ocurrencia sin marcar o de un grupo bloqueado. */
export function textoMotivo(t: Traductor["t"], motivo: string | undefined): string {
  if (!motivo) return "";
  const clave = MOTIVOS[motivo];
  return clave ? t(clave) : motivo;
}

const NOMBRE_OP: Record<string, ClaveTexto> = {
  mover: "edicion.op.mover",
  "mover-redimensionar": "edicion.op.mover",
  "mover-columna": "edicion.op.moverColumna",
  redimensionar: "edicion.op.redimensionar",
  estilo: "edicion.op.estilo",
  renombrar: "edicion.op.renombrar",
  "cambiar-etiqueta": "edicion.op.renombrar",
  borrar: "edicion.op.borrar",
  crear: "edicion.op.crear",
  reordenar: "edicion.op.reordenar",
  "renombrar-tabla": "edicion.op.renombrar",
  "renombrar-columna": "edicion.op.renombrarColumna",
  "cambiar-tipo": "edicion.op.cambiarTipo",
  "cambiar-nulabilidad": "edicion.op.cambiarNulabilidad",
  "cambiar-nota": "edicion.op.cambiarNota",
  "crear-tabla": "edicion.op.crearTabla",
  "crear-columna": "edicion.op.crearColumna",
  "crear-relacion": "edicion.op.crearRelacion",
  "borrar-tabla": "edicion.op.borrarTabla",
  "borrar-columna": "edicion.op.borrarColumna",
  "borrar-relacion": "edicion.op.borrarRelacion",
};

/** Nombre visible de una operación de la matriz (o de un paso del historial); undefined si no se conoce. */
export function nombreOperacion(t: Traductor["t"], op: string): string | undefined {
  const clave = NOMBRE_OP[op];
  return clave ? t(clave) : undefined;
}
