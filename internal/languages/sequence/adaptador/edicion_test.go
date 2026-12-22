package adaptador

import (
	"strings"
	"testing"

	"diagramas/internal/languages/sequence"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// T015: cambiar la etiqueta es una edición mínima. Fuera del rango de la
// declaración la fuente queda idéntica byte a byte y el modelo solo cambia
// en esa etiqueta.
func TestCambiarEtiquetaEdicionMinima(t *testing.T) {
	t.Parallel()
	casos := []struct {
		archivo, alias string
		sintaxis       sequence.Sintaxis
	}{
		{"participantes.seq", "W", sequence.SintaxisDiagrams},
		{"participantes.seq", "A", sequence.SintaxisDiagrams},
		{"participantes.mmd", "W", sequence.SintaxisMermaid},
		{"tipos-participante.mmd", "D", sequence.SintaxisMermaid},
		{"participantes.puml", "W", sequence.SintaxisPlantUML},
		{"participantes.puml", "A", sequence.SintaxisPlantUML},
		{"estilos.puml", "A", sequence.SintaxisPlantUML},
	}
	for _, c := range casos {
		fuente := corpus(t, c.archivo)
		cambios, err := CambiarEtiqueta(fuente, c.sintaxis, c.alias, "Nueva: etiqueta")
		if err != nil {
			t.Fatalf("%s %s: %v", c.archivo, c.alias, err)
		}
		if len(cambios) != 1 {
			t.Fatalf("%s: cambios %+v", c.archivo, cambios)
		}
		ch := cambios[0]
		nuevo, err := text.Reemplazar(fuente, ch.Desde, ch.Hasta, ch.Texto)
		if err != nil {
			t.Fatal(err)
		}
		ini, _ := text.BytesDesdeUTF16(fuente, ch.Desde)
		fin, _ := text.BytesDesdeUTF16(fuente, ch.Hasta)
		if !strings.HasPrefix(nuevo, fuente[:ini]) || !strings.HasSuffix(nuevo, fuente[fin:]) || strings.Contains(fuente[ini:fin], "\n") {
			t.Fatalf("%s: la edición sale de la declaración: %+v", c.archivo, ch)
		}
		antes := Analizar(fuente, c.sintaxis).Secuencia
		r := Analizar(nuevo, c.sintaxis)
		if r.TieneErrores() {
			t.Fatalf("%s: %q %+v", c.archivo, nuevo, r.Diagnosticos)
		}
		despues := r.Secuencia
		if despues.Participante(c.alias).Texto() != "Nueva: etiqueta" {
			t.Fatalf("%s: etiqueta %q en\n%s", c.archivo, despues.Participante(c.alias).Texto(), nuevo)
		}
		antes.Participante(c.alias).Etiqueta = "Nueva: etiqueta"
		if sequence.Resumen(antes) != sequence.Resumen(despues) {
			t.Fatalf("%s: el modelo cambió más allá de la etiqueta:\n%s\n%s", c.archivo, sequence.Resumen(antes), sequence.Resumen(despues))
		}
		if antes.Participante(c.alias).Color != despues.Participante(c.alias).Color {
			t.Fatalf("%s: se perdió el color", c.archivo)
		}
	}
}

func TestCambiarEtiquetaRechazos(t *testing.T) {
	t.Parallel()
	fuente := corpus(t, "participantes.seq")
	if _, err := CambiarEtiqueta(fuente, sequence.SintaxisDiagrams, "B", "x"); !validation.Es(err, CodigoParticipanteImplicito) {
		t.Fatalf("implícito: %v", err)
	}
	if _, err := CambiarEtiqueta(fuente, sequence.SintaxisDiagrams, "Z", "x"); !validation.Es(err, CodigoParticipanteDesconocido) {
		t.Fatalf("desconocido: %v", err)
	}
	if _, err := CambiarEtiqueta(fuente, sequence.SintaxisDiagrams, "W", "a\nb"); !validation.Es(err, CodigoEtiquetaNoValida) {
		t.Fatalf("salto de línea: %v", err)
	}
	if _, err := CambiarEtiqueta("participant A\nesto no\n", sequence.SintaxisDiagrams, "A", "x"); !validation.Es(err, CodigoFuenteConErrores) {
		t.Fatalf("fuente con errores: %v", err)
	}
}
