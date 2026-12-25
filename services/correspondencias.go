package services

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"diagramas/internal/compare"
	"diagramas/internal/schema/diff"
	"diagramas/internal/validation"
)

// reIDArchivo limita los identificadores que dan nombre a un archivo.
var reIDArchivo = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,79}$`)

// ConflictoConjuntoDTO: el conjunto propone otro destino para un origen que
// ya tiene pareja (CA-062k). Nada cambia hasta elegirlo.
type ConflictoConjuntoDTO struct {
	Origen string `json:"origen"`
	Actual string `json:"actual"`
	Nuevo  string `json:"nuevo"`
}

// AplicacionConjuntoDTO es el resultado, o la vista previa, de aplicar un
// conjunto a la comparación. Pendientes: extremos ausentes o con otra
// estructura, que no se aplican (CA-129).
type AplicacionConjuntoDTO struct {
	Simulada   bool                   `json:"simulada"`
	Aplicadas  []string               `json:"aplicadas"`
	Conflictos []ConflictoConjuntoDTO `json:"conflictos"`
	Pendientes []string               `json:"pendientes"`
}

// extremos localiza los elementos de una instantánea por nombre calificado.
type extremos struct {
	porNombre map[string]diff.Elemento
	porID     map[string]diff.Elemento
	hijos     map[string][]diff.Elemento
}

func extremosDe(i diff.Instantanea) extremos {
	x := extremos{map[string]diff.Elemento{}, map[string]diff.Elemento{}, map[string][]diff.Elemento{}}
	for _, e := range i.Elementos {
		x.porID[e.ID] = e
	}
	for _, e := range i.Elementos {
		if _, ok := x.porID[e.Padre]; ok {
			x.hijos[e.Padre] = append(x.hijos[e.Padre], e)
		}
		if e.Tipo == "tabla" || e.Tipo == "columna" {
			x.porNombre[x.nombre(e)] = e
		}
	}
	return x
}

// nombre calificado: esquema.tabla o esquema.tabla.columna.
func (x extremos) nombre(e diff.Elemento) string {
	if p, ok := x.porID[e.Padre]; ok {
		return p.Esquema + "." + p.Nombre + "." + e.Nombre
	}
	return e.Esquema + "." + e.Nombre
}

// huella estructural: tipos de las columnas y claves, sin nombres (RF-062e).
func (x extremos) huella(e diff.Elemento) string {
	partes := []string{huellaElemento(e)}
	for _, h := range x.hijos[e.ID] {
		if h.Tipo == "columna" {
			partes = append(partes, huellaElemento(h))
		}
	}
	slices.Sort(partes[1:])
	s := sha256.Sum256([]byte(strings.Join(partes, "\n")))
	return hex.EncodeToString(s[:16])
}

func (x extremos) extremo(e diff.Elemento) compare.Extremo {
	return compare.Extremo{Nombre: x.nombre(e), Huella: x.huella(e)}
}

// recalcular repite la comparación con los vínculos de la persona y olvida
// las confirmaciones que ya no corresponden a ninguna diferencia.
func (c *comparacionViva) recalcular() {
	if c.Origen.Modelo || c.Destino.Modelo {
		c.Origen.Instantanea, c.Destino.Instantanea = completarLados(c.CrudoOrigen, c.CrudoDestino, c.Origen.Modelo, c.Destino.Modelo, c.Vinculos)
	}
	c.Res = diff.CompararVinculado(c.Destino.Instantanea, c.Origen.Instantanea, c.Cob, c.Vinculos)
	maps.DeleteFunc(c.Confirmados, func(id string, _ bool) bool {
		return !slices.ContainsFunc(c.Res.Diferencias, func(d diff.Diferencia) bool { return d.ID == id && d.Tipo == diff.Renombrado })
	})
}

// enlazar vincula a mano un elemento actual con uno del modelo como
// renombrado confirmado (RF-062d); un vínculo anterior de cualquiera de los
// dos se sustituye. Debe llamarse con dm.mu tomado.
func enlazar(c *comparacionViva, origen, destino string) error {
	previos := maps.Clone(c.Vinculos)
	maps.DeleteFunc(c.Vinculos, func(_, d string) bool { return d == destino })
	c.Vinculos[origen] = destino
	c.recalcular()
	i := slices.IndexFunc(c.Res.Diferencias, func(d diff.Diferencia) bool {
		return d.Tipo == diff.Renombrado && d.Objeto == origen && d.Destino == destino
	})
	if i < 0 {
		c.Vinculos = previos
		c.recalcular()
		return validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "enlace"})
	}
	c.Confirmados[c.Res.Diferencias[i].ID] = true
	return nil
}

// desenlazar deshace un vínculo manual o deja pendiente una propuesta.
func desenlazar(c *comparacionViva, diferenciaID string) {
	for _, d := range c.Res.Diferencias {
		if d.ID == diferenciaID {
			if _, ok := c.Vinculos[d.Objeto]; ok {
				delete(c.Vinculos, d.Objeto)
				c.recalcular()
			}
			break
		}
	}
	delete(c.Confirmados, diferenciaID)
}

// confirmadas son las correspondencias que la persona ha aceptado.
func (c *comparacionViva) confirmadas() []compare.Correspondencia {
	antes, despues := extremosDe(c.Destino.Instantanea), extremosDe(c.Origen.Instantanea)
	r := []compare.Correspondencia{}
	for _, d := range c.Res.Diferencias {
		if d.Tipo == diff.Renombrado && c.Confirmados[d.ID] && (d.ElementoTipo == "tabla" || d.ElementoTipo == "columna") {
			r = append(r, compare.Correspondencia{Origen: antes.extremo(*d.Antes), Destino: despues.extremo(*d.Despues), Confianza: d.Confianza, Estado: compare.EstadoConfirmada})
		}
	}
	return r
}

// aplicar lleva a la comparación las correspondencias de un conjunto. Un
// extremo se reconoce por nombre y huella. Un origen que ya tiene otra
// pareja es un conflicto y solo cambia si se elige en elegidos.
func (c *comparacionViva) aplicar(x compare.Conjunto, elegidos []string, simular bool) AplicacionConjuntoDTO {
	r := AplicacionConjuntoDTO{Simulada: simular, Aplicadas: []string{}, Conflictos: []ConflictoConjuntoDTO{}, Pendientes: []string{}}
	antes, despues := extremosDe(c.Destino.Instantanea), extremosDe(c.Origen.Instantanea)
	efectivas := x.Efectivas()
	// Las tablas primero: una columna solo se vincula entre tablas emparejadas.
	slices.SortStableFunc(efectivas, func(a, b compare.Correspondencia) int {
		return strings.Count(a.Origen.Nombre, ".") - strings.Count(b.Origen.Nombre, ".")
	})
	for _, k := range efectivas {
		nombre := k.Origen.Nombre
		a, okA := antes.porNombre[nombre]
		d, okD := despues.porNombre[k.Destino.Nombre]
		if !okA || !okD || a.Tipo != d.Tipo || antes.huella(a) != k.Origen.Huella || despues.huella(d) != k.Destino.Huella {
			r.Pendientes = append(r.Pendientes, nombre)
			continue
		}
		actual := ""
		for _, y := range c.Res.Diferencias {
			if y.Tipo == diff.Renombrado && y.Objeto == a.ID && c.Confirmados[y.ID] {
				actual = y.Destino
			}
		}
		if _, igual := despues.porID[a.ID]; igual && actual == "" {
			actual = a.ID // conserva su nombre en el modelo: ya tiene pareja
		}
		if actual == d.ID {
			r.Aplicadas = append(r.Aplicadas, nombre)
			continue
		}
		if actual != "" && !slices.Contains(elegidos, nombre) {
			r.Conflictos = append(r.Conflictos, ConflictoConjuntoDTO{Origen: nombre, Actual: despues.nombre(despues.porID[actual]), Nuevo: k.Destino.Nombre})
			continue
		}
		if !simular && enlazar(c, a.ID, d.ID) != nil {
			r.Pendientes = append(r.Pendientes, nombre)
			continue
		}
		r.Aplicadas = append(r.Aplicadas, nombre)
	}
	return r
}

// guardar crea un conjunto con las correspondencias confirmadas (RF-062e).
func (s *ComparacionService) guardar(dm *DependenciasMigraciones, x CorrespondenciasDTO, cs []compare.Correspondencia) error {
	if len(cs) == 0 {
		return validation.Nuevo(compare.CodigoConjuntoNoVale, map[string]string{"campo": "correspondencias"})
	}
	ub := compare.UbicacionProyecto
	if x.Ubicacion == compare.UbicacionBiblioteca {
		ub = compare.UbicacionBiblioteca
	}
	return s.guardarConjunto(dm, x.ProyectoID, compare.Conjunto{ID: nuevoIDMig("cj"), Nombre: strings.TrimSpace(x.Nombre), Ubicacion: ub, Modo: compare.ModoCopia, Version: 1, Correspondencias: cs})
}

// excepcionar cambia una correspondencia solo para el proyecto, sin romper
// el vínculo con la biblioteca (RF-062g). La huella es la de la comparación.
func (s *ComparacionService) excepcionar(dm *DependenciasMigraciones, x CorrespondenciasDTO, c *comparacionViva) error {
	k, ok := s.buscar(dm, x.ProyectoID, x.ConjuntoID)
	if !ok || k.Ubicacion != compare.UbicacionProyecto {
		return validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "conjunto"})
	}
	antes, despues := extremosDe(c.Destino.Instantanea), extremosDe(c.Origen.Instantanea)
	a, okA := antes.porNombre[x.Origen]
	d, okD := despues.porNombre[x.Destino]
	if !okA || !okD || a.Tipo != d.Tipo {
		return validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "extremo"})
	}
	k.Excepcionar(compare.Correspondencia{Origen: antes.extremo(a), Destino: despues.extremo(d), Confianza: 1, Estado: compare.EstadoConfirmada})
	return s.guardarConjunto(dm, x.ProyectoID, k)
}

// eliminar borra el archivo del conjunto elegido. Los proyectos vinculados a
// uno de la biblioteca conservan su última combinación aceptada (RF-062f).
func (s *ComparacionService) eliminar(dm *DependenciasMigraciones, proyectoID, id string) error {
	k, ok := s.buscar(dm, proyectoID, id)
	if !ok {
		return validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "conjunto"})
	}
	if k.Ubicacion == compare.UbicacionBiblioteca {
		return os.Remove(s.rutaBiblioteca(dm, k.ID))
	}
	p, err := s.n.proyecto(proyectoID)
	if err != nil {
		return err
	}
	if err = os.Remove(rutaProyectoJSON(p.raiz, carpetaConjuntos, k.ID)); err != nil {
		return err
	}
	return s.n.reempaquetar(p)
}
