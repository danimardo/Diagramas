// Dobles en memoria de los puertos de 016 para las pruebas de componente.
import type { AcercaDe, AvisoRestauracion, EstadoActualizacion, EstadoPolitica, Paquete, Registros } from "../../shared/contratos-distribucion";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosDistribucion } from "../../shared/puertos-distribucion";

export function estadoActualizacion(parcial: Partial<EstadoActualizacion> = {}): EstadoActualizacion {
  return { disponible: true, versionInstalada: "0.1.0", estado: "al-dia", escrito: 0, total: 0, intentos: 0, bloqueos: [], canal: "estable", automatica: false, ...parcial };
}

export function estadoPolitica(parcial: Partial<EstadoPolitica> = {}): EstadoPolitica {
  return { modo: "normal", version: "0.1.0", enCurso: 0, bloqueadas: [], avisos: [], ...parcial };
}

export interface DoblesDistribucion {
  puertos: PuertosDistribucion;
  acerca: AcercaDe;
  registros: Registros;
  filtros: unknown[];
  paquete: Paquete;
  guardados: number;
  instalaciones: number;
  /** Lo que devolverá la próxima petición del aviso de restauración (se da una sola vez). */
  restauracion: AvisoRestauracion;
  /** Cuántas veces se pidió el aviso de restauración. */
  peticionesRestauracion: number;
  /** El próximo acercaDe falla. */
  fallarAcerca: boolean;
  emitirPolitica(e: EstadoPolitica): void;
  emitirActualizacion(e: EstadoActualizacion): void;
  politica: EstadoPolitica;
  actualizacion: EstadoActualizacion;
}

export function crearDoblesDistribucion(): DoblesDistribucion {
  const oyentesP = new Set<(e: EstadoPolitica) => void>();
  const oyentesA = new Set<(e: EstadoActualizacion) => void>();
  const d: DoblesDistribucion = {
    acerca: {
      producto: "Diagramas",
      version: "0.2.0",
      licencia: "Apache-2.0",
      novedades: [
        { version: "0.2.0", fecha: "2027-01-10", texto: "- Segunda versión." },
        { version: "0.1.0", texto: "- Primera versión." },
      ],
      licencias: [
        { nombre: "zod", version: "4.6.7", ecosistema: "npm", licencia: "MIT", texto: "Permission is hereby granted" },
        { nombre: "modernc.org/sqlite", version: "v1.64.0", ecosistema: "go", licencia: "BSD-3-Clause AND blessing AND MIT", texto: "Redistribution and use" },
      ],
    },
    registros: {
      total: 2,
      entradas: [
        { instante: "2026-12-20T10:00:01Z", nivel: "ERROR", codigo: "FRT-ERROR-NO-CONTROLADO", campos: { componente: "ventana" } },
        { instante: "2026-12-20T10:00:00Z", nivel: "INFO", codigo: "APP-INICIO", campos: {} },
      ],
    },
    filtros: [],
    paquete: { archivos: [{ nombre: "resumen.json", contenido: '{"sistema":"Windows 11"}' }, { nombre: "errores.jsonl", contenido: "" }], errores: 0 },
    guardados: 0,
    instalaciones: 0,
    restauracion: { hay: false },
    peticionesRestauracion: 0,
    fallarAcerca: false,
    politica: estadoPolitica(),
    actualizacion: estadoActualizacion(),
    emitirPolitica(e) {
      d.politica = e;
      oyentesP.forEach((f) => f(e));
    },
    emitirActualizacion(e) {
      d.actualizacion = e;
      oyentesA.forEach((f) => f(e));
    },
    puertos: {
      acercaDe: () => (d.fallarAcerca ? Promise.reject(new FalloDominio({ codigo: "APP-RESPUESTA-INVALIDA" })) : Promise.resolve(d.acerca)),
      diagnostico: {
        registros: (f) => {
          d.filtros.push(f);
          const niveles = f.niveles ?? [];
          const entradas = d.registros.entradas.filter((e) => niveles.length === 0 || niveles.includes(e.nivel));
          return Promise.resolve({ total: entradas.length, entradas });
        },
        vistaPrevia: () => Promise.resolve(d.paquete),
        guardarPaquete: () => {
          d.guardados++;
          return Promise.resolve(true);
        },
      },
      politica: {
        estado: () => Promise.resolve(d.politica),
        alCambiar: (cb) => {
          oyentesP.add(cb);
          return () => oyentesP.delete(cb);
        },
      },
      actualizacion: {
        estado: () => Promise.resolve(d.actualizacion),
        alCambiar: (cb) => {
          oyentesA.add(cb);
          return () => oyentesA.delete(cb);
        },
        avisoRestauracion: () => {
          d.peticionesRestauracion++;
          const a = d.restauracion;
          d.restauracion = { hay: false };
          return Promise.resolve(a);
        },
        buscar: () => Promise.resolve(),
        descargar: () => Promise.resolve(),
        cancelar: () => Promise.resolve(),
        instalar: () => {
          d.instalaciones++;
          return Promise.resolve();
        },
      },
    },
  };
  return d;
}
