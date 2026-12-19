import Konva from "konva";
import { tablas, relaciones, ANCHO, ALTO, CAMPOS } from "../datos.js";

const parametros = new URLSearchParams(location.search);
// escuchar=0: sin grafo de impacto (hit graph) ni eventos, el caso del lienzo de solo lectura.
const escuchar = parametros.get("escuchar") !== "0";
// recorte=1: solo se dibujan los elementos cuya caja toca la ventana (el recorte
// que konva no hace por sí mismo).
const recorte = parametros.get("recorte") === "1";
// detalle=1: niveles de detalle por zoom (RF-054). Por debajo de UMBRAL, tabla
// esquemática (rectángulo con nombre, sin campos) y relaciones rectas.
const detalle = parametros.get("detalle") === "1";
const UMBRAL = 0.4;
const cajas = [];
const bez = [], rec = [], camposTxt = [];
const contenedor = document.getElementById("c");
const stage = new Konva.Stage({ container: contenedor, width: contenedor.clientWidth, height: contenedor.clientHeight });
const capaRel = new Konva.Layer({ listening: false });
const capaTab = new Konva.Layer({ listening: escuchar });
stage.add(capaRel, capaTab);

const ts = tablas();
for (const r of relaciones()) {
  const a = ts[r.de], b = ts[r.a];
  const x1 = a.x + ANCHO, y1 = a.y + ALTO / 2, x2 = b.x, y2 = b.y + ALTO / 2;
  const dx = Math.max(40, Math.abs(x2 - x1) / 2);
  // Bezier cúbica como la relación por omisión de @xyflow.
  cajas.push({ x0: Math.min(x1, x2) - dx, x1: Math.max(x1, x2) + dx, y0: Math.min(y1, y2), y1: Math.max(y1, y2) });
  capaRel.add(new Konva.Line({ points: [x1, y1, x1 + dx, y1, x2 - dx, y2, x2, y2], bezier: true, stroke: "#6a6e76", strokeWidth: 1, listening: false, perfectDrawEnabled: false }));
  if (detalle) capaRel.add(new Konva.Line({ points: [x1, y1, x2, y2], stroke: "#6a6e76", strokeWidth: 1, listening: false, visible: false, perfectDrawEnabled: false }));
}
for (const t of ts) {
  const g = new Konva.Group({ x: t.x, y: t.y });
  g.add(new Konva.Rect({ width: ANCHO, height: ALTO, fill: "#fff", stroke: "#6a6e76", cornerRadius: 6, perfectDrawEnabled: false }));
  g.add(new Konva.Rect({ width: ANCHO, height: 22, fill: "#e5e2dc", cornerRadius: [6, 6, 0, 0], perfectDrawEnabled: false }));
  g.add(new Konva.Text({ x: 8, y: 5, text: t.titulo, fontSize: 12, fontStyle: "bold", fill: "#000", listening: false }));
  CAMPOS.forEach((c, i) => { const tx = new Konva.Text({ x: 8, y: 28 + i * 22, text: c, fontSize: 12, fill: "#000", listening: false }); camposTxt.push(tx); g.add(tx); });
  cajas.push({ x0: t.x, x1: t.x + ANCHO, y0: t.y, y1: t.y + ALTO });
  capaTab.add(g);
}
stage.draw();

let nivelEsq = false;
window.banco = {
  biblioteca: "konva",
  modo: (detalle ? "detalle+" : "") + (escuchar ? "capa-con-eventos" : "capa-sin-eventos") + (recorte ? "+recorte" : ""),
  fijar(v) {
    const esq = detalle && v.zoom < UMBRAL;
    const [vx0, vy0, vx1, vy1] = [-v.x / v.zoom, -v.y / v.zoom, (stage.width() - v.x) / v.zoom, (stage.height() - v.y) / v.zoom];
    const dentro = (c) => !recorte || (c.x1 >= vx0 && c.x0 <= vx1 && c.y1 >= vy0 && c.y0 <= vy1);
    if (recorte || detalle) {
      const rels = capaRel.getChildren();
      const paso = detalle ? 2 : 1;
      for (let k = 0; k < rels.length; k += paso) {
        const c = cajas[k / paso], d = dentro(c);
        if (detalle) { rels[k].visible(d && !esq); rels[k + 1].visible(d && esq); } else rels[k].visible(d);
      }
      let i = 3000;
      for (const hijo of capaTab.getChildren()) hijo.visible(dentro(cajas[i++]));
    }
    if (detalle && esq !== nivelEsq) { nivelEsq = esq; for (const tx of camposTxt) tx.visible(!esq); }
    stage.position({ x: v.x, y: v.y });
    stage.scale({ x: v.zoom, y: v.zoom });
    stage.batchDraw();
  },
  formas: () => stage.find("Shape").length,
};
window.bancoListo = true;
