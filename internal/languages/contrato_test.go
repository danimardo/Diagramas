package languages_test

import (
	"errors"
	"reflect"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/validation"
)

// prueba es un lenguaje de prueba: cada línea «def NOMBRE» define un símbolo y
// cada «ref NOMBRE» lo referencia. Corrige «tipo» → «tipo!» solo si hay un
// diagnóstico PRB-SUFIJO sobre el rango.
type prueba struct {
	simbolos     func(languages.Fuente) []languages.Simbolo
	reglas       []languages.ReglaCalidad
	correcciones func(languages.Fuente, []diagrams.Diagnostico) []languages.Correccion
}

func (p prueba) Simbolos(f languages.Fuente) []languages.Simbolo { return p.simbolos(f) }
func (p prueba) Reglas() []languages.ReglaCalidad                { return p.reglas }
func (p prueba) Correcciones(f languages.Fuente, ds []diagrams.Diagnostico) []languages.Correccion {
	return p.correcciones(f, ds)
}

const fuenteBase = "def Cliente\nref Cliente\ndef Pedído\n"

func fuente() languages.Fuente {
	return languages.Fuente{DocumentoID: "doc-1", Revision: 3, Texto: fuenteBase}
}

func valido() prueba {
	return prueba{
		simbolos: func(f languages.Fuente) []languages.Simbolo {
			return []languages.Simbolo{
				{DocumentoID: f.DocumentoID, Nombre: "Cliente", Tipo: "tabla", Rango: diagrams.Rango{Desde: 4, Hasta: 11}, Definicion: true},
				{DocumentoID: f.DocumentoID, Nombre: "Cliente", Tipo: "tabla", Rango: diagrams.Rango{Desde: 16, Hasta: 23}},
			}
		},
		reglas: []languages.ReglaCalidad{
			{Lenguaje: "prueba", Codigo: "PRB-R1", GravedadPorDefecto: diagrams.Advertencia, Desactivable: true},
			{Lenguaje: "prueba", Codigo: "PRB-R2", GravedadPorDefecto: diagrams.Error, Desactivable: false},
		},
		correcciones: func(f languages.Fuente, ds []diagrams.Diagnostico) []languages.Correccion {
			var out []languages.Correccion
			for _, d := range ds {
				if d.Codigo == "PRB-R1" && d.Rango != nil {
					out = append(out, languages.Correccion{ID: "c-" + d.Codigo, DiagnosticoCodigo: d.Codigo, DocumentoID: f.DocumentoID,
						RevisionBase: f.Revision, Cambios: []languages.Cambio{{Desde: d.Rango.Desde, Hasta: d.Rango.Hasta, Texto: "Cliente!"}}})
				}
			}
			return out
		},
	}
}

func diag() []diagrams.Diagnostico {
	return []diagrams.Diagnostico{{Codigo: "PRB-R1", Gravedad: diagrams.Advertencia, Clase: diagrams.Semantica,
		Rango: &diagrams.Rango{Desde: 4, Hasta: 11}, DocumentoID: "doc-1"}}
}

func TestContratoLenguajeValido(t *testing.T) {
	if err := languages.Verificar(valido(), fuente(), diag()); err != nil {
		t.Fatalf("un lenguaje que cumple el contrato falla: %v", err)
	}
	// Determinista: la misma fuente da los mismos símbolos.
	l := valido()
	if !reflect.DeepEqual(l.Simbolos(fuente()), l.Simbolos(fuente())) {
		t.Fatal("Simbolos no es determinista")
	}
	// Sin diagnósticos no hay correcciones.
	if got := l.Correcciones(fuente(), nil); len(got) != 0 {
		t.Fatalf("correcciones sin diagnóstico: %v", got)
	}
}

