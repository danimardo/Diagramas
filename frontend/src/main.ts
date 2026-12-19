import { mount } from "svelte";
import App from "./App.svelte";
import { crearPuertosWails } from "./adapters/wails";
import "./app.css";

const destino = document.getElementById("app");
if (!destino) {
  throw new Error("Falta el contenedor #app");
}
mount(App, { target: destino, props: { puertos: crearPuertosWails() } });
