// Package webp codifica imágenes en WebP sin pérdida (VP8L), limitado a ese
// modo (011 D-011-2, opción A; RF-041). Sin transformaciones ni caché de
// color: píxeles literales y referencias hacia atrás al píxel anterior y al
// de la fila superior, con códigos prefijo canónicos de longitud acotada.
// Es determinista. La conformidad se comprueba contra el decodificador de
// golang.org/x/image/webp.
package webp

import (
	"bufio"
	"encoding/binary"
	"image"
	"image/color"
	"io"
	"strconv"

	"diagramas/internal/validation"
)

// CodigoDimensiones: anchura o altura fuera de 1…16384 (límite de VP8L).
const CodigoDimensiones = "EXP-WEBP-DIMENSIONES"

// MaxLado es el lado máximo que admite VP8L (14 bits).
const MaxLado = 16384

const (
	alfabetoVerde     = 256 + 24 // literales y prefijos de longitud, sin caché
	alfabetoDistancia = 40
	longitudMaxima    = 4096
	longitudMinima    = 3
	bitsMaxCodigo     = 15
	bitsMaxLongitudes = 7
	// códigos de plano (VP8L 4.2.2): 1 es (0,1), la fila superior; 2 es
	// (1,0), el píxel anterior.
	planoArriba    = 1
	planoIzquierda = 2
)

// Codificar escribe img en w como WebP sin pérdida.
func Codificar(w io.Writer, img image.Image) error {
	b := img.Bounds()
	an, al := b.Dx(), b.Dy()
	if an < 1 || al < 1 || an > MaxLado || al > MaxLado {
		return validation.Nuevo(CodigoDimensiones, map[string]string{"ancho": strconv.Itoa(an), "alto": strconv.Itoa(al), "maximo": strconv.Itoa(MaxLado)})
	}
	px, alfa := argb(img)
	ts := tokens(px, an)
	cuerpo := codificarImagen(ts, an, al, alfa)

	tam := 4 + 8 + len(cuerpo)
	relleno := len(cuerpo) % 2
	bw := bufio.NewWriter(w)
	var cab [20]byte
	copy(cab[0:4], "RIFF")
	binary.LittleEndian.PutUint32(cab[4:8], uint32(tam+relleno)) //nolint:gosec // acotado: 16384² píxeles caben en 32 bits
	copy(cab[8:12], "WEBP")
	copy(cab[12:16], "VP8L")
	binary.LittleEndian.PutUint32(cab[16:20], uint32(len(cuerpo))) //nolint:gosec // acotado como el anterior
	if _, err := bw.Write(cab[:]); err != nil {
		return err
	}
	if _, err := bw.Write(cuerpo); err != nil {
		return err
	}
	if relleno == 1 {
		if err := bw.WriteByte(0); err != nil {
			return err
		}
	}
	return bw.Flush()
}

// argb devuelve los píxeles en ARGB sin premultiplicar y si algún píxel no
// es opaco.
func argb(img image.Image) ([]uint32, bool) {
	b := img.Bounds()
	px := make([]uint32, 0, b.Dx()*b.Dy())
	alfa := false
	n, esNRGBA := img.(*image.NRGBA)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			var c color.NRGBA
			if esNRGBA {
				c = n.NRGBAAt(x, y)
			} else {
				c, _ = color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			}
			if c.A != 0xff {
				alfa = true
			}
			px = append(px, uint32(c.A)<<24|uint32(c.R)<<16|uint32(c.G)<<8|uint32(c.B))
		}
	}
	return px, alfa
}

// token es un píxel literal (longitud 0) o una copia de longitud desde un
// código de plano.
type token struct {
	argb     uint32
	longitud int
	plano    int
}

func tokens(px []uint32, ancho int) []token {
	var ts []token
	for i := 0; i < len(px); {
		mejor, plano := 0, 0
		if i >= 1 {
			if n := racha(px, i, 1); n > mejor {
				mejor, plano = n, planoIzquierda
			}
		}
		if i >= ancho {
			if n := racha(px, i, ancho); n > mejor {
				mejor, plano = n, planoArriba
			}
		}
		if mejor >= longitudMinima {
			ts = append(ts, token{longitud: mejor, plano: plano})
			i += mejor
			continue
		}
		ts = append(ts, token{argb: px[i]})
		i++
	}
	return ts
}

func racha(px []uint32, i, dist int) int {
	n := 0
	for i+n < len(px) && n < longitudMaxima && px[i+n] == px[i+n-dist] {
		n++
	}
	return n
}

// prefijo codifica un valor ≥ 1 como en VP8L 5.2.2: código, bits extra y su
// valor.
func prefijo(v int) (codigo, extra, valor int) {
	d := v - 1
	if d < 2 {
		return d, 0, 0
	}
	hb := 0
	for x := d; x > 1; x >>= 1 {
		hb++
	}
	sb := (d >> (hb - 1)) & 1
	extra = hb - 1
	return 2*hb + sb, extra, d & (1<<extra - 1)
}

