// Banco HALL-005 · Compila las dos páginas con el vite de frontend/ (sin
// dependencias nuevas). Las bibliotecas se resuelven en frontend/node_modules.
import { existsSync, symlinkSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const aqui = dirname(fileURLToPath(import.meta.url));
const modulos = join(aqui, "..", "..", "..", "frontend", "node_modules");
// Las dos páginas importan svelte, @xyflow/svelte y konva: una unión (junction)
// local, fuera de Git, evita instalar una segunda copia.
if (!existsSync(join(aqui, "node_modules"))) symlinkSync(modulos, join(aqui, "node_modules"), "junction");
const req = createRequire(join(aqui, "..", "..", "..", "frontend", "package.json"));
const { build } = await import(pathToFileURL(req.resolve("vite")).href);
const { svelte } = await import(pathToFileURL(req.resolve("@sveltejs/vite-plugin-svelte")).href);

for (const pagina of ["xyflow", "konva"]) {
  await build({
    configFile: false,
    root: join(aqui, pagina),
    base: "./",
    logLevel: "warn",
    plugins: pagina === "xyflow" ? [svelte()] : [],
    build: { outDir: join(aqui, "dist", pagina), emptyOutDir: true, target: "es2022", minify: true },
  });
}
console.log("banco compilado en", join(aqui, "dist"));
