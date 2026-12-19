# Catálogo de patrones

Usa estas fichas como punto de partida, no como plantillas obligatorias. Registra variantes aceptadas por proyecto.

| Patrón | Seleccionar cuando | Evitar cuando | Verificación clave |
|---|---|---|---|
| P01 Formulario de columna única | Entrada secuencial, usuario ocasional, dependencias lineales | Necesidad real de comparación simultánea | Orden y foco únicos; ancho proporcional |
| P02 Fila de campos relacionados | Fecha inicio/fin, puerto/protocolo, límites de una misma entidad | Campos independientes o etiquetas demasiado largas | Reflow y orden visual; etiquetas completas |
| P03 Secciones en cuadrícula | Grupos autónomos, técnicos, uso frecuente | Flujo obligatorio de arriba abajo | Dependencias, estados y lectura no ambiguos |
| P04 Pestañas | Categorías equivalentes, mutuamente distinguibles | Pasos secuenciales, comparación continua | APG, errores fuera de pestaña, cambios conservados |
| P05 Navegación secundaria / anclas | Muchas categorías, configuración extensa | Pocas opciones o espacio pequeño | Destino activo, acceso directo si procede, foco |
| P06 Acordeón / detalles | Información avanzada o secundaria | Contenido que todos necesitan leer | Descubribilidad, teclado, errores visibles |
| P07 Wizard | Orden necesario y decisiones dependientes | Edición aleatoria y recurrente | Atrás sin pérdida, progreso, resumen antes de confirmar |
| P08 Lista-detalle | Selección frecuente y edición/comparación contextual | Tarea lineal o falta de ancho | Selección y navegación al compactar |
| P09 Panel lateral | Edición breve sin abandonar lista | Formulario extenso o proceso crítico | Foco, cierre, cambios pendientes |
| P10 Modal | Confirmación o decisión corta y bloqueante | Edición extensa, navegación compleja | Trampa de foco, Escape cuando proceda, restauración |
| P11 Tabla + filtros | Comparación de atributos homogéneos | Contenido heterogéneo, exploración visual | Encabezados, ordenación, scroll local, selección |
| P12 Dashboard | Seguimiento y decisión con indicadores | Información que no conduce a acciones | Contexto, unidades, alternativas textuales |
| P13 Edición en línea | Cambio simple y reversible | Dependencias o validación extensa | Escape/cancelar, éxito/fallo real |
| P14 Página de objeto | Entidad compleja, grupos de configuración | Tarea de alta sencilla | Jerarquía, secciones y persistencia |

## Ejemplos y antipatrones
- P01 + P02: nombre en una fila, fecha inicio y fin juntas, descripción en ancho mayor. Incorrecto: dos columnas largas con secuencia de lectura ambigua.
- P03 + P04: pestaña General con dos grupos semánticos y controles cortos en filas; no duplicar tarjetas decorativas ni crear pestañas por cada campo.
- P05 + P14: menú interno General, Licencias, Seguridad; mantiene una cabecera de entidad. Si cada grupo necesita guardado independiente, mostrar su alcance claramente.
- P08: lista a la izquierda, detalle a la derecha; en estrecho se navega al detalle y al volver se restaura selección.
- P11: filtro de estado, búsqueda, contador, acciones masivas; no ocultar filtros activos ni usar tarjetas para una comparación de decenas de filas.
- P12: mostrar primero métricas accionables; no llenar el dashboard con gráficos decorativos.
- P10: confirmar revocación irreversible; no colocar una página de configuración completa en un modal pequeño.

## Selección de anchuras (heurística inicial, no estándar)
Controles cortos: tamaño de contenido + espacio de edición, por ejemplo 8–14ch en web; medios 20–36ch; largos flexibles; áreas de texto con límite de lectura cuando proceda. No truncar datos válidos ni usar `ch` como garantía de número de caracteres. Usa `max-inline-size: 100%`, `min-width: 0`, tokens de separación y reflow. Prueba traducciones y zoom antes de fijar medidas.
