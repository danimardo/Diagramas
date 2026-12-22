package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"diagramas/internal/validation"
)

// Códigos y motivos estables.
const (
	CodigoLecturaDenegada = "CLI-LECTURA-DENEGADA"
	CodigoRutaNoValida    = "CLI-RUTA-NO-VALIDA"
	CodigoDemasiado       = "CLI-ARCHIVO-DEMASIADO-GRANDE"
	MotivoEnlace          = "CLI-ENLACE-NO-SEGUIDO"
)

// Errores de lectura (RF-023): el mensaje no lleva rutas.
var (
	ErrLecturaDenegada = validation.Nuevo(CodigoLecturaDenegada, nil)
	ErrDemasiadoGrande = validation.Nuevo(CodigoDemasiado, nil)
)

// Raices son las raíces de lectura de una invocación (RF-023): las entradas
// y sus carpetas, las de --allow-read y las de la configuración administrada.
// Se leen siempre a través de os.Root, que impide salir de ellas por enlaces.
type Raices struct {
	abiertas []raiz
}

type raiz struct {
	real string
	root *os.Root
}

// NuevasRaices abre las raíces. Una entrada que es un archivo aporta su
// carpeta; una carpeta se aporta a sí misma. extra son --allow-read y las
// raíces administradas: deben existir y ser carpetas.
func NuevasRaices(entradas, extra []string) (*Raices, error) {
	r := &Raices{}
	for _, e := range entradas {
		// Una entrada que no se puede resolver no aporta raíz: fallará al
		// recorrerla, con su propio resultado.
		if dir, err := carpetaDe(e); err == nil {
			if err := r.abrir(dir); err != nil {
				_ = r.Cerrar()
				return nil, err
			}
		}
	}
	for _, e := range extra {
		if err := r.AnadirCarpeta(e); err != nil {
			_ = r.Cerrar()
			return nil, err
		}
	}
	return r, nil
}

// AnadirCarpeta añade una raíz de lectura: debe ser una carpeta existente.
func (r *Raices) AnadirCarpeta(ruta string) error {
	real, err := rutaSegura(ruta)
	if err != nil {
		return err
	}
	if st, err := os.Stat(real); err != nil || !st.IsDir() {
		return uso("%q no es una carpeta existente", filepath.Base(ruta))
	}
	return r.abrir(real)
}

func carpetaDe(entrada string) (string, error) {
	real, err := rutaSegura(entrada)
	if err != nil {
		return "", err
	}
	st, err := os.Stat(real)
	if err != nil {
		return "", validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "no-existe"})
	}
	if st.IsDir() {
		return real, nil
	}
	return filepath.Dir(real), nil
}

// rutaSegura valida y resuelve una ruta existente a su ruta real.
func rutaSegura(ruta string) (string, error) {
	if ruta == "" || strings.ContainsRune(ruta, 0) {
		return "", validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "vacia"})
	}
	if m := rutaNoValida(ruta); m != "" {
		return "", validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": m})
	}
	abs, err := filepath.Abs(ruta)
	if err != nil {
		return "", validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "absoluta"})
	}
	real, err := rutaReal(abs)
	if err != nil {
		return "", validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "no-existe"})
	}
	return real, nil
}

func (r *Raices) abrir(real string) error {
	if slices.ContainsFunc(r.abiertas, func(x raiz) bool { return iguales(x.real, real) }) {
		return nil
	}
	root, err := os.OpenRoot(real)
	if err != nil {
		return validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "raiz"})
	}
	r.abiertas = append(r.abiertas, raiz{real: real, root: root})
	return nil
}

// Cerrar libera las raíces.
func (r *Raices) Cerrar() error {
	var errs []error
	for _, x := range r.abiertas {
		errs = append(errs, x.root.Close())
	}
	r.abiertas = nil
	return errors.Join(errs...)
}

// Reales devuelve las rutas reales de las raíces.
func (r *Raices) Reales() []string {
	var rs []string
	for _, x := range r.abiertas {
		rs = append(rs, x.real)
	}
	return rs
}

func iguales(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }

// relativaDentro devuelve la ruta de real relativa a base si está dentro.
func relativaDentro(base, real string) (string, bool) {
	rel, err := filepath.Rel(base, real)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return rel, true
}

