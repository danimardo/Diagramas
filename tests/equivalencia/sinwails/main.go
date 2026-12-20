// Binario de prueba sin Wails para la equivalencia de 003 (T016, RF-103).
//
// La CLI de 012 aún no existe. Este programa hace su papel en la prueba: solo
// usa internal/ (planificador, anfitrión JS y los motores de DBML, secuencias, Mermaid y BPMN), sin services ni
// Wails, y produce la escena de cada archivo del corpus por el mismo camino
// que RenderizadoService (rendering.Planificador → diagrams.Motor). Escribe
// en stdout una lista JSON de forma.Resultado. No forma parte del producto.
//
// Uso: sinwails ARCHIVO...
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js"
	"diagramas/internal/languages/bpmn"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/languages/mermaid"
	"diagramas/internal/languages/sequence/adaptador"
	"diagramas/internal/rendering"
	"diagramas/tests/equivalencia/forma"
)

const esperaMaxima = time.Minute

func main() {
	if err := ejecutar(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sinwails:", err)
		os.Exit(1)
	}
}

func ejecutar(archivos []string, salida io.Writer) error {
	if len(archivos) == 0 {
		return errors.New("uso: sinwails ARCHIVO [ARCHIVO]")
	}
	anf := js.Nuevo(js.Opciones{BuscarEnPATH: true})
	defer func() { _ = anf.Cerrar() }()
	an, err := dbml.NuevoAnalizador(anf)
	if err != nil {
		return fmt.Errorf("analizador DBML: %w", err)
	}
	mm, err := mermaid.NuevoAnalizador(anf)
	if err != nil {
		return fmt.Errorf("analizador Mermaid: %w", err)
	}
	ab, err := bpmn.NuevoAnalizador(anf)
	if err != nil {
		return fmt.Errorf("analizador BPMN: %w", err)
	}
	// Los mismos motores que registra main.go.
	plan := rendering.Nuevo(adaptador.NuevoMotor(), dbml.NuevoMotor(an), mermaid.NuevoMotor(mm), bpmn.NuevoMotor(ab))
	defer plan.Cerrar()
	listo := make(chan string, 1)
	plan.AlTerminar(func(_ string, _ int64, op string) {
		select {
		case listo <- op:
		default: // el bucle de espera también consulta periódicamente
		}
	})

	resultados := make([]forma.Resultado, 0, len(archivos))
	for i, ruta := range archivos {
		l, ok := forma.Lenguaje(ruta)
		if !ok {
			return fmt.Errorf("%s: lenguaje sin motor", ruta)
		}
		fuente, err := os.ReadFile(ruta) //nolint:gosec // rutas del corpus que pasa la prueba
		if err != nil {
			return err
		}
		doc := fmt.Sprintf("doc-%d", i)
		plan.FijarRevision(doc, forma.Revision)
		id, err := plan.Solicitar(diagrams.SolicitudEscena{DocumentoID: doc, Revision: forma.Revision, Lenguaje: l, Fuente: forma.Texto(ruta, fuente)})
		if err != nil {
			return fmt.Errorf("%s: %w", ruta, err)
		}
		r, err := esperar(plan, listo, id)
		if err != nil {
			return fmt.Errorf("%s: %w", ruta, err)
		}
		f, err := forma.Formar(ruta, r)
		if err != nil {
			return fmt.Errorf("%s: %w", ruta, err)
		}
		resultados = append(resultados, f)
	}
	enc := json.NewEncoder(salida)
	enc.SetEscapeHTML(false)
	return enc.Encode(resultados)
}

// esperar al aviso de la operación. Un resultado sin escena (fuente no
// válida) no se aplica a la revisión vigente con escena y no avisa, así que
// también se consulta el resultado periódicamente.
func esperar(plan *rendering.Planificador, listo <-chan string, id string) (diagrams.ResultadoEscena, error) {
	limite := time.After(esperaMaxima)
	tic := time.NewTicker(20 * time.Millisecond)
	defer tic.Stop()
	for {
		select {
		case <-listo:
		case <-tic.C:
		case <-limite:
			return diagrams.ResultadoEscena{}, errors.New("la escena no llegó a tiempo")
		}
		r, terminada, err := plan.Resultado(id)
		if err != nil {
			return diagrams.ResultadoEscena{}, err
		}
		if terminada {
			return r, nil
		}
	}
}
