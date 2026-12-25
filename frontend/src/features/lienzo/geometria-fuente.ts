// 010 T023 · Frontera entre el lienzo y la edición: con BPMN DI, la geometría se
// escribe en el archivo. El lienzo no sabe de propuestas ni diálogos.
export interface GeometriaElemento {
  elementoId: string;
  x: number;
  y: number;
  ancho: number;
  alto: number;
}

export type ResultadoGeometria =
  /** La fuente no guarda nada de esto: va al complemento. */
  | { tipo: "complemento" }
  | { tipo: "aplicado"; operacionId: string; sinForma: string[] }
  | { tipo: "cancelado" }
  | { tipo: "fallo"; codigo: string };

export interface EscritorGeometria {
  escribir(operacion: "mover" | "redimensionar", revision: number, geometrias: GeometriaElemento[]): Promise<ResultadoGeometria>;
  deshacer(operacionId: string): Promise<boolean>;
}
