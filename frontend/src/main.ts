import { mount } from "svelte";
import App from "./App.svelte";
import AppLienzo from "./AppLienzo.svelte";
import { crearPuertosWails } from "./adapters/wails";
import { crearPuertosEditorWails } from "./adapters/wails-editor";
import { crearPuertosEscenaWails } from "./adapters/wails-escena";
import { crearPuertosMenuWails } from "./adapters/wails-menu";
import { crearPuertosEspacioWails } from "./adapters/wails-espacio";
import { crearPuertosDistribucionWails } from "./adapters/wails-distribucion";
import { crearPuertosLienzoWails } from "./adapters/wails-lienzo";
import { crearPuertosMermaidWails } from "./adapters/wails-mermaid";
import { crearPuertosModeloWails } from "./adapters/wails-modelo";
import { crearPuertosRendimientoWails } from "./adapters/wails-rendimiento";
import { crearPuertosEdicionWails } from "./adapters/wails-edicion";
import { crearPuertosConversionWails } from "./adapters/wails-conversion";
import { crearPuertosConexionesWails } from "./adapters/wails-conexiones";
import { crearPuertosMigracionesWails } from "./adapters/wails-migraciones";
import { crearPuertosIngenieriaWails } from "./adapters/wails-ingenieria";
import { crearPuertosIntercambioWails } from "./adapters/wails-intercambio";
import { crearPuertosVentanaLienzoWails } from "./adapters/wails-ventana-lienzo";
import "./app.css";

const destino = document.getElementById("app");
if (!destino) {
  throw new Error("Falta el contenedor #app");
}
const puertos = crearPuertosWails();
const puertosEscena = crearPuertosEscenaWails();
const puertosLienzo = crearPuertosLienzoWails();
const puertosModelo = crearPuertosModeloWails();
const puertosRendimiento = crearPuertosRendimientoWails();
const puertosVentanaLienzo = crearPuertosVentanaLienzoWails();

// 005 T012: la segunda ventana carga la misma aplicación con otra raíz.
if (new URLSearchParams(location.search).get("ventana") === "lienzo") {
  mount(AppLienzo, { target: destino, props: { puertos, puertosEscena, puertosLienzo, puertosModelo, puertosRendimiento, puertosVentanaLienzo, puertosIngenieria: crearPuertosIngenieriaWails() } });
} else {
  mount(App, {
    target: destino,
    props: {
      puertos,
      puertosEscena,
      puertosLienzo,
      puertosModelo,
      puertosRendimiento,
      puertosVentanaLienzo,
      puertosEspacio: crearPuertosEspacioWails(),
      puertosMenu: crearPuertosMenuWails(),
      puertosEditor: crearPuertosEditorWails(),
      puertosDistribucion: crearPuertosDistribucionWails(),
      puertosEdicion: crearPuertosEdicionWails(),
      puertosConversion: crearPuertosConversionWails(),
      puertosMermaid: crearPuertosMermaidWails(),
      puertosIntercambio: crearPuertosIntercambioWails(),
      puertosConexiones: crearPuertosConexionesWails(),
      puertosIngenieria: crearPuertosIngenieriaWails(),
      puertosMigraciones: crearPuertosMigracionesWails(),
    },
  });
}
