package mermaid

import (
	"regexp"

	"diagramas/internal/diagrams"
)

// Códigos de los avisos de mermaid traducidos (contracts/adaptador.md,
// RF-115). Cada caso de CA-115 tiene el suyo.
const (
	// CodigoConfiguracionInsegura: una directiva o el frontmatter intentan
	// cambiar una clave reservada al integrador (CONFIG_SECURE_KEY) o
	// darle un valor inseguro; se ignora.
	CodigoConfiguracionInsegura = "MMD-CONFIGURACION-INSEGURA"
	// CodigoEnlaceRechazado: enlace no relativo, `javascript:` o destino no
	// admitido (URL_REFUSED de enlace, LINK_TARGET_DROPPED).
	CodigoEnlaceRechazado = "MMD-ENLACE-RECHAZADO"
	// CodigoClickIgnorado: `click … call` o `callback` (CALLBACK_IGNORED).
	CodigoClickIgnorado = "MMD-CLICK-IGNORADO"
	// CodigoHTMLIgnorado: HTML en una etiqueta, que se muestra como texto
	// (HTML_NOT_RENDERED).
	CodigoHTMLIgnorado = "MMD-HTML-IGNORADO"
	// CodigoRecursoRemoto: imagen externa rechazada (URL_REFUSED de imagen).
	CodigoRecursoRemoto = "MMD-RECURSO-REMOTO"
	// CodigoSintaxis: mermaid rechaza la fuente (SYNTAX o SEMANTIC).
	CodigoSintaxis = "MMD-SINTAXIS"
	// CodigoAviso: cualquier otro aviso de mermaid, con su código en el
	// parámetro «aviso». Decidido por delegación (ejecucion.md, T007).
	CodigoAviso = "MMD-AVISO"
)

// traducciones de AvisoBiblioteca.codigo (data-model.md) a códigos MMD-.
var traducciones = map[string]string{
	"CONFIG_SECURE_KEY":   CodigoConfiguracionInsegura,
	"CONFIG_UNSAFE_VALUE": CodigoConfiguracionInsegura,
	"SECURITY_LEVEL":      CodigoConfiguracionInsegura,
	"URL_REFUSED":         CodigoEnlaceRechazado,
	"LINK_TARGET_DROPPED": CodigoEnlaceRechazado,
	"CALLBACK_IGNORED":    CodigoClickIgnorado,
	"HTML_NOT_RENDERED":   CodigoHTMLIgnorado,
}

var (
	reCodigoMermaid = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)
	reClave         = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9.]{0,63}$`)
)

func codigoMermaid(c string) bool { return reCodigoMermaid.MatchString(c) }

// traducirAviso convierte un aviso de mermaid en un diagnóstico de
// advertencia semántica: la construcción se ignora y el resto se dibuja.
// Un aviso que el paquete no pudo localizar se señala en la cabecera. Solo
// entran en los parámetros el código de mermaid y la clave de
// configuración, si tienen forma de identificador.
func traducirAviso(a avisoJS, fuente string, cab diagrams.Rango) diagrams.Diagnostico {
	codigo, ok := traducciones[a.Codigo]
	if a.Codigo == "URL_REFUSED" && a.Variante == "imagen" {
		codigo = CodigoRecursoRemoto
	}
	d := diagrams.Diagnostico{Codigo: codigo, Gravedad: diagrams.Advertencia, Clase: diagrams.Semantica, Rango: rangoEn(a.Rango, fuente, cab)}
	switch {
	case !ok:
		d.Codigo = CodigoAviso
		if codigoMermaid(a.Codigo) {
			d.Parametros = map[string]string{"aviso": a.Codigo}
		}
	case codigo == CodigoConfiguracionInsegura && reClave.MatchString(a.Clave):
		d.Parametros = map[string]string{"clave": a.Clave}
	}
	return d
}
