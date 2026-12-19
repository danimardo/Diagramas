# Especificación de HU-005 · Lienzo y distribución inteligente

Borrador para revisión · 18-12-2026 · CAMBIO-002

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-004 OBJ-007 · OUT-004 OUT-008 · Dependencias 003

## Escenarios de usuario y verificación

### HU-005 · Prioridad P1 propuesta

Como arquitecto, quiero organizar el lienzo para explicar una parte del sistema sin alterar las demás.

**Comprobación independiente**. **CA-BASE-005**. Reordenar la selección conservando coordenadas externas, zoom y acceso por teclado.

### Casos límite y recuperación

Seleccionar dos nodos unidos a un tercero externo. Reordenar y deshacer. Comparar coordenadas externas y comprobar que las conexiones conservan sus extremos.

## Requisitos y aceptación

### DEC-038 · Paneles

- **RF-017**. Permitir acoplar, dividir vertical y horizontalmente, mover pestañas entre paneles y ventanas, maximizar temporalmente, guardar distribuciones y restablecer la inicial.
- **CA-017 · EV-017**. Separar código y escena en monitores distintos, maximizar y restaurar. Verificar también una ruta por teclado.

### DEC-064 · Estilos

- **RF-043**. Editar colores, tipografías, tamaños, bordes y conectores con grosor, recorrido y terminaciones. Permitir edición múltiple, estilos reutilizables, formato condicional, copiar, pegar y restablecer formato.
- **CA-043 · EV-043**. Asignar color por esquema, distinguir hechos y dimensiones y destacar claves sin introducir cambios innecesarios en la fuente.

### DEC-065 · Precedencia visual

- **RF-044**. Resolver por propiedad en orden descendente de ajuste manual, regla condicional ordenada, estilo reutilizable, valor del tipo y tema general. Mostrar origen y permitir quitar la excepción manual.
- **CA-044 · EV-044**. Cambiar el fondo a rojo y conservar el borde heredado. Quitar el fondo local y recuperar el azul de la regla.


**CA-LIENZO-01 · PI-001 §7.1**. Permitir distribución manual, automática e inteligente, alineación y ajuste a cuadrícula magnética. Partir de una escena con conexiones cruzadas y una disposición conocida con menos cruces. Comprobar el ajuste de los nodos a la cuadrícula, la alineación y la reducción de cruces en ese caso. Reabrir y cotejar posiciones y estilos. En una operación parcial, mantener las coordenadas externas.

### Estilos por vista · ACL-010

- **CA-044a**. Aplicar un color manual en una sola vista según [RF-061b](../014-ingenieria-inversa/spec.md). Cambiar después el color predeterminado del modelo. La vista personalizada conserva su color y las que lo heredan muestran el nuevo. Quitar la excepción recupera el color vigente según RF-044 sin alterar posición ni tamaño.

### Navegación entre vistas · ACL-011

- **CA-055b**. Usar solo el teclado para abrir el indicador de [RF-055a](../006-dbml/spec.md), consultar una tabla y cerrar la previsualización. Comprobar que el foco vuelve al indicador. Ocultar los indicadores y volver a mostrarlos sin modificar relaciones ni posiciones.

### Distribución al contraer ramas · ACL-012

- **CA-055d**. Desde A, expandir dos ramas que llegan a D mediante B y C según [RF-055b](../006-dbml/spec.md). Mostrar D una sola vez. Contraer la rama de B y conservar D mientras sea visible por C. Volver a expandir y cotejar las posiciones personalizadas de las tablas con las anteriores a la contracción.

### Navegación comparativa · ACL-014

- **CA-062d**. En la comparación de [RF-062a](../015-migraciones/spec.md), recorrer las diferencias mediante teclado en paralelo y en superposición. Distinguir altas, bajas y modificaciones estructurales sin depender solo del color. Según RF-062b (ACL-015), mover una tabla sin cambiar su estructura no debe generar una marca de diferencia ni una parada de navegación. Al salir, comprobar que la comparación no alteró las posiciones guardadas en las vistas.

### Vinculación entre versiones · ACL-017

- **CA-062j**. Crear una correspondencia gráfica según [RF-062d](../015-migraciones/spec.md). Repetir la vinculación mediante la lista usando solo el teclado. Verificar que ambos métodos identifican los mismos extremos y producen la misma comparación. Cancelar una corrección y comprobar que se conserva el vínculo confirmado.

## Criterios de éxito compartidos

- **OUT-004**. Se puede navegar y trabajar con diagramas de al menos 1.000 elementos y miles de relaciones.
- **OUT-008**. El usuario puede reorganizar una parte del lienzo conservando las posiciones ajenas a la selección.

## Dependencias y límites

- 002 posee la revisión del documento. 004, 005 y 010 la consumen. 005 puede probar la geometría con escenas fijas antes de integrar la persistencia de posiciones de 002.
- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-002 | HU-005 | Distribución automática | Reordenar sin perder conexiones ni mover elementos externos a la selección. |
| PAR-012 | HU-005 | Desplazamiento | Recorrer un modelo extenso sin cambiar coordenadas del modelo. |
| PAR-013 | HU-005 | Zoom | Variar la escala sin modificar la fuente. |
| PAR-014 | HU-005 | Encuadre | Mostrar todos los elementos tras alejarse del contenido. |
| PAR-015 | HU-005 | Minimapa | Identificar el área visible y comprobar que cambia al desplazarse. |
| PAR-016 | HU-005 | Relaciones bajo el puntero | Destacar conexiones y ofrecer información equivalente con teclado. |
| PAR-017 | HU-005 | Selección de conexiones | Distinguir la conexión seleccionada mediante clic o teclado. |
| PAR-018 | HU-005 | Animación de selección | Sustituir la animación por una señal estática con movimiento reducido. |

## Diseño de interacción

Consultar [UX-005 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes.
