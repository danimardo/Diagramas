# Diseñar la distribución antes de implementar

## Recorrido de trabajo

Para nivel 0 sigue §33.5. En nivel 1 reutiliza el patrón y revisa solo el cambio, su foco y sus estados. Para niveles 2 y 3 incorpora lo siguiente a ui-spec.md. Si un cambio aparentemente menor introduce una decisión compleja, revisa el nivel.

1. Escribe una tarea observable con persona, frecuencia, punto de entrada, decisión y resultado. Distingue uso ocasional de trabajo repetitivo. Anota supuestos si faltan datos.
2. Inventaría campos, acciones y datos de consulta. Para cada grupo indica propósito, dependencias, visibilidad por rol, frecuencia, qué se compara y qué se guarda junto. En existentes cruza origen y destino para detectar omisiones. Respeta validaciones, permisos y borradores.
3. Boceta dos estructuras realmente distintas en texto breve. Usa [patrones](PATTERNS.md) y [matriz](DECISION-MATRIX.md). Recorre en ambas la tarea frecuente y un caso de error. Compara cambios de vista, datos simultáneos, desplazamiento, esfuerzo de teclado y riesgo de pérdida. Distingue estimación de medición. Recomienda una y dibuja en detalle solo la elegida. Integra la decisión en la revisión habitual.
4. Dimensiona por contenido y espacio útil tras navegación y paneles. Ordena el foco siguiendo la tarea. Define qué se apila, qué se oculta y cómo se llega a un error en otro grupo. Prueba textos largos, zoom, ventana mínima y amplia. Conserva el contexto al redimensionar.
5. En la revisión independiente reproduce la tarea con datos sintéticos. Contrasta el resultado con el diseño y con la alternativa descartada si persiste la fricción. Documenta el defecto observable, corrige dentro del alcance y repite. Una captura bonita por sí sola no acredita que el flujo funcione.

## Ejemplo de decisión

Una persona configura una licencia y compara su límite general con excepciones por nivel. A coloca ambos en pestañas separadas. B reúne el límite y la tabla de excepciones en Licencias y mantiene Seguridad en otra sección. Elige B si la comparación es frecuente. En ventana estrecha sitúa el límite sobre la tabla, conserva los encabezados y limita el desplazamiento horizontal a la tabla. Si el guardado es global, mantén una acción global y señala los errores de otras secciones.

Criterio observable para UX-INT-002 y UX-NAV-003: modifica una excepción, visita Seguridad y vuelve. Comprueba que se mantiene el valor. Fuerza un rechazo al guardar, localiza el campo por teclado, corrígelo y confirma la persistencia tras reabrir. Si el producto tiene guardado inmediato, sustituye el ensayo de borrador por fallo, recuperación y confirmación real.

En una lista de revisión repetitiva compara lista-detalle con navegación a una ficha. Comprueba si al revisar el segundo registro se conservan filtro, posición y selección. En un alta secuencial compara una columna agrupada con pasos solo cuando las respuestas condicionen la etapa siguiente. Evita repartir campos en columnas por simetría.
