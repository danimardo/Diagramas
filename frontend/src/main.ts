import { mount } from "svelte";
import App from "./App.svelte";
import { crearPuertosWails } from "./adapters/wails";
import { crearPuertosEditorWails } from "./adapters/wails-editor";
import { crearPuertosEscenaWails } from "./adapters/wails-escena";
import { crearPuertosMenuWails } from "./adapters/wails-menu";
import { crearPuertosEspacioWails } from "./adapters/wails-espacio";
import { crearPuertosDistribucionWails } from "./adapters/wails-distribucion";
import { crearPuertosIntercambioWails } from "./adapters/wails-intercambio";
import "./app.css";

const destino = document.getElementById("app");
if (!destino) {
  throw new Error("Falta el contenedor #app");
}
mount(App, { target: destino, props: { puertos: crearPuertosWails(), puertosEspacio: crearPuertosEspacioWails(), puertosEscena: crearPuertosEscenaWails(), puertosMenu: crearPuertosMenuWails(), puertosEditor: crearPuertosEditorWails(), puertosDistribucion: crearPuertosDistribucionWails(), puertosIntercambio: crearPuertosIntercambioWails() } });
