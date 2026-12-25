// 013 T035 (UI-DEC-027, CA-CONEX-07) · Suspender y reanudar las comprobaciones.
import { fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import type { Autorizacion } from "../../shared/contratos-conexiones";
import { CATALOGOS } from "../../shared/i18n/index.svelte";
import Suspension from "./Suspension.svelte";
import { crearDoblesConexiones } from "./dobles";

afterEach(() => document.body.replaceChildren());
const es = CATALOGOS.es;
const vigente: Autorizacion = { proyectoId: "p1", conexionId: "b", horarios: [], zona: "", aceptadaEn: "2026-12-21T09:00:00Z", vigente: true, proximas: [] };

function montar(autorizacion: Autorizacion) {
  const d = crearDoblesConexiones();
  d.autorizaciones["b"] = autorizacion;
  const cambios: Autorizacion[] = [];
  render(Proveedor, { props: { componente: Suspension, props: { puertos: d.puertos, autorizacion, onCambio: (a: Autorizacion) => cambios.push(a) } } as never });
  return { d, cambios };
}

describe("suspensión temporal", () => {
  it("suspende durante el plazo elegido", async () => {
    const { cambios } = montar(vigente);
    await fireEvent.change(screen.getByLabelText(es["cx.aut.durante"], { exact: false }), { target: { value: "24" } });
    const antes = Date.now();
    await fireEvent.click(screen.getByRole("button", { name: es["cx.aut.suspender"] }));
    await waitFor(() => expect(cambios).toHaveLength(1));
    const hasta = Date.parse(cambios[0]!.suspendidaHasta!);
    expect(hasta).toBeGreaterThanOrEqual(antes + 24 * 3_600_000);
    expect(hasta).toBeLessThan(antes + 24 * 3_600_000 + 60_000);
    expect(cambios[0]).toMatchObject({ vigente: false, motivo: "suspendida" });
  });

  it("suspendida, dice hasta cuándo y reanuda sin volver a autorizar", async () => {
    const hasta = new Date(Date.now() + 3_600_000).toISOString();
    const { d, cambios } = montar({ ...vigente, vigente: false, motivo: "suspendida", suspendidaHasta: hasta });
    expect(screen.getByRole("status").textContent).toContain(new Date(hasta).toLocaleString());
    await fireEvent.click(screen.getByRole("button", { name: es["cx.aut.reanudar"] }));
    await waitFor(() => expect(cambios).toHaveLength(1));
    expect(cambios[0]?.vigente).toBe(true);
    expect(d.autorizaciones["b"]?.aceptadaEn).toBe(vigente.aceptadaEn);
  });
});
