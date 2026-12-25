// 015 · La preparación muestra textos legibles en lugar de códigos internos,
// en los cuatro idiomas; un código sin traducción se muestra tal cual.
import { fireEvent, render, screen, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import type { Migracion } from "../../shared/contratos-migraciones";
import { CATALOGOS, crearTraductor } from "../../shared/i18n/index.svelte";
import { legible, nombreOperacion, textoBloqueo } from "./codigos";
import { crearDobles } from "./dobles";
import Preparacion from "./Preparacion.svelte";

afterEach(() => document.body.replaceChildren());

async function montar(cambios: Partial<Migracion>) {
  const dobles = crearDobles();
  const preparar = dobles.puertos.migraciones.preparar;
  dobles.puertos.migraciones.preparar = async (...a) => ({ ...(await preparar(...a)), ...cambios });
  const { container } = render(Proveedor, { props: { componente: Preparacion, props: { puertos: dobles.puertos, proyectoId: "p1", comparacionId: "cmp-1" } } });
  await screen.findByRole("list", { name: "Secciones" });
  return container;
}

const op = (id: string, tipo: string, objeto: string, p = {}) => ({
  id, tipo, objeto, riesgo: "bajo", reversibilidad: "reversible", destructiva: false, estado: "incluida" as const, dependencias: [], autorizada: false, ...p,
});

describe("Preparación sin códigos internos", () => {
  it("traduce operaciones, bloqueos, motivos, avisos, errores de simulación y árboles", async () => {
    const t = await montar({
      operaciones: [
        op("crear-tabla:tabla:p.a", "crear-tabla", "p.a", { bloqueo: "sin-verificar:geometry" }),
        op("crear-indice:i", "crear-indice", "p.i", { estado: "revision-manual" }),
      ],
      recomendacion: { estrategia: "ninguna", motivo: "capacidad-no-verificada" },
      avisos: [{ codigo: "capacidad-incierta", operaciones: [] }],
      secciones: [
        { id: "operaciones", estado: "pendiente", motivo: "revision-manual" },
        { id: "simulacion", estado: "bloqueada", motivo: "errores" },
        { id: "generacion", estado: "bloqueada", motivo: "MIG-SIMULACION-REQUERIDA" },
      ],
      generarHabilitado: false,
      motivoGenerar: "MIG-SIMULACION-REQUERIDA",
      arboles: { "crear-tabla:tabla:p.a": { raiz: "crear-tabla:tabla:p.a", ramas: [{ operacion: "crear-indice:i", requisito: "crear-tabla:tabla:p.a", ramas: [] }] } },
      simulacion: {
        vigente: true, completadaEn: "2026-12-21T12:00:00Z", correctas: [], advertencias: [],
        errores: [{ operacion: "crear-tabla:tabla:p.a", codigo: "SIM-TABLA-EXISTE", parametros: { tabla: "a" } }],
        bloqueadas: [{ operacion: "crear-indice:i", causa: "crear-tabla:tabla:p.a" }],
      },
    });
    const texto = t.textContent ?? "";
    for (const codigo of ["crear-tabla", "crear-indice", "capacidad-", "sin-verificar", "MIG-", "SIM-", "(revision-manual)", "(errores)"]) {
      expect(texto, codigo).not.toContain(codigo);
    }
    expect(texto).toContain("Estrategia recomendada: Sin transacciones (no está verificado que el motor admita estas operaciones dentro de una transacción)");
    expect(texto).toContain("Bloqueada: la conversión del tipo «geometry» no está verificada");
    expect(texto).toContain("Crear tabla p.a: ya existe la tabla «a»");
    expect(texto).toContain("Crear índice p.i: Bloqueada: antes falla «Crear tabla p.a»");
    expect(texto).toContain("Crear índice p.i — falta: Crear tabla p.a");
    expect(within(screen.getByRole("list", { name: "Secciones" })).getByText(/hace falta una simulación vigente/)).toBeInTheDocument();
  });

  it("los archivos generados se presentan por su clase", async () => {
    const dobles = crearDobles();
    dobles.bloquearTodo();
    render(Proveedor, { props: { componente: Preparacion, props: { puertos: dobles.puertos, proyectoId: "p1", comparacionId: "cmp-1" } } });
    await fireEvent.click(await screen.findByRole("button", { name: "Vista previa" }));
    const lista = await screen.findByRole("list", { name: "Archivos generados" });
    expect(lista.textContent).not.toMatch(/· (informe|revision-manual)\b/);
  });

  it("tiene texto en los cuatro idiomas y usa el código como respaldo", () => {
    for (const idioma of ["es", "en", "pt", "fr"] as const) {
      const t = crearTraductor(idioma).t;
      expect(legible(t, "motivo", "capacidad-no-verificada")).not.toBe("capacidad-no-verificada");
      expect(legible(t, "motivo", "algo-nuevo")).toBe("algo-nuevo");
      expect(textoBloqueo(t, "causa-nueva:x")).toBe("causa-nueva:x");
      expect(nombreOperacion(t, [], "op-x")).toBe("op-x");
      const claves = Object.keys(CATALOGOS[idioma]).filter((c) => c.startsWith("mig.cod."));
      expect(claves.length).toBeGreaterThan(50);
      expect(claves).toEqual(Object.keys(CATALOGOS.es).filter((c) => c.startsWith("mig.cod.")));
    }
  });
});
