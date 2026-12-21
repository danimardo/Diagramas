package claves

import (
	"fmt"
	"io"
)

// Informar muestra SOLO lo público: las claves públicas, los archivos y dónde
// se incrustan. Nunca el contenido de un archivo privado.
func Informar(w io.Writer, r Resultado) {
	fmt.Fprintf(w, "Claves generadas en %s\n\n", r.Carpeta)
	fmt.Fprintf(w, "POLÍTICA (firma diagramas-policy.json)\n  identificador:  %s\n  clave pública:  %s\n  archivo privado: %s   (NO SALE DE ESTA CARPETA)\n\n", r.Politica.ID, r.Politica.Base64, r.Politica.ArchivoPrivado)
	fmt.Fprintf(w, "ACTUALIZADOR (firma los instaladores)\n  clave pública:  %s\n  archivo privado: %s   (NO SALE DE ESTA CARPETA)\n\n", r.Actualizador.Base64, r.Actualizador.ArchivoPrivado)
	fmt.Fprintln(w, "DÓNDE PONER LAS CLAVES PÚBLICAS")
	fmt.Fprintf(w, "  Al empaquetar:  wails3 task instalador NODE=<node.exe> CLAVES_POLITICA=%s:%s CLAVE_ACTUALIZADOR=%s ...\n", r.Politica.ID, r.Politica.Base64, r.Actualizador.Base64)
	fmt.Fprintf(w, "  (equivale a -ldflags \"-X main.clavesPolitica=%s:%s -X main.claveActualizador=%s\")\n", r.Politica.ID, r.Politica.Base64, r.Actualizador.Base64)
	fmt.Fprintln(w, "  Los .pub de la carpeta se pueden compartir; los .key, no. Guarde una copia cifrada de los .key fuera de este equipo.")
	fmt.Fprintln(w, "  Pasos siguientes: docs/publicacion.md, sección «Claves de firma».")
}
