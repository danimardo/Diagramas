package policy

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"

	"diagramas/internal/validation"
)

// Archivos de la copia local, en la carpeta de datos de la política. Esa
// carpeta no figura en la desinstalación selectiva de RF-079, de modo que la
// mínima sobrevive a una reinstalación (T028).
const (
	ArchivoPolitica = "diagramas-policy.json"
	sufijoFirma     = ".sig"
	archivoEstado   = "estado.json"
)

// Gestor une verificación, copia local y guarda. Es seguro para uso
// concurrente.
type Gestor struct {
	mu      sync.Mutex
	dir     string
	ver     *Verificador
	vigente *Vigente
	guarda  *Guarda
}

// AbrirGestor carga la última política válida de dir y la vuelve a verificar.
// Una copia que no verifica se descarta: sin política se permite el uso
// local (RF-131).
func AbrirGestor(dir string, ver *Verificador, version string) (*Gestor, error) {
	g := &Gestor{dir: dir, ver: ver, guarda: NuevaGuarda(version)}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	p, err := g.leer(filepath.Join(dir, ArchivoPolitica))
	if err != nil {
		return g, nil //nolint:nilerr // una copia ilegible o alterada equivale a no tener política
	}
	v, _ := Aceptar(nil, p, OrigenRed)
	if guardado, err := os.ReadFile(filepath.Join(dir, archivoEstado)); err == nil { //nolint:gosec // ruta propia
		var e Vigente
		if json.Unmarshal(guardado, &e) == nil && e.Hash == p.Hash {
			v.Origen = e.Origen
			v.Minima = mayor(v.Minima, e.Minima)
		}
	}
	g.vigente = &v
	g.guarda.FijarMinima(v.Minima)
	return g, nil
}

// Guarda devuelve la guarda compartida.
func (g *Gestor) Guarda() *Guarda { return g.guarda }

// Verificador devuelve el verificador de firmas.
func (g *Gestor) Verificador() *Verificador { return g.ver }

// Vigente devuelve una copia de la política vigente o nil.
func (g *Gestor) Vigente() *Vigente {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.vigente == nil {
		return nil
	}
	c := *g.vigente
	c.Avisos = append([]Aviso(nil), g.vigente.Avisos...)
	return &c
}

// Importar verifica, acepta y guarda una política. Un rechazo no cambia la
// vigente ni su mínima.
func (g *Gestor) Importar(datos, firma []byte, origen Origen) (Vigente, error) {
	p, err := g.ver.VerificarArchivos(datos, firma)
	if err != nil {
		return g.actual(), err
	}
	g.mu.Lock()
	nueva, err := Aceptar(g.vigente, p, origen)
	if err != nil {
		g.mu.Unlock()
		return nueva, err
	}
	if g.vigente != nil && nueva.Hash == g.vigente.Hash && nueva.Minima == g.vigente.Minima {
		g.mu.Unlock()
		return nueva, nil
	}
	if err := g.guardar(p, nueva); err != nil {
		actual := g.actualSinCerrojo()
		g.mu.Unlock()
		return actual, err
	}
	g.vigente = &nueva
	g.mu.Unlock()
	// Fuera del cerrojo: quien escucha a la guarda puede consultar Vigente.
	g.guarda.FijarMinima(nueva.Minima)
	return nueva, nil
}

// ImportarRuta lee ruta y ruta+".sig" con el tope de 256 KB e importa.
func (g *Gestor) ImportarRuta(ruta string, origen Origen) (Vigente, error) {
	datos, err := leerAcotado(ruta, MaxBytes)
	if err != nil {
		return g.actual(), err
	}
	firma, err := leerAcotado(ruta+sufijoFirma, MaxBytesFirma)
	if err != nil {
		if validation.Es(err, CodigoTamano) {
			err = validation.Nuevo(CodigoFirmaNoValida, nil)
		}
		return g.actual(), err
	}
	return g.Importar(datos, firma, origen)
}

func (g *Gestor) actual() Vigente {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.actualSinCerrojo()
}

func (g *Gestor) actualSinCerrojo() Vigente {
	if g.vigente == nil {
		return Vigente{}
	}
	return *g.vigente
}

func (g *Gestor) leer(ruta string) (Verificada, error) {
	datos, err := leerAcotado(ruta, MaxBytes)
	if err != nil {
		return Verificada{}, err
	}
	firma, err := leerAcotado(ruta+sufijoFirma, MaxBytesFirma)
	if err != nil {
		return Verificada{}, err
	}
	return g.ver.VerificarArchivos(datos, firma)
}

func (g *Gestor) guardar(p Verificada, v Vigente) error {
	estado, err := json.Marshal(v)
	if err != nil {
		return err
	}
	for nombre, datos := range map[string][]byte{ArchivoPolitica: p.Datos, ArchivoPolitica + sufijoFirma: p.Firma} {
		if err := escribirAtomico(filepath.Join(g.dir, nombre), datos); err != nil {
			return err
		}
	}
	return escribirAtomico(filepath.Join(g.dir, archivoEstado), estado)
}

// leerAcotado lee como mucho max bytes; si hay más devuelve POL-TAMAÑO sin
// leer el resto. Un archivo ausente o ilegible es POL-FORMATO.
func leerAcotado(ruta string, max int64) ([]byte, error) {
	f, err := os.Open(ruta) //nolint:gosec // ruta elegida por el usuario o propia; solo se lee con tope
	if err != nil {
		return nil, validation.Nuevo(CodigoFormato, nil)
	}
	defer func() { _ = f.Close() }()
	datos, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, validation.Nuevo(CodigoFormato, nil)
	}
	if int64(len(datos)) > max {
		return nil, validation.Nuevo(CodigoTamano, map[string]string{"maximo": "262144"})
	}
	return datos, nil
}

func escribirAtomico(ruta string, datos []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(ruta), ".pol-*")
	if err != nil {
		return err
	}
	nombre := tmp.Name()
	_, errW := tmp.Write(datos)
	errS := tmp.Sync()
	errC := tmp.Close()
	if err := errors.Join(errW, errS, errC); err != nil {
		_ = os.Remove(nombre)
		return err
	}
	if err := os.Rename(nombre, ruta); err != nil {
		_ = os.Remove(nombre)
		return err
	}
	return nil
}
