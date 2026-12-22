// Construye los paquetes JS de producción del anfitrión de 003 (decidido por
// delegación en specs/006-dbml/research.md, R-006). Empaqueta cada entrada de
// entradas/ en un IIFE minificado y autónomo con el rolldown de frontend/ (sin
// dependencias de construcción nuevas) y lo escribe en
// internal/engines/js/paquetes/generados/, que Go incrusta con go:embed.
// Los generados no se versionan; los produce `wails3 task motores:js`.
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const aqui = dirname(fileURLToPath(import.meta.url));
const raiz = join(aqui, "..", "..");
const frontend = createRequire(join(raiz, "frontend", "package.json"));
const { build } = await import(pathToFileURL(frontend.resolve("rolldown")).href);
const destino = join(raiz, "internal", "engines", "js", "paquetes", "generados");
mkdirSync(destino, { recursive: true });

for (const nombre of ["dbml", "bpmn", "mermaid", "distribucion", "sql"]) {
  const ruta = join(destino, `${nombre}.js`);
  await build({
    input: join(aqui, "entradas", `${nombre}.js`),
    platform: "browser",
    logLevel: "silent",
    transform: { define: { "process.env.NODE_ENV": "'production'" } },
    output: { file: ruta, format: "iife", codeSplitting: false, minify: true },
  });
  // Un NUL literal (el minificador los deja en plantillas) se escribe como
  // \u0000, válido en literales, como en el piloto de 003.
  writeFileSync(ruta, readFileSync(ruta, "utf8").replaceAll("\u0000", "\\u0000"));
  console.log(`paquete ${nombre} listo`);
}
