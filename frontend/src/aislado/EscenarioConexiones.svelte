<script lang="ts">
  // Escenario «conexiones» (013): panel, diálogos y barra de estado reales con
  // puertos falsos programables desde window.__dobles.conexiones. Permite
  // simular clases de fallo y avisos sin servidor (UI-TEST-068 y 069).
  import { onMount } from "svelte";
  import PanelConexiones from "../features/conexiones/PanelConexiones.svelte";
  import IndicadorEntorno from "../features/conexiones/IndicadorEntorno.svelte";
  import { EstadoConexiones } from "../features/conexiones/estado.svelte";
  import { conexion, crearDoblesConexiones } from "../features/conexiones/dobles";
  import { crearDobles } from "../features/ingenieria-inversa/dobles";

  const dobles = crearDoblesConexiones();
  const ing = crearDobles();
  dobles.conexiones = [
    conexion({ id: "c1", nombre: "Ventas desarrollo", categoriaId: "desarrollo" }),
    conexion({ id: "c2", nombre: "Ventas producción", categoriaId: "produccion", parametros: { servidor: "prod.local", base: "ventas", usuario: "lector", autenticacion: "contrasena" } }),
    conexion({ id: "c3", nombre: "Ventas pruebas", categoriaId: "pruebas" }),
  ];
  const estado = new EstadoConexiones(dobles.puertos);
  let texto = $state("");

  onMount(() => {
    (window as unknown as { __dobles: unknown }).__dobles = { conexiones: dobles, ingenieria: ing };
  });
</script>

<div class="escenario">
  <PanelConexiones {estado} puertos={dobles.puertos} ingenieria={ing.puertos} proyectoId="p1" />
  <label>
    Editor simulado
    <textarea bind:value={texto} rows="3"></textarea>
  </label>
  <footer role="status" aria-label="Barra de estado"><IndicadorEntorno {estado} /></footer>
</div>
