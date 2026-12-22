<script lang="ts">
  // 007 · Preferencias › Editor › PlantUML (UI-SCR-004, T3, RF-110): estado del
  // motor oficial con texto y selección de las rutas de Java y del .jar. Las
  // rutas se guardan solo en este equipo. Sin Java, el adaptador integrado
  // sigue activo y la edición de secuencias PlantUML no cambia.
  import { onMount } from "svelte";
  import { Button } from "../../design-system";
  import type { MotorPlantUMLDTO } from "../../shared/contratos-conversion";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import { usarPuertosConversion } from "../../shared/puertos-conversion";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";
  import { es } from "../../shared/i18n/locales/es";

  const t = usarTraductor().t;
  const puertos = usarPuertosConversion();
  const dialogos = usarPuertosEspacio().dialogos;

  let estado = $state<MotorPlantUMLDTO | null>(null);
  let java = $state("");
  let motor = $state("");
  let error = $state("");
  let guardado = $state(false);

  function cargar(e: MotorPlantUMLDTO) {
    estado = e;
    java = e.javaRuta ?? java;
    motor = e.motorRuta ?? motor;
  }
  onMount(() => {
    void puertos?.motor.estado().then(cargar, () => {});
  });

  const textoEstado = $derived.by(() => {
    if (!estado) return "";
    if (estado.estado === "disponible") return t("plantuml.estado.disponible");
    if (estado.estado === "no-configurado") return t("plantuml.estado.noConfigurado");
    if (estado.motivo === "java-ausente") return t("plantuml.estado.javaAusente");
    if (estado.motivo === "motor-ausente") return t("plantuml.estado.motorAusente");
    return t("plantuml.estado.ilegible");
  });

  async function elegir(campo: "java" | "motor") {
    const ruta = await dialogos.elegirArchivo();
    if (ruta) {
      if (campo === "java") java = ruta;
      else motor = ruta;
    }
  }
  async function guardar() {
    error = "";
    guardado = false;
    try {
      cargar(await puertos!.motor.configurar(java.trim(), motor.trim()));
      guardado = true;
    } catch (e) {
      const f = e instanceof FalloDominio ? e : null;
      const clave = `plantuml.error.${f?.parametros?.["motivo"] ?? ""}`;
      error = clave in es ? t(clave as ClaveTexto) : t("plantuml.error.otro", { codigo: f?.codigo ?? "APP-ERROR" });
    }
  }
</script>

{#if puertos}
  <section class="plantuml" aria-labelledby="plantuml-titulo" data-seccion="plantuml">
    <h3 id="plantuml-titulo" class="plantuml__titulo">{t("plantuml.titulo")}</h3>
    <p class="plantuml__estado" role="status" data-estado={estado?.estado}>{t("plantuml.integrado")} {textoEstado}</p>
    <div class="plantuml__fila">
      <label for="plantuml-java">{t("plantuml.java")}</label>
      <input id="plantuml-java" type="text" bind:value={java} autocomplete="off" />
      <Button variant="secondary" size="sm" onclick={() => void elegir("java")}>{t("plantuml.elegir")}</Button>
    </div>
    <div class="plantuml__fila">
      <label for="plantuml-motor">{t("plantuml.motor")}</label>
      <input id="plantuml-motor" type="text" bind:value={motor} autocomplete="off" />
      <Button variant="secondary" size="sm" onclick={() => void elegir("motor")}>{t("plantuml.elegir")}</Button>
    </div>
    <p class="plantuml__nota">{t("plantuml.local")}</p>
    <div class="plantuml__acciones">
      <Button variant="primary" size="sm" disabled={!java.trim() || !motor.trim()} onclick={() => void guardar()}>{t("plantuml.guardar")}</Button>
    </div>
    <p class="plantuml__error" role="alert">{error}</p>
    <p class="plantuml__nota" role="status">{guardado ? t("plantuml.guardado") : ""}</p>
  </section>
{/if}

<style>
  .plantuml {
    display: grid;
    gap: var(--space-2);
    margin-block-start: var(--space-3);
  }
  .plantuml__titulo {
    margin: 0;
    font-size: var(--text-body-size);
  }
  .plantuml__fila {
    display: grid;
    gap: var(--space-1);
  }
  .plantuml__estado,
  .plantuml__nota {
    margin: 0;
    color: var(--text-secondary);
  }
  .plantuml__error {
    margin: 0;
    color: var(--text-danger);
  }
  .plantuml__acciones {
    display: flex;
    gap: var(--space-2);
  }
</style>
