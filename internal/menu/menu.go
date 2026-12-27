// Package menu define la barra de menú nativa (001 T053): su estructura, las
// etiquetas traducidas que aporta la interfaz y su construcción sobre un
// constructor abstracto. No conoce Wails: la composición lo adapta.
package menu

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"diagramas/internal/validation"
)

// CodigoEtiquetasInvalidas rechaza un juego de etiquetas incompleto o hostil.
const CodigoEtiquetasInvalidas = "MEN-ETIQUETAS-INVALIDAS"

// CodigoAccionInvalida rechaza un conjunto de acciones habilitadas con una
// acción desconocida, no condicional o repetida.
const CodigoAccionInvalida = "MEN-ACCION-INVALIDA"

// maxEtiqueta acota cada etiqueta, en caracteres.
const maxEtiqueta = 64

// Accion identifica lo que hace una entrada. Es la misma acción que ejecuta el
// atajo equivalente de la interfaz.
type Accion string

const (
	AccionNuevo        Accion = "nuevo"
	AccionAbrir        Accion = "abrir"
	AccionGuardar      Accion = "guardar"
	AccionSalir        Accion = "salir"
	AccionPreferencias Accion = "preferencias"
	AccionAcercaDe     Accion = "acerca-de"
	// 001 T054: entradas que solo se habilitan cuando proceden.
	AccionRenombrar   Accion = "renombrar"
	AccionHistorial   Accion = "historial"
	AccionComparar    Accion = "comparar"
	AccionDiagnostico Accion = "diagnostico"
	// 002 RF-013 y RF-019: Guardar como (sin atajo) y guardado por alcance.
	AccionGuardarComo     Accion = "guardar-como"
	AccionGuardarProyecto Accion = "guardar-proyecto"
	AccionGuardarVentana  Accion = "guardar-ventana"
	AccionGuardarTodo     Accion = "guardar-todo"
	// 002 RF-020a y RF-020c: crear un proyecto y añadir documentos sueltos.
	AccionNuevoProyecto   Accion = "nuevo-proyecto"
	AccionAnadirAProyecto Accion = "anadir-a-proyecto"
	// 002 RF-006a y RF-007a: cerrar y volver a Inicio.
	AccionCerrar     Accion = "cerrar"
	AccionCerrarTodo Accion = "cerrar-todo"
	AccionInicio     Accion = "inicio"
)

// Habilitadas es el conjunto de acciones condicionales que proceden ahora.
// Las entradas no condicionales siempre están habilitadas.
type Habilitadas map[Accion]bool

// condicionales son las acciones que la interfaz habilita y deshabilita.
var condicionales = []Accion{AccionRenombrar, AccionHistorial, AccionComparar,
	AccionGuardarComo, AccionGuardarProyecto, AccionGuardarVentana, AccionAnadirAProyecto, AccionCerrar, AccionCerrarTodo}

// ValidarHabilitadas convierte la lista que envía la interfaz: solo acciones
// condicionales conocidas y sin repetir.
func ValidarHabilitadas(acciones []string) (Habilitadas, error) {
	if len(acciones) > len(condicionales) {
		return nil, validation.Nuevo(CodigoAccionInvalida, map[string]string{"motivo": "demasiadas"})
	}
	out := make(Habilitadas, len(acciones))
	for _, a := range acciones {
		x := Accion(a)
		if !slices.Contains(condicionales, x) {
			return nil, validation.Nuevo(CodigoAccionInvalida, map[string]string{"motivo": "desconocida"})
		}
		if out[x] {
			return nil, validation.Nuevo(CodigoAccionInvalida, map[string]string{"motivo": "repetida"})
		}
		out[x] = true
	}
	return out, nil
}

func (h Habilitadas) permite(e Entrada) bool {
	return !slices.Contains(condicionales, e.Accion) || h[e.Accion]
}

// Entrada es una línea de un menú; Accion vacía indica un separador. Atajo es
// solo un texto informativo: lo registra la interfaz, no el menú, para que una
// pulsación no se ejecute dos veces.
type Entrada struct {
	Accion   Accion
	Etiqueta string // clave del catálogo de la interfaz
	Atajo    string
}

// Menu es un menú de la barra.
type Menu struct {
	Etiqueta string // clave del catálogo de la interfaz
	Entradas []Entrada
}

