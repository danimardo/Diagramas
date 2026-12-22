// T037 · RF-094: F6 y Mayús+F6 entre regiones visibles, último foco por región,
// restauración al volver a la ventana y al cerrar un diálogo.
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { crearGestorFoco, type GestorFoco } from "./index";

let gestor: GestorFoco;
let liberar: Array<() => void> = [];

function region(id: string, botones: string[]): HTMLElement {
  const el = document.createElement("section");
  el.id = id;
  for (const b of botones) {
    const boton = document.createElement("button");
    boton.textContent = b;
    boton.id = b;
    el.append(boton);
  }
  document.body.append(el);
  return el;
}

const f6 = (shift = false) =>
  document.dispatchEvent(new KeyboardEvent("keydown", { key: "F6", shiftKey: shift, bubbles: true, cancelable: true }));
const activo = () => document.activeElement?.id;

beforeEach(() => {
  document.body.innerHTML = "";
  gestor = crearGestorFoco(document);
  liberar = [
    gestor.registrarRegion("actividades", region("actividades", ["a1", "a2"]), 1),
    gestor.registrarRegion("documento", region("documento", ["d1"]), 3),
    gestor.registrarRegion("lateral", region("lateral", ["l1", "l2"]), 2),
    gestor.registrarRegion("estado", region("estado", []), 4),
  ];
  gestor.conectar();
});

afterEach(() => {
  liberar.forEach((f) => f());
  gestor.desconectar();
});

describe("F6 entre regiones", () => {
  it("recorre las regiones por su orden y vuelve al principio", () => {
    document.getElementById("a1")!.focus();
    f6();
    expect(activo()).toBe("l1");
    f6();
    expect(activo()).toBe("d1");
    f6();
    expect(activo()).toBe("estado"); // región sin controles: recibe el foco ella misma
    f6();
    expect(activo()).toBe("a1");
  });

  it("Mayús+F6 recorre al revés", () => {
    document.getElementById("a1")!.focus();
    f6(true);
    expect(activo()).toBe("estado");
  });

  it("salta las regiones ocultas", () => {
    document.getElementById("lateral")!.hidden = true;
    document.getElementById("a1")!.focus();
    f6();
    expect(activo()).toBe("d1");
  });

  it("al volver a una región va a su último control activo", () => {
    document.getElementById("l2")!.focus();
    f6();
    f6(true);
    expect(activo()).toBe("l2");
  });
});

describe("restauración", () => {
  it("al volver a la ventana restaura el último foco", () => {
    document.getElementById("l2")!.focus();
    document.getElementById("l2")!.blur();
    window.dispatchEvent(new FocusEvent("focus"));
    expect(activo()).toBe("l2");
  });

  it("al cerrar un diálogo devuelve el foco a quien lo abrió", () => {
    document.getElementById("d1")!.focus();
    const devolver = gestor.recordarOrigen();
    document.getElementById("a2")!.focus();
    devolver();
    expect(activo()).toBe("d1");
  });

  it("si el control ya no existe, va a la región que lo contenía", () => {
    document.getElementById("l2")!.focus();
    document.getElementById("l2")!.remove();
    window.dispatchEvent(new FocusEvent("focus"));
    expect(activo()).toBe("l1");
  });
});
