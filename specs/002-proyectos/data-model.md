# Modelo de datos · 002 Persistencia, proyectos e historial

Fase 1 del [plan](plan.md). PRO-001 contrastado en [R-001](research.md#r-001--contraste-de-pro-001-y-pro-002-hall-005). Instantes en UTC con RFC 3339 (VAL-004).

## Portable: proyecto en carpeta o `.diagramas`

### Manifiesto

Contrato en [manifiesto](contracts/manifiesto.md). Campos: `formato`, `producto`, `proyecto.id`, `proyecto.nombre`, `documentos[]` y `vistas[]`. Las propiedades desconocidas se conservan (VAL-002, RF-080).

### Documento del proyecto

| Campo | Regla |
|---|---|
| id | UUID estable; no cambia al mover, renombrar ni convertir el proyecto. |
| ruta | Relativa al proyecto. |
| etiquetas | Opcional; hasta 20 textos de 1 a 64 caracteres, portables en el manifiesto (011 RF-034). |
| tipo | `dbml`, `mermaid`, `plantuml`, `diagrams` (sintaxis de secuencias propia de Diagramas, extensión `.seq`), `bpmn` y los que añadan otras funcionalidades. Las extensiones reconocidas son `.dbml`, `.mmd` y `.mermaid`, `.puml` y `.plantuml`, `.seq` y `.bpmn`. |
| vinculado | Booleano; la ruta del vínculo nunca va en el manifiesto (RF-098). |

### Complemento visual

`nombre.extensión.diagramas.json` con posiciones y estilos por identificador de elemento, con su versión de formato (RF-045).

## Local: base interna (esquema 2)

| Tabla | Campos | Invariante |
|---|---|---|
| documento | id PK, proyecto_id?, ruta_local?, revision, huella_base?, tamano_base?, modificado_base? | Una identidad por documento, también sin nombre. La huella base es la de lo último leído o escrito. |
| vista | id PK, documento_id FK, ventana, estado (JSON local) | La navegación es independiente por vista. |
| contenido | hash PK (SHA-256), datos BLOB comprimido, tamano | Inmutable. Se borra cuando ningún punto ni grupo de deshacer lo referencia. |
| punto | id PK, documento_id FK, contenido_hash FK, clase, creado, etiqueta? | Las clases `borrador`, `manual` y `emergencia` no se purgan automáticamente. |
| deshacer | documento_id FK, secuencia, grupo, origen, ambito, huella_complemento?, contenido_hash FK, posicion_actual, usado, creado, descripcion | PK (documento_id, secuencia). `creado` y `descripcion` son de la versión 3 (010, RF-011). `grupo` es global: un cambio en varios documentos comparte grupo y se deshace en todos o en ninguno (`HIS-GRUPO-DIVERGENTE` si alguno tiene un estado posterior). `origen` ∈ {codigo, lienzo, refactor}; `ambito` ∈ {documento, complemento}, con deshacer independiente por ámbito. Una fila por documento y ámbito tiene `posicion_actual = 1`. `usado` (UTC) marca el último uso. Retención según D-002-1: 500 grupos más el estado de partida y 90 días sin uso (T030, R1-02). |
| operacion | id PK, proyecto_id?, tipo, estado, raiz, creada | Se registra antes de la primera escritura. `raiz` es la carpeta local donde se resuelven las rutas relativas; solo vive en la base local. Un proyecto con una operación sin cerrar no admite otra (`REC-RECUPERACION-PENDIENTE`); los demás siguen disponibles. |
| elemento | operacion_id FK, documento_id FK, orden, ruta_relativa, hash_previo?, hash_final, respaldo? | PK (operacion_id, documento_id). `orden` fija el orden de escritura. El respaldo y el resultado se guardan en `contenido` y la purga no los toca mientras la operación no esté `cerrada`. |
| sesion | ventana, orden, documento_id, activo, disposicion | Se reescribe al cerrar y cada 30 s con cambios. |
| ventana | id PK, orden, estado (JSON: marco y maximizada) | Ventanas de la sesión en orden; `sesion.disposicion` guarda el estado de navegación de cada pestaña como objeto JSON de hasta 64 KiB. |
| distribucion | configuracion PK (huella de los monitores), ventanas (JSON: marco por ventana), usada | Una por configuración de monitores, hasta 10. Permite recuperar la distribución al reconectar (CA-018). |
| reciente | clave PK (ruta local, sin distinguir mayúsculas), tipo, nombre, ultimo_uso | Sin rutas en registros ni diagnósticos. Hasta 30 por tipo (`proyecto`, `documento`). |
| confianza | proyecto_id, recurso, lectura, escritura, concedida | Nunca viaja (RF-022). |
| vinculo | documento_id, ruta_local | Solo local (RF-098). |
| copia | id PK, proyecto_id, destino (ruta del archivo), creada, huella, estado ∈ {verificada, danada}, cifrada | Diez por proyecto por defecto (RF-081). La huella SHA-256 es la del archivo; el informe `.copia-diagramas.json` dentro del paquete lleva la de cada archivo incluido, así que se verifica también en otro equipo. |
| preferencia_proyecto (copias) | claves `copias.desactivadas`, `copias.carpeta`, `copias.contenido` | Programación de las copias automáticas y huella del contenido ya copiado. Sin fila: activadas en la carpeta por omisión. |
| copia_ajuste | proyecto_id PK, cifrar, referencia? | `referencia` es la referencia opaca de `internal/credentials` si el usuario consiente guardar la contraseña en el llavero (RF-083, ADR-004). |
| preferencia_proyecto | proyecto_id, clave, valor | Excepciones locales (RF-018a). |

## Estados del documento

```text
limpio ──editar──▶ modificado ──guardar──▶ guardando ──ok──▶ limpio
                       │                       ├──conflicto──▶ en conflicto ──resolver──▶ limpio | modificado
                       │                       └──fallo──▶ fallo al guardar ──reintentar──▶ guardando
                       └──error de sintaxis──▶ modificado (guardado automático suspendido)
```

Solo lectura es un atributo independiente con su motivo: formato incompatible, recuperación pendiente, proyecto ajeno o modo restringido.

## Estados de una operación multidocumento (RF-090)

`preparada → aplicando → verificando → cerrada`. Desde `aplicando` o `verificando`, una interrupción lleva a `revirtiendo` o a `manual` tras contrastar cada destino con sus huellas. Los respaldos se liberan solo en `cerrada`.

## Retención (RF-009, RF-088)

90 días, 100 versiones por documento y 1 GB en total. Se purgan primero los puntos `automatico` más antiguos. Si solo quedan objetos protegidos, se avisa sin borrar. Cachés: renderizado 500 MB y miniaturas 100 MB, reconstruibles.

## Complemento local (26-12-2026, propuesta sin aprobar)

| Tabla | Columnas | Reglas |
|---|---|---|
| complemento_local | clave PK, documento_id, datos, huella_archivo, actualizado | Esquema 4 de `historial.db`. Solo documentos sin proyecto. `clave` es la ruta normalizada o `doc:<id>` sin archivo. `huella_archivo` es la del archivo compartible visto o escrito por última vez: si el archivo cambia por fuera, en modo compartible manda el archivo y el estado local queda como paso de deshacer; en modo local manda lo local y el archivo no se toca (CA-046). La pregunta de RF-046 sigue pendiente. |
