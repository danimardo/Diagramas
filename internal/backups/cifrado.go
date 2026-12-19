package backups

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"

	"diagramas/internal/validation"
)

// Códigos del cifrado. Una clave errónea y una copia manipulada dan el
// mismo código: GCM no las distingue y no conviene dar pistas.
const (
	CodigoCopiaRechazada     = "COP-COPIA-RECHAZADA"
	CodigoFormatoDesconocido = "COP-FORMATO-DESCONOCIDO"
	CodigoContrasenaNoValida = "COP-CONTRASENA-NO-VALIDA"
)

// Parametros de Argon2id guardados en la cabecera (R-008).
type Parametros struct {
	MemoriaKiB uint32
	Pasadas    uint32
	Hilos      uint32
}

// ParametrosIniciales: 64 MiB y 3 pasadas (D-002-3); 4 hilos, decidido por
// delegación.
func ParametrosIniciales() Parametros { return Parametros{MemoriaKiB: 64 * 1024, Pasadas: 3, Hilos: 4} }

// Formato: magia y versión (8), algoritmo (1), memoria (4), pasadas (4),
// hilos (4), tamaño de fragmento (4), sal (16) y prefijo de nonce (8). Cada
// fragmento: bandera final (1), longitud (4) y texto cifrado con etiqueta.
// El nonce es el prefijo más el índice de 32 bits; el AAD es la cabecera, el
// índice y la bandera final (T035).
const (
	magia            = "DGCOPIA\x01"
	algoritmo        = 1
	longitudSal      = 16
	longitudPrefijo  = 8
	longitudCabecera = 8 + 1 + 4*4 + longitudSal + longitudPrefijo
	TamanoFragmento  = 1 << 20
	minFragmento     = 4 << 10
	maxFragmento     = 4 << 20
	minContrasena    = 8
	maxContrasena    = 1024
	longitudClave    = 32
	longitudEtiqueta = 16
)

func copiaRechazada() error { return validation.Nuevo(CodigoCopiaRechazada, nil) }

func validarContrasena(c string) error {
	if !utf8.ValidString(c) || utf8.RuneCountInString(c) < minContrasena || len(c) > maxContrasena {
		return validation.Nuevo(CodigoContrasenaNoValida, nil)
	}
	return nil
}

func (p Parametros) validos() bool {
	return p.MemoriaKiB >= 8*1024 && p.MemoriaKiB <= 1024*1024 && p.Pasadas >= 1 && p.Pasadas <= 10 && p.Hilos >= 1 && p.Hilos <= 16
}

func aead(contrasena string, sal []byte, p Parametros) (cipher.AEAD, error) {
	k := argon2.IDKey([]byte(contrasena), sal, p.Pasadas, p.MemoriaKiB, uint8(p.Hilos), longitudClave) //nolint:gosec // hilos acotados a 16
	bloque, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(bloque)
}

func nonce(prefijo []byte, indice uint32) []byte {
	n := make([]byte, 12)
	copy(n, prefijo)
	binary.BigEndian.PutUint32(n[8:], indice)
	return n
}

func aad(cabecera []byte, indice uint32, final bool) []byte {
	a := make([]byte, 0, len(cabecera)+5)
	a = append(a, cabecera...)
	a = binary.BigEndian.AppendUint32(a, indice)
	if final {
		return append(a, 1)
	}
	return append(a, 0)
}

// Cifrar cifra src en dst con los parámetros iniciales.
func Cifrar(dst io.Writer, src io.Reader, contrasena string) error {
	return cifrarCon(dst, src, contrasena, ParametrosIniciales(), TamanoFragmento)
}

