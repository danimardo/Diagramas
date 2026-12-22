// Rasteriza un SVG con Microsoft Edge (lector independiente) a escala 2.
// Uso: node svg_captura.mjs <playwright-core> <svg> <png> <ancho> <alto>
import { createRequire } from "node:module";
const [, , core, svg, png, ancho, alto] = process.argv;
const { chromium } = createRequire(import.meta.url)(core);
const nav = await chromium.launch({ channel: "msedge" });
const pag = await nav.newPage({ viewport: { width: +ancho, height: +alto }, deviceScaleFactor: 2 });
await pag.goto("file:///" + svg.replaceAll("\\", "/"));
await pag.evaluate(() => document.fonts.ready);
await pag.screenshot({ path: png, omitBackground: true });
await nav.close();
