// Piloto HALL-003 · BPMN con bpmn-moddle: elementos de flujo y XML de vuelta.
import { BpmnModdle } from "bpmn-moddle";

globalThis.piloto = async (fuente) => {
  const moddle = new BpmnModdle();
  const { rootElement, warnings } = await moddle.fromXML(fuente);
  const procesos = (rootElement.rootElements ?? []).filter((e) => e.$type === "bpmn:Process");
  const elementos = procesos.flatMap((p) =>
    (p.flowElements ?? []).map((e) => ({ id: e.id, tipo: e.$type, nombre: e.name ?? null, origen: e.sourceRef?.id ?? null, destino: e.targetRef?.id ?? null })),
  );
  const carriles = procesos.flatMap((p) => (p.laneSets ?? []).flatMap((ls) => (ls.lanes ?? []).map((l) => ({ id: l.id, nombre: l.name ?? null }))));
  const { xml } = await moddle.toXML(rootElement, { format: true });
  return JSON.stringify({ elementos, carriles, avisos: warnings.length, bytesXml: xml.length, etiquetas: [...elementos, ...carriles].map((e) => e.nombre).filter(Boolean) });
};
