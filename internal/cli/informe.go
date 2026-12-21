package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"diagramas/internal/exporting"
)

// VersionInforme es la versión del esquema JSON. Los campos solo se añaden;
// un consumidor debe ignorar los que no conoce (contracts/cli.md).
const VersionInforme = 1

// ResultadoJSON es un resultado por documento y formato (RF-118).
type ResultadoJSON struct {
	Entrada string `json:"entrada"`
	Formato string `json:"formato,omitempty"`
	Destino string `json:"destino,omitempty"`
	Estado  string `json:"estado"`
	// Duracion en milisegundos.
	Duracion  int64    `json:"duracion"`
	Motivo    string   `json:"motivo,omitempty"`
	Perdidas  []string `json:"perdidas,omitempty"`
	Avisos    []string `json:"avisos,omitempty"`
	Omisiones []string `json:"omisiones,omitempty"`
}

// InformeLote (data-model.md). Las fechas son UTC (VAL-004).
type InformeLote struct {
	Version    int             `json:"version"`
	Inicio     string          `json:"inicio"`
	Fin        string          `json:"fin"`
	Resultados []ResultadoJSON `json:"resultados"`
	Resumen    map[string]int  `json:"resumen"`
	Codigo     int             `json:"codigo"`
}

// Estados del informe además de los de exporting.
const (
	EstadoOmitido = string(exporting.Omitido)
)

func nuevoInforme(inicio, fin time.Time, rs []ResultadoJSON, codigo int) InformeLote {
	resumen := map[string]int{}
	for _, r := range rs {
		resumen[r.Estado]++
	}
	return InformeLote{
		Version: VersionInforme, Inicio: inicio.UTC().Format(time.RFC3339), Fin: fin.UTC().Format(time.RFC3339),
		Resultados: rs, Resumen: resumen, Codigo: codigo,
	}
}

// codigoGlobal sigue la tabla de RF-118 sobre los estados del informe.
func codigoGlobal(rs []ResultadoJSON) int {
	decision := false
	for _, r := range rs {
		switch exporting.Estado(r.Estado) {
		case exporting.Fallido, exporting.Incompleto, exporting.Conflicto:
			return CodigoFallo
		case exporting.RequiereDecision:
			decision = true
		}
	}
	if decision {
		return CodigoDecision
	}
	return CodigoCorrecto
}

func escribirInforme(w io.Writer, inf InformeLote, enJSON bool) {
	if enJSON {
		b, _ := json.MarshalIndent(inf, "", "  ")
		_, _ = w.Write(append(b, '\n'))
		return
	}
	for _, r := range inf.Resultados {
		if r.Estado == string(exporting.Completo) {
			continue
		}
		linea := fmt.Sprintf("%s\t%s", r.Estado, r.Entrada)
		if r.Formato != "" {
			linea += "\t" + r.Formato
		}
		if r.Motivo != "" {
			linea += "\t" + r.Motivo
		}
		_, _ = fmt.Fprintln(w, linea)
	}
	var partes []string
	for _, e := range []exporting.Estado{exporting.Completo, exporting.Omitido, exporting.Incompleto, exporting.RequiereDecision, exporting.Conflicto, exporting.Fallido} {
		if n := inf.Resumen[string(e)]; n > 0 {
			partes = append(partes, fmt.Sprintf("%d %s", n, e))
		}
	}
	if len(partes) == 0 {
		partes = []string{"sin resultados"}
	}
	_, _ = fmt.Fprintf(w, "resumen: %s (código %d)\n", strings.Join(partes, ", "), inf.Codigo)
}

func jsonIndentado(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
