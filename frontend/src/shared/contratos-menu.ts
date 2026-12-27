// Contrato de la barra de menú nativa (001 T053). Las acciones coinciden con
// internal/menu; Go emite menu:accion al pulsar una entrada (salvo «salir»).
import { z } from "zod";

export const ACCIONES_MENU = ["nuevo", "nuevo-proyecto", "anadir-a-proyecto", "abrir", "guardar", "guardar-como", "guardar-proyecto", "guardar-ventana", "guardar-todo", "cerrar", "cerrar-todo", "salir", "inicio", "renombrar", "historial", "comparar", "preferencias", "diagnostico", "acerca-de"] as const;
export type AccionMenu = (typeof ACCIONES_MENU)[number];

export const menuAccionEventoDTO = z.strictObject({ accion: z.enum(ACCIONES_MENU) });
