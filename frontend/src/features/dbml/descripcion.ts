// 006 · Qué muestra cada tipo de nodo de DBML en cada nivel de detalle
// (RF-054). Los textos son marcas del lenguaje (PK, FK, NOT NULL…), iguales en
// todos los idiomas; los nombres vienen de la fuente.
import type { TablaDetalleDTO } from "../../shared/contratos-modelo";
import type { CampoNodo, ContextoDescripcion, Descripcion } from "../lienzo/extensiones";
import type { ElementoEscena } from "../lienzo/motor";

type Detalle = TablaDetalleDTO | undefined;

const esPk = (h: ElementoEscena) => h.campo?.pk ?? h.estilo === "columna-pk";
const esFk = (h: ElementoEscena) => h.campo?.fk ?? h.estilo === "columna-fk";

/** La tarjeta de una tabla (RF-054b) con lo que enseña cada nivel (RF-054d). */
export function describirTabla(el: ElementoEscena, hijos: readonly ElementoEscena[], ctx?: ContextoDescripcion): Descripcion {
  const nivel = ctx?.nivel ?? "completo";
  const base: Descripcion = { titulo: el.etiqueta ?? el.id, tarjeta: true };
  if (nivel === "esquematico") return base;
  const detalle = ctx?.extra as Detalle;
  const columnas = new Map((detalle?.columnas ?? []).map((c) => [c.id, c]));
  const completo = nivel === "completo" || nivel === "detallado";
  const detallado = nivel === "detallado";
  const visibles = nivel === "relaciones" ? hijos.filter((h) => esPk(h) || esFk(h)) : hijos;
  const campos = visibles.map((h) => {
    const d = columnas.get(h.id);
    const f: CampoNodo = { id: h.id, nombre: h.etiqueta ?? h.id, familia: h.campo?.familia ?? "otro" };
    if (esPk(h)) f.pk = true;
    if (esFk(h)) f.fk = true;
    if (!completo) return f;
    const tipo = h.campo?.tipo ?? d?.tipo;
    if (tipo) f.tipo = tipo;
    if (h.campo?.nulable ?? d?.nulable) f.nulable = true;
    if (h.campo?.unico ?? d?.unica) f.unico = true;
    if (h.campo?.indice) f.indice = true;
    if (detallado && d) {
      const extra = [
        d.incremento ? "AUTOINCREMENT" : "",
        d.predeterminado !== undefined && d.predeterminado !== "" ? `= ${d.predeterminado}` : "",
        d.nota ? `— ${d.nota}` : "",
      ].filter(Boolean);
      if (extra.length > 0) f.extra = extra.join(" ");
    }
    return f;
  });
  const out: Descripcion = { ...base, campos };
  if (!detallado || !detalle) return out;
  // Una línea por índice, sin identificador: no se selecciona.
  const lineas = detalle.indices.map((i) => `${i.pk ? "PK" : i.unico ? "UQ" : "IX"} ${i.nombre} (${i.columnas.join(", ")})`.replace("  ", " "));
  return { ...out, lineas, ...(detalle.nota ? { subtitulo: detalle.nota } : {}) };
}

export function describirEnumeracion(el: ElementoEscena, hijos: readonly ElementoEscena[], ctx?: ContextoDescripcion): Descripcion {
  const titulo = el.etiqueta ?? el.id;
  const nivel = ctx?.nivel ?? "completo";
  const base: Descripcion = { titulo, tarjeta: true, icono: "list", subtitulo: "enum" };
  if (nivel === "esquematico") return base;
  return { ...base, campos: hijos.map((h) => ({ id: h.id, nombre: h.etiqueta ?? h.id, familia: "enumeracion" as const, sinIcono: true, elegible: false })) };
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
