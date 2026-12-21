package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"diagramas/internal/policy"
	"diagramas/internal/policy/fetch"
	"diagramas/internal/validation"
)

// Politica es lo que la CLI necesita de la política de versión mínima de 016
// (A-8: contrato versionado que 012 consume).
type Politica interface {
	Guarda() *policy.Guarda
	Vigente() *policy.Vigente
	// Importar verifica y acepta un archivo de política con su .sig.
	Importar(ruta string) (policy.Vigente, error)
	// Refrescar descarga solo la política firmada (nunca la aplicación).
	Refrescar(ctx context.Context) (policy.Vigente, error)
}

// PoliticaGestor adapta policy.Gestor y policy/fetch a Politica.
type PoliticaGestor struct {
	Gestor *policy.Gestor
	// URL de la política publicada; vacía no permite refrescar.
	URL string
	// Cliente HTTP; nil usa el predeterminado de fetch.
	Cliente *http.Client
	Plazo   time.Duration
}

// Guarda devuelve la guarda compartida con el escritorio.
func (p *PoliticaGestor) Guarda() *policy.Guarda { return p.Gestor.Guarda() }

// Vigente devuelve la política vigente o nil.
func (p *PoliticaGestor) Vigente() *policy.Vigente { return p.Gestor.Vigente() }

// Importar lee ruta y ruta+".sig".
func (p *PoliticaGestor) Importar(ruta string) (policy.Vigente, error) {
	return p.Gestor.ImportarRuta(ruta, policy.OrigenImportada)
}

// Refrescar descarga y acepta la política (POL-SIN-RED si no hay dirección o
// red).
func (p *PoliticaGestor) Refrescar(ctx context.Context) (policy.Vigente, error) {
	if p.URL == "" {
		return policy.Vigente{}, validation.Nuevo(policy.CodigoSinRed, map[string]string{"motivo": "sin-direccion"})
	}
	datos, firma, err := fetch.Descargar(ctx, p.URL, fetch.Opciones{Cliente: p.Cliente, Plazo: p.Plazo})
	if err != nil {
		return policy.Vigente{}, err
	}
	return p.Gestor.Importar(datos, firma, policy.OrigenRed)
}

// operacionDe devuelve la operación que la guarda debe autorizar antes de
// atender la invocación, o "" si se atiende siempre (RF-120, T019): ayuda,
// versión, diagnóstico, `policy check` y `policy refresh`.
func operacionDe(inv *Invocacion) policy.Operacion {
	switch inv.Orden {
	case "export", "convert":
		return policy.OpConvertir
	case "policy":
		if inv.Subcomando == "import" {
			return policy.OpImportar
		}
	}
	return ""
}

// comprobarPolitica aplica la guarda antes de leer entradas o escribir
// salidas. Sin política (sin claves, RF-131) se permite el uso local.
func comprobarPolitica(env Entorno, inv *Invocacion) error {
	op := operacionDe(inv)
	if op == "" || env.Politica == nil {
		return nil
	}
	return env.Politica.Guarda().Permitir(op)
}

func ejecutarPolitica(ctx context.Context, env Entorno, inv *Invocacion) int {
	if env.Politica == nil {
		fallo(env, fmt.Errorf("no hay política de versión mínima en esta compilación"))
		return CodigoFallo
	}
	switch inv.Subcomando {
	case "check":
		e := env.Politica.Guarda().Estado()
		origen, emitida := "ninguno", "-"
		if v := env.Politica.Vigente(); v != nil {
			origen, emitida = string(v.Origen), v.Emitida.UTC().Format(time.RFC3339)
		}
		minima := e.Minima
		if minima == "" {
			minima = "-"
		}
		_, _ = fmt.Fprintf(env.Stdout, "modo: %s\nversion: %s\nminima: %s\norigen: %s\nemitida: %s\n", e.Modo, e.Version, minima, origen, emitida)
		return CodigoCorrecto
	case "import":
		v, err := env.Politica.Importar(inv.Entradas[0])
		if err != nil {
			fallo(env, err)
			return CodigoFallo
		}
		_, _ = fmt.Fprintf(env.Stdout, "política importada: minima %s, origen %s\n", v.Minima, v.Origen)
		return CodigoCorrecto
	default: // refresh
		v, err := env.Politica.Refrescar(ctx)
		if err != nil {
			fallo(env, err)
			return CodigoFallo
		}
		_, _ = fmt.Fprintf(env.Stdout, "política actualizada: minima %s, origen %s\n", v.Minima, v.Origen)
		return CodigoCorrecto
	}
}

// fallo escribe un error en la salida de errores con su código estable si lo
// tiene, sin rutas ni contenido.
func fallo(env Entorno, err error) {
	if e, ok := asValidacion(err); ok {
		_, _ = fmt.Fprintf(env.Stderr, "diagramas-cli: %s\n", e)
		return
	}
	_, _ = fmt.Fprintf(env.Stderr, "diagramas-cli: %v\n", err)
}

func asValidacion(err error) (*validation.Error, bool) { return errors.AsType[*validation.Error](err) }
