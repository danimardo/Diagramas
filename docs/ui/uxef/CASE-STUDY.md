# Caso práctico: configuración de producto

## Observación y límites
Este ejemplo hipotético representa una página de administración extensa, con grupos de configuración, campos de distintas longitudes, acciones y un gran espacio horizontal disponible. La captura no demuestra que las secciones sean independientes en backend ni que los botones de guardado sean redundantes. No se ha inspeccionado el código ni ejecutado la aplicación.

## Propuesta de arquitectura (validar con inventario real)
- Cabecera persistente de producto: identidad, estado, retorno al listado y acciones globales si existen.
- General: identificación, datos básicos y URLs/documentación según inventario real.
- Licencias y niveles: niveles, valores por defecto e individuales; conservar juntos los que se comparan o dependen entre sí.
- Extras: funciones opcionales y configuraciones relacionadas.
- Seguridad: detección de abuso, claves públicas, integridad/secretos y operaciones sensibles; proteger con permisos reales y no incluir valores en capturas.

Preferir navegación secundaria si hay categorías numerosas o subsecciones; pestañas si el conjunto es pequeño y equivalente. Comparar contra página única con anclas si se requiere revisión global. Dentro de cada categoría, usar una columna principal y filas de parámetros relacionados. No reducir campos de URLs hasta dificultar edición. No inventar campos o eliminar existentes.

```text
┌───────────────────────────────────────────────────────────────┐
│ Producto / editar             Estado       Volver al listado │
├──────────────┬────────────────────────────────────────────────┤
│ General      │ Identificación                                 │
│ Licencias    │ Nombre [_______________________]               │
│ Extras       │ ID [____________]   Prefijo [_______]           │
│ Seguridad    │                                                │
│              │ Versiones y enlaces                            │
│              │ Versión mínima [______]   Términos [______]     │
│              │ URL [____________________________________]     │
│              │                       [Guardar sección]*       │
└──────────────┴────────────────────────────────────────────────┘
* Solo si corresponde al límite transaccional real.
```

En ventana estrecha: navegación compacta, una columna, foco lógico. En escritorio amplio: grupos independientes en cuadrícula solo si mejoran comprensión. Si el guardado es independiente, mostrar estado por sección; si es global, preservar borradores y señalar errores en otros grupos. No cambiar endpoints para hacer que la maqueta encaje.

## Aceptación propuesta
Inventario de todos los campos y acciones conservado; tarea de localizar y editar valores de licencia; cambio de grupo sin pérdida; éxito/fallo real; teclado y lector; zoom/reflow; capturas antes/después en los tamaños del proyecto; revisión de roles y secretos. Medir scroll y tiempo de tareas antes/después si se dispone de línea base. No prometer porcentajes de mejora sin medición.
