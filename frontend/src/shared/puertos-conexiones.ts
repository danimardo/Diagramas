// Puertos de 013. La ventana los recibe por el adaptador de Wails; las
// pruebas de componente y el arnés aislado pasan dobles en memoria.
import type { Autorizacion, AvisoEvento, Categoria, Conexion, EstadoEvento, Guardado, InfoServidor, Lectura } from "./contratos-conexiones";

export interface PuertosConexiones {
  /** `ambito` vacío: todas las disponibles para el proyecto. */
  listar(ambito: "" | "global" | "proyecto", proyectoId: string): Promise<Conexion[]>;
  guardar(c: Conexion): Promise<Guardado>;
  borrar(id: string): Promise<void>;
  categorias(): Promise<Categoria[]>;
  /** Comprobación manual que confirma reutilizar las credenciales rechazadas (RF-CRED-02). */
  probarReutilizando(id: string): Promise<InfoServidor>;
  probar(id: string): Promise<InfoServidor>;
  /** El secreto solo viaja hacia Go; con `guardar` se guarda en el almacén de Windows. */
  credenciales(id: string, secreto: string, guardar: boolean): Promise<void>;
  olvidar(id: string): Promise<void>;
  autorizacion(proyectoId: string, id: string): Promise<Autorizacion>;
  autorizar(proyectoId: string, id: string, horarios: string[], zona: string): Promise<Autorizacion>;
  suspender(proyectoId: string, id: string, hasta: string): Promise<Autorizacion>;
  actividad(id: string): Promise<Lectura[]>;
  alEstado(cb: (e: EstadoEvento) => void): () => void;
  alAviso(cb: (e: AvisoEvento) => void): () => void;
}
