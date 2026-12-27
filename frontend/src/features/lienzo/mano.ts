// 005 · Cuándo Espacio mantenido hace de «mano» (RF-136). Nunca al escribir ni
// en un diálogo; un control enfocado conserva su Espacio salvo que se pulsara
// con el ratón y el puntero esté ya sobre el lienzo.
const ESCRITURA = 'input, textarea, select, [contenteditable]:not([contenteditable="false"]), dialog, [role="dialog"], [role="alertdialog"]';
const CONTROL = 'button, a[href], summary, [role="button"], [role="menuitem"], [role="tab"], [role="option"], [role="checkbox"], [role="radio"], [role="switch"], [role="treeitem"]';

export interface ContextoEspacio {
  /** Zona de dibujo del lienzo. */
  lienzo: Element;
  punteroEncima: boolean;
  /** El último foco lo dio el puntero, no el teclado. */
  focoPorPuntero: boolean;
}

export function espacioEsMano(objetivo: EventTarget | null, c: ContextoEspacio): boolean {
  if (!(objetivo instanceof Element)) return false;
  if (objetivo.closest(ESCRITURA)) return false;
  if (objetivo.closest(CONTROL)) return c.punteroEncima && c.focoPorPuntero;
  return c.punteroEncima || c.lienzo.contains(objetivo) || objetivo === objetivo.ownerDocument.body;
}
