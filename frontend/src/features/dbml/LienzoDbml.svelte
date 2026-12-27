<script lang="ts">
  // 006 · Lienzo de un documento DBML: la barra de la vista ER y el lienzo de
  // 005 con la escena de la vista de trabajo (filtrada, con previsualización
  // y relaciones lógicas y sugeridas). Escape cancela la previsualización y
  // devuelve la vista exacta (CA-055c).
  import { untrack } from "svelte";
  import type { EscenaDTO } from "../../shared/contratos-escena";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { ControlesLienzo } from "../lienzo/controles.svelte";
  import type { EstadoLienzo } from "../lienzo/estado.svelte";
  import LienzoVisual from "../lienzo/LienzoVisual.svelte";
  import BarraDbml from "./BarraDbml.svelte";
  import DialogoVista from "./DialogoVista.svelte";
  import type { EstadoDbml } from "./estado.svelte";
  import { registrarDbml } from "./niveles";

  interface Props {
    dbml: EstadoDbml;
    estado: EstadoLienzo;
    escena: EscenaDTO;
    soloLectura?: boolean;
    controles?: ControlesLienzo | undefined;
  }
  let { dbml, estado, escena, soloLectura = false, controles }: Props = $props();
  const t = usarTraductor().t;
  registrarDbml();

  $effect(() => {
    const e = escena;
    untrack(() => void dbml.cargar(e));
  });
  $effect(() => {
    dbml.textoIndicador = (n) => t("dbml.indicador", { n });
  });

  const mostrada = $derived(dbml.escenaVista ?? escena);

  /** Posiciones actuales de las tablas de la vista, para guardarlas con ella. */
  async function guardar(nombre: string, modalidad: "estatica" | "dinamica"): Promise<boolean> {
    const cajas = estado.cajas(mostrada);
    const distribucion: Record<string, { x: number; y: number }> = {};
    for (const id of dbml.visibles) {
      const c = cajas.get(id);
      if (c) distribucion[id] = { x: c.x, y: c.y };
    }
    return dbml.guardarVista(nombre, modalidad, distribucion);
  }

  function alTeclear(e: KeyboardEvent) {
    if (e.key !== "Escape" || e.defaultPrevented || !dbml.enPrevisualizacion) return;
    e.preventDefault();
    dbml.cancelarExploracion();
  }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="dbml-lienzo" onkeydown={alTeclear}>
  <BarraDbml {dbml} {soloLectura} />
  <div class="dbml-lienzo__visual">
    <LienzoVisual {estado} escena={mostrada} lenguaje="dbml" {soloLectura} decoraciones={dbml.decoraciones} {controles} />
  </div>
</div>
<DialogoVista bind:open={dbml.dialogoVista} onGuardar={guardar} />

<style>
  .dbml-lienzo {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }
  .dbml-lienzo__visual {
    flex: 1;
    min-height: 0;
  }
</style>
