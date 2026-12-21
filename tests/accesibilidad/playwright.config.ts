// 017 T016 · Comprobación automática de accesibilidad (axe-core) contra la
// misma server build que las e2e. Se ejecuta con `wails3 task test:accesibilidad`.
import base from "../e2e/playwright.config";

export default { ...base, testDir: __dirname };
