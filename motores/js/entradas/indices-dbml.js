// Índices para el modelo de @dbml/core 13.1.1 (017 T010, CA-072). `Schema`
// busca tablas y referencias repetidas recorriendo la lista entera en cada
// alta: con 5.000 tablas y 15.000 relaciones pasaba de 45 s. Aquí se sustituyen
// esas búsquedas por mapas con el mismo resultado; ante un duplicado se llama al
// método original para que el error sea el de la biblioteca. No se modifica el
// paquete. Si cambia la versión, revisar lib/model_structure/{schema,endpoint,ref}.mjs.
import Schema from "../node_modules/@dbml/core/lib/model_structure/schema.mjs";

const originales = { checkTable: Schema.prototype.checkTable, checkRef: Schema.prototype.checkRef };
const indices = new WeakMap();

function indiceDe(esquema) {
  let i = indices.get(esquema);
  if (!i) {
    i = { tablas: new Map(), nTablas: 0, refs: new Set(), nRefs: 0 };
    indices.set(esquema, i);
  }
  // Se pone al día con lo añadido desde la última consulta.
  for (; i.nTablas < esquema.tables.length; i.nTablas++) {
    const t = esquema.tables[i.nTablas];
    if (!i.tablas.has(t.name)) i.tablas.set(t.name, t); // `find` devuelve la primera
  }
  for (; i.nRefs < esquema.refs.length; i.nRefs++) i.refs.add(claveRef(esquema.refs[i.nRefs]));
  return i;
}

// Igual que Endpoint.equals y Ref.equals: el mismo conjunto de campos en cada
// extremo, sin importar el orden de los campos ni el de los extremos.
const claveExtremo = (e) => e.fields.map((f) => f.id).sort().join(",");
const claveRef = (r) => r.endpoints.map(claveExtremo).sort().join("|");

Schema.prototype.findTable = function (nombre) {
  return indiceDe(this).tablas.get(nombre);
};
Schema.prototype.checkTable = function (tabla) {
  if (indiceDe(this).tablas.has(tabla.name)) originales.checkTable.call(this, tabla);
};
Schema.prototype.checkRef = function (ref) {
  if (indiceDe(this).refs.has(claveRef(ref))) originales.checkRef.call(this, ref);
};
