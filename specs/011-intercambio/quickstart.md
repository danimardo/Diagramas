# Guía de validación · 011 Intercambio y exportación

Fase 1 del [plan](plan.md).

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Consolidado sin red | Integración con 25 diagramas | HTML navegable sin red, índice correcto y sin fuente. | CA-032 |
| 2 | Errores en un lote | 50 diagramas, 3 con errores | 47 gráficos y 3 secciones de error; con `strict` el destino no cambia. | CA-033 |
| 3 | Perfiles | Integración entre dos perfiles locales | Misma selección; sin autorizaciones ni rutas; `--dry-run` sin archivos. | CA-034, CA-035 |
| 4 | Paginación | Unidad y comparación visual | Continuidad en mosaico; `fit` con `tile` rechazado; umbral en los extremos. | CA-037 a CA-040 |
| 5 | Imágenes | Por formato | Proporciones, alfa, fondo blanco en JPEG y WebP sin pérdida decodificado igual. | CA-041 |
| 6 | Tema | Exportar en claro desde el editor oscuro | El original conserva sus estilos. | CA-042 |
| 7 | Draw.io | Ida y vuelta con corpus y XML hostil | Pérdidas previsualizadas; original intacto; contenido activo bloqueado. | CA-067 |
| 8 | SQL | Archivo con CREATE, ALTER, INSERT y una sentencia inválida | Errores por línea; importación parcial confirmada; nada ejecutado. | CA-068 |
| 9 | DDL | Claves compuestas, relación física y lógica | Al reimportar, las claves coinciden y la lógica no aparece. | CA-117 |
| 10 | Exclusiones | Perfil cliente con `--include-source` | Error sin contenido; el cambio de tema sigue permitido. | CA-087, CA-PERFIL-01 |
| 11 | Interfaz | Playwright | UI-TEST de exportación, publicación e importación. | ui-spec |
