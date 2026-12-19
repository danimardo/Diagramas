// Piloto HALL-003 · DBML con @dbml/core: modelo JSON normalizado de la fuente.
import { ModelExporter, Parser } from "@dbml/core";

globalThis.piloto = async (fuente) => {
  const db = new Parser().parse(fuente, "dbmlv2");
  const modelo = JSON.parse(ModelExporter.export(db, "json", { isNormalized: false }));
  const tablas = [];
  for (const s of modelo.schemas ?? []) for (const t of s.tables ?? []) tablas.push({ id: `tabla:${s.name}.${t.name}`, columnas: (t.fields ?? []).map((f) => f.name) });
  const refs = [];
  for (const s of modelo.schemas ?? []) for (const r of s.refs ?? []) refs.push(r.endpoints.map((e) => `${e.schemaName ?? "public"}.${e.tableName}.${(e.fieldNames ?? []).join(",")}:${e.relation}`).join(" "));
  return JSON.stringify({ tablas, refs, etiquetas: tablas.flatMap((t) => [t.id, ...t.columnas]) });
};
