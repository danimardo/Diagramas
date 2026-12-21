package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"diagramas/internal/exporting"
)

// dobleExportador es el doble del puerto Exportador con el que se prueba la
// CLI sin el motor de 011. Escribe un contenido que depende de la fuente, del
// formato y de las propiedades, para que las pruebas incrementales detecten
// qué se regeneró.
type dobleExportador struct {
	mu       sync.Mutex
	version  string
	formatos []string
	// fallar: «relativa|formato» → error.
	fallar map[string]error
	// parcial, decision y legibilidad: «relativa|formato» → informe.
	parcial, decision, ilegible map[string]bool
	perdidas                    map[string][]string
	// recursos por relativa.
	recursos map[string][]string
	// parcialAntesDeFallar escribe bytes antes de devolver el error.
	escribirAntes bool
	llamadas      []string
	esperar       time.Duration
	tras          func(clave string)
}

func nuevoDoble() *dobleExportador {
	return &dobleExportador{version: "motor-1", formatos: FormatosExport}
}

func (d *dobleExportador) Version() string    { return d.version }
func (d *dobleExportador) Formatos() []string { return d.formatos }

func (d *dobleExportador) Dependencias(_ context.Context, s Solicitud) (Dependencias, error) {
	return Dependencias{Recursos: d.recursos[s.Documento.Relativa], Estilos: []byte("estilos-1")}, nil
}

func (d *dobleExportador) Generar(ctx context.Context, s Solicitud, w io.Writer) (exporting.Informe, error) {
	clave := s.Documento.Relativa + "|" + s.Formato
	d.mu.Lock()
	d.llamadas = append(d.llamadas, clave)
	d.mu.Unlock()
	if d.esperar > 0 {
		select {
		case <-time.After(d.esperar):
		case <-ctx.Done():
		}
	}
	if d.tras != nil {
		d.tras(clave)
	}
	if err := d.fallar[clave]; err != nil {
		if d.escribirAntes {
			_, _ = io.WriteString(w, "contenido a medias")
		}
		return exporting.Informe{}, err
	}
	// Los recursos se leen por la función acotada de la CLI.
	var rec strings.Builder
	for _, r := range d.recursos[s.Documento.Relativa] {
		b, err := s.Leer(r, 1<<20)
		if err != nil {
			return exporting.Informe{}, err
		}
		rec.Write(b)
	}
	fmt.Fprintf(w, "%s|%s|%s|%s|%s|%s", s.Formato, s.Documento.Fuente, rec.String(), s.Propiedades["theme"], s.Propiedades["dpi"], d.version)
	return exporting.Informe{
		Incompleto:       d.parcial[clave],
		Ilegible:         d.ilegible[clave],
		RequiereDecision: d.decision[clave],
		Motivo:           map[bool]string{true: "SEQ-PERDIDAS"}[d.decision[clave]],
		Omisiones:        d.perdidas[clave],
	}, nil
}

var errMotor = errors.New("el motor falló")

// crearDocumentos escribe n documentos DBML en dir y devuelve sus rutas.
func crearDocumentos(dir string, n int) []string {
	_ = os.MkdirAll(dir, 0o750)
	var rs []string
	for i := range n {
		r := filepath.Join(dir, fmt.Sprintf("d%03d.dbml", i))
		_ = os.WriteFile(r, fmt.Appendf(nil, "Table t%d { id int }", i), 0o600)
		rs = append(rs, r)
	}
	return rs
}