func cifrarCon(dst io.Writer, src io.Reader, contrasena string, p Parametros, fragmento int) error {
	if err := validarContrasena(contrasena); err != nil {
		return err
	}
	cab := make([]byte, 0, longitudCabecera)
	cab = append(cab, magia...)
	cab = append(cab, algoritmo)
	cab = binary.BigEndian.AppendUint32(cab, p.MemoriaKiB)
	cab = binary.BigEndian.AppendUint32(cab, p.Pasadas)
	cab = binary.BigEndian.AppendUint32(cab, p.Hilos)
	cab = binary.BigEndian.AppendUint32(cab, uint32(fragmento)) //nolint:gosec // fragmento acotado
	aleatorio := make([]byte, longitudSal+longitudPrefijo)
	if _, err := rand.Read(aleatorio); err != nil {
		return err
	}
	cab = append(cab, aleatorio...)
	g, err := aead(contrasena, aleatorio[:longitudSal], p)
	if err != nil {
		return err
	}
	if _, err = dst.Write(cab); err != nil {
		return err
	}
	prefijo := aleatorio[longitudSal:]
	actual := make([]byte, fragmento)
	siguiente := make([]byte, fragmento)
	n, err := io.ReadFull(src, actual)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return err
	}
	for indice := uint32(0); ; indice++ {
		m := 0
		if n == fragmento {
			m, err = io.ReadFull(src, siguiente)
			if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
				return err
			}
		}
		final := m == 0
		sellado := g.Seal(nil, nonce(prefijo, indice), actual[:n], aad(cab, indice, final))
		marco := make([]byte, 0, 5+len(sellado))
		if final {
			marco = append(marco, 1)
		} else {
			marco = append(marco, 0)
		}
		marco = binary.BigEndian.AppendUint32(marco, uint32(len(sellado))) //nolint:gosec // acotado por el fragmento
		if _, err = dst.Write(append(marco, sellado...)); err != nil {
			return err
		}
		if final {
			return nil
		}
		actual, siguiente, n = siguiente, actual, m
	}
}

// leerCabecera valida la cabecera y deriva la clave.
func leerCabecera(src io.Reader, contrasena string) (cipher.AEAD, []byte, int, error) {
	cab := make([]byte, longitudCabecera)
	if _, err := io.ReadFull(src, cab); err != nil || !bytes.Equal(cab[:8], []byte(magia)) || cab[8] != algoritmo {
		return nil, nil, 0, validation.Nuevo(CodigoFormatoDesconocido, nil)
	}
	p := Parametros{
		MemoriaKiB: binary.BigEndian.Uint32(cab[9:]),
		Pasadas:    binary.BigEndian.Uint32(cab[13:]),
		Hilos:      binary.BigEndian.Uint32(cab[17:]),
	}
	fragmento := binary.BigEndian.Uint32(cab[21:])
	if !p.validos() || fragmento < minFragmento || fragmento > maxFragmento {
		return nil, nil, 0, copiaRechazada()
	}
	g, err := aead(contrasena, cab[25:25+longitudSal], p)
	if err != nil {
		return nil, nil, 0, copiaRechazada()
	}
	return g, cab, int(fragmento), nil
}

// recorrer autentica todos los fragmentos y, si dst no es nil, escribe el
// texto en claro fragmento a fragmento.
func recorrer(dst io.Writer, src io.Reader, g cipher.AEAD, cab []byte, fragmento int) error {
	prefijo := cab[25+longitudSal:]
	marco := make([]byte, 5)
	for indice := uint32(0); ; indice++ {
		if _, err := io.ReadFull(src, marco); err != nil {
			return copiaRechazada() // truncada o sin fragmento final
		}
		final := marco[0] == 1
		if marco[0] > 1 {
			return copiaRechazada()
		}
		n := binary.BigEndian.Uint32(marco[1:])
		if n < longitudEtiqueta || n > uint32(fragmento+longitudEtiqueta) { //nolint:gosec // fragmento acotado
			return copiaRechazada()
		}
		sellado := make([]byte, n)
		if _, err := io.ReadFull(src, sellado); err != nil {
			return copiaRechazada()
		}
		claro, err := g.Open(nil, nonce(prefijo, indice), sellado, aad(cab, indice, final))
		if err != nil {
			return copiaRechazada()
		}
		if dst != nil {
			if _, err = dst.Write(claro); err != nil {
				return err
			}
		}
		if final {
			var sobra [1]byte
			if m, _ := src.Read(sobra[:]); m != 0 {
				return copiaRechazada()
			}
			return nil
		}
		if indice == ^uint32(0) {
			return copiaRechazada()
		}
	}
}

// Descifrar autentica la copia completa antes de escribir nada en dst y la
// descifra después. Con clave errónea o copia manipulada no escribe nada.
func Descifrar(dst io.Writer, src io.ReadSeeker, contrasena string) error {
	g, cab, fragmento, err := leerCabecera(src, contrasena)
	if err != nil {
		return err
	}
	if err = recorrer(nil, src, g, cab, fragmento); err != nil {
		return err
	}
	if _, err = src.Seek(int64(longitudCabecera), io.SeekStart); err != nil {
		return err
	}
	return recorrer(dst, src, g, cab, fragmento)
}

// Comprobar autentica la copia sin descifrarla a ningún sitio.
func Comprobar(src io.Reader, contrasena string) error {
	g, cab, fragmento, err := leerCabecera(src, contrasena)
	if err != nil {
		return err
	}
	return recorrer(nil, src, g, cab, fragmento)
}
