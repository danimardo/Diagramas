// T027 · ARCHITECTURE: la configuración efectiva de watchers, compilación y
// pruebas excluye copias anidadas y salidas generadas, sin perder fuentes,
// pruebas, bindings ni recursos. Se ejecuta con Vitest desde frontend/.
import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join, matchesGlob, resolve } from "node:path";
import viteConfig from "../../frontend/vite.config";
import vitestConfig from "../../frontend/vitest.config";
import eslintConfig from "../../frontend/eslint.config.js";
import { EXCLUSIONES } from "../../frontend/vigilancia.js";

const raiz = resolve(import.meta.dirname, "..", "..");
const frontend = join(raiz, "frontend");
const posix = (p: string) => p.replaceAll("\\", "/");

const RECHAZAR = [
  join(raiz, ".local/worktrees/otra/frontend/src/App.svelte"),
  join(raiz, ".local/worktrees/otra/frontend/src/shared/estado.test.ts"),
  join(frontend, "dist/assets/index.js"),
  join(raiz, ".task/diagramas-server.exe"),
  join(raiz, "test-results/informe.json"),
];
const ACEPTAR = [
  join(frontend, "src/App.svelte"),
  join(frontend, "src/shared/estado.test.ts"),
  join(frontend, "bindings/diagramas/services/index.ts"),
  join(frontend, "src/design-system/tokens/tokens.css"),
];

/** Faltas de una lista de exclusiones frente a los casos de la arquitectura. */
export function faltas(excluidos: readonly string[]): string[] {
  const excluido = (r: string) => excluidos.some((g) => matchesGlob(posix(r), g));
  return [
    ...RECHAZAR.filter((r) => !excluido(r)).map((r) => `no excluye ${posix(r)}`),
    ...ACEPTAR.filter((r) => excluido(r)).map((r) => `excluye ${posix(r)}`),
  ];
}

function ignoradosVite(): string[] {
  const c = viteConfig as { server?: { watch?: { ignored?: unknown } } };
  return (c.server?.watch?.ignored as string[] | undefined) ?? [];
}

function excluidosVitest(): string[] {
  const c = vitestConfig as { test?: { exclude?: string[] } };
  return c.test?.exclude ?? [];
}

function ignoradosEslint(): string[] {
  const lista = eslintConfig as Array<{ ignores?: string[]; files?: unknown }>;
  return lista.filter((b) => b.ignores && !b.files).flatMap((b) => b.ignores ?? []);
}

describe("exclusiones de watchers", () => {
  it.each([
    ["común", () => [...EXCLUSIONES]],
    ["Vite", ignoradosVite],
    ["Vitest", excluidosVitest],
    ["ESLint", ignoradosEslint],
  ])("%s rechaza copias y salidas y acepta fuentes, pruebas, bindings y recursos", (_n, obtener) => {
    expect(faltas(obtener())).toEqual([]);
  });

  it("TypeScript solo incluye fuentes del frontend activo", () => {
    const ts = JSON.parse(readFileSync(join(frontend, "tsconfig.json"), "utf8")) as { include: string[] };
    const incluido = (r: string) => ts.include.some((g) => matchesGlob(posix(r), posix(join(frontend, g))));
    expect(RECHAZAR.filter(incluido)).toEqual([]);
    expect(incluido(join(frontend, "src/App.svelte"))).toBe(true);
  });

  it("el watcher de Wails ignora .local y .task", () => {
    const yml = readFileSync(join(raiz, "build/config.yml"), "utf8");
    const bloque = /ignore:\s*\n\s*dir:\s*\n((?:\s*- .+\n)+)/.exec(yml)?.[1] ?? "";
    const dirs = [...bloque.matchAll(/- (.+)/g)].map((m) => m[1]!.trim());
    expect(dirs).toEqual(expect.arrayContaining([".local", ".task", "frontend", "node_modules"]));
  });

  it("detecta que se ha retirado una exclusión", () => {
    const sinLocal = EXCLUSIONES.filter((g) => g !== "**/.local/**");
    expect(faltas(sinLocal).some((f) => f.includes(".local/worktrees"))).toBe(true);
    const sinDist = EXCLUSIONES.filter((g) => g !== "**/dist/**");
    expect(faltas(sinDist).some((f) => f.includes("dist/assets"))).toBe(true);
  });
});
