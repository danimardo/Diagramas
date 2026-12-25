// Paquete de producción de DBML (006 T001 y T005). Se ejecuta en el contexto
// vm del anfitrión de 003 (internal/engines/js): sin require, process, red ni
// archivos. Analiza la fuente con @dbml/core y devuelve una estructura JSON
// mínima con rangos en unidades UTF-16 (índices de cadena de JavaScript).
// Go la valida y la convierte al modelo semántico de internal/languages/dbml.
// No compone texto para la persona: los diagnósticos llevan solo el código
// numérico de @dbml/core y su rango (RF-101).
//
// Solo se importa la ruta `dbmlv2` de @dbml/core 13.1.1 (003 T015): el
// compilador de @dbml/parse, el modelo `Database` y `CompilerDiagnostics`.
// Importar `Parser` arrastraba los analizadores ANTLR y PEG de SQL y de DBML
// antiguo, que este paquete nunca usa: el IIFE pasaba de 0,6 MB a 15,6 MB,
// cargarlo costaba unos 360 MB y 0,6 s en Node, y el montón mayor encarecía
// el análisis. `analizarV2` reproduce `Parser.parse(fuente, "dbmlv2")` de
// lib/parse/Parser.mjs (parseDBMLToJSONv2 y parseJSONToDatabase sin ajuste de
// cardinalidad); la salida es idéntica en el corpus y en la escala de
// D-003-1. Las rutas profundas no están en `exports` de @dbml/core, así que
// se citan por archivo; si cambia la versión, revisar esta función.
import { Compiler, DEFAULT_ENTRY, MemoryProjectLayout } from "@dbml/parse";
import "./indices-dbml.js";
import "./claves-dbml.js";
import Database from "../node_modules/@dbml/core/lib/model_structure/database.mjs";
import { CompilerDiagnostics } from "../node_modules/@dbml/core/lib/parse/error.mjs";

const posicion = (p) => ({ line: p.line + 1, column: p.column + 1 });
const errorCompilador = (e) => ({
  message: e.diagnostic,
  filepath: e.filepath.absolute,
  location: { start: posicion(e.nodeOrToken.startPos), end: posicion(e.nodeOrToken.endPos) },
  code: e.code,
});

function analizarV2(fuente) {
  try {
    const capa = new MemoryProjectLayout();
    capa.setSource(DEFAULT_ENTRY, fuente);
    const compilador = new Compiler(capa);
    const errores = compilador.parse.errors(DEFAULT_ENTRY).map(errorCompilador);
    if (errores.length > 0) throw CompilerDiagnostics.create(errores);
    return new Database(compilador.parse.rawDb(DEFAULT_ENTRY));
  } catch (e) {
    throw CompilerDiagnostics.create(e);
  }
}

const rango = (x) => (x && x.token ? [x.token.start.offset, x.token.end.offset] : null);
const rangoNota = (x) => (x && x.noteToken ? [x.noteToken.start.offset, x.noteToken.end.offset] : null);
const texto = (v) => (v === undefined || v === null ? null : String(v));

// inicios de línea para convertir línea y columna (base 1, en unidades
// UTF-16) en desplazamiento.
function iniciosDeLinea(fuente) {
  const inicios = [0];
  for (let i = 0; i < fuente.length; i++) if (fuente.charCodeAt(i) === 10) inicios.push(i + 1);
  return inicios;
}

function desplazamiento(inicios, total, p) {
  if (!p || typeof p.line !== "number" || typeof p.column !== "number") return 0;
  const linea = Math.min(Math.max(p.line, 1), inicios.length) - 1;
  return Math.min(Math.max(inicios[linea] + p.column - 1, 0), total);
}

// Mensajes de @dbml/core que tienen corrección determinista. Solo se usa para
// elegir un código estable; el texto no sale del paquete.
function variante(d) {
  const m = typeof d.message === "string" ? d.message : "";
  if (d.code === 1005 && m.startsWith("Expect a closing brace")) return "llave";
  return "";
}

