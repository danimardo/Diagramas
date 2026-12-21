// 017 · Prueba de claves-dbml.js: la clave de una ruta o de un nodo se calcula una vez.
// Se ejecuta con `node --test motores/js/entradas/claves-dbml.test.mjs`.
import assert from "node:assert/strict";
import { test } from "node:test";
import { Filepath, SyntaxNode } from "@dbml/parse";

const antes = Filepath.prototype.toKey;
const claveSinParche = (ruta) => antes.call(Filepath.from(ruta));
await import("./claves-dbml.js");

test("la clave y la identidad no cambian", () => {
  for (const ruta of ["/", "/a", "/a/b c/d.dbml", "C:/proyecto/ñ/modelo.dbml"]) {
    const f = Filepath.from(ruta);
    assert.equal(f.toKey(), claveSinParche(ruta));
    assert.equal(f.intern(), `filepath@${claveSinParche(ruta)}`);
  }
});

test("la clave se calcula una sola vez por ruta", () => {
  const f = Filepath.from("/proyecto/modelo.dbml");
  let llamadas = 0;
  const segmentos = [...f.segments];
  segmentos.map = (...a) => {
    llamadas++;
    return Array.prototype.map.apply(segmentos, a);
  };
  f.segments = segmentos;
  const k = f.toKey();
  for (let i = 0; i < 1000; i++) assert.equal(f.toKey(), k);
  assert.equal(llamadas, 1);
});

test("rutas distintas tienen claves distintas y equals sigue funcionando", () => {
  const a = Filepath.from("/x/a.dbml");
  const b = Filepath.from("/x/b.dbml");
  assert.notEqual(a.toKey(), b.toKey());
  assert.equal(a.equals(Filepath.from("/x/a.dbml")), true);
  assert.equal(a.equals(b), false);
});

test("la identidad de un nodo se compone una sola vez y no cambia", () => {
  const f = Filepath.from("/proyecto/modelo.dbml");
  const n = new SyntaxNode(7, "Program", f, []);
  let llamadas = 0;
  const original = f.intern.bind(f);
  f.intern = () => {
    llamadas++;
    return original();
  };
  const esperado = "node@filepath@/proyecto/modelo.dbml:7";
  assert.equal(n.intern(), esperado);
  for (let i = 0; i < 1000; i++) assert.equal(n.intern(), esperado);
  assert.equal(llamadas, 1);
  assert.notEqual(new SyntaxNode(8, "Program", f, []).intern(), esperado);
});
