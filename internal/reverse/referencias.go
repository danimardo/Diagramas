package reverse

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"

	"diagramas/internal/validation"
)

// Códigos de la referencia guardada en el proyecto.
const (
	// CodigoReferenciaNoValida: el identificador del documento no sirve como
	// nombre de archivo del proyecto.
	CodigoReferenciaNoValida = "RI-REFERENCIA-NO-VALIDA"
	// CodigoReferenciaIlegible: el archivo no es una referencia legible.
	CodigoReferenciaIlegible = "RI-REFERENCIA-ILEGIBLE"
	// CodigoReferenciaPosterior: la referencia es de un formato más nuevo y
	// no se reescribe.
	CodigoReferenciaPosterior = "RI-REFERENCIA-POSTERIOR"
)

const (
	formatoReferencia  = "diagramas.importacion"
	versionReferencia  = 1
	carpetaReferencias = "ingenieria"
	maxReferencia      = 64 << 20
)

var reDocumento = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`)

// Referencias guarda en el proyecto (carpeta o paquete .diagramas) la
// importación que genera cada documento, en ingenieria/<documento>.json
// (decisión del promotor del 21-12-2026). Contiene nombres, estructura y, si
// se pidió, definiciones; nunca credenciales, cadena de conexión, servidor ni
// usuario: de la conexión solo se guarda su identificador local. os.Root
// impide salir de la raíz del proyecto.
type Referencias struct {
	raiz *os.Root
}

// NuevasReferencias usa la raíz del proyecto.
func NuevasReferencias(raiz *os.Root) *Referencias { return &Referencias{raiz: raiz} }

type archivoReferencia struct {
	Formato     string      `json:"formato"`
	Version     int         `json:"version"`
	DocumentoID string      `json:"documentoId"`
	ConexionID  string      `json:"conexionId"`
	Importacion Importacion `json:"importacion"`
}

func noValidaReferencia() error {
	return validation.Nuevo(CodigoReferenciaNoValida, map[string]string{"campo": "documentoId"})
}

func rutaReferencia(documento string) (string, error) {
	if !reDocumento.MatchString(documento) {
		return "", noValidaReferencia()
	}
	return carpetaReferencias + "/" + documento + ".json", nil
}

func (r *Referencias) leer(ruta string) (Registro, error) {
	f, err := r.raiz.Open(ruta)
	if err != nil {
		return Registro{}, err
	}
	defer f.Close()
	datos, err := io.ReadAll(io.LimitReader(f, maxReferencia+1))
	if err != nil {
		return Registro{}, err
	}
	var a archivoReferencia
	if len(datos) > maxReferencia || json.Unmarshal(datos, &a) != nil || a.Formato != formatoReferencia {
		return Registro{}, validation.Nuevo(CodigoReferenciaIlegible, nil)
	}
	if a.Version > versionReferencia {
		return Registro{}, validation.Nuevo(CodigoReferenciaPosterior, nil)
	}
	if a.Version < 1 || !reDocumento.MatchString(a.DocumentoID) {
		return Registro{}, validation.Nuevo(CodigoReferenciaIlegible, nil)
	}
	return Registro{DocumentoID: a.DocumentoID, ConexionID: a.ConexionID, Importacion: a.Importacion}, nil
}

// Cargar devuelve la referencia del documento. ok es false si no existe. El
// ProyectoID queda vacío: lo asigna quien conoce el proyecto abierto.
func (r *Referencias) Cargar(documento string) (Registro, bool, error) {
	ruta, err := rutaReferencia(documento)
	if err != nil {
		return Registro{}, false, err
	}
	reg, err := r.leer(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return Registro{}, false, nil
	}
	if err != nil {
		return Registro{}, false, err
	}
	if reg.DocumentoID != documento {
		return Registro{}, false, validation.Nuevo(CodigoReferenciaIlegible, nil)
	}
	return reg, true, nil
}

// Listar devuelve las referencias legibles, ordenadas por documento. Las
// dañadas o de formato posterior se omiten sin modificarlas.
func (r *Referencias) Listar() ([]Registro, error) {
	entradas, err := fs.ReadDir(r.raiz.FS(), carpetaReferencias)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Registro
	for _, e := range entradas {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || e.IsDir() {
			continue
		}
		if reg, ok, errC := r.Cargar(id); errC == nil && ok {
			out = append(out, reg)
		}
	}
	slices.SortFunc(out, func(a, b Registro) int { return strings.Compare(a.DocumentoID, b.DocumentoID) })
	return out, nil
}

// Guardar escribe la referencia en un temporal y la renombra. No pisa una
// referencia de formato posterior. La forma guardada no incluye el proyecto.
func (r *Referencias) Guardar(reg Registro) error {
	ruta, err := rutaReferencia(reg.DocumentoID)
	if err != nil {
		return err
	}
	if _, errC := r.leer(ruta); validation.Es(errC, CodigoReferenciaPosterior) {
		return errC
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err = enc.Encode(archivoReferencia{Formato: formatoReferencia, Version: versionReferencia, DocumentoID: reg.DocumentoID,
		ConexionID: reg.ConexionID, Importacion: reg.Importacion}); err != nil {
		return err
	}
	if err = r.raiz.MkdirAll(carpetaReferencias, 0o750); err != nil {
		return err
	}
	var sufijo [6]byte
	if _, err = rand.Read(sufijo[:]); err != nil {
		return err
	}
	tmp := carpetaReferencias + "/." + reg.DocumentoID + "." + hex.EncodeToString(sufijo[:]) + ".tmp"
	if err = r.raiz.WriteFile(tmp, b.Bytes(), 0o600); err != nil {
		return err
	}
	if err = r.raiz.Rename(tmp, ruta); err != nil {
		_ = r.raiz.Remove(tmp)
		return err
	}
	return nil
}

// Quitar borra la referencia del documento; no falla si no existe.
func (r *Referencias) Quitar(documento string) error {
	ruta, err := rutaReferencia(documento)
	if err != nil {
		return err
	}
	if err = r.raiz.Remove(ruta); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
