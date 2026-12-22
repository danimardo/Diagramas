// Paquete de SQL de 011 (T018, T020, T030). Se ejecuta en el contexto vm del
// anfitrión de 003 (internal/engines/js): sin require, process, red ni
// archivos. Usa @dbml/core 13.1.1 (importer y exporter) sobre texto: nunca
// abre una base de datos ni ejecuta sentencias (RF-068). La decisión
// D-003-2 vigente es Node auxiliar; donde las tareas decían QuickJS, rige
// Node.
//
// importarSql recibe {dialecto, sentencias: [{texto, linea}]} y devuelve el
// DBML de las sentencias que @dbml/core acepta, más la línea de las que no.
// Las sentencias se validan aisladas porque un ALTER o un CREATE INDEX solos
// no producen nada: se evalúan junto a los CREATE TABLE y CREATE TYPE ya
// aceptados. La fusión de resultados parciales la hace Go. No se devuelve
// texto de error de la biblioteca (puede citar el contenido del archivo).
//
// exportarSql recibe {dialecto, dbml} y devuelve el SQL. Go valida antes
// los identificadores, tipos y valores y revisa la salida después: la
// biblioteca no escapa las comillas del identificador.
import { exporter, importer } from "@dbml/core";

const formatos = { postgres: "postgres", mysql: "mysql", mariadb: "mysql", mssql: "mssql" };

// @dbml/core escribe «?<?», «<?» o «?>» cuando no conoce la cardinalidad de
// un extremo; DBML solo admite <, > y -. Una clave foránea es de muchos a
// uno: se conserva la dirección y se quita la interrogación.
function normalizar(dbml) {
  return dbml.replace(/^(Ref.*? )\??([<>-])\?? /gm, "$1$2 ");
}

function convertir(sql, formato) {
  return normalizar(importer.import(sql, formato, { includeRecords: false }));
}

function posicion(e) {
  const d = e && Array.isArray(e.diags) ? e.diags[0] : null;
  const l = (d && d.location && d.location.start) || (e && e.location && e.location.start) || null;
  return l && typeof l.line === "number" ? l.line : 0;
}

const MAX_VALIDACIONES = 200;

globalThis.importarSql = (entrada) => {
  const formato = formatos[entrada && entrada.dialecto];
  const sentencias = entrada && Array.isArray(entrada.sentencias) ? entrada.sentencias : [];
  if (!formato) return { dbml: "", errores: [], omitidas: [], dialecto: false };
  const todo = sentencias.map((s) => s.texto).join(";\n") + ";";
  try {
    return { dbml: convertir(todo, formato), errores: [], omitidas: [], dialecto: true };
  } catch (e) {
    // Sigue con la validación una a una.
  }
  const aceptadas = [];
  const errores = [];
  const omitidas = [];
  const base = (s) => /^\s*(create\s+(or\s+replace\s+)?(table|type)|create\s+table)/i.test(s.texto);
  for (const s of sentencias.filter(base)) {
    try {
      convertir(s.texto + ";", formato);
      aceptadas.push(s);
    } catch (e) {
      errores.push({ linea: s.linea || posicion(e) });
    }
  }
  const contexto = aceptadas.map((s) => s.texto).join(";\n") + ";\n";
  let validadas = 0;
  const resto = [];
  for (const s of sentencias.filter((x) => !base(x))) {
    if (validadas++ >= MAX_VALIDACIONES) {
      omitidas.push({ linea: s.linea });
      continue;
    }
    try {
      convertir(contexto + s.texto + ";", formato);
      resto.push(s);
    } catch (e) {
      errores.push({ linea: s.linea });
    }
  }
  const texto = aceptadas.concat(resto).map((s) => s.texto).join(";\n") + ";";
  try {
    return { dbml: aceptadas.length + resto.length > 0 ? convertir(texto, formato) : "", errores, omitidas, dialecto: true };
  } catch (e) {
    return { dbml: "", errores: errores.concat([{ linea: 0 }]), omitidas, dialecto: true };
  }
};

globalThis.exportarSql = (entrada) => {
  const formato = formatos[entrada && entrada.dialecto];
  if (!formato || typeof entrada.dbml !== "string") return { sql: "", valido: false };
  try {
    return { sql: exporter.export(entrada.dbml, formato), valido: true };
  } catch (e) {
    return { sql: "", valido: false };
  }
};