func TestContratoLenguajeIncumplimientos(t *testing.T) {
	casos := []struct {
		nombre string
		mutar  func(*prueba)
		motivo string
	}{
		{"símbolo en otro documento", func(p *prueba) {
			p.simbolos = func(f languages.Fuente) []languages.Simbolo {
				return []languages.Simbolo{{DocumentoID: "otro", Nombre: "x", Tipo: "t", Rango: diagrams.Rango{Desde: 0, Hasta: 1}}}
			}
		}, "simbolo-documento"},
		{"símbolo sin nombre", func(p *prueba) {
			p.simbolos = func(f languages.Fuente) []languages.Simbolo {
				return []languages.Simbolo{{DocumentoID: f.DocumentoID, Tipo: "t", Rango: diagrams.Rango{Desde: 0, Hasta: 1}}}
			}
		}, "simbolo-nombre"},
		{"símbolo fuera de la fuente", func(p *prueba) {
			p.simbolos = func(f languages.Fuente) []languages.Simbolo {
				return []languages.Simbolo{{DocumentoID: f.DocumentoID, Nombre: "x", Tipo: "t", Rango: diagrams.Rango{Desde: 0, Hasta: 999}}}
			}
		}, "simbolo-rango"},
		{"rango invertido", func(p *prueba) {
			p.simbolos = func(f languages.Fuente) []languages.Simbolo {
				return []languages.Simbolo{{DocumentoID: f.DocumentoID, Nombre: "x", Tipo: "t", Rango: diagrams.Rango{Desde: 5, Hasta: 2}}}
			}
		}, "simbolo-rango"},
		{"rango en medio de un par subrogado", func(p *prueba) {
			p.simbolos = func(f languages.Fuente) []languages.Simbolo {
				return []languages.Simbolo{{DocumentoID: f.DocumentoID, Nombre: "x", Tipo: "t", Rango: diagrams.Rango{Desde: 0, Hasta: 1}}}
			}
		}, "simbolo-rango"},
		{"regla sin código", func(p *prueba) {
			p.reglas = []languages.ReglaCalidad{{Lenguaje: "prueba", GravedadPorDefecto: diagrams.Error}}
		}, "regla-codigo"},
		{"regla duplicada", func(p *prueba) {
			r := languages.ReglaCalidad{Lenguaje: "prueba", Codigo: "PRB-R1", GravedadPorDefecto: diagrams.Error}
			p.reglas = []languages.ReglaCalidad{r, r}
		}, "regla-duplicada"},
		{"gravedad desconocida", func(p *prueba) {
			p.reglas = []languages.ReglaCalidad{{Lenguaje: "prueba", Codigo: "PRB-R1", GravedadPorDefecto: "grave"}}
		}, "regla-gravedad"},
		{"corrección de otra revisión", func(p *prueba) {
			p.correcciones = func(f languages.Fuente, ds []diagrams.Diagnostico) []languages.Correccion {
				return []languages.Correccion{{ID: "c", DiagnosticoCodigo: "PRB-R1", DocumentoID: f.DocumentoID, RevisionBase: f.Revision - 1,
					Cambios: []languages.Cambio{{Desde: 0, Hasta: 0, Texto: "x"}}}}
			}
		}, "correccion-revision"},
		{"corrección de un diagnóstico ausente", func(p *prueba) {
			p.correcciones = func(f languages.Fuente, ds []diagrams.Diagnostico) []languages.Correccion {
				return []languages.Correccion{{ID: "c", DiagnosticoCodigo: "PRB-OTRO", DocumentoID: f.DocumentoID, RevisionBase: f.Revision,
					Cambios: []languages.Cambio{{Desde: 0, Hasta: 0, Texto: "x"}}}}
			}
		}, "correccion-diagnostico"},
		{"corrección sin cambios", func(p *prueba) {
			p.correcciones = func(f languages.Fuente, ds []diagrams.Diagnostico) []languages.Correccion {
				return []languages.Correccion{{ID: "c", DiagnosticoCodigo: "PRB-R1", DocumentoID: f.DocumentoID, RevisionBase: f.Revision}}
			}
		}, "correccion-cambios"},
		{"cambios solapados", func(p *prueba) {
			p.correcciones = func(f languages.Fuente, ds []diagrams.Diagnostico) []languages.Correccion {
				return []languages.Correccion{{ID: "c", DiagnosticoCodigo: "PRB-R1", DocumentoID: f.DocumentoID, RevisionBase: f.Revision,
					Cambios: []languages.Cambio{{Desde: 0, Hasta: 5, Texto: "a"}, {Desde: 4, Hasta: 8, Texto: "b"}}}}
			}
		}, "correccion-solape"},
		{"cambio fuera de la fuente", func(p *prueba) {
			p.correcciones = func(f languages.Fuente, ds []diagrams.Diagnostico) []languages.Correccion {
				return []languages.Correccion{{ID: "c", DiagnosticoCodigo: "PRB-R1", DocumentoID: f.DocumentoID, RevisionBase: f.Revision,
					Cambios: []languages.Cambio{{Desde: 0, Hasta: 999, Texto: "a"}}}}
			}
		}, "correccion-rango"},
		{"identificador de corrección repetido", func(p *prueba) {
			p.correcciones = func(f languages.Fuente, ds []diagrams.Diagnostico) []languages.Correccion {
				c := languages.Correccion{ID: "c", DiagnosticoCodigo: "PRB-R1", DocumentoID: f.DocumentoID, RevisionBase: f.Revision,
					Cambios: []languages.Cambio{{Desde: 0, Hasta: 0, Texto: "a"}}}
				return []languages.Correccion{c, c}
			}
		}, "correccion-id"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := valido()
			c.mutar(&p)
			f := fuente()
			if c.nombre == "rango en medio de un par subrogado" {
				f.Texto = "😀 resto"
			}
			err := languages.Verificar(p, f, diag())
			if !validation.Es(err, languages.CodigoContratoIncumplido) {
				t.Fatalf("esperaba %s, obtuve %v", languages.CodigoContratoIncumplido, err)
			}
			if e, ok := errors.AsType[*validation.Error](err); !ok || e.Parametros["motivo"] != c.motivo {
				t.Fatalf("motivo %v, esperaba %q", err, c.motivo)
			}
		})
	}
}

