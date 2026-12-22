// Indicador de cambios de esquema pendientes por proyecto (014, D-EJ-10): lee
// los avisos pendientes al montar y se actualiza con el evento avisos:cambio.
import type { Contadores } from "../../shared/contratos-ingenieria";
import type { PuertosIngenieria } from "../../shared/puertos-ingenieria";

export class IndicadorAvisos {
  /** Avisos pendientes por proyecto. */
  pendientes = $state<Record<string, number>>({});
  /** Pendientes de importancia alta por proyecto. */
  altas = $state<Record<string, number>>({});

  constructor(readonly puertos: PuertosIngenieria) {}

  aplicar(c: Contadores): void {
    const p: Record<string, number> = {};
    const a: Record<string, number> = {};
    for (const [id, v] of Object.entries(c.proyectos)) {
      p[id] = v.pendientes;
      a[id] = v.porImportancia["alta"] ?? 0;
    }
    this.pendientes = p;
    this.altas = a;
  }

  /** Lee el estado inicial de un proyecto sin esperar al primer evento. */
  async leer(proyectoId: string): Promise<void> {
    if (!proyectoId) return;
    try {
      const avisos = await this.puertos.avisos.listar({ proyectoId });
      this.pendientes[proyectoId] = avisos.length;
      this.altas[proyectoId] = avisos.filter((x) => x.importancia === "alta").length;
    } catch {
      /* sin lectura: el indicador no se muestra */
    }
  }

  conectar(): () => void {
    return this.puertos.avisos.alCambiar((c) => this.aplicar(c));
  }

  total(proyectoId: string): number {
    return this.pendientes[proyectoId] ?? 0;
  }
}
