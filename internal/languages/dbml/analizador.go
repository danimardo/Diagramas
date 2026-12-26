package dbml

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"maps"
	"sync"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js"
	"diagramas/internal/engines/js/paquetes"
)

// Nombre del paquete JS y de su función (motores/js/entradas/dbml.js).
const (
	paqueteJS = "dbml"
	funcionJS = "analizarDbml"
	// VersionDBML es la versión de @dbml/core que fija motores/js/package.json.
	VersionDBML = "13.1.1"
	// capacidadCache: análisis recientes que se conservan, para que la
	// escena, los símbolos y las sugerencias de una misma revisión compartan
	// un único análisis (parsear 1.000 tablas cuesta unos 2,5 s, R-008 de 003).
	capacidadCache = 8
)

// Analizador ejecuta @dbml/core en el anfitrión JS de 003 y convierte su
// salida al modelo. Es seguro para uso concurrente; el anfitrión atiende las
// peticiones de una en una.
type Analizador struct {
	anf *js.Anfitrion

	mu    sync.Mutex
	cache []entradaCache // la más reciente al final
}

type entradaCache struct {
	huella [sha256.Size]byte
	modelo *Modelo
	diags  []diagrams.Diagnostico
}

// NuevoAnalizador registra el paquete DBML incrustado en el anfitrión. Falla
// si el anfitrión es nil o si el paquete no se generó (paquetes.ErrNoGenerado).
func NuevoAnalizador(anf *js.Anfitrion) (*Analizador, error) {
	if anf == nil {
		return nil, errors.New("dbml: anfitrión JS nulo")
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

// Analizar aplica los topes previos, ejecuta el analizador y devuelve el
// modelo, o nil y los diagnósticos si la fuente no compila. El modelo
// devuelto se comparte con la caché y no debe modificarse.
func (a *Analizador) Analizar(ctx context.Context, fuente string) (*Modelo, []diagrams.Diagnostico, error) {
	if err := TopesPrevios(fuente); err != nil {
		return nil, nil, err
	}
	huella := sha256.Sum256([]byte(fuente))
	if m, d, ok := a.buscar(huella); ok {
		return m, d, nil
	}
	entrada, err := json.Marshal(map[string]string{"fuente": fuente})
	if err != nil {
		return nil, nil, salidaNoValida()
	}
	salida, err := a.anf.Ejecutar(ctx, paqueteJS, funcionJS, entrada)
	if err != nil {
		return nil, nil, err
	}
	m, diags, err := Convertir(salida, fuente)
	if err != nil {
		return nil, nil, err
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
