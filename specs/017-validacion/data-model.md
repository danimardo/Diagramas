# Modelo de datos · 017 Rendimiento, accesibilidad y validación integral

Fase 1 del [plan](plan.md).

| Entidad | Campos | Reglas |
|---|---|---|
| EscenarioReferencia | id, lenguaje, semilla, tamaños {tablas, columnas, relaciones, participantes, mensajes, elementos, flujos, nodos, aristas} | Generado de forma determinista; D-017-1. |
| EquipoMedida | cpu, nucleos, memoria, disco, sistema, version de Windows y WebView2 | Se registra con cada serie. |
| SerieMedida | indicador, escenarioId, equipo, versionProducto, ejecuciones[20] (sin redondear), percentil (95, o 5 para FPS), objetivo, cumple | Una desviación exige evidencia antes de cambiar el objetivo. |
| ModoRendimiento | activo, motivo (`tamaño` o `fluidez`), desde | Regla de R-003; no se persiste. |
| MuestraFps | instante, fps | Ventana de 3 s para activar y de 10 s para desactivar. |
| ComprobacionAccesibilidad | criterio WCAG, tipo (`automatica`, `manual` o `ambas`), recorrido, lector (`Narrador` o `NVDA`), resultado, evidencia | Una por criterio de RF-134 y de D-017-4. |
