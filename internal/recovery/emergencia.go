package recovery

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"diagramas/internal/history"
	"diagramas/internal/validation"
)

// DocumentoEmergencia es el texto en memoria de un documento sin proteger.
type DocumentoEmergencia struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Texto  string `json:"-"`
}

type entradaIndice struct {
	ID      string `json:"id"`
	Nombre  string `json:"nombre"`
	Archivo string `json:"archivo"`
	SHA256  string `json:"sha256"`
}

const maxIndice = 4 << 20

// sanear convierte un nombre en un nombre de archivo seguro en Windows.
func sanear(nombre string) string {
	var b strings.Builder
	for _, r := range nombre {
		if r < 0x20 || strings.ContainsRune(`<>:"/\|?*`, r) {
			r = '_'
		}
		b.WriteRune(r)
	}
	s := strings.TrimRight(b.String(), ". ")
	for utf8.RuneCountInString(s) > 100 {
		_, n := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-n]
	}
	if s == "" {
		s = "documento"
	}
	return s
}

// CopiaEmergencia escribe los documentos en una carpeta nueva dentro de dir,
// otra ubicación elegida por el usuario, con un índice de huellas para
// recuperarlos después (RF-008, CA-008). No usa SQLite.
func CopiaEmergencia(dir string, docs []DocumentoEmergencia, ahora time.Time) (string, error) {
	if !filepath.IsAbs(dir) {
		return "", validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "emergencia"})
	}
	base := filepath.Join(dir, "diagramas-emergencia-"+ahora.UTC().Format("20060102T150405Z"))
	carpeta := base
	for i := 2; ; i++ {
		err := os.Mkdir(carpeta, 0o750)
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrExist) || i > 100 {
			return "", err
		}
		carpeta = fmt.Sprintf("%s-%d", base, i)
	}
	indice := make([]entradaIndice, 0, len(docs))
	for i, d := range docs {
		archivo := fmt.Sprintf("%02d-%s", i+1, sanear(d.Nombre))
		if err := EscribirSeguro(filepath.Join(carpeta, archivo), []byte(d.Texto)); err != nil {
			return carpeta, err
		}
		indice = append(indice, entradaIndice{ID: d.ID, Nombre: d.Nombre, Archivo: archivo, SHA256: history.Huella([]byte(d.Texto))})
	}
	datos, err := json.MarshalIndent(indice, "", "  ")
	if err != nil {
		return carpeta, err
	}
	// El índice va al final: sin índice, la copia está incompleta.
	return carpeta, EscribirSeguro(filepath.Join(carpeta, "indice.json"), datos)
}

// LeerEmergencia recupera una copia de emergencia y comprueba sus huellas.
func LeerEmergencia(carpeta string) ([]DocumentoEmergencia, error) {
	danada := validation.Nuevo(CodigoCopiaDanada, nil)
	datos, err := os.ReadFile(filepath.Join(carpeta, "indice.json")) //nolint:gosec // carpeta elegida por el usuario
	if err != nil || len(datos) > maxIndice {
		return nil, danada
	}
	var indice []entradaIndice
	if validation.DecodificarEstricto(datos, &indice, maxIndice) != nil {
		return nil, danada
	}
	docs := make([]DocumentoEmergencia, 0, len(indice))
	for _, e := range indice {
		if e.Archivo != filepath.Base(e.Archivo) || !filepath.IsLocal(e.Archivo) {
			return nil, danada
		}
		texto, err := os.ReadFile(filepath.Join(carpeta, e.Archivo)) //nolint:gosec // nombre local comprobado
		if err != nil || history.Huella(texto) != e.SHA256 {
			return nil, danada
		}
		docs = append(docs, DocumentoEmergencia{ID: e.ID, Nombre: e.Nombre, Texto: string(texto)})
	}
	return docs, nil
}