// Estructura devuelve la barra: Archivo, Editar, Ver y Ayuda. Las funcionalidades
// posteriores añaden aquí sus entradas.
func Estructura() []Menu {
	return []Menu{
		{Etiqueta: "menu.archivo", Entradas: []Entrada{
			{AccionNuevo, "menu.archivo.nuevo", "Ctrl+N"},
			{AccionNuevoProyecto, "menu.archivo.nuevoProyecto", ""},
			{AccionAbrir, "menu.archivo.abrir", ""},
			{AccionAnadirAProyecto, "menu.archivo.anadirAProyecto", ""},
			{AccionGuardar, "menu.archivo.guardar", "Ctrl+S"},
			{AccionGuardarComo, "menu.archivo.guardarComo", ""},
			{AccionGuardarProyecto, "menu.archivo.guardarProyecto", ""},
			{AccionGuardarVentana, "menu.archivo.guardarVentana", ""},
			{AccionGuardarTodo, "menu.archivo.guardarTodo", "Ctrl+Shift+S"},
			{},
			{AccionCerrar, "menu.archivo.cerrar", "Ctrl+W"},
			{AccionCerrarTodo, "menu.archivo.cerrarTodo", ""},
			{},
			{AccionSalir, "menu.archivo.salir", ""},
		}},
		{Etiqueta: "menu.editar", Entradas: []Entrada{
			{AccionRenombrar, "menu.editar.renombrar", "F2"},
		}},
		{Etiqueta: "menu.ver", Entradas: []Entrada{
			{AccionInicio, "menu.ver.inicio", ""},
			{AccionHistorial, "menu.ver.historial", ""},
			{AccionComparar, "menu.ver.comparar", ""},
		}},
		{Etiqueta: "menu.ayuda", Entradas: []Entrada{
			{AccionPreferencias, "menu.ayuda.preferencias", "Ctrl+,"},
			{AccionDiagnostico, "menu.ayuda.diagnostico", ""},
			{AccionAcercaDe, "menu.ayuda.acercaDe", ""},
		}},
	}
}

// Claves devuelve, en orden, todas las claves de etiqueta que la interfaz debe
// aportar.
func Claves() []string {
	var out []string
	for _, m := range Estructura() {
		out = append(out, m.Etiqueta)
		for _, e := range m.Entradas {
			if e.Accion != "" {
				out = append(out, e.Etiqueta)
			}
		}
	}
	return out
}

// Etiquetas es un juego validado de textos traducidos por clave.
type Etiquetas map[string]string

// Validar exige exactamente las claves de la estructura, con textos de 1 a 64
// caracteres sin caracteres de control (el tabulador separa el atajo).
func Validar(crudas map[string]string) (Etiquetas, error) {
	claves := Claves()
	if len(crudas) != len(claves) {
		return nil, validation.Nuevo(CodigoEtiquetasInvalidas, map[string]string{"motivo": "claves"})
	}
	out := make(Etiquetas, len(claves))
	for _, k := range claves {
		v, ok := crudas[k]
		if !ok {
			return nil, validation.Nuevo(CodigoEtiquetasInvalidas, map[string]string{"motivo": "claves"})
		}
		v = strings.TrimSpace(v)
		if v == "" || utf8.RuneCountInString(v) > maxEtiqueta || strings.IndexFunc(v, unicode.IsControl) >= 0 {
			return nil, validation.Nuevo(CodigoEtiquetasInvalidas, map[string]string{"motivo": "texto"})
		}
		out[k] = v
	}
	return out, nil
}

// Cuerpo es un menú desplegable en construcción.
type Cuerpo interface {
	// AnadirEntrada añade una entrada; deshabilitada no se puede pulsar. Nunca
	// registra un acelerador: el atajo solo es texto de la etiqueta.
	AnadirEntrada(etiqueta string, habilitada bool, pulsar func())
	AnadirSeparador()
}

// Constructor abstrae el menú nativo.
type Constructor interface {
	AnadirMenu(etiqueta string) Cuerpo
}

// Construir levanta la barra sobre c con las etiquetas dadas. Cada entrada
// llama a pulsar con su acción. Las condicionales se habilitan según
// habilitadas (nil: ninguna). Se vuelve a llamar con un constructor nuevo al
// cambiar el idioma o el estado.
func Construir(c Constructor, et Etiquetas, habilitadas Habilitadas, pulsar func(Accion)) {
	for _, m := range Estructura() {
		cuerpo := c.AnadirMenu(et[m.Etiqueta])
		for _, e := range m.Entradas {
			if e.Accion == "" {
				cuerpo.AnadirSeparador()
				continue
			}
			texto := et[e.Etiqueta]
			if e.Atajo != "" {
				texto += "\t" + e.Atajo
			}
			cuerpo.AnadirEntrada(texto, habilitadas.permite(e), func() { pulsar(e.Accion) })
		}
	}
}
