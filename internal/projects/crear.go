package projects

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"diagramas/internal/ids"
	"diagramas/internal/validation"
)

// Códigos de la creación y ampliación de proyectos (002, RF-020a a RF-020c).
const (
	CodigoCarpetaNoVacia = "PRY-CARPETA-NO-VACIA"
	CodigoNombreNoValido = "PRY-NOMBRE-NO-VALIDO"
	CodigoYaEsProyecto   = "PRY-YA-ES-PROYECTO"
	CodigoDestinoExiste  = "PRY-DESTINO-EXISTE"
)

// Archivo del manifiesto en la raíz del proyecto.
const ArchivoManifiesto = "manifest.json"

const (
	maxRecorridas = 200000
	maxOmitidos   = 1000
)

// NuevoManifiesto crea un manifiesto vacío con identificador propio.
func NuevoManifiesto(nombre string) (*Manifiesto, error) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" || !utf8.ValidString(nombre) || utf8.RuneCountInString(nombre) > maxNombre || strings.IndexFunc(nombre, unicode.IsControl) >= 0 {
		return nil, validation.Nuevo(CodigoNombreNoValido, nil)
	}
	return &Manifiesto{Formato: FormatoActual, Producto: VersionProducto, Proyecto: Proyecto{ID: ids.Nuevo(), Nombre: nombre}}, nil
}

// Candidato es un archivo que puede entrar en el manifiesto.
type Candidato struct{ Ruta, Tipo string }

// Omitido es una entrada que se queda fuera y por qué: enlace, ruta, tamano,
// duplicado, proyecto-anidado o sin-acceso.
type Omitido struct{ Ruta, Motivo string }

// Inventario de una carpeta sin manifiesto.
type Inventario struct {
	Documentos []Candidato
	Omitidos   []Omitido
}

// Inventariar lista los diagramas de una carpeta sin manifiesto, sin escribir
// nada ni seguir enlaces o uniones. tipo devuelve "" para lo que no es un
// diagrama. No recorre carpetas que empiezan por punto ni node_modules.
func Inventariar(raiz string, tipo func(ruta string) string, t Topes) (Inventario, error) {
	inv := Inventario{}
	info, err := os.Stat(raiz)
	if !filepath.IsAbs(raiz) || err != nil || !info.IsDir() {
		return inv, rutaNoValida("carpeta")
	}
	if _, err = os.Lstat(filepath.Join(raiz, ArchivoManifiesto)); err == nil {
		return inv, validation.Nuevo(CodigoYaEsProyecto, nil)
	}
	omitir := func(rel, motivo string) {
		if len(inv.Omitidos) < maxOmitidos {
			inv.Omitidos = append(inv.Omitidos, Omitido{Ruta: rel, Motivo: motivo})
		}
	}
	vistas := map[string]bool{}
	recorridas := 0
	var bytes int64
	// os.DirFS recorre también una raíz que sea un enlace elegido por el usuario.
	err = fs.WalkDir(os.DirFS(raiz), ".", func(rel string, d fs.DirEntry, errEntrada error) error {
		if rel == "." {
			return errEntrada
		}
		if recorridas++; recorridas > maxRecorridas {
			return tope("entradas")
		}
		if errEntrada != nil {
			omitir(rel, "sin-acceso")
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			omitir(rel, "enlace")
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") || strings.EqualFold(d.Name(), "node_modules") {
				return fs.SkipDir
			}
			if _, errAnidado := os.Lstat(filepath.Join(raiz, filepath.FromSlash(rel), ArchivoManifiesto)); errAnidado == nil {
				omitir(rel, "proyecto-anidado")
				return fs.SkipDir
			}
			return nil
		}
		clase := tipo(d.Name())
		if clase == "" || !d.Type().IsRegular() {
			return nil
		}
		if ValidarRuta(rel) != nil || comprobarTopesRuta(rel, t) != nil {
			omitir(rel, "ruta")
			return nil //nolint:nilerr // la entrada se informa como omitida
		}
		i, errInfo := d.Info()
		if errInfo != nil {
			omitir(rel, "sin-acceso")
			return nil //nolint:nilerr // la entrada se informa como omitida
		}
		if i.Size() > t.BytesEntrada {
			omitir(rel, "tamano")
			return nil
		}
		if vistas[clave(rel)] {
			omitir(rel, "duplicado")
			return nil
		}
		vistas[clave(rel)] = true
		if bytes += i.Size(); bytes > t.BytesTotales {
			return tope("bytes-totales")
		}
		if inv.Documentos = append(inv.Documentos, Candidato{Ruta: rel, Tipo: clase}); len(inv.Documentos) > t.Entradas {
			return tope("documentos")
		}
		return nil
	})
	if err != nil {
		if _, ok := err.(*validation.Error); ok { //nolint:errorlint // errores propios sin envolver
			return Inventario{}, err
		}
		return Inventario{}, rutaNoValida("lectura")
	}
	return inv, nil
}

// Destino resuelve una ruta relativa dentro del proyecto para escribir en ella
// y dice si ya hay un archivo. Rechaza el manifiesto y cualquier tramo que sea
// un enlace o no sea una carpeta: nada se escribe fuera del proyecto.
func Destino(raiz, rel string, t Topes) (string, bool, error) {
	if err := ValidarRuta(rel); err != nil {
		return "", false, err
	}
	if err := comprobarTopesRuta(rel, t); err != nil {
		return "", false, err
	}
	if clave(rel) == ArchivoManifiesto {
		return "", false, rutaNoValida("reservado")
	}
	abs := filepath.Join(raiz, filepath.FromSlash(rel))
	actual := raiz
	partes := strings.Split(rel, "/")
	for i, s := range partes {
		actual = filepath.Join(actual, s)
		info, err := os.Lstat(actual)
		if os.IsNotExist(err) {
			return abs, false, nil
		}
		if err != nil {
			return "", false, rutaNoValida("lectura")
		}
		if i < len(partes)-1 {
			if !info.IsDir() {
				return "", false, rutaNoValida("enlace")
			}
		} else if !info.Mode().IsRegular() {
			return "", false, rutaNoValida("tipo-de-entrada")
		}
	}
	return abs, true, nil
}
