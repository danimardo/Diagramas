package cli

import (
	"context"
	"io"

	"diagramas/internal/exporting"
	"diagramas/internal/identidad"
)

// Documento es una fuente leída dentro de las raíces autorizadas.
type Documento struct {
	// Ruta real, absoluta.
	Ruta string
	// Relativa a la entrada, con «/»; identifica al documento en el informe.
	Relativa string
	// Nombre sin extensión.
	Nombre string
	// Tipo: dbml, secuencias, mermaid o bpmn ("" si la extensión no tiene
	// motor).
	Tipo     string
	Carpeta  string
	Proyecto string
	// RaizProyecto es la carpeta de la entrada (absoluta): en ella están
	// perfiles/ y los recursos relativos de la plantilla.
	RaizProyecto string
	// Fuente son los bytes tal cual; la decodificación (por ejemplo el
	// ISO-8859-1 de un .bpmn) es del motor.
	Fuente []byte
}

// Solicitud es lo que la CLI pide al motor para un par documento y formato.
type Solicitud struct {
	Documento Documento
	Formato   string
	// Propiedades ordinarias ya resueltas con la precedencia de RF-047
	// (tema, dpi, página…).
	Propiedades map[string]string
	// Identidad que el perfil escribe sobre la plantilla (011 RF-036).
	Identidad *identidad.Identidad
	// Documentos son los documentos de un consolidado (--combine, RF-032);
	// en una solicitud individual, nil. Documento describe entonces al
	// conjunto y su Fuente solo sirve para la huella incremental.
	Documentos []Documento
	// Destino relativo a la carpeta de salida, con «/» (lo conoce quien
	// genera: los archivos auxiliares del Markdown van junto a él).
	Destino string
	// Auxiliar escribe un archivo junto al destino (la carpeta de imágenes
	// del Markdown); la ruta es relativa a la carpeta de salida.
	Auxiliar func(ruta string, datos []byte) error
	// Leer es la única forma de leer recursos vinculados, logotipos o
	// perfiles: limita la lectura a las raíces autorizadas (RF-023).
	Leer func(ruta string, max int64) ([]byte, error)
}

// Dependencias de un documento: lo que, si cambia, obliga a regenerar su
// salida (RF-026).
type Dependencias struct {
	// Recursos vinculados, por ruta; se leen con Solicitud.Leer.
	Recursos []string
	// Estilos efectivos, en una serialización estable.
	Estilos []byte
}

// Exportador es el puerto hacia el motor de exportación de 011 (pintor y
// consolidados), que escribe otro equipo. 012 solo conoce esta interfaz;
// las pruebas usan un doble. Los errores de Generar con código de validación
// aparecen en el informe como motivo, sin texto libre (puede llevar rutas).
type Exportador interface {
	// Version del motor, parte de la huella incremental.
	Version() string
	// Formatos que el motor produce hoy.
	Formatos() []string
	// Dependencias de un documento para el formato pedido.
	Dependencias(ctx context.Context, s Solicitud) (Dependencias, error)
	// Generar escribe en w la salida y la describe. No debe escribir en
	// ningún otro sitio.
	Generar(ctx context.Context, s Solicitud, w io.Writer) (exporting.Informe, error)
}
