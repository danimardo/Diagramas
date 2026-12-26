package bpmn

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"sync"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js"
	"diagramas/internal/engines/js/paquetes"
)

// Nombre del paquete JS y de su función (motores/js/entradas/bpmn.js).
const (
	paqueteJS = "bpmn"
	funcionJS = "analizarBpmn"
	// VersionBPMN es la versión de bpmn-moddle que fija motores/js/package.json.
	VersionBPMN = "10.4.0"
	// capacidadCache: análisis recientes que comparten la escena, los
	// símbolos y la matriz de una misma revisión.
	capacidadCache = 8
)

// Analizador revisa la fuente en Go y, si es XML, ejecuta bpmn-moddle en el
// anfitrión JS de 003. Es seguro para uso concurrente.
type Analizador struct {
	anf *js.Anfitrion

	mu    sync.Mutex
	cache []entradaCache
}

type entradaCache struct {
	huella [sha256.Size]byte
	modelo *Modelo
	diags  []diagrams.Diagnostico
}

// NuevoAnalizador registra el paquete BPMN incrustado en el anfitrión. Falla
// si el anfitrión es nil o si el paquete no se generó (paquetes.ErrNoGenerado).
func NuevoAnalizador(anf *js.Anfitrion) (*Analizador, error) {
	if anf == nil {
		return nil, errors.New("bpmn: anfitrión JS nulo")
	}
	codigo, err := paquetes.Leer(paqueteJS)
	if err != nil {
		return nil, err
	}
	if err := anf.Registrar(paqueteJS, codigo); err != nil {
		return nil, err
	}
	return &Analizador{anf: anf}, nil
}

// FormatoDe distingue el XML (el primer carácter significativo es «<») de
// la sintaxis textual de Diagrams.
func FormatoDe(fuente string) Formato {
	s := strings.TrimLeft(strings.TrimPrefix(fuente, "\uFEFF"), " \t\r\n")
	if strings.HasPrefix(s, "<") {
		return FormatoXML
	}
	return FormatoTexto
}

// Analizar devuelve el modelo y sus diagnósticos, o nil y los diagnósticos
// si la fuente se rechaza o no se puede leer. El XML se revisa en Go antes
// de llegar a bpmn-moddle (R-001); la sintaxis textual se analiza solo en
// Go. El modelo devuelto se comparte con la caché y no debe modificarse.
func (a *Analizador) Analizar(ctx context.Context, fuente string) (*Modelo, []diagrams.Diagnostico, error) {
	huella := sha256.Sum256([]byte(fuente))
	if m, d, ok := a.buscar(huella); ok {
		return m, d, nil
	}
	var (
		m     *Modelo
		diags []diagrams.Diagnostico
	)
	if FormatoDe(fuente) == FormatoTexto {
		m, diags = DesdeTexto(fuente)
	} else {
		doc, d := Revisar(fuente)
		if d != nil {
			diags = []diagrams.Diagnostico{*d}
		} else {
			entrada, err := json.Marshal(map[string]string{"fuente": fuente})
			if err != nil {
				return nil, nil, salidaNoValida()
			}
			salida, err := a.anf.Ejecutar(ctx, paqueteJS, funcionJS, entrada)
			if err != nil {
				return nil, nil, err
			}
			m, diags, err = Convertir(salida, doc)
			if err != nil {
				return nil, nil, err
			}
		}
	}
	a.guardar(entradaCache{huella: huella, modelo: m, diags: diags})
	return m, clonarDiags(diags), nil
}

func (a *Analizador) buscar(h [sha256.Size]byte) (*Modelo, []diagrams.Diagnostico, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, e := range a.cache {
		if e.huella == h {
			return e.modelo, clonarDiags(e.diags), true
		}
	}
	return nil, nil, false
}

// EnMemoria dice cuántos análisis se conservan (002 T093, RF-088).
func (a *Analizador) EnMemoria() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.cache)
}

// Vaciar descarta los análisis conservados; se rehacen al pedirlos.
func (a *Analizador) Vaciar() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cache = nil
}

func (a *Analizador) guardar(e entradaCache) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.cache) >= capacidadCache {
		a.cache = append(a.cache[:0], a.cache[1:]...)
	}
	a.cache = append(a.cache, e)
}

func clonarDiags(ds []diagrams.Diagnostico) []diagrams.Diagnostico {
	out := make([]diagrams.Diagnostico, len(ds))
	for i, d := range ds {
		out[i] = d
		if d.Rango != nil {
			r := *d.Rango
			out[i].Rango = &r
		}
		if d.Parametros != nil {
			out[i].Parametros = maps.Clone(d.Parametros)
		}
	}
	return out
}
