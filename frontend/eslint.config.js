// ESLint del frontend (TESTING.md, T025). Además de las reglas recomendadas,
// impone la frontera de ARCHITECTURE: solo src/adapters/ importa los bindings
// de Wails y el runtime.
import svelteConfig from "./svelte.config.js";
import { defineConfig } from "eslint/config";
import globals from "globals";
import js from "@eslint/js";
import ts from "typescript-eslint";
import svelte from "eslint-plugin-svelte";
import { EXCLUSIONES } from "./vigilancia.js";

export default defineConfig(
  { ignores: ["bindings/", ...EXCLUSIONES] },
  js.configs.recommended,
  ts.configs.recommended,
  svelte.configs.recommended,
  {
    languageOptions: {
      parserOptions: { extraFileExtensions: [".svelte"] },
      globals: { ...globals.browser },
    },
  },
  {
    files: ["**/*.svelte", "**/*.svelte.ts"],
    languageOptions: {
      parserOptions: { projectService: true, parser: ts.parser, svelteConfig },
    },
  },
  {
    files: ["src/**/*.{ts,svelte}"],
    ignores: ["src/adapters/**"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            { group: ["**/bindings/**", "**/bindings"], message: "Solo src/adapters/ importa los bindings (ARCHITECTURE)." },
            { group: ["@wailsio/runtime", "@wailsio/runtime/**"], message: "Solo src/adapters/ usa el runtime de Wails." },
          ],
        },
      ],
    },
  },
  {
    files: ["**/*.test.ts", "*.config.ts", "*.config.js", "vitest.setup.ts"],
    languageOptions: { globals: { ...globals.node } },
  },
  {
    rules: {
      "@typescript-eslint/no-unused-vars": ["error", { argsIgnorePattern: "^_", varsIgnorePattern: "^_" }],
    },
  },
);
