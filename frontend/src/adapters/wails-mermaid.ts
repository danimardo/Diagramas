// Adaptador de 009 (único punto que importa los bindings, ARCHITECTURE): la
// familia del documento sale de la matriz de capacidades del servicio de edición.
import { EdicionService } from "../../bindings/diagramas/services";
import { capacidadesDTO } from "../shared/contratos-mermaid";
import type { PuertosMermaid } from "../shared/puertos-mermaid";
import { llamar } from "./wails-espacio";

export function crearPuertosMermaidWails(): PuertosMermaid {
  return {
    capacidades: (documentoId) => llamar(EdicionService.Capacidades({ documentoId }), capacidadesDTO),
  };
}
