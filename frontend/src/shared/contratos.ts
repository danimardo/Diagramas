// Contratos de los servicios de 001 (contracts/servicios.md) en el frontend.
// Zod valida lo que llega de Go antes de usarlo y adelanta en el formulario las
// mismas reglas que Go aplica (VAL-001). Go sigue siendo la autoridad.
import { z } from "zod";

export const IDIOMAS = ["es", "en", "pt", "fr"] as const;
export type Idioma = (typeof IDIOMAS)[number];

export const ADMITIDOS = {
  idioma: ["sistema", ...IDIOMAS],
  apariencia: ["sistema", "claro", "oscuro"],
  efectos: ["automatico", "reducidos", "sin-efectos"],
  // RF-002 y RF-004: guardado automático desactivado por omisión, con
  // inactividad en segundos (30 por omisión).
  autoguardado: ["desactivado", "activado"],
  intervaloGuardado: ["5", "10", "30", "60", "120"],
  // RF-045a: complemento visual de los documentos sin proyecto.
  complementoVisual: ["local", "compartido"],
  // RF-018a: ajuste general de recálculo de las migraciones. Una excepción del
  // proyecto prevalece. El umbral son segundos (RF-063q).
  recalculoModo: ["predeterminado", "automatico", "manual"],
  recalculoUmbral: ["3", "5", "10", "15", "30", "60"],
  // RF-006 y RF-007: arranque y cierre de la ventana con cambios.
  inicio: ["restaurar", "bienvenida"],
  cierre: ["preguntar", "silencioso"],
  // 014 RF-059e: notificaciones del sistema por importancia del aviso.
  notificarAlta: ["desactivado", "activado"],
  notificarMedia: ["desactivado", "activado"],
  notificarBaja: ["desactivado", "activado"],
  notificarInformativa: ["desactivado", "activado"],
} as const;

export type ClavePreferencia = keyof typeof ADMITIDOS;
export const MAX_CLAVE = 64;
export const MAX_BYTES_VALOR = 4096;

export const preferenciasDTO = z.strictObject({
  idioma: z.enum(ADMITIDOS.idioma),
  apariencia: z.enum(ADMITIDOS.apariencia),
  efectos: z.enum(ADMITIDOS.efectos),
  autoguardado: z.enum(ADMITIDOS.autoguardado),
  intervaloGuardado: z.enum(ADMITIDOS.intervaloGuardado),
  recalculoModo: z.enum(ADMITIDOS.recalculoModo),
  recalculoUmbral: z.enum(ADMITIDOS.recalculoUmbral),
  inicio: z.enum(ADMITIDOS.inicio),
  cierre: z.enum(ADMITIDOS.cierre),
  notificarAlta: z.enum(ADMITIDOS.notificarAlta),
  notificarMedia: z.enum(ADMITIDOS.notificarMedia),
  notificarBaja: z.enum(ADMITIDOS.notificarBaja),
  notificarInformativa: z.enum(ADMITIDOS.notificarInformativa),
  complementoVisual: z.enum(ADMITIDOS.complementoVisual),
});
export type Preferencias = z.infer<typeof preferenciasDTO>;

const tema = z.enum(["claro", "oscuro"]);

export const estadoAplicacionDTO = z.strictObject({
  version: z.string().max(64),
  depuracion: z.boolean(),
  idiomaSistema: z.enum(IDIOMAS),
  temaSistema: tema,
  transparencia: z.boolean(),
  movimientoReducido: z.boolean(),
  preferenciasIlegibles: z.boolean(),
});
export type EstadoAplicacion = z.infer<typeof estadoAplicacionDTO>;

export const aparienciaEventoDTO = z.strictObject({
  tema,
  transparencia: z.boolean(),
  movimientoReducido: z.boolean(),
});
export type AparienciaSistema = z.infer<typeof aparienciaEventoDTO>;

export const estadoRegistro = z.enum(["activo", "suspendido", "recuperado"]);
export const registroEventoDTO = z.strictObject({ estado: estadoRegistro });
export type EstadoRegistro = z.infer<typeof estadoRegistro>;

export interface CambioPreferencia {
  clave: string;
  valor: string;
}

/**
 * Comprueba un cambio con las reglas y el orden de `preferences.Validar` en Go.
 * Devuelve el código de error o null si el cambio es válido.
 */
export function validarCambio({ clave, valor }: CambioPreferencia): string | null {
  if ([...clave].length > MAX_CLAVE) return "VAL-TOPE-SUPERADO";
  if (new TextEncoder().encode(valor).length > MAX_BYTES_VALOR) return "VAL-TOPE-SUPERADO";
  if (!Object.hasOwn(ADMITIDOS, clave)) return "PRF-CLAVE-DESCONOCIDA";
  const admitidos: readonly string[] = ADMITIDOS[clave as ClavePreferencia];
  return admitidos.includes(valor) ? null : "PRF-VALOR-NO-ADMITIDO";
}

/** Error de dominio tal como lo serializa `validation.Error` en Go. */
export interface ErrorDominio {
  codigo: string;
  parametros?: Record<string, string>;
}

const errorGo = z.object({
  codigo: z.string().regex(/^[A-Z]{2,4}(?:-[A-Z0-9]+)+$/),
  parametros: z.record(z.string(), z.string()).nullish(),
});

/** Traduce un rechazo de una llamada a Wails a un código estable. */
export function aErrorDominio(error: unknown): ErrorDominio {
  const causa = typeof error === "object" && error !== null && "cause" in error ? error.cause : undefined;
  const r = errorGo.safeParse(causa);
  if (!r.success) return { codigo: "APP-ERROR-DESCONOCIDO" };
  return r.data.parametros ? { codigo: r.data.codigo, parametros: r.data.parametros } : { codigo: r.data.codigo };
}
