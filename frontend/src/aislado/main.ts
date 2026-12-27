// Entrada de pruebas aisladas (TESTING.md). Monta un escenario enumerado con
// puertos falsos; nunca forma parte del build de producción ni usa bindings.
// Parámetros de la URL: escenario (obligatorio), tema (light|dark), idioma.
import { mount, type Component } from "svelte";
import "../app.css";
import { IDIOMAS, type Idioma } from "../shared/contratos";
import EscenarioAyuda from "./EscenarioAyuda.svelte";
import EscenarioConexiones from "./EscenarioConexiones.svelte";
import EscenarioEscena from "./EscenarioEscena.svelte";
import EscenarioIngenieria from "./EscenarioIngenieria.svelte";
import EscenarioMigraciones from "./EscenarioMigraciones.svelte";
import Proveedor from "./Proveedor.svelte";

// eslint-disable-next-line @typescript-eslint/no-explicit-any -- registro heterogéneo de escenarios
const ESCENARIOS: Record<string, Component<any>> = {
  ayuda: EscenarioAyuda,
  escena: EscenarioEscena,
  ingenieria: EscenarioIngenieria,
  conexiones: EscenarioConexiones,
  migraciones: EscenarioMigraciones,
};

const parametros = new URLSearchParams(location.search);
const nombre = parametros.get("escenario") ?? "";
const componente = ESCENARIOS[nombre];
if (!componente) throw new Error(`Escenario aislado desconocido: «${nombre}». Disponibles: ${Object.keys(ESCENARIOS).join(", ")}`);

const idioma = (IDIOMAS as readonly string[]).includes(parametros.get("idioma") ?? "") ? (parametros.get("idioma") as Idioma) : "es";
document.documentElement.lang = idioma;
document.documentElement.dataset.theme = parametros.get("tema") === "dark" ? "dark" : "light";

const destino = document.getElementById("app");
if (!destino) throw new Error("Falta el contenedor #app");
mount(Proveedor, { target: destino, props: { idioma, componente } });
