<script lang="ts">
  // Explorador (UI-REG-003): proyectos y documentos con marcas de estado,
  // vínculos y destinos rotos con Relocalizar (RF-095, RF-098).
  import { Button, Icon } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { DocumentoProyectoDTO, ProyectoDTO } from "../../shared/contratos-espacio";
  import { marcaDe } from "../guardado/marca";
  import type { Espacio } from "./espacio.svelte";

  interface Props {
    espacio: Espacio;
    onAbrir: (proyectoId: string, documentoId: string) => void;
    onAcceso: (p: ProyectoDTO) => void;
    onPropiedades: (p: ProyectoDTO) => void;
    onRelocalizar: (d: DocumentoProyectoDTO) => void;
  }

  let { espacio, onAbrir, onAcceso, onPropiedades, onRelocalizar }: Props = $props();
  const t = usarTraductor().t;

  const nombre = (ruta: string) => ruta.split("/").at(-1) ?? ruta;
</script>

{#if espacio.proyectos.length === 0}
  <p class="nota">{t("panel.sinProyectos")}</p>
{:else}
  <ul class="arbol" role="tree" aria-label={t("explorador.titulo")}>
    {#each espacio.proyectos as p (p.id)}
      <li role="treeitem" aria-expanded="true" aria-selected="false" class="proyecto">
        <div class="proyecto__cabecera">
          <Icon name="folder" />
          <span class="proyecto__nombre">{p.nombre}</span>
          {#if p.ajeno}<span role="img" aria-label={t("ajeno.titulo")} title={t("ajeno.titulo")}><Icon name="shield" /></span>{/if}
          {#if p.copia}<span class="proyecto__etiqueta" data-copia>{t("duplicado.etiqueta")}</span>{/if}
        </div>
        <div class="proyecto__acciones">
          <Button size="sm" variant="ghost" onclick={() => espacio.guardarTodo()}>{t("explorador.guardar")}</Button>
          <Button size="sm" variant="ghost" onclick={() => onAcceso(p)}>{t("explorador.acceso")}</Button>
          <Button size="sm" variant="ghost" onclick={() => onPropiedades(p)}>{t("explorador.propiedades")}</Button>
        </div>
        <ul role="group" class="documentos">
          {#each p.documentos as d (d.id)}
            {@const abierto = espacio.documento(d.id)}
            {@const marca = abierto ? marcaDe(abierto) : null}
            {@const n = d.ruta ? nombre(d.ruta) : d.id}
            <li role="treeitem" aria-selected={espacio.activo === d.id} class="documento">
              <button
                type="button"
                class="documento__abrir"
                disabled={d.pendiente}
                title={d.ruta}
                onclick={() => onAbrir(p.id, d.id)}
                aria-label={marca?.texto ? `${n}, ${t(marca.texto)}` : undefined}
              >
                <Icon name="file" />
                <span>{n}</span>
                {#if marca?.punto}<span class="punto" aria-hidden="true">●</span>{/if}
                {#if d.vinculado}<span class="nota">{t("explorador.vinculado")}</span>{/if}
                {#if d.pendiente}<span class="nota">{t("explorador.noEncontrado")}</span>{/if}
              </button>
              {#if d.pendiente || d.vinculado}
                <Button size="sm" variant="ghost" aria-label={t("explorador.relocalizar", { nombre: n })} onclick={() => onRelocalizar(d)}>
                  {t("reciente.relocalizar")}
                </Button>
              {/if}
            </li>
          {/each}
        </ul>
      </li>
    {/each}
  </ul>
{/if}

<style>
  .arbol,
  .documentos {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .arbol {
    padding: var(--space-2) var(--space-3);
  }
  .proyecto__cabecera,
  .documento,
  .documento__abrir {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .proyecto__nombre {
    font-weight: var(--text-label-weight);
  }
  .proyecto__acciones {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
    margin: var(--space-1) 0;
  }
  .documentos {
    padding-inline-start: var(--space-4);
  }
  .documento__abrir {
    flex: 1;
    padding: var(--space-1) var(--space-2);
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    background: transparent;
    color: inherit;
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .documento__abrir:hover:not(:disabled) {
    background: var(--surface-sunken);
  }
  .documento__abrir:disabled {
    color: var(--text-secondary);
  }
  .nota {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .punto {
    color: var(--text-accent);
  }
  .proyecto__etiqueta {
    padding: 0 var(--space-2);
    border-radius: var(--radius-md);
    background: var(--surface-sunken);
    color: var(--text-secondary);
    font-size: var(--text-caption-size);
  }
</style>
