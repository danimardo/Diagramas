package dbml

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"diagramas/internal/diagrams"
)

// Códigos de las reglas de calidad y de los avisos del motor.
const (
	// CodigoTablaSinPK: la tabla no tiene clave primaria.
	CodigoTablaSinPK = "DBML-TABLA-SIN-PK"
	// CodigoRelacionTipos: los tipos de las columnas de una relación no son
	// compatibles.
	CodigoRelacionTipos = "DBML-RELACION-TIPOS"
	// CodigoModoRendimiento: el modelo supera el tope de distribución
	// automática de D-003-1 (RF-104a) y se coloca en cuadrícula determinista.
	CodigoModoRendimiento = "DBML-MODO-RENDIMIENTO"
)

// TopeDistribucion es el tope provisional de distribución automática de
// D-003-1 (RF-104a de 003).
const TopeDistribucion = 200

// Motor implementa diagrams.Motor para DBML (contrato de escena de 003).
type Motor struct {
	an *Analizador
}

// NuevoMotor crea el motor sobre un analizador.
func NuevoMotor(an *Analizador) *Motor { return &Motor{an: an} }

var info = diagrams.MotorInfo{Nombre: "@dbml/core", Version: VersionDBML}

// Capacidades declara el motor y el lenguaje DBML.
func (m *Motor) Capacidades() diagrams.Capacidades {
	return diagrams.Capacidades{Motor: info, Lenguajes: []diagrams.Lenguaje{diagrams.LenguajeDBML}}
}

// Renderizar analiza la fuente y produce la escena. Si la fuente no compila
// devuelve los diagnósticos sin escena: el planificador conserva la última
// válida como obsoleta (RF-052). Los errores del anfitrión y los topes se
// devuelven como error estable.
func (m *Motor) Renderizar(ctx context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	modelo, diags, err := m.an.Analizar(ctx, s.Fuente)
	if err != nil {
		return diagrams.ResultadoEscena{}, err
	}
	for i := range diags {
		diags[i].DocumentoID = s.DocumentoID
	}
	r := diagrams.ResultadoEscena{OperacionID: s.OperacionID, Estado: diagrams.Terminada, Diagnosticos: diags}
	if modelo == nil {
		return r, nil
	}
	e := Escena(modelo, s.Opciones.Detalle)
	e.DocumentoID, e.Revision, e.Estado, e.Motor = s.DocumentoID, s.Revision, diagrams.Vigente, info
	r.Escena = &e
	for _, d := range Calidad(modelo) {
		d.DocumentoID = s.DocumentoID
		r.Diagnosticos = append(r.Diagnosticos, d)
	}
	if n := len(modelo.Tablas); n > TopeDistribucion {
		r.Diagnosticos = append(r.Diagnosticos, diagrams.Diagnostico{
			Codigo: CodigoModoRendimiento, Gravedad: diagrams.Informacion, Clase: diagrams.Semantica, DocumentoID: s.DocumentoID,
			Parametros: map[string]string{"tablas": strconv.Itoa(n), "tope": strconv.Itoa(TopeDistribucion)},
		})
	}
	return r, nil
}

// Calidad aplica las reglas de calidad al modelo. La activación de cada
// regla es una preferencia de 004, no de este paquete.
func Calidad(m *Modelo) []diagrams.Diagnostico {
	var out []diagrams.Diagnostico
	for _, t := range m.Tablas {
		tienePK := false
		for _, c := range t.Columnas {
			tienePK = tienePK || c.PK
		}
		if !tienePK {
			r := t.Rango
			out = append(out, diagrams.Diagnostico{
				Codigo: CodigoTablaSinPK, Gravedad: diagrams.Recomendacion, Clase: diagrams.Semantica, Rango: &r,
				Parametros: map[string]string{"tabla": recortar(t.Nombre)},
			})
		}
	}
	for _, r := range m.Relaciones {
		if r.Tipo != Fisica || len(r.Origen.Columnas) != len(r.Destino.Columnas) {
			continue
		}
		to, _ := m.Tabla(r.Origen.Tabla)
		td, _ := m.Tabla(r.Destino.Tabla)
		for i := range r.Origen.Columnas {
			a, b := tipoColumna(to, r.Origen.Columnas[i]), tipoColumna(td, r.Destino.Columnas[i])
			if a == "" || b == "" || a == b {
				continue
			}
			d := diagrams.Diagnostico{
				Codigo: CodigoRelacionTipos, Gravedad: diagrams.Advertencia, Clase: diagrams.Semantica, Rango: r.Rango,
				Parametros: map[string]string{"origen": recortar(to.Nombre + "." + r.Origen.Columnas[i]), "destino": recortar(td.Nombre + "." + r.Destino.Columnas[i])},
			}
			if r.Rango != nil {
				x := *r.Rango
				d.Rango = &x
			}
			out = append(out, d)
			break
		}
	}
	return out
}

// recortar acota un parámetro de diagnóstico a diagrams.MaxParametro bytes
// sin partir un carácter.
func recortar(s string) string {
	if len(s) <= diagrams.MaxParametro {
		return s
	}
	n := diagrams.MaxParametro
	for n > 0 && s[n]&0xC0 == 0x80 {
		n--
	}
	return s[:n]
}

var reArgs = regexp.MustCompile(`\s*\(.*\)\s*$`)

// sinonimos de tipos que se consideran el mismo al comparar relaciones.
var sinonimos = map[string]string{
	"int": "integer", "int4": "integer", "serial": "integer",
	"int8": "bigint", "bigserial": "bigint",
	"int2":              "smallint",
	"bool":              "boolean",
	"character varying": "varchar", "text": "varchar", "string": "varchar",
	"character": "char",
}

// tipoColumna devuelve el tipo normalizado de una columna: minúsculas, sin
// argumentos de tamaño y con sinónimos resueltos.
func tipoColumna(t *Tabla, nombre string) string {
	if t == nil {
		return ""
	}
	for _, c := range t.Columnas {
		if c.Nombre != nombre {
			continue
		}
		tipo := strings.ToLower(reArgs.ReplaceAllString(strings.TrimSpace(c.Tipo), ""))
		if s, ok := sinonimos[tipo]; ok {
			return s
		}
		return tipo
	}
	return ""
}
