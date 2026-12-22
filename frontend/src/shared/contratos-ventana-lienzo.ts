// 005 T012 · Esquemas de VentanaLienzoService: validan en el adaptador lo que llega de Go.
import { z } from "zod";

export const ventanaLienzoDTO = z.object({
  disponible: z.boolean(),
  abierta: z.boolean(),
  documentoId: z.string(),
  lenguaje: z.string(),
  soloLectura: z.boolean(),
  seleccion: z.array(z.string()),
  origen: z.string(),
});
export type VentanaLienzo = z.infer<typeof ventanaLienzoDTO>;

export const complementoCambioDTO = z.object({ documentoId: z.string().min(1), revisionVisual: z.number() });
export type ComplementoCambio = z.infer<typeof complementoCambioDTO>;

export const vistaCambioDTO = z.object({ documentoId: z.string().min(1), vistaId: z.string().min(1), borrada: z.boolean() });
export type VistaCambio = z.infer<typeof vistaCambioDTO>;

/** Ventana que hace el cambio: cada una ignora el eco de los suyos. */
export type OrigenVentana = "principal" | "lienzo";