// Leer lee un archivo que debe estar, por su ruta real, dentro de alguna
// raíz, con un tope de bytes. Un enlace que sale de la raíz no autoriza
// leer su destino (CA-023).
func (r *Raices) Leer(ruta string, max int64) ([]byte, error) {
	real, err := rutaSegura(ruta)
	if err != nil {
		return nil, ErrLecturaDenegada
	}
	for _, x := range r.abiertas {
		rel, ok := relativaDentro(x.real, real)
		if !ok || rel == "." {
			continue
		}
		f, err := x.root.Open(rel)
		if err != nil {
			continue
		}
		defer func() { _ = f.Close() }()
		st, err := f.Stat()
		if err != nil || !st.Mode().IsRegular() {
			return nil, ErrLecturaDenegada
		}
		datos, err := io.ReadAll(io.LimitReader(f, max+1))
		if err != nil {
			return nil, ErrLecturaDenegada
		}
		if int64(len(datos)) > max {
			return nil, ErrDemasiadoGrande
		}
		return datos, nil
	}
	return nil, ErrLecturaDenegada
}

// Hallazgo es un documento encontrado.
type Hallazgo struct {
	// Ruta absoluta tal como se debe leer.
	Ruta string
	// Relativa a la entrada, con «/». Un archivo suelto es su nombre.
	Relativa string
	// Entrada de la línea de órdenes de la que sale.
	Entrada string
}

// Omision es algo del recorrido que no se procesa y se informa.
type Omision struct {
	Relativa string
	Motivo   string
}

// OpcionesRecorrido de RF-028.
type OpcionesRecorrido struct {
	Recursivo bool
	// Incluir: si no está vacía solo entran los archivos que casen.
	Incluir []string
	// Excluir: archivos y carpetas que casen; sus ramas no se recorren.
	Excluir []string
	// MaxProfundidad cuenta las carpetas por debajo de la entrada; 0 es solo
	// la propia carpeta y -1 no limita. Sin Recursivo no se baja.
	MaxProfundidad int
}

func casa(patrones []string, relativa string) bool {
	base := relativa
	if _, cola, ok := strings.CutLast(relativa, "/"); ok {
		base = cola
	}
	for _, p := range patrones {
		if ok, _ := filepath.Match(p, base); ok {
			return true
		}
		if ok, _ := filepath.Match(p, relativa); ok {
			return true
		}
	}
	return false
}

// Extensiones de los documentos que la CLI recorre en una carpeta.
var extensionesDocumento = []string{".dbml", ".mmd", ".mermaid", ".puml", ".plantuml", ".seq", ".bpmn"}

// EsDocumento indica si la extensión es de un documento que se recorre.
func EsDocumento(nombre string) bool {
	return slices.Contains(extensionesDocumento, strings.ToLower(filepath.Ext(nombre)))
}

// Recorrer devuelve los documentos de una entrada. Una entrada archivo se
// devuelve tal cual (la persona la pidió expresamente). En una carpeta no se
// siguen enlaces simbólicos, uniones ni puntos de montaje: se omiten y se
// informan (RF-028).
func Recorrer(entrada string, op OpcionesRecorrido) ([]Hallazgo, []Omision, error) {
	real, err := rutaSegura(entrada)
	if err != nil {
		return nil, nil, err
	}
	st, err := os.Stat(real)
	if err != nil {
		return nil, nil, validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "no-existe"})
	}
	if !st.IsDir() {
		return []Hallazgo{{Ruta: real, Relativa: filepath.Base(real), Entrada: entrada}}, nil, nil
	}
	root, err := os.OpenRoot(real)
	if err != nil {
		return nil, nil, validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "raiz"})
	}
	defer func() { _ = root.Close() }()
	sistema := root.FS()
	var hs []Hallazgo
	var om []Omision
	var bajar func(dir string, nivel int) error
	bajar = func(dir string, nivel int) error {
		es, err := fs.ReadDir(sistema, dir)
		if err != nil {
			return fmt.Errorf("no se pudo leer una carpeta de la entrada: %w", err)
		}
		for _, e := range es {
			rel := e.Name()
			if dir != "." {
				rel = dir + "/" + e.Name()
			}
			tipo := e.Type()
			switch {
			case tipo&(fs.ModeSymlink|fs.ModeIrregular) != 0:
				om = append(om, Omision{Relativa: rel, Motivo: MotivoEnlace})
			case casa(op.Excluir, rel):
				// excluido: no se recorre ni se informa como error
			case tipo.IsDir():
				if !op.Recursivo || (op.MaxProfundidad >= 0 && nivel >= op.MaxProfundidad) {
					continue
				}
				if err := bajar(rel, nivel+1); err != nil {
					return err
				}
			case tipo.IsRegular():
				if !EsDocumento(rel) || (len(op.Incluir) > 0 && !casa(op.Incluir, rel)) {
					continue
				}
				hs = append(hs, Hallazgo{Ruta: filepath.Join(real, filepath.FromSlash(rel)), Relativa: rel, Entrada: entrada})
			}
		}
		return nil
	}
	if err := bajar(".", 0); err != nil {
		return nil, nil, err
	}
	return hs, om, nil
}
