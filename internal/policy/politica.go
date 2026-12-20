// Package policy verifica la política firmada de versión mínima (RF-074,
// RF-131), conserva la última válida y decide con GuardaPolitica qué
// operaciones admite el estado actual (RF-130, RF-ACL-073). No conoce Wails:
// lo consultan el escritorio y la CLI.
package policy

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"diagramas/internal/validation"
)

// Códigos estables del contrato (contracts/servicios.md de 016).
const (
	CodigoFirmaNoValida = "POL-FIRMA-NO-VALIDA"
	CodigoAnterior      = "POL-ANTERIOR"
	CodigoTamano        = "POL-TAMAÑO"
	CodigoFormato       = "POL-FORMATO"
	CodigoSinRed        = "POL-SIN-RED"
	CodigoRestringido   = "POL-RESTRINGIDO"
)

// Topes (VAL-003, T037).
const (
	MaxBytes          = 256 * 1024
	MaxBytesFirma     = 1024
	MaxAvisos         = 16
	MaxTextoAviso     = 500
	MaxVersionesAviso = 64
	// FormatoActual es la única versión de formato que entiende este producto.
	FormatoActual = 1
)

// Tipos de aviso admitidos: solo informativos (RF-074).
const (
	AvisoSeguridad        = "seguridad"
	AvisoIncompatibilidad = "incompatibilidad"
)

// ClavePublica es una clave Ed25519 incrustada con un identificador estable.
// Durante una rotación (RF-131) conviven la vigente y la anterior.
type ClavePublica struct {
	ID    string
	Clave ed25519.PublicKey
}

// Aviso informativo de la política. El texto es texto plano acotado.
type Aviso struct {
	Tipo      string `json:"tipo"`
	Texto     string `json:"texto"`
	Versiones string `json:"versiones,omitempty"`
}

// Politica verificada (data-model.md).
type Politica struct {
	Formato    int
	Emitida    time.Time
	MinVersion string
	Avisos     []Aviso
	ClaveUsada string
}

// Verificada es una política con su huella y los bytes firmados, para poder
// guardarla tal cual y volver a verificarla al arrancar.
type Verificada struct {
	Politica
	Hash  string
	Datos []byte
	Firma []byte
}

// Verificador comprueba firmas con las claves públicas incrustadas.
type Verificador struct {
	claves []ClavePublica
}

// NuevoVerificador crea un verificador. Sin claves rechaza toda política.
func NuevoVerificador(claves ...ClavePublica) *Verificador {
	v := &Verificador{}
	for _, c := range claves {
		if len(c.Clave) == ed25519.PublicKeySize {
			v.claves = append(v.claves, c)
		}
	}
	return v
}

// TieneClaves indica si hay alguna clave con la que verificar.
func (v *Verificador) TieneClaves() bool { return len(v.claves) > 0 }

// Verificar comprueba tamaño, firma y formato, en ese orden: nada del
// contenido se interpreta antes de verificar la firma.
func (v *Verificador) Verificar(datos, firma []byte) (Politica, error) {
	r, err := v.VerificarArchivos(datos, firma)
	return r.Politica, err
}

// VerificarArchivos es Verificar y además devuelve la huella y los bytes.
func (v *Verificador) VerificarArchivos(datos, firma []byte) (Verificada, error) {
	if len(datos) > MaxBytes {
		return Verificada{}, validation.Nuevo(CodigoTamano, map[string]string{"maximo": "262144"})
	}
	sig, ok := decodificarFirma(firma)
	if !ok {
		return Verificada{}, validation.Nuevo(CodigoFirmaNoValida, nil)
	}
	usada := ""
	for _, c := range v.claves {
		if ed25519.Verify(c.Clave, datos, sig) {
			usada = c.ID
			break
		}
	}
	if usada == "" {
		return Verificada{}, validation.Nuevo(CodigoFirmaNoValida, nil)
	}
	p, err := interpretar(datos)
	if err != nil {
		return Verificada{}, err
	}
	p.ClaveUsada = usada
	suma := sha256.Sum256(datos)
	return Verificada{Politica: p, Hash: hex.EncodeToString(suma[:]), Datos: bytes.Clone(datos), Firma: bytes.Clone(firma)}, nil
}

// decodificarFirma admite la firma en base64 (con espacios o salto final) o
// los 64 bytes en bruto.
func decodificarFirma(firma []byte) ([]byte, bool) {
	if len(firma) > MaxBytesFirma {
		return nil, false
	}
	if len(firma) == ed25519.SignatureSize {
		if s, err := base64.StdEncoding.DecodeString(string(firma)); err != nil || len(s) != ed25519.SignatureSize {
			return firma, true
		}
	}
	s, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(firma)))
	if err != nil || len(s) != ed25519.SignatureSize {
		return nil, false
	}
	return s, true
}

// archivo es el JSON publicado. Los campos desconocidos se ignoran (VAL-002).
type archivo struct {
	Formato    *int    `json:"formato"`
	Emitida    *string `json:"emitida"`
	MinVersion *string `json:"min_version"`
	Avisos     []Aviso `json:"avisos"`
}

func interpretar(datos []byte) (Politica, error) {
	formato := validation.Nuevo(CodigoFormato, nil)
	var a archivo
	if err := json.Unmarshal(datos, &a); err != nil {
		return Politica{}, formato
	}
	if a.Formato == nil || *a.Formato != FormatoActual || a.Emitida == nil || a.MinVersion == nil {
		return Politica{}, formato
	}
	emitida, err := time.Parse(time.RFC3339, *a.Emitida)
	if err != nil {
		return Politica{}, formato
	}
	if _, err := ParsearVersion(*a.MinVersion); err != nil {
		return Politica{}, formato
	}
	p := Politica{Formato: *a.Formato, Emitida: emitida.UTC(), MinVersion: strings.TrimPrefix(*a.MinVersion, "v")}
	for _, av := range a.Avisos {
		if len(p.Avisos) == MaxAvisos {
			break
		}
		if av.Tipo != AvisoSeguridad && av.Tipo != AvisoIncompatibilidad {
			continue
		}
		texto := TextoPlano(av.Texto, MaxTextoAviso)
		if texto == "" {
			continue
		}
		p.Avisos = append(p.Avisos, Aviso{Tipo: av.Tipo, Texto: texto, Versiones: TextoPlano(av.Versiones, MaxVersionesAviso)})
	}
	return p, nil
}

// TextoPlano retira los caracteres de control, agrupa los espacios y acota a
// max caracteres (T037). El escape para HTML lo hace la interfaz al mostrarlo
// como texto, nunca como marcado.
func TextoPlano(s string, max int) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}
	limpio := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, s)
	limpio = strings.Join(strings.Fields(limpio), " ")
	if utf8.RuneCountInString(limpio) > max {
		limpio = string([]rune(limpio)[:max])
	}
	return limpio
}
