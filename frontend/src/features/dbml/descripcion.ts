// 006 · Qué muestra cada tipo de nodo de DBML en cada nivel de detalle
// (RF-054). Los textos son marcas del lenguaje (PK, FK, NOT NULL…), iguales en
// todos los idiomas; los nombres vienen de la fuente.
import type { TablaDetalleDTO } from "../../shared/contratos-modelo";
import type { ContextoDescripcion, Descripcion } from "../lienzo/extensiones";
import type { ElementoEscena } from "../lienzo/motor";

type Detalle = TablaDetalleDTO | undefined;

const marca = (h: ElementoEscena, pk?: boolean) => (pk || h.estilo === "columna-pk" ? "PK " : h.estilo === "columna-fk" ? "FK " : "");

export function describirTabla(el: ElementoEscena, hijos: readonly ElementoEscena[], ctx?: ContextoDescripcion): Descripcion {
  const nivel = ctx?.nivel ?? "completo";
  const titulo = el.etiqueta ?? el.id;
  if (nivel === "esquematico") return { titulo };
  const detalle = ctx?.extra as Detalle;
  const columnas = new Map((detalle?.columnas ?? []).map((c) => [c.id, c]));
  if (nivel === "relaciones") {
    const claves = hijos.filter((h) => h.estilo === "columna-pk" || h.estilo === "columna-fk");
    return { titulo, lineas: claves.map((h) => `${marca(h)}${h.etiqueta ?? h.id}`), ids: claves.map((h) => h.id) };
  }
  const nombre = (h: ElementoEscena) => h.etiqueta ?? h.id;
  const ids = hijos.map((h) => h.id);
  if (nivel === "compacto" || !detalle) {
    return { titulo, lineas: hijos.map((h) => `${marca(h, columnas.get(h.id)?.pk)}${nombre(h)}`), ids };
  }
  const detallado = nivel === "detallado";
  const lineas = hijos.map((h) => {
    const c = columnas.get(h.id);
    if (!c) return `${marca(h)}${nombre(h)}`;
    let l = `${marca(h, c.pk)}${nombre(h)} ${c.tipo} ${c.nulable ? "NULL" : "NOT NULL"}${c.unica ? " UNIQUE" : ""}`;
    if (detallado) {
      if (c.incremento) l += " AUTOINCREMENT";
      if (c.predeterminado !== undefined && c.predeterminado !== "") l += ` = ${c.predeterminado}`;
      if (c.nota) l += ` — ${c.nota}`;
    }
    return l;
  });
  if (detallado) {
    for (const i of detalle.indices) lineas.push(`${i.pk ? "PK" : i.unico ? "UQ" : "IX"} ${i.nombre} (${i.columnas.join(", ")})`.replace("  ", " "));
    // Las líneas de índices, al final, no tienen identificador.
    return detalle.nota ? { titulo, subtitulo: detalle.nota, lineas, ids } : { titulo, lineas, ids };
  }
  return { titulo, lineas, ids };
}

export function describirEnumeracion(el: ElementoEscena, hijos: readonly ElementoEscena[], ctx?: ContextoDescripcion): Descripcion {
  const titulo = el.etiqueta ?? el.id;
  const nivel = ctx?.nivel ?? "completo";
  if (nivel === "esquematico") return { titulo, subtitulo: "enum" };
  return { titulo, subtitulo: "enum", lineas: hijos.map((h) => h.etiqueta ?? h.id) };
}

export function describirNota(el: ElementoEscena): Descripcion {
  return { titulo: el.etiqueta ?? el.id };
}

/** Vista de la base (014 RF-057a): `extra` es su subtítulo ya traducido. */
export function describirVistaBd(el: ElementoEscena, hijos: readonly ElementoEscena[], ctx?: ContextoDescripcion): Descripcion {
  const titulo = el.etiqueta ?? el.id;
  const nivel = ctx?.nivel ?? "completo";
  if (nivel === "esquematico") return { titulo };
  const subtitulo = typeof ctx?.extra === "string" ? { subtitulo: ctx.extra } : {};
  if (nivel === "relaciones") return { titulo, ...subtitulo };
  return { titulo, ...subtitulo, lineas: hijos.map((h) => h.etiqueta ?? h.id), ids: hijos.map((h) => h.id) };
}