func codificarImagen(ts []token, an, al int, alfa bool) []byte {
	hVerde := make([]int, alfabetoVerde)
	hRojo := make([]int, 256)
	hAzul := make([]int, 256)
	hAlfa := make([]int, 256)
	hDist := make([]int, alfabetoDistancia)
	for _, t := range ts {
		if t.longitud == 0 {
			hVerde[t.argb>>8&0xff]++
			hRojo[t.argb>>16&0xff]++
			hAzul[t.argb&0xff]++
			hAlfa[t.argb>>24]++
			continue
		}
		c, _, _ := prefijo(t.longitud)
		hVerde[256+c]++
		d, _, _ := prefijo(t.plano)
		hDist[d]++
	}
	var e escritor
	e.bits(0x2f, 8)
	e.bits(an-1, 14)
	e.bits(al-1, 14)
	if alfa {
		e.bits(1, 1)
	} else {
		e.bits(0, 1)
	}
	e.bits(0, 3) // versión
	e.bits(0, 1) // sin transformaciones
	e.bits(0, 1) // sin caché de color
	e.bits(0, 1) // sin metacódigos prefijo
	cods := [5]codigo{}
	for i, h := range [][]int{hVerde, hRojo, hAzul, hAlfa, hDist} {
		cods[i] = escribirCodigo(&e, h)
	}
	for _, t := range ts {
		if t.longitud == 0 {
			cods[0].poner(&e, int(t.argb>>8&0xff))
			cods[1].poner(&e, int(t.argb>>16&0xff))
			cods[2].poner(&e, int(t.argb&0xff))
			cods[3].poner(&e, int(t.argb>>24))
			continue
		}
		c, x, v := prefijo(t.longitud)
		cods[0].poner(&e, 256+c)
		e.bits(v, x)
		c, x, v = prefijo(t.plano)
		cods[4].poner(&e, c)
		e.bits(v, x)
	}
	return e.cerrar()
}

// --- Bits -------------------------------------------------------------------

type escritor struct {
	buf  []byte
	acum uint64
	n    int
}

// bits escribe los n bits bajos de v, el menos significativo primero.
func (e *escritor) bits(v, n int) {
	if n == 0 {
		return
	}
	e.acum |= uint64(v&(1<<n-1)) << e.n //nolint:gosec // v se enmascara a n ≤ 15 bits, no negativos
	e.n += n
	for e.n >= 8 {
		e.buf = append(e.buf, byte(e.acum&0xff))
		e.acum >>= 8
		e.n -= 8
	}
}

func (e *escritor) cerrar() []byte {
	if e.n > 0 {
		e.buf = append(e.buf, byte(e.acum&0xff))
		e.acum, e.n = 0, 0
	}
	return e.buf
}

// --- Códigos prefijo ----------------------------------------------------------

// codigo canónico: longitudes y códigos con los bits invertidos, listos para
// escribirse el menos significativo primero.
type codigo struct {
	longitudes []int
	codigos    []uint32
}

func (c codigo) poner(e *escritor, s int) {
	e.bits(int(c.codigos[s]), c.longitudes[s])
}

func canonico(lon []int) codigo {
	maxL := 0
	for _, l := range lon {
		maxL = max(maxL, l)
	}
	cuenta := make([]int, maxL+1)
	for _, l := range lon {
		if l > 0 {
			cuenta[l]++
		}
	}
	siguiente := make([]uint32, maxL+2)
	var cod uint32
	for l := 1; l <= maxL; l++ {
		cod = (cod + uint32(cuenta[l-1])) << 1 //nolint:gosec // cuenta ≤ 280 símbolos
		if l == 1 {
			cod = 0
		}
		siguiente[l] = cod
	}
	c := codigo{longitudes: lon, codigos: make([]uint32, len(lon))}
	for s, l := range lon {
		if l == 0 {
			continue
		}
		c.codigos[s] = invertir(siguiente[l], l)
		siguiente[l]++
	}
	return c
}

func invertir(v uint32, n int) uint32 {
	var r uint32
	for range n {
		r = r<<1 | v&1
		v >>= 1
	}
	return r
}

// longitudesHuffman calcula longitudes de Huffman acotadas a maxBits: si el
// árbol supera el límite, aplana las frecuencias y repite.
func longitudesHuffman(h []int, maxBits int) []int {
	f := append([]int(nil), h...)
	for {
		lon := huffman(f)
		ok := true
		for _, l := range lon {
			if l > maxBits {
				ok = false
				break
			}
		}
		if ok {
			return lon
		}
		for i := range f {
			if f[i] > 0 {
				f[i] = f[i]/2 + 1
			}
		}
	}
}

