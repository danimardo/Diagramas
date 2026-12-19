// Piloto HALL-003 · Mermaid 13: modelo serializable de prepare() y SVG de
// render(), sin DOM. Mide también el texto accesible del SVG. T019: modo
// determinista con tablas de métricas (fontTables) y dos dibujos idénticos.
import { createMermaid } from "mermaid";
import verdana from "mermaid/fonts/verdana.json";

const mermaid = createMermaid();
mermaid.initialize({ deterministic: true, fontFamily: "verdana, sans-serif", fontTables: [verdana] });

globalThis.piloto = async (fuente) => {
  const p = await mermaid.prepare(fuente);
  let svg = null;
  let errorSvg = null;
  let determinista = null;
  try {
    svg = (await mermaid.render("piloto", fuente)).svg;
    determinista = svg === (await mermaid.render("piloto", fuente)).svg;
  } catch (e) {
    errorSvg = String(e?.message ?? e).slice(0, 200);
  }
  const textos = svg ? [...svg.matchAll(/<(?:text|tspan|span|p)[^>]*>([^<]+)</g)].map((m) => m[1].trim()).filter(Boolean) : [];
  const accesible = svg ? { title: /<title[\s>]/.test(svg), desc: /<desc[\s>]/.test(svg), role: /role="/.test(svg), aria: /aria-(label|roledescription|describedby)/.test(svg) } : null;
  return JSON.stringify({
    tipo: p.diagramType,
    modelo: p.parse.model,
    diagnosticos: p.parse.diagnostics.length,
    bytesSvg: svg?.length ?? 0,
    etiquetas: textos,
    accesible,
    errorSvg,
    determinista,
  });
};
