// 017 · Esquemas de contracts/rendimiento.md: validan en el adaptador lo que llega de Go.
import { z } from "zod";

const motivo = z.enum(["tamaño", "fluidez"]);
export const modoRendimientoDTO = z.object({ activo: z.boolean(), motivo: motivo.optional(), desde: z.string().optional() });
export type ModoRendimiento = z.infer<typeof modoRendimientoDTO>;
export const modoRendimientoEventoDTO = modoRendimientoDTO.extend({ documentoId: z.string().min(1) });
export type ModoRendimientoEvento = z.infer<typeof modoRendimientoEventoDTO>;

export interface MuestraFps {
  /** RFC 3339. */
  instante: string;
  fps: number;
}
