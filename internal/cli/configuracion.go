package cli

import (
	"slices"
	"strconv"
	"strings"
)

// Origen de un valor de configuración (Invocacion.origenOpcion).
type Origen string

// Orígenes, de mayor a menor precedencia (RF-047).
const (
	OrigenCLI            Origen = "cli"
	OrigenPerfil         Origen = "perfil"
	OrigenComplemento    Origen = "complemento"
	OrigenProyecto       Origen = "proyecto"
	OrigenLocal          Origen = "local"
	OrigenPredeterminado Origen = "predeterminado"
)

// Fuentes son las seis fuentes de una propiedad ordinaria (RF-047, VAL-005).
// Las variables de entorno no son una fuente: la CLI no las lee.
type Fuentes struct {
	CLI, Perfil, Complemento, Proyecto, Local, Predeterminados map[string]string
	// UsarLocal activa los ajustes locales (--use-local-settings).
	UsarLocal bool
	// Excluidas son las propiedades que el perfil excluye (RF-087): ninguna
	// fuente ordinaria puede activarlas.
	Excluidas []string
}

// Resolver devuelve el valor de la primera fuente que lo fija, en el orden
// CLI, perfil, complemento del diagrama, proyecto, ajustes locales (solo con
// UsarLocal) y predeterminados.
func (f Fuentes) Resolver(prop string) (string, Origen, bool) {
	orden := []struct {
		o Origen
		m map[string]string
	}{
		{OrigenCLI, f.CLI}, {OrigenPerfil, f.Perfil}, {OrigenComplemento, f.Complemento},
		{OrigenProyecto, f.Proyecto}, {OrigenLocal, f.Local}, {OrigenPredeterminado, f.Predeterminados},
	}
	for _, s := range orden {
		if s.o == OrigenLocal && !f.UsarLocal {
			continue
		}
		if v, ok := s.m[prop]; ok {
			return v, s.o, true
		}
	}
	return "", "", false
}

// ResolverOrdinaria es Resolver con las exclusiones de RF-087, que prevalecen
// siempre: si la propiedad excluida llega activada desde cualquier fuente se
// informa del conflicto (código 2) sin revelar contenido; si no, queda
// desactivada.
func (f Fuentes) ResolverOrdinaria(prop string) (string, Origen, error) {
	v, o, ok := f.Resolver(prop)
	if !slices.Contains(f.Excluidas, prop) {
		return v, o, nil
	}
	if ok {
		if b, err := strconv.ParseBool(v); err == nil && b {
			return "", o, uso("--%s entra en conflicto con lo que el perfil excluye (%s)", prop, prop)
		}
	}
	return "false", OrigenPerfil, nil
}

// Origenes devuelve de dónde sale cada propiedad que tiene valor.
func (f Fuentes) Origenes(props []string) map[string]Origen {
	m := map[string]Origen{}
	for _, p := range props {
		if _, o, ok := f.Resolver(p); ok {
			m[p] = o
		}
	}
	return m
}

// Mapa devuelve las opciones establecidas como texto; las repetibles se
// unen con saltos de línea.
func (o Opciones) Mapa() map[string]string {
	m := make(map[string]string, len(o.valores))
	for n, v := range o.valores {
		if o.tipos[n] == tLista || o.tipos[n] == tListaCS {
			m[n] = strings.Join(v, "\n")
		} else if len(v) > 0 {
			m[n] = v[len(v)-1]
		}
	}
	return m
}

// FuentesDe crea las fuentes con la línea de órdenes como primera. El resto
// (perfil, complemento, proyecto, ajustes locales, predeterminados) las
// rellena quien llama.
func FuentesDe(inv *Invocacion) Fuentes {
	return Fuentes{CLI: inv.Opciones.Mapa(), UsarLocal: inv.Opciones.Bool("use-local-settings")}
}
