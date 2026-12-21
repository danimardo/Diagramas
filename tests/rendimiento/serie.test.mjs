import assert from "node:assert/strict";
import { test } from "node:test";
import { percentil, serie } from "./serie.mjs";

const base = { escenarioId: "dbml", equipo: {}, versionProducto: "0" };
const veinte = (f) => Array.from({ length: 20 }, (_, i) => f(i));

test("percentil por rango más cercano, sin redondear", () => {
  assert.equal(percentil(veinte((i) => 20 - i), 95), 19);
  assert.equal(percentil(veinte((i) => 20 - i), 5), 1);
  assert.equal(percentil([1.23456789], 95), 1.23456789);
  assert.equal(percentil([], 95), null);
});

test("el objetivo se cumple justo en el límite; una ejecución mala de 20 no lo incumple y dos sí", () => {
  const con = (malas) => serie({ ...base, indicador: "arranque", valores: veinte((i) => (i < malas ? 3000.1 : 3000)) }).cumple;
  assert.deepEqual([con(0), con(1), con(2)], [true, true, false]);
});

test("los FPS se evalúan con el percentil 5: una ejecución por debajo ya incumple", () => {
  const con = (malas) => serie({ ...base, indicador: "navegacion", valores: veinte((i) => (i < malas ? 44.9 : 45)) }).cumple;
  assert.deepEqual([con(0), con(1)], [true, false]);
});

test("una serie incompleta o con fallos no se da por buena", () => {
  assert.equal(serie({ ...base, indicador: "editor", valores: [10] }).cumple, null);
  assert.equal(serie({ ...base, indicador: "editor", valores: veinte(() => 10), fallos: ["x"] }).cumple, null);
  assert.throws(() => serie({ ...base, indicador: "otro", valores: [] }));
});
