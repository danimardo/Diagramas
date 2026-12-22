// 007 · Contratos de la conversión de secuencias (specs/007-secuencias/contracts/servicios.md).
import { z } from "zod";

export const DESTINOS_CONVERSION = ["mermaid", "plantuml", "diagrams"] as const;
export type DestinoConversion = (typeof DESTINOS_CONVERSION)[number];

export const avisoConversionDTO = z.object({
  construccion: z.string(),
  lineaOrigen: z.number().int(),
  estado: z.enum(["degradada", "perdida"]),
  efecto: z.string(),
});
export type AvisoConversionDTO = z.infer<typeof avisoConversionDTO>;

export const informeConversionDTO = z.object({
  origen: z.string(),
  destino: z.string(),
  avisos: z.array(avisoConversionDTO).nullable().transform((v) => v ?? []),
  textoResultado: z.string(),
  huella: z.string(),
});
export type InformeConversionDTO = z.infer<typeof informeConversionDTO>;

export const motorPlantUMLDTO = z.object({
  javaRuta: z.string().optional(),
  motorRuta: z.string().optional(),
  estado: z.enum(["no-configurado", "disponible", "no-disponible"]),
  motivo: z.string().optional(),
});
export type MotorPlantUMLDTO = z.infer<typeof motorPlantUMLDTO>;