func TestRegistroDeLenguajes(t *testing.T) {
	r := languages.NuevoRegistro()
	if _, ok := r.Obtener(diagrams.LenguajeDBML); ok {
		t.Fatal("un registro vacío no debe devolver lenguajes")
	}
	if err := r.Registrar(diagrams.LenguajeMermaid, valido()); err != nil {
		t.Fatal(err)
	}
	if err := r.Registrar(diagrams.LenguajeDBML, valido()); err != nil {
		t.Fatal(err)
	}
	if got := r.Nombres(); !reflect.DeepEqual(got, []diagrams.Lenguaje{diagrams.LenguajeDBML, diagrams.LenguajeMermaid}) {
		t.Fatalf("nombres %v, esperaba orden estable", got)
	}
	if _, ok := r.Obtener(diagrams.LenguajeMermaid); !ok {
		t.Fatal("el lenguaje registrado no se obtiene")
	}
	// Recuperación: tras un rechazo el registro sigue intacto y operativo.
	if err := r.Registrar(diagrams.LenguajeDBML, valido()); !validation.Es(err, languages.CodigoDuplicado) {
		t.Fatalf("duplicado: %v", err)
	}
	if err := r.Registrar("", valido()); !validation.Es(err, languages.CodigoNoValido) {
		t.Fatalf("nombre vacío: %v", err)
	}
	if err := r.Registrar(diagrams.LenguajeBPMN, nil); !validation.Es(err, languages.CodigoNoValido) {
		t.Fatalf("lenguaje nulo: %v", err)
	}
	if len(r.Nombres()) != 2 {
		t.Fatalf("un rechazo cambió el registro: %v", r.Nombres())
	}
	if err := r.Registrar(diagrams.LenguajeBPMN, valido()); err != nil {
		t.Fatalf("el registro no se recupera tras un rechazo: %v", err)
	}
}
