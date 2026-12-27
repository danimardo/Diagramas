<script lang="ts">
  // Escenario aislado de RF-153 y RF-154: Tooltip (con atajo y en un botón
  // apagado) y Toggletip junto a los bordes de la ventana.
  import { IconButton, Icon, Toggletip, Tooltip } from "../design-system";

  let pulsaciones = $state(0);
</script>

{#snippet icono()}<Icon name="trash-2" />{/snippet}

<main class="ayuda">
  <Tooltip nombre="Ajustar" atajo="Ctrl+0" frase="Muestra todo el diagrama">
    {#snippet children(props)}
      <button type="button" {...props} onclick={() => pulsaciones++}>Ajustar</button>
    {/snippet}
  </Tooltip>
  <IconButton label="Borrar" icon={icono} ayuda="Borra la vista guardada" disabled motivo="Solo lectura" onclick={() => pulsaciones++} />
  <span class="ayuda__fin">
    <Toggletip nombre="Ayuda sobre las relaciones sugeridas">Las relaciones sugeridas se dibujan con puntos y no cambian el archivo hasta que se aceptan.</Toggletip>
  </span>
  <p data-testid="pulsaciones">{pulsaciones}</p>
</main>

<style>
  .ayuda {
    display: flex;
    align-items: center;
    gap: var(--space-4);
    padding: var(--space-4);
  }
  .ayuda__fin {
    margin-left: auto;
  }
</style>
