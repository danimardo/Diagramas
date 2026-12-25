package projects

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"diagramas/internal/validation"
)

// Informe de un paquete válido.
type Informe struct {
	Manifiesto *Manifiesto
	Rutas      []string
	Bytes      int64
}

func ilegiblePaquete(motivo string) error {
	return validation.Nuevo(CodigoPaqueteIlegible, map[string]string{"motivo": motivo})
}

// comprobarEntradas valida nombres, tipos y tamaños declarados sin
// descomprimir nada.
func comprobarEntradas(archivos []*zip.File, t Topes) ([]string, error) {
	if len(archivos) > t.Entradas {
		return nil, tope("entradas")
	}
	vistos := map[string]bool{}
	var rutas []string
	var declarado uint64
	for _, f := range archivos {
		nombre := f.Name
		dir := strings.HasSuffix(nombre, "/") && f.Mode().IsDir()
		if dir {
			nombre = strings.TrimSuffix(nombre, "/")
		}
		if err := ValidarRuta(nombre); err != nil {
			return nil, err
		}
		if !dir && !f.Mode().IsRegular() {
			return nil, rutaNoValida("tipo-de-entrada")
		}
		if err := comprobarTopesRuta(nombre, t); err != nil {
			return nil, err
		}
		if vistos[clave(nombre)] {
			return nil, validation.Nuevo(CodigoDuplicado, map[string]string{"campo": "ruta"})
		}
		vistos[clave(nombre)] = true
		if f.UncompressedSize64 > uint64(t.BytesEntrada) { //nolint:gosec // topes positivos
			return nil, tope("bytes-entrada")
		}
		declarado += f.UncompressedSize64
		if declarado > uint64(t.BytesTotales) { //nolint:gosec // topes positivos
			return nil, tope("bytes-totales")
		}
		rutas = append(rutas, f.Name)
	}
	return rutas, nil
}

// contador cuenta los bytes realmente descomprimidos de una entrada y del
// paquete, sin fiarse del encabezado (T036).
type contador struct {
	t         Topes
	total     int64
	entrada   int64
	comprimid int64
}

func (c *contador) copiar(dst io.Writer, f *zip.File) error {
	r, err := f.Open()
	if err != nil {
		return ilegiblePaquete("entrada")
	}
	defer func() { _ = r.Close() }()                      // lectura
	c.entrada, c.comprimid = 0, int64(f.CompressedSize64) //nolint:gosec // tamaño de zip acotado por el archivo
	buf := make([]byte, 32<<10)
	for {
		n, errLeer := r.Read(buf)
		c.entrada += int64(n)
		c.total += int64(n)
		switch {
		case c.entrada > c.t.BytesEntrada:
			return tope("bytes-entrada")
		case c.total > c.t.BytesTotales:
			return tope("bytes-totales")
		case c.entrada > c.t.UmbralProporcion && c.entrada > c.t.Proporcion*max(c.comprimid, 1):
			return tope("proporcion")
		}
		if n > 0 {
			if _, err = dst.Write(buf[:n]); err != nil {
				return err
			}
		}
		if errors.Is(errLeer, io.EOF) {
			return nil
		}
		if errLeer != nil {
			return ilegiblePaquete("datos")
		}
	}
}

type limite struct {
	b   []byte
	max int64
}

func (l *limite) Write(p []byte) (int, error) {
	if int64(len(l.b)+len(p)) > l.max {
		return 0, tope("manifiesto")
	}
	l.b = append(l.b, p...)
	return len(p), nil
}

// ValidarPaquete valida un paquete completo antes de extraerlo: nombres,
// tipos, duplicados, topes declarados y reales, y el manifiesto (RF-097).
func ValidarPaquete(r io.ReaderAt, tamano int64, t Topes) (*Informe, error) {
	z, err := zip.NewReader(r, tamano)
	if err != nil {
		return nil, ilegiblePaquete("zip")
	}
	rutas, err := comprobarEntradas(z.File, t)
	if err != nil {
		return nil, err
	}
	c := &contador{t: t}
	var manifiesto *limite
	for _, f := range z.File {
		if f.Mode().IsDir() {
			continue
		}
		destino := io.Discard
		if f.Name == "manifest.json" {
			manifiesto = &limite{max: t.BytesManifiesto}
			destino = manifiesto
		}
		if err = c.copiar(destino, f); err != nil {
			return nil, err
		}
	}
	if manifiesto == nil {
		return nil, ilegible("sin-manifiesto")
	}
	m, err := LeerManifiesto(manifiesto.b)
	if err != nil {
		return nil, err
	}
	return &Informe{Manifiesto: m, Rutas: rutas, Bytes: c.total}, nil
}

func abrirZip(ruta string, t Topes) (*os.File, *zip.Reader, *Informe, error) {
	f, err := os.Open(ruta) //nolint:gosec // ruta elegida por el usuario
	if err != nil {
		return nil, nil, nil, rutaNoValida("paquete")
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, nil, nil, rutaNoValida("paquete")
	}
	inf, err := ValidarPaquete(f, info.Size(), t)
	if err != nil {
		_ = f.Close()
		return nil, nil, nil, err
	}
	z, err := zip.NewReader(f, info.Size())
	if err != nil {
		_ = f.Close()
		return nil, nil, nil, ilegiblePaquete("zip")
	}
	return f, z, inf, nil
}

func noExiste(ruta string) error {
	if _, err := os.Lstat(ruta); !errors.Is(err, fs.ErrNotExist) {
		return rutaNoValida("destino-existe")
	}
	return nil
}