// huffman devuelve las longitudes de un código de Huffman; con un solo
// símbolo usado, longitud 1. Desempata por índice para ser determinista.
func huffman(f []int) []int {
	type nodo struct {
		peso, hijoA, hijoB, simbolo, orden int
	}
	var nodos []nodo
	var cola []int
	for s, p := range f {
		if p > 0 {
			nodos = append(nodos, nodo{peso: p, hijoA: -1, hijoB: -1, simbolo: s, orden: len(nodos)})
			cola = append(cola, len(nodos)-1)
		}
	}
	lon := make([]int, len(f))
	if len(cola) == 1 {
		lon[nodos[0].simbolo] = 1
		return lon
	}
	menor := func(a, b int) bool {
		if nodos[a].peso != nodos[b].peso {
			return nodos[a].peso < nodos[b].peso
		}
		return nodos[a].orden < nodos[b].orden
	}
	sacar := func() int {
		m := 0
		for i := 1; i < len(cola); i++ {
			if menor(cola[i], cola[m]) {
				m = i
			}
		}
		x := cola[m]
		cola = append(cola[:m], cola[m+1:]...)
		return x
	}
	for len(cola) > 1 {
		a, b := sacar(), sacar()
		nodos = append(nodos, nodo{peso: nodos[a].peso + nodos[b].peso, hijoA: a, hijoB: b, simbolo: -1, orden: len(nodos)})
		cola = append(cola, len(nodos)-1)
	}
	var recorrer func(i, d int)
	recorrer = func(i, d int) {
		n := nodos[i]
		if n.simbolo >= 0 {
			lon[n.simbolo] = d
			return
		}
		recorrer(n.hijoA, d+1)
		recorrer(n.hijoB, d+1)
	}
	if len(cola) == 1 {
		recorrer(cola[0], 0)
	}
	return lon
}

var ordenLongitudes = [19]int{17, 18, 0, 1, 2, 3, 4, 5, 16, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}

// escribirCodigo escribe el código prefijo del histograma y lo devuelve. Con
// cero, uno o dos símbolos menores de 256 usa el código simple, que no
// gasta bits por símbolo cuando solo hay uno.
func escribirCodigo(e *escritor, h []int) codigo {
	var usados []int
	for s, n := range h {
		if n > 0 {
			usados = append(usados, s)
		}
	}
	if len(usados) <= 2 && (len(usados) == 0 || usados[len(usados)-1] < 256) {
		lon := make([]int, len(h))
		e.bits(1, 1) // código simple
		if len(usados) == 0 {
			usados = []int{0}
		}
		e.bits(len(usados)-1, 1)
		if usados[0] < 2 {
			e.bits(0, 1)
			e.bits(usados[0], 1)
		} else {
			e.bits(1, 1)
			e.bits(usados[0], 8)
		}
		if len(usados) == 2 {
			e.bits(usados[1], 8)
			lon[usados[0]], lon[usados[1]] = 1, 1
			return canonico(lon)
		}
		// Un solo símbolo: el decodificador no lee bits.
		return codigo{longitudes: lon, codigos: make([]uint32, len(h))}
	}
	lon := longitudesHuffman(h, bitsMaxCodigo)
	// Longitudes del alfabeto como símbolos 0…15, con 17 y 18 para rachas
	// de ceros.
	type sim struct{ s, extra, nExtra int }
	var seq []sim
	for i := 0; i < len(lon); {
		if lon[i] != 0 {
			seq = append(seq, sim{s: lon[i]})
			i++
			continue
		}
		j := i
		for j < len(lon) && lon[j] == 0 && j-i < 138 {
			j++
		}
		n := j - i
		switch {
		case n >= 11:
			seq = append(seq, sim{s: 18, extra: n - 11, nExtra: 7})
		case n >= 3:
			seq = append(seq, sim{s: 17, extra: n - 3, nExtra: 3})
		default:
			for range n {
				seq = append(seq, sim{s: 0})
			}
		}
		i = j
	}
	hl := make([]int, 19)
	for _, x := range seq {
		hl[x.s]++
	}
	ll := longitudesHuffman(hl, bitsMaxLongitudes)
	// Un único símbolo de longitudes daría un código de cero bits que el
	// decodificador no admite en este nivel: se fuerza un segundo.
	if usadosEn(ll) < 2 {
		for s := range ll {
			if ll[s] == 0 {
				ll[s] = 1
				break
			}
		}
		for s := range ll {
			if ll[s] > 0 {
				ll[s] = 1
			}
		}
	}
	cl := canonico(ll)
	n := 19
	for n > 4 && ll[ordenLongitudes[n-1]] == 0 {
		n--
	}
	e.bits(0, 1) // código normal
	e.bits(n-4, 4)
	for i := range n {
		e.bits(ll[ordenLongitudes[i]], 3)
	}
	e.bits(0, 1) // sin max_symbol: se leen todas las longitudes
	for _, x := range seq {
		cl.poner(e, x.s)
		e.bits(x.extra, x.nExtra)
	}
	return canonico(lon)
}

func usadosEn(l []int) int {
	n := 0
	for _, x := range l {
		if x > 0 {
			n++
		}
	}
	return n
}
