# Guía de validación · 010 Edición bidireccional

Fase 1 del [plan](plan.md). Requiere los cuatro adaptadores reales.

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Deshacer conjunto | Integración | Mover 20 tablas o renombrar con referencias: un deshacer revierte todo en ambas vistas. | CA-011 |
| 2 | Rama abandonada | Integración | Deshacer 5 de 10 y editar: rehacer vacío y el estado de 10 recuperable. | CA-012 |
| 3 | Renombrado | Integración multidocumento | Sin alterar comentarios ni homónimos; ambiguas mostradas; deshacer en conjunto. | CA-049 |
| 4 | Edición parcial | Integración con 200 tablas y una relación inválida | Editar otra tabla sin reescribir el fragmento erróneo. | CA-052 |
| 5 | Cambios masivos | Integración con 50 documentos, dos conflictos y uno de lectura | Ningún grupo deja referencias rotas; los bloqueados se informan. | CA-089 |
| 6 | Comentarios y regeneración | Por lenguaje, con la fuente comparada | Comentarios conservados; las regeneraciones muestran diferencias; cancelar conserva los bytes. | CA-FUENTE-01 |
| 7 | Escena obsoleta | Extremo a extremo | No se sobrescribe la fuente; al corregir, vuelve la edición gráfica. | CA-ACL-075 |
| 8 | Matrices | Por lenguaje | Mínimo común y operaciones no admitidas deshabilitadas con motivo. | CA-116 |
| 9 | Interfaz | Playwright y Narrador | UI-TEST-040 a UI-TEST-044. | ui-spec |
