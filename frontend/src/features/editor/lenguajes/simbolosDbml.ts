// 004 T022 (PAR-037) · Tablas y columnas de un DBML, leídas del texto abierto
// para el autocompletado. Es una lectura ligera, no un analizador: la
// validación y los símbolos de referencia son de Lenguaje.Simbolos (Go).
// Decidido por delegación: hasta que 006 publique sus símbolos y la búsqueda
// devuelva nombre y tipo, el autocompletado usa esta lectura del texto.

export interface ColumnaDbml {
  nombre: string;
  tipo: string;
}

export interface TablaDbml {
  /** Nombre completo como se escribe: `esquema.tabla` o `tabla`. */
  nombre: string;
  columnas: ColumnaDbml[];
}

export interface SimbolosDbml {
  tablas: TablaDbml[];
  enumeraciones: string[];
}

const NOMBRE = String.raw`(?:"[^"]+"|[\w$]+)(?:\.(?:"[^"]+"|[\w$]+))?`;
const APERTURA = new RegExp(String.raw`^\s*(table|enum)\s+(${NOMBRE})(?:\s+as\s+[\w$"]+)?(?:\s*\[[^\]]*\])?\s*\{`, "i");
const COLUMNA = /^\s*("[^"]+"|[A-Za-z_][\w$]*)\s+([A-Za-z_][\w$]*(?:\([^)]*\))?)/;
const RESERVADAS = new Set(["indexes", "note", "ref", "primary", "unique"]);

const sinComillas = (s: string) => s.replace(/"/g, "");

/** Lee tablas con sus columnas y enumeraciones; ignora comentarios de línea y lo que no reconoce. */
export function leerSimbolosDbml(texto: string): SimbolosDbml {
  const tablas: TablaDbml[] = [];
  const enumeraciones: string[] = [];
  let actual: { tipo: "table" | "enum"; tabla?: TablaDbml; prof: number } | null = null;
  let profundidad = 0;
  for (const bruta of texto.split("\n")) {
    const linea = bruta.replace(/\/\/.*$/, "");
    if (!actual) {
      const m = APERTURA.exec(linea);
      if (m) {
        const tipo = m[1]!.toLowerCase() as "table" | "enum";
        const nombre = sinComillas(m[2]!);
        if (tipo === "table") {
          const t: TablaDbml = { nombre, columnas: [] };
          tablas.push(t);
          actual = { tipo, tabla: t, prof: 0 };
        } else {
          enumeraciones.push(nombre);
          actual = { tipo, prof: 0 };
        }
        profundidad = 0;
      } else continue;
    } else if (actual.tipo === "table" && profundidad === 1) {
      const c = COLUMNA.exec(linea);
      if (c && !RESERVADAS.has(sinComillas(c[1]!).toLowerCase())) actual.tabla!.columnas.push({ nombre: sinComillas(c[1]!), tipo: c[2]! });
    }
    for (const ch of linea.replace(/'(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*"/g, "")) {
      if (ch === "{") profundidad++;
      else if (ch === "}") profundidad--;
    }
    if (profundidad <= 0) actual = null;
  }
  return { tablas, enumeraciones };
}