function diagnosticos(fuente, e) {
  const lista = Array.isArray(e && e.diags) ? e.diags : [];
  if (lista.length === 0) throw e;
  const inicios = iniciosDeLinea(fuente);
  return lista.map((d) => {
    const desde = desplazamiento(inicios, fuente.length, d.location && d.location.start);
    const hasta = Math.max(desde, desplazamiento(inicios, fuente.length, d.location && d.location.end));
    return { codigo: typeof d.code === "number" ? d.code : 0, variante: variante(d), rango: [desde, hasta] };
  });
}

function columna(f) {
  const t = f.type || {};
  const pre = f.dbdefault;
  return {
    nombre: texto(f.name),
    tipo: texto(t.type_name) || "",
    tipoEsquema: texto(t.schemaName),
    pk: f.pk === true,
    noNulo: f.not_null === true,
    nuloEscrito: f.not_null !== undefined,
    unica: f.unique === true,
    incremento: f.increment === true,
    predeterminado: pre ? { valor: texto(pre.value), tipo: texto(pre.type) || "" } : null,
    nota: texto(f.note),
    enumeracion: f._enum ? { esquema: texto(f._enum.schema && f._enum.schema.name), nombre: texto(f._enum.name) } : null,
    rango: rango(f),
  };
}

function tabla(s, t) {
  return {
    esquema: texto(s.name),
    nombre: texto(t.name),
    alias: texto(t.alias),
    nota: texto(t.note),
    rangoNota: rangoNota(t),
    color: texto(t.headerColor),
    columnas: (t.fields || []).map(columna),
    indices: (t.indexes || []).map((i) => ({
      nombre: texto(i.name),
      columnas: (i.columns || []).map((c) => texto(c.value)),
      unico: i.unique === true,
      pk: i.pk === true,
      rango: rango(i),
    })),
    rango: rango(t),
  };
}

function extremo(e) {
  const f = (e.fields || [])[0];
  const esquema = f && f.table && f.table.schema ? f.table.schema.name : e.schemaName;
  return { esquema: texto(esquema), tabla: texto(e.tableName), columnas: (e.fieldNames || []).map(texto), relacion: texto(e.relation) || "", rango: rango(e) };
}

function modelo(db) {
  const out = { tablas: [], relaciones: [], enumeraciones: [], grupos: [], notas: [], diagnosticos: [] };
  for (const s of db.schemas || []) {
    for (const t of s.tables || []) out.tablas.push(tabla(s, t));
    for (const r of s.refs || []) out.relaciones.push({ nombre: texto(r.name), extremos: (r.endpoints || []).map(extremo), rango: rango(r) });
    for (const e of s.enums || []) {
      out.enumeraciones.push({ esquema: texto(s.name), nombre: texto(e.name), nota: texto(e.note), valores: (e.values || []).map((v) => ({ nombre: texto(v.name), nota: texto(v.note), rango: rango(v) })), rango: rango(e) });
    }
    for (const g of s.tableGroups || []) {
      out.grupos.push({
        esquema: texto(s.name),
        nombre: texto(g.name),
        color: texto(g.color),
        nota: texto(g.note),
        tablas: (g.tables || []).map((t) => ({ esquema: texto(t.schema && t.schema.name), nombre: texto(t.name) })),
        rango: rango(g),
      });
    }
  }
  for (const n of db.notes || []) out.notas.push({ nombre: texto(n.name), contenido: texto(n.content) || "", rango: rango(n) });
  return out;
}

// analizarDbml recibe {fuente} y devuelve el modelo o {diagnosticos} si la
// fuente no compila. Cualquier otra excepción es un fallo del motor.
globalThis.analizarDbml = (entrada) => {
  const fuente = entrada && typeof entrada.fuente === "string" ? entrada.fuente : "";
  let db;
  try {
    db = analizarV2(fuente);
  } catch (e) {
    return { tablas: [], relaciones: [], enumeraciones: [], grupos: [], notas: [], diagnosticos: diagnosticos(fuente, e) };
  }
  return modelo(db);
};
