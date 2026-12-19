package projects

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"maps"
	"regexp"
	"unicode/utf8"

	"diagramas/internal/validation"
)

// Formato y topes del manifiesto (contracts/manifiesto.md).
const (
	FormatoActual   = 1
	VersionProducto = "0.1.0"
	MaxManifiesto   = 16 << 20
	maxNombre       = 255
)

var (
	reUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	reTipo = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
)

type resto map[string]json.RawMessage

// Proyecto del manifiesto.
type Proyecto struct {
	ID     string
	Nombre string
	resto  resto
}

// Documento del proyecto (data-model.md, Documento del proyecto).
type Documento struct {
	ID        string
	Ruta      string // vacía si Vinculado: la ruta del vínculo es local (RF-098)
	Tipo      string
	Vinculado bool
	resto     resto
}

// Vista guardada de un documento.
type Vista struct {
	ID        string
	Documento string
	Ruta      string
	resto     resto
}

// Manifiesto de formato 1. Toda propiedad desconocida se conserva al
// reescribir (VAL-002).
type Manifiesto struct {
	Formato    int
	Producto   string
	Proyecto   Proyecto
	Documentos []Documento
	Vistas     []Vista
	resto      resto
}

func ilegible(motivo string) error {
	return validation.Nuevo(CodigoManifiestoIlegible, map[string]string{"motivo": motivo})
}

func objeto(datos []byte) (resto, error) {
	var r resto
	if err := json.Unmarshal(datos, &r); err != nil || r == nil {
		return nil, ilegible("objeto")
	}
	return r, nil
}

// tomar saca una clave conocida y la decodifica con su tipo.
func tomar(r resto, clave string, destino any, obligatoria bool) error {
	v, ok := r[clave]
	if !ok {
		if obligatoria {
			return ilegible(clave)
		}
		return nil
	}
	delete(r, clave)
	if err := json.Unmarshal(v, destino); err != nil {
		return ilegible(clave)
	}
	return nil
}

// LeerManifiesto decodifica y valida un manifiesto. Un formato posterior
// legible se devuelve con Posterior() verdadero para abrir en solo lectura.
func LeerManifiesto(datos []byte) (*Manifiesto, error) {
	if len(datos) > MaxManifiesto {
		return nil, tope("manifiesto")
	}
	if !utf8.Valid(datos) || bytes.HasPrefix(datos, []byte("\xef\xbb\xbf")) {
		return nil, ilegible("codificacion")
	}
	raiz, err := objeto(datos)
	if err != nil {
		return nil, err
	}
	m := &Manifiesto{}
	var proyecto json.RawMessage
	var docs, vistas []json.RawMessage
	if err = validation.Comprobar(
		tomar(raiz, "formato", &m.Formato, true),
		tomar(raiz, "producto", &m.Producto, false),
		tomar(raiz, "proyecto", &proyecto, true),
		tomar(raiz, "documentos", &docs, false),
		tomar(raiz, "vistas", &vistas, false),
	); err != nil {
		return nil, err
	}
	if m.Formato < 1 {
		return nil, ilegible("formato")
	}
	m.resto = raiz
	if m.Proyecto, err = leerProyecto(proyecto); err != nil {
		return nil, err
	}
	if len(docs)+len(vistas) > TopesIniciales().Entradas {
		return nil, tope("documentos")
	}
	for _, d := range docs {
		doc, err := leerDocumento(d)
		if err != nil {
			return nil, err
		}
		m.Documentos = append(m.Documentos, doc)
	}
	for _, v := range vistas {
		vista, err := leerVista(v)
		if err != nil {
			return nil, err
		}
		m.Vistas = append(m.Vistas, vista)
	}
	return m, m.validar()
}

func leerProyecto(datos json.RawMessage) (Proyecto, error) {
	r, err := objeto(datos)
	if err != nil {
		return Proyecto{}, err
	}
	p := Proyecto{}
	if err = validation.Comprobar(tomar(r, "id", &p.ID, true), tomar(r, "nombre", &p.Nombre, true)); err != nil {
		return p, err
	}
	if !reUUID.MatchString(p.ID) || p.Nombre == "" || utf8.RuneCountInString(p.Nombre) > maxNombre {
		return p, ilegible("proyecto")
	}
	p.resto = r
	return p, nil
}

func leerDocumento(datos json.RawMessage) (Documento, error) {
	r, err := objeto(datos)
	if err != nil {
		return Documento{}, err
	}
	d := Documento{}
	if err = validation.Comprobar(tomar(r, "id", &d.ID, true), tomar(r, "ruta", &d.Ruta, false),
		tomar(r, "tipo", &d.Tipo, true), tomar(r, "vinculado", &d.Vinculado, false)); err != nil {
		return d, err
	}
	d.resto = r
	return d, nil
}

func leerVista(datos json.RawMessage) (Vista, error) {
	r, err := objeto(datos)
	if err != nil {
		return Vista{}, err
	}
	v := Vista{}
	if err = validation.Comprobar(tomar(r, "id", &v.ID, true), tomar(r, "documento", &v.Documento, true),
		tomar(r, "ruta", &v.Ruta, true)); err != nil {
		return v, err
	}
	v.resto = r
	return v, nil
}

