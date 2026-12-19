package projects

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"unicode/utf8"

	"diagramas/internal/validation"
)

// CodigoComplementoIlegible indica un complemento visual no válido.
const CodigoComplementoIlegible = "PRY-COMPLEMENTO-ILEGIBLE"

const (
	formatoComplemento = 1
	maxElementos       = 20000
	maxIDElemento      = 256
)

// RutaComplemento devuelve `nombre.extensión.diagramas.json` (RF-045).
func RutaComplemento(rutaDocumento string) string { return rutaDocumento + ".diagramas.json" }

// Posicion de un elemento. Las propiedades desconocidas se conservan.
type Posicion struct {
	X, Y  float64
	resto resto
}

// Complemento visual: posiciones y estilos por identificador de elemento.
type Complemento struct {
	Formato    int
	Posiciones map[string]Posicion
	Estilos    map[string]json.RawMessage
	resto      resto
}

func complementoIlegible(motivo string) error {
	return validation.Nuevo(CodigoComplementoIlegible, map[string]string{"motivo": motivo})
}

func idElemento(id string) bool {
	return id != "" && utf8.ValidString(id) && utf8.RuneCountInString(id) <= maxIDElemento
}

// LeerComplemento decodifica y valida un complemento visual.
func LeerComplemento(datos []byte) (*Complemento, error) {
	if len(datos) > MaxManifiesto {
		return nil, tope("complemento")
	}
	raiz, err := objeto(datos)
	if err != nil {
		return nil, complementoIlegible("objeto")
	}
	c := &Complemento{Posiciones: map[string]Posicion{}, Estilos: map[string]json.RawMessage{}}
	var posiciones map[string]json.RawMessage
	if validation.Comprobar(
		tomar(raiz, "formato", &c.Formato, true),
		tomar(raiz, "posiciones", &posiciones, false),
		tomar(raiz, "estilos", &c.Estilos, false),
	) != nil || c.Formato < 1 {
		return nil, complementoIlegible("campos")
	}
	if len(posiciones)+len(c.Estilos) > maxElementos {
		return nil, tope("elementos")
	}
	for id, v := range posiciones {
		r, err := objeto(v)
		p := Posicion{}
		if err != nil || !idElemento(id) || tomar(r, "x", &p.X, true) != nil || tomar(r, "y", &p.Y, true) != nil {
			return nil, complementoIlegible("posicion")
		}
		p.resto = r
		c.Posiciones[id] = p
	}
	for id := range c.Estilos {
		if !idElemento(id) {
			return nil, complementoIlegible("estilo")
		}
	}
	if c.Estilos == nil {
		c.Estilos = map[string]json.RawMessage{}
	}
	c.resto = raiz
	return c, nil
}

// Posterior indica un formato más nuevo que el conocido.
func (c *Complemento) Posterior() bool { return c.Formato > formatoComplemento }

// Mover fija la posición de un elemento conservando sus otras propiedades.
func (c *Complemento) Mover(id string, x, y float64) {
	p := c.Posiciones[id]
	p.X, p.Y = x, y
	c.Posiciones[id] = p
}

func (c *Complemento) canonico() ([]byte, error) {
	posiciones := make(map[string]any, len(c.Posiciones))
	for id, p := range c.Posiciones {
		o := toAny(p.resto)
		o["x"], o["y"] = p.X, p.Y
		posiciones[id] = o
	}
	raiz := toAny(c.resto)
	raiz["formato"], raiz["posiciones"], raiz["estilos"] = c.Formato, posiciones, c.Estilos
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(raiz); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func toAny(r resto) map[string]any {
	m := make(map[string]any, len(r))
	for k, v := range r {
		m[k] = v
	}
	return m
}

// Serializar escribe el complemento con claves ordenadas, así que la salida
// es canónica. Un formato posterior no se reescribe.
func (c *Complemento) Serializar() ([]byte, error) {
	if c.Posterior() {
		return nil, validation.Nuevo(CodigoFormatoPosterior, nil)
	}
	return c.canonico()
}

// Huella SHA-256 de la forma canónica: compara local y compartido (R-009) y
// es la huella_complemento del deshacer.
func (c *Complemento) Huella() string {
	datos, err := c.canonico()
	if err != nil {
		return ""
	}
	// Las RawMessage conservan los espacios del original; se recompactan.
	var compacto bytes.Buffer
	if json.Compact(&compacto, datos) == nil {
		datos = compacto.Bytes()
	}
	s := sha256.Sum256(datos)
	return hex.EncodeToString(s[:])
}
