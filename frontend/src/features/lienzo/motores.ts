// 005 · Registro de motores por lenguaje. Para sustituir una biblioteca basta
// con cambiar aquí el componente (ver motor.ts); nada más conoce a @xyflow ni a konva.
import MotorGrafos from "./MotorGrafos.svelte";
import MotorSecuencias from "./MotorSecuencias.svelte";
import type { Lenguaje } from "./extensiones";
import type { MotorDibujo } from "./motor";

export const MOTOR_GRAFOS: MotorDibujo = { id: "xyflow", componente: MotorGrafos, admiteMover: true };
export const MOTOR_SECUENCIAS: MotorDibujo = { id: "konva", componente: MotorSecuencias, admiteMover: false };

const porLenguaje = new Map<Lenguaje, MotorDibujo>([
  ["dbml", MOTOR_GRAFOS],
  ["mermaid", MOTOR_GRAFOS],
  ["bpmn", MOTOR_GRAFOS],
  ["secuencias", MOTOR_SECUENCIAS],
]);

export function motorPara(lenguaje: Lenguaje | undefined): MotorDibujo {
  return (lenguaje && porLenguaje.get(lenguaje)) || MOTOR_GRAFOS;
}

/** Sustituye el motor de un lenguaje (arnés de pruebas o motor alternativo). */
export function registrarMotor(lenguaje: Lenguaje, motor: MotorDibujo): () => void {
  const previo = porLenguaje.get(lenguaje);
  porLenguaje.set(lenguaje, motor);
  return () => {
    if (previo) porLenguaje.set(lenguaje, previo);
  };
}
