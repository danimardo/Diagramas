// Claves memoizadas para @dbml/parse 13.1.1 (017, RNF-071). El compilador
// consulta su caché con `intern()` de rutas y nodos en cada consulta interna y la
// clave se recomponía cada vez (`split`, `encodeURIComponent` y `join` de los
// segmentos, o la plantilla del nodo): con 1.000 tablas y 3.000 relaciones eran casi 3 s de los 6 s de
// análisis. Una ruta es inmutable (`root` y `segments` solo se fijan al
// construirla), así que la clave se guarda en la propia instancia. No se
// modifica el paquete. Si cambia la versión, revisar `Filepath` en
// node_modules/@dbml/parse/dist/dbml-parse.mjs.
import { Filepath, SyntaxNode } from "@dbml/parse";

const CLAVE = Symbol("clave");
const INTERNO = Symbol("interno");
const { toKey, intern } = Filepath.prototype;

Filepath.prototype.toKey = function () {
  return (this[CLAVE] ??= toKey.call(this));
};
Filepath.prototype.intern = function () {
  return (this[INTERNO] ??= intern.call(this));
};

// Un nodo es inmutable en su identificador y su ruta.
const internoNodo = SyntaxNode.prototype.intern;
SyntaxNode.prototype.intern = function () {
  return (this[INTERNO] ??= internoNodo.call(this));
};