// ExtraerPaquete valida el paquete y lo extrae en una carpeta temporal junto
// al destino, que solo se renombra al terminar. destino no debe existir.
func ExtraerPaquete(paquete, destino string, t Topes) error {
	if err := noExiste(destino); err != nil {
		return err
	}
	f, z, _, err := abrirZip(paquete, t)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }() // lectura
	tmp, err := os.MkdirTemp(filepath.Dir(destino), "."+filepath.Base(destino)+"-*.tmp")
	if err != nil {
		return rutaNoValida("destino")
	}
	if err = extraerEn(z, tmp, t); err != nil {
		_ = os.RemoveAll(tmp) // temporal propio, incompleto
		return err
	}
	if err = os.Rename(tmp, destino); err != nil {
		_ = os.RemoveAll(tmp) // temporal propio
		return rutaNoValida("destino")
	}
	return nil
}

func extraerEn(z *zip.Reader, raiz string, t Topes) error {
	c := &contador{t: t}
	for _, e := range z.File {
		nombre := strings.TrimSuffix(e.Name, "/")
		ruta := filepath.Join(raiz, filepath.FromSlash(nombre))
		if rel, err := filepath.Rel(raiz, ruta); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return rutaNoValida("fuera")
		}
		if e.Mode().IsDir() {
			if err := os.MkdirAll(ruta, 0o750); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
			return err
		}
		out, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // ruta validada dentro del temporal
		if err != nil {
			return err
		}
		err = c.copiar(out, e)
		if errCerrar := out.Close(); err == nil {
			err = errCerrar
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// Empaquetar convierte una carpeta en paquete copiando sus entradas, así que
// conserva los identificadores (R-003). destino no debe existir. transformar
// permite sustituir u omitir entradas en el paquete sin tocar la carpeta.
func Empaquetar(carpeta, destino string, t Topes, transformar ...Transformacion) error {
	if err := noExiste(destino); err != nil {
		return err
	}
	if _, err := AbrirCarpeta(carpeta); err != nil {
		return err
	}
	var rutas []string
	err := filepath.WalkDir(carpeta, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ruta == carpeta {
			return nil
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			return rutaNoValida("tipo-de-entrada")
		}
		rel, err := filepath.Rel(carpeta, ruta)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if err = ValidarRuta(rel); err != nil {
			return err
		}
		if err = comprobarTopesRuta(rel, t); err != nil {
			return err
		}
		if d.IsDir() {
			rel += "/"
		}
		rutas = append(rutas, rel)
		return nil
	})
	if err != nil {
		if _, ok := errors.AsType[*validation.Error](err); ok {
			return err
		}
		return rutaNoValida("carpeta")
	}
	if len(rutas) > t.Entradas {
		return tope("entradas")
	}
	tmp, err := os.CreateTemp(filepath.Dir(destino), "."+filepath.Base(destino)+"-*.tmp")
	if err != nil {
		return rutaNoValida("destino")
	}
	if err = escribirZip(tmp, carpeta, rutas, transformar); err == nil {
		err = tmp.Sync()
	}
	if errCerrar := tmp.Close(); err == nil {
		err = errCerrar
	}
	if err == nil {
		// Se verifica el paquete escrito antes de darlo por bueno.
		var f *os.File
		if f, _, _, err = abrirZip(tmp.Name(), t); err == nil {
			_ = f.Close()
			err = os.Rename(tmp.Name(), destino)
		}
	}
	if err != nil {
		_ = os.Remove(tmp.Name()) // temporal propio
		return err
	}
	return nil
}

// Transformacion decide qué se empaqueta de un archivo: datos sustituye su
// contenido (nil lo copia tal cual) y omitir lo deja fuera.
type Transformacion func(rel string, leer func() ([]byte, error)) (datos []byte, omitir bool, err error)

func transformada(carpeta, rel string, transformar []Transformacion) (datos []byte, omitir bool, err error) {
	leer := func() ([]byte, error) {
		return os.ReadFile(filepath.Join(carpeta, filepath.FromSlash(rel))) //nolint:gosec // ruta validada dentro de la carpeta
	}
	for _, f := range transformar {
		if datos, omitir, err = f(rel, leer); err != nil || omitir || datos != nil {
			break
		}
	}
	return datos, omitir, err
}

func escribirZip(w io.Writer, carpeta string, rutas []string, transformar []Transformacion) error {
	z := zip.NewWriter(w)
	for _, rel := range rutas {
		if strings.HasSuffix(rel, "/") {
			if _, err := z.Create(rel); err != nil {
				return err
			}
			continue
		}
		info, err := os.Lstat(filepath.Join(carpeta, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		h, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		h.Name, h.Method = rel, zip.Deflate
		datos, omitir, err := transformada(carpeta, rel, transformar)
		if err != nil {
			return err
		}
		if omitir {
			continue
		}
		dst, err := z.CreateHeader(h)
		if err != nil {
			return err
		}
		if datos != nil {
			if _, err = dst.Write(datos); err != nil {
				return err
			}
			continue
		}
		src, err := os.Open(filepath.Join(carpeta, filepath.FromSlash(rel))) //nolint:gosec // ruta validada dentro de la carpeta
		if err != nil {
			return err
		}
		_, err = io.Copy(dst, src)
		_ = src.Close() // lectura
		if err != nil {
			return err
		}
	}
	return z.Close()
}
