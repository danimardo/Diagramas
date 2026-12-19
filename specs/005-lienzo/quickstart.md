# Guía de validación · 005 Lienzo y distribución inteligente

Fase 1 del [plan](plan.md). Escenas fijas para la geometría hasta integrar los adaptadores reales.

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Precedencia | `go test ./internal/styles/...` | Fondo manual rojo con borde heredado; quitar el ajuste recupera el azul de la regla; el ajuste de la vista prevalece. | CA-044, CA-044a |
| 2 | Fuente intacta | Integración: estilos y posiciones, comparando la fuente byte a byte | La fuente no cambia. | CA-043 |
| 3 | Inteligente | `go test ./internal/layout/...` con escena de cruces conocida | Los fijados no se mueven; el desplazamiento medio es menor que con la automática; los cruces se reducen. | CA-107, CA-LIENZO-01 |
| 4 | Selección | Unidad | Las coordenadas externas a la selección no cambian. | CA-LIENZO-01 |
| 5 | Deshacer | Extremo a extremo con la *server build* | La reorganización completa crea una versión y se deshace en un paso. | CA-107 |
| 6 | Piloto de dibujo | Banco de pruebas en WebView2 con 1.000 tablas y 3.000 relaciones | 45 FPS o más en navegación y zoom con el motor elegido. | D-005-2 |
| 7 | Paneles | Recorrido nativo con dos monitores y solo teclado | Código y escena en monitores distintos; maximizar y restaurar. | CA-017 |
| 8 | Vista estructurada | Narrador sin ratón con 50 tablas | Se oyen los extremos y la cardinalidad; seleccionar destaca en el lienzo. | CA-105 |
| 9 | Movimiento reducido | Recorrido con Efectos en Sin efectos | La animación de selección se sustituye por una señal estática. | PAR-018 |