func validarDocumento(d Documento) error {
	if !reUUID.MatchString(d.ID) || !reTipo.MatchString(d.Tipo) {
		return ilegible("documento")
	}
	if d.Vinculado {
		if d.Ruta != "" {
			return rutaNoValida("vinculado-con-ruta")
		}
		return nil
	}
	if err := ValidarRuta(d.Ruta); err != nil {
		return err
	}
	return comprobarTopesRuta(d.Ruta, TopesIniciales())
}

// validar comprueba identificadores, rutas y referencias.
func (m *Manifiesto) validar() error {
	ids := map[string]bool{}
	rutas := map[string]bool{clave("manifest.json"): true}
	unico := func(id, ruta string) error {
		if ids[clave(id)] {
			return validation.Nuevo(CodigoDuplicado, map[string]string{"campo": "id"})
		}
		ids[clave(id)] = true
		if ruta != "" {
			if rutas[clave(ruta)] {
				return validation.Nuevo(CodigoDuplicado, map[string]string{"campo": "ruta"})
			}
			rutas[clave(ruta)] = true
		}
		return nil
	}
	docs := map[string]bool{}
	for _, d := range m.Documentos {
		if err := validarDocumento(d); err != nil {
			return err
		}
		if err := unico(d.ID, d.Ruta); err != nil {
			return err
		}
		docs[d.ID] = true
	}
	for _, v := range m.Vistas {
		if !reUUID.MatchString(v.ID) || !docs[v.Documento] {
			return ilegible("vista")
		}
		if err := ValidarRuta(v.Ruta); err != nil {
			return err
		}
		if err := comprobarTopesRuta(v.Ruta, TopesIniciales()); err != nil {
			return err
		}
		if err := unico(v.ID, v.Ruta); err != nil {
			return err
		}
	}
	return nil
}

// Posterior indica un formato más nuevo que el conocido: solo lectura.
func (m *Manifiesto) Posterior() bool { return m.Formato > FormatoActual }

func nuevoUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand no falla en las plataformas admitidas
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

// AgregarDocumento añade un documento con identificador nuevo. Un documento
// vinculado no lleva ruta en el manifiesto (RF-098).
func (m *Manifiesto) AgregarDocumento(ruta, tipo string, vinculado bool) (string, error) {
	d := Documento{ID: nuevoUUID(), Ruta: ruta, Tipo: tipo, Vinculado: vinculado}
	m.Documentos = append(m.Documentos, d)
	if err := m.validar(); err != nil {
		m.Documentos = m.Documentos[:len(m.Documentos)-1]
		return "", err
	}
	return d.ID, nil
}

// Renombrar cambia la ruta de un documento sin cambiar su identificador.
func (m *Manifiesto) Renombrar(id, ruta string) error {
	for i := range m.Documentos {
		if m.Documentos[i].ID == id {
			anterior := m.Documentos[i].Ruta
			m.Documentos[i].Ruta = ruta
			if err := m.validar(); err != nil {
				m.Documentos[i].Ruta = anterior
				return err
			}
			return nil
		}
	}
	return ilegible("documento-desconocido")
}

func fusionar(r resto, conocidos map[string]any) map[string]any {
	salida := make(map[string]any, len(r)+len(conocidos))
	for k, v := range r {
		salida[k] = v
	}
	maps.Copy(salida, conocidos)
	return salida
}

// Serializar escribe el manifiesto en UTF-8 sin BOM, con las propiedades
// desconocidas conservadas. Un formato posterior no se reescribe.
func (m *Manifiesto) Serializar() ([]byte, error) {
	if m.Posterior() {
		return nil, validation.Nuevo(CodigoFormatoPosterior, nil)
	}
	if err := m.validar(); err != nil {
		return nil, err
	}
	proyecto := fusionar(m.Proyecto.resto, map[string]any{"id": m.Proyecto.ID, "nombre": m.Proyecto.Nombre})
	docs := make([]any, 0, len(m.Documentos))
	for _, d := range m.Documentos {
		c := map[string]any{"id": d.ID, "tipo": d.Tipo, "vinculado": d.Vinculado}
		if !d.Vinculado {
			c["ruta"] = d.Ruta
		}
		o := fusionar(d.resto, c)
		if d.Vinculado {
			delete(o, "ruta")
		}
		docs = append(docs, o)
	}
	vistas := make([]any, 0, len(m.Vistas))
	for _, v := range m.Vistas {
		o := fusionar(v.resto, map[string]any{"id": v.ID, "documento": v.Documento, "ruta": v.Ruta})
		vistas = append(vistas, o)
	}
	producto := m.Producto
	if producto == "" {
		producto = VersionProducto
	}
	raiz := fusionar(m.resto, map[string]any{"formato": m.Formato, "producto": producto,
		"proyecto": proyecto, "documentos": docs, "vistas": vistas})
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(raiz); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
