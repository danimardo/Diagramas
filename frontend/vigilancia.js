// Exclusiones comunes de watchers, compilación y pruebas (ARCHITECTURE, T027).
// Las usan vite.config.ts, vitest.config.ts y eslint.config.js; la prueba
// tests/watchers/ comprueba la configuración efectiva de cada herramienta.
export const EXCLUSIONES = [
  "**/.local/**",
  "**/.git/**",
  "**/node_modules/**",
  "**/dist/**",
  "**/.task/**",
  "**/test-results/**",
  "**/playwright-report/**",
  "**/coverage/**",
  "**/reports/**",
  "**/.stryker-tmp/**",
  "**/build/bin/**",
];
