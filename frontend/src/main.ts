import { mount } from "svelte";
import App from "./App.svelte";
import { crearPuertosWails } from "./adapters/wails";
import { crearPuertosEditorWails } from "./adapters/wails-editor";
import { crearPuertosEscenaWails } from "./adapters/wails-escena";
import { crearPuertosMenuWails } from "./adapters/wails-menu";
import { crearPuertosEspacioWails } from "./adapters/wails-espacio";
import { crearPuertosDistribucionWails } from "./adapters/wails-distribucion";
import { crearPuertosLienzoWails } from "./adapters/wails-lienzo";
import { crearPuertosMermaidWails } from "./adapters/wails-mermaid";
import { crearPuertosModeloWails } from "./adapters/wails-modelo";
import { crearPuertosConexionesWails } from "./adapters/wails-conexiones";
import { crearPuertosIngenieriaWails } from "./adapters/wails-ingenieria";
import { crearPuertosIntercambioWails } from "./adapters/wails-intercambio";
import "./app.css";

const destino = document.getElementById("app");
if (!destino) {
  throw new Error("Falta el contenedor #app");
}
mount(App, { target: destino, props: { puertos: crearPuertosWails(), puertosEspacio: crearPuertosEspacioWails(), puertosEscena: crearPuertosEscenaWails(), puertosMenu: crearPuertosMenuWails(), puertosEditor: crearPuertosEditorWails(), puertosDistribucion: crearPuertosDistribucionWails(), puertosLienzo: crearPuertosLienzoWails(), puertosModelo: crearPuertosModeloWails(), puertosMermaid: crearPuertosMermaidWails(), puertosIntercambio: crearPuertosIntercambioWails(), puertosConexiones: crearPuertosConexionesWails(), puertosIngenieria: crearPuertosIngenieriaWails() } });
