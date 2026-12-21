// 009 · Contrato de la familia de un documento Mermaid: la matriz de capacidades
// que ya publica el servicio de edición (RF-116) lleva la familia detectada.
import { z } from "zod";

export const capacidadDTO = z.object({
  lenguaje: z.string(),
  familia: z.string().optional(),
  operacion: z.string(),
  estado: z.string(),
  motivo: z.string().optional(),
});
export type CapacidadDTO = z.infer<typeof capacidadDTO>;
export const capacidadesDTO = z.array(capacidadDTO).nullable().transform((v) => v ?? []);
