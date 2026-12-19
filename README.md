![Diagramas · Del código al lienzo](docs/public/portada.svg)

# Diagramas

![Estado: diseño](https://img.shields.io/badge/estado-dise%C3%B1o-6741d9) ![Licencia prevista: Apache 2.0](https://img.shields.io/badge/licencia-Apache%202.0-087f5b) ![Plataformas previstas](https://img.shields.io/badge/escritorio-Windows%20%C2%B7%20macOS%20%C2%B7%20Linux-1c4d78)

**Del esquema de datos al diagrama que explica cómo funciona tu sistema.**

Diagramas es un proyecto de aplicación de escritorio libre y gratuita para arquitectos de software, equipos de desarrollo, BI y administración de bases de datos. Su objetivo es mantener sincronizados el texto que describe un sistema, su representación visual y la documentación que se entrega al equipo.

> [!IMPORTANT]
> **En fase de diseño.** Todavía no hay instalador ni CLI ejecutable. Esta guía describe el uso previsto. Los diagramas son ejemplos de trabajo, no capturas del producto.

[Ejemplo](#ejemplo--qué-cambia-si-modificamos-pedidos) · [Guía de uso](#guía-de-uso-prevista) · [Automatización](#automatización) · [Alternativas](#dónde-encaja-diagramas)

## Ejemplo · ¿Qué cambia si modificamos Pedidos?

Un equipo de BI quiere cambiar el identificador de un pedido. Antes de preparar el SQL necesita saber qué tablas lo utilizan, qué informes dependen de él y qué parte del catálogo ha podido consultar.

```mermaid
flowchart LR
  C[Clientes] --> P[Pedidos]
  P --> L[Líneas de pedido]
  P --> F[Facturas]
  L --> V[Vista de ventas]
  F --> V
  V --> I[Informe mensual]
  classDef origen fill:#11324d,color:#fff,stroke:#57c7ff
  classDef foco fill:#ffd166,color:#172332,stroke:#d69c14
  classDef salida fill:#0d675c,color:#fff,stroke:#52d6bf
  class C,L,F origen
  class P foco
  class V,I salida
```

La vista de ventas y el informe ilustran dependencias conocidas. El alcance del análisis depende de los metadatos disponibles. Si faltan permisos para leer un esquema, su contenido se marcará como desconocido. Una tabla ausente de la consulta no se considerará eliminada por ese motivo.

## Guía de uso prevista

1. **Abre una fuente o crea un proyecto.** Trabaja con DBML, secuencias, BPMN textual o Mermaid. Guarda varios diagramas en una carpeta o en un archivo `.diagramas`.
2. **Importa un catálogo si lo necesitas.** Selecciona tablas, esquemas y profundidad de las relaciones. Los motores previstos son PostgreSQL, SQL Server, MySQL, MariaDB y SQLite. Las conexiones externas serán de solo lectura.
3. **Edita en texto o en el lienzo.** Revisa los diagnósticos y las diferencias antes de regenerar contenido. Conserva comentarios y formato cuando el lenguaje lo permita.
4. **Crea vistas para cada audiencia.** Muestra todas las columnas al equipo de datos y solo las entidades principales al equipo de negocio. Las vistas comparten estructura y conservan sus propios estilos y posiciones.
5. **Compara y simula.** Revisa los cambios estructurales, confirma renombrados ambiguos y simula las operaciones sobre una copia local. Exporta el SQL para revisión externa. Diagramas nunca ejecutará migraciones sobre la base conectada.
6. **Comparte lo necesario.** Exporta imágenes PNG, SVG, JPEG o WebP, documentos PDF, Markdown o HTML autónomo. Los perfiles permiten excluir fuentes y definiciones SQL sensibles.

### Una fuente de ejemplo

Guarda este texto como `ventas.mmd`. GitHub ya puede representar el bloque Mermaid y permite revisar el ejemplo sin instalar Diagramas.

```mermaid
erDiagram
    CLIENTE ||--o{ PEDIDO : realiza
    PEDIDO ||--|{ LINEA : contiene
    CLIENTE {
        int id PK
        string nombre
    }
    PEDIDO {
        int id PK
        int cliente_id FK
        date fecha
    }
    LINEA {
        int id PK
        int pedido_id FK
        int cantidad
    }
```

Un cliente puede tener cero o más pedidos. Cada pedido del ejemplo contiene al menos una línea. Para comprobar el modelo, sigue la relación desde `LINEA.pedido_id` hasta `PEDIDO.id`.

![Ejemplo conceptual del editor de ventas](docs/public/editor.svg)

## Automatización

La CLI prevista permitirá regenerar documentación en servidores sin pantalla. Este ejemplo es ilustrativo. El nombre del ejecutable y la sintaxis final están pendientes de validación.

```sh
diagramas ventas.mmd --format png,svg,pdf
```

El resultado esperado son tres archivos con el mismo contenido visual. Si ya existe un destino, se protegerá por defecto. En lotes se podrá solicitar un informe JSON por archivo y formato. Un fallo devolverá un código distinto de cero para que el proceso de integración detecte resultados incompletos.

## Dónde encaja Diagramas

La comparación describe objetivos del proyecto. La equivalencia funcional todavía debe validarse.

| Herramienta | Tipo | Flujo que Diagramas aspira a cubrir o complementar |
|---|---|---|
| [Diagrams](https://github.com/dquinteros/diagrams) | Código abierto | Referencia para la edición local de ER, secuencias y BPMN. El proyecto añade como objetivos el trabajo por lotes y el análisis de esquemas. |
| [draw.io](https://github.com/jgraph/drawio) | Código abierto | Complementar el dibujo libre con vistas generadas desde texto y catálogos. Se prevé intercambio con Draw.io sujeto a comprobaciones de fidelidad. |
| [Mermaid](https://mermaid.js.org/) | Código abierto | Conservar el texto versionable y añadir edición visual local para las familias compatibles. |
| [DBeaver Community](https://dbeaver.io/) | Código abierto | Complementar el trabajo de administración con vistas de dependencias y documentación portable. |
| [Microsoft Visio](https://www.microsoft.com/en-us/microsoft-365/visio) | Privativo | Sustituir parte del dibujo manual de procesos y modelos de datos. El formato Visio queda fuera del alcance inicial. |
| [SQL Compare](https://www.red-gate.com/products/sql-compare/) | Privativo | Cubrir parte de la comparación de esquemas y preparación de scripts. El despliegue seguirá en manos del administrador. |

## Privacidad y arquitectura

La edición y la exportación de recursos locales están diseñadas para funcionar sin conexión, sin cuentas propias y sin telemetría. Las consultas de catálogos requieren autorización. Las credenciales persistentes se guardarán voluntariamente en el almacén seguro del sistema.

```mermaid
flowchart TB
  UI[Escritorio · Svelte y Wails] --> G[Núcleo compartido · Go]
  CLI[CLI sin pantalla] --> G
  G --> R[Renderizado y exportación]
  G --> D[Fuentes y proyectos locales]
  UI --> A[Adaptador de catálogo]
  A -->|Solo lectura| DB[(Base de datos)]
  A --> G
```

## Prueba el prototipo

[Descargar el HTML autónomo](https://raw.githubusercontent.com/danimardo/Diagramas/main/docs/ux/index.html) · [Guía de uso](docs/ux/README.md) · [Tema oscuro](docs/ux/oscuro.png) · [Especificaciones en revisión](specs/revision-transversal.md)

Guarda el enlace del HTML como `index.html` y ábrelo en tu navegador. También puedes abrir [el archivo en GitHub](docs/ux/index.html) y pulsar **Download raw file**. Funciona sin servidor y sin instalar dependencias.

![Editor del prototipo con cinco tablas de ventas relacionadas y su fuente DBML](docs/ux/editor.png)

Selecciona **pedidos**, pulsa el lápiz y cambia su nombre. Observa cómo se actualizan las referencias en el texto. Prueba **Exportar** para descargar la fuente DBML o el diagrama SVG. Los cambios se mantienen en memoria hasta cerrar la página.

El editor interpreta un subconjunto de DBML. **Datos** y **Cambios** usan ejemplos simulados. Las especificaciones contienen referencias al entorno de trabajo interno, como Historias, la constitución y el mapa de funcionalidades, que no forman parte de esta publicación.

## Estado del proyecto

El alcance inicial se organiza en 17 funcionalidades. La preparación incluye especificaciones, revisión de interfaces, planes y pruebas de viabilidad. Queda por demostrar la fidelidad de las conversiones, el rendimiento en modelos grandes y la distribución en Windows, macOS y Linux.

**Licencia prevista para el código propio** · [Apache 2.0](https://www.apache.org/licenses/LICENSE-2.0). Cada dependencia y recurso de terceros conserva su licencia.

