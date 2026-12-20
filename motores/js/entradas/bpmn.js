// Paquete de producción de BPMN (008 T001, T005 y T007). Se ejecuta en el
// contexto vm del anfitrión de 003 (internal/engines/js): sin require,
// process, red ni archivos. Go ya revisó el XML por tokens (internal/xmlsafe:
// sin DOCTYPE ni entidades y dentro de los topes) antes de llamarlo.
// bpmn-moddle solo valida y modela: devuelve una estructura JSON mínima por
// identificador; los rangos de la fuente los pone Go desde su pasada de
// tokens (T015). No compone texto para la persona ni carga nada: las
// importaciones y los guiones solo se leen como datos.
import { BpmnModdle } from "bpmn-moddle";

const moddle = new BpmnModdle();

const texto = (v) => (v === undefined || v === null ? null : String(v));
const id = (el) => (el && typeof el.id === "string" && el.id !== "" ? el.id : null);
const local = (t) => {
  const s = texto(t) || "";
  const i = s.indexOf(":");
  return i < 0 ? s : s.slice(i + 1);
};
const numero = (v) => (typeof v === "number" && Number.isFinite(v) ? v : null);
const lista = (v) => (Array.isArray(v) ? v : []);

function elemento(el, padre) {
  const defs = lista(el.eventDefinitions);
  return {
    id: id(el),
    tipo: local(el.$type),
    nombre: texto(el.name),
    padre,
    adjunto: id(el.attachedToRef),
    definicion: defs.length > 0 ? local(defs[0].$type) : null,
  };
}

function flujo(el, padre) {
  return { id: id(el), tipo: local(el.$type), nombre: texto(el.name), origen: id(el.sourceRef), destino: id(el.targetRef), padre };
}

// contenido recorre los elementos de flujo y los artefactos de un proceso o
// subproceso, también anidados, y los aplana con el identificador del padre.
function contenido(cont, padre, out) {
  for (const el of [...lista(cont.flowElements), ...lista(cont.artifacts)]) {
    const t = local(el.$type);
    if (t === "SequenceFlow" || t === "Association" || t === "DataInputAssociation" || t === "DataOutputAssociation") {
      out.flujos.push(flujo(el, padre));
      continue;
    }
    out.elementos.push(elemento(el, padre));
    if (lista(el.flowElements).length > 0 || lista(el.artifacts).length > 0) contenido(el, id(el), out);
  }
}

function carriles(conjuntos, padre, out) {
  for (const ls of lista(conjuntos)) {
    for (const c of lista(ls.lanes)) {
      out.push({ id: id(c), nombre: texto(c.name), padre, refs: lista(c.flowNodeRef).map(id).filter((x) => x !== null) });
      if (c.childLaneSet) carriles([c.childLaneSet], id(c), out);
    }
  }
}

function proceso(p) {
  const out = { id: id(p), nombre: texto(p.name), elementos: [], flujos: [], carriles: [] };
  contenido(p, null, out);
  carriles(p.laneSets, null, out.carriles);
  return out;
}

function colaboracion(c) {
  return {
    id: id(c),
    nombre: texto(c.name),
    participantes: lista(c.participants).map((p) => ({ id: id(p), nombre: texto(p.name), proceso: id(p.processRef) })),
    flujos: lista(c.messageFlows).map((f) => flujo(f, null)),
  };
}

function geometria(defs, out) {
  for (const d of lista(defs.diagrams)) {
    const plano = d && d.plane;
    if (!plano) continue;
    for (const pe of lista(plano.planeElement)) {
      const t = local(pe.$type);
      const ref = id(pe.bpmnElement);
      if (ref === null) continue;
      if (t === "BPMNShape" && pe.bounds) {
        const b = pe.bounds;
        out.formas.push({ elemento: ref, x: numero(b.x), y: numero(b.y), ancho: numero(b.width), alto: numero(b.height) });
      } else if (t === "BPMNEdge") {
        out.aristas.push({ elemento: ref, puntos: lista(pe.waypoint).map((w) => [numero(w.x), numero(w.y)]) });
      }
    }
  }
}

// aviso reduce un aviso de moddle a datos: el tipo, el nombre de la etiqueta
// o del atributo, la línea y la columna (base 1) y el elemento, sin texto.
function aviso(w) {
  const m = typeof w.message === "string" ? w.message : "";
  const pos = /line: (\d+)\s+column: (\d+)/.exec(m);
  const etiqueta = /^unparsable content <\/?([^\s>/]+)/.exec(m);
  let tipo = "otro";
  let nombre = null;
  if (m.startsWith("unknown attribute")) {
    tipo = "atributo";
    nombre = texto(w.property);
  } else if (m.startsWith("unresolved reference")) {
    tipo = "referencia";
    nombre = texto(w.property);
  } else if (etiqueta) {
    tipo = "elemento";
    nombre = etiqueta[1];
  }
  // saxen cuenta líneas y columnas desde 0; aquí pasan a base 1.
  return { tipo, nombre, linea: pos ? Number(pos[1]) + 1 : 0, columna: pos ? Number(pos[2]) + 1 : 0, elemento: id(w.element) };
}

function posicion(e) {
  const m = e && typeof e.message === "string" ? e.message : "";
  const pos = /line: (\d+)\s+column: (\d+)/.exec(m);
  return pos ? { linea: Number(pos[1]) + 1, columna: Number(pos[2]) + 1 } : { linea: 0, columna: 0 };
}

const vacio = () => ({ error: null, procesos: [], colaboraciones: [], formas: [], aristas: [], avisos: [] });

// analizarBpmn recibe {fuente} y devuelve el modelo, o {error} con la
// posición si bpmn-moddle no puede leer el documento.
globalThis.analizarBpmn = async (entrada) => {
  const fuente = entrada && typeof entrada.fuente === "string" ? entrada.fuente : "";
  const out = vacio();
  let r;
  try {
    r = await moddle.fromXML(fuente);
  } catch (e) {
    out.error = posicion(e);
    return out;
  }
  const defs = r.rootElement;
  for (const el of lista(defs.rootElements)) {
    const t = local(el.$type);
    if (t === "Process") out.procesos.push(proceso(el));
    else if (t === "Collaboration") out.colaboraciones.push(colaboracion(el));
  }
  geometria(defs, out);
  out.avisos = lista(r.warnings).map(aviso);
  return out;
};

// idaYVueltaBpmn (piloto de T005) lee y vuelve a escribir el documento con
// bpmn-moddle, sin cambios, para medir qué conserva.
globalThis.idaYVueltaBpmn = async (entrada) => {
  const fuente = entrada && typeof entrada.fuente === "string" ? entrada.fuente : "";
  const r = await moddle.fromXML(fuente);
  const { xml } = await moddle.toXML(r.rootElement, { format: true });
  return { xml, avisos: lista(r.warnings).length };
};
