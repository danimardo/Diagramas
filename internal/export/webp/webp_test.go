package webp_test

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"math/rand/v2"
	"testing"

	xwebp "golang.org/x/image/webp"

	"diagramas/internal/export/webp"
	"diagramas/internal/validation"
)

// decodificar usa el decodificador de referencia de golang.org/x/image.
func decodificar(t *testing.T, b []byte) *image.NRGBA {
	t.Helper()
	img, err := xwebp.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("el decodificador de referencia rechaza la salida: %v", err)
	}
	n, ok := img.(*image.NRGBA)
	if !ok {
		t.Fatalf("tipo decodificado %T, quiere *image.NRGBA (VP8L)", img)
	}
	return n
}

func igual(t *testing.T, nombre string, a image.Image, b *image.NRGBA) {
	t.Helper()
	if a.Bounds().Size() != b.Bounds().Size() {
		t.Fatalf("%s: tamaño %v, quiere %v", nombre, b.Bounds().Size(), a.Bounds().Size())
	}
	ab := a.Bounds()
	for y := range ab.Dy() {
		for x := range ab.Dx() {
			q := color.NRGBAModel.Convert(a.At(ab.Min.X+x, ab.Min.Y+y)).(color.NRGBA)
			g := b.NRGBAAt(b.Rect.Min.X+x, b.Rect.Min.Y+y)
			if q.A == 0 && g.A == 0 {
				continue // sin alfa, el color no importa
			}
			if q != g {
				t.Fatalf("%s: píxel (%d,%d) = %v, quiere %v", nombre, x, y, g, q)
			}
		}
	}
}

func imagenes() map[string]image.Image {
	out := map[string]image.Image{}
	uno := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	uno.SetNRGBA(0, 0, color.NRGBA{10, 20, 30, 255})
	out["1x1"] = uno

	plano := image.NewNRGBA(image.Rect(0, 0, 300, 200))
	for y := range 200 {
		for x := range 300 {
			c := color.NRGBA{255, 255, 255, 255}
			if x > 40 && x < 260 && y > 30 && y < 170 {
				c = color.NRGBA{0xe2, 0xe8, 0xf0, 255}
			}
			if y == 100 || x == 150 {
				c = color.NRGBA{0xc2, 0x5b, 0x3f, 255}
			}
			plano.SetNRGBA(x, y, c)
		}
	}
	out["diagrama-plano"] = plano

	alfa := image.NewNRGBA(image.Rect(0, 0, 64, 48))
	for y := range 48 {
		for x := range 64 {
			alfa.SetNRGBA(x, y, color.NRGBA{uint8(x * 4), uint8(y * 5), 128, uint8((x + y) * 2)})
		}
	}
	out["degradado-alfa"] = alfa

	ruido := image.NewNRGBA(image.Rect(0, 0, 97, 61))
	r := rand.New(rand.NewPCG(1, 2))
	for i := range ruido.Pix {
		ruido.Pix[i] = uint8(r.Uint32())
	}
	out["ruido"] = ruido

	// Un RGBA premultiplicado y con origen no nulo.
	rgba := image.NewRGBA(image.Rect(5, 7, 45, 37))
	for y := 7; y < 37; y++ {
		for x := 5; x < 45; x++ {
			rgba.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), 0, 255})
		}
	}
	out["rgba-desplazado"] = rgba
	return out
}

func TestConformidadConDecodificadorDeReferencia(t *testing.T) {
	for nombre, img := range imagenes() {
		t.Run(nombre, func(t *testing.T) {
			var b bytes.Buffer
			if err := webp.Codificar(&b, img); err != nil {
				t.Fatal(err)
			}
			igual(t, nombre, img, decodificar(t, b.Bytes()))
		})
	}
}

func TestCabeceraRIFFyAlfa(t *testing.T) {
	for nombre, img := range imagenes() {
		var b bytes.Buffer
		if err := webp.Codificar(&b, img); err != nil {
			t.Fatal(err)
		}
		d := b.Bytes()
		if string(d[0:4]) != "RIFF" || string(d[8:12]) != "WEBP" || string(d[12:16]) != "VP8L" {
			t.Fatalf("%s: cabecera %q", nombre, d[:16])
		}
		if int(binary.LittleEndian.Uint32(d[4:8])) != len(d)-8 || len(d)%2 != 0 {
			t.Errorf("%s: tamaño RIFF %d con archivo de %d", nombre, binary.LittleEndian.Uint32(d[4:8]), len(d))
		}
		// Bit 28 de la cabecera VP8L: alfa usado.
		cab := binary.LittleEndian.Uint32(d[21:25])
		quiere := nombre == "degradado-alfa" || nombre == "ruido"
		if got := cab>>28&1 == 1; got != quiere {
			t.Errorf("%s: alfa usado = %v, quiere %v", nombre, got, quiere)
		}
	}
}

func TestDeterministaYCompacto(t *testing.T) {
	img := imagenes()["diagrama-plano"]
	var a, b bytes.Buffer
	if err := webp.Codificar(&a, img); err != nil {
		t.Fatal(err)
	}
	if err := webp.Codificar(&b, img); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Error("salida no determinista")
	}
	// 300×200 píxeles en bruto son 240 kB; las referencias hacia atrás deben
	// reducir mucho un diagrama de colores planos.
	if a.Len() > 4000 {
		t.Errorf("diagrama plano en %d bytes, quiere menos de 4000", a.Len())
	}
}

func TestTopes(t *testing.T) {
	for _, r := range []image.Rectangle{image.Rect(0, 0, 0, 10), image.Rect(0, 0, 16385, 1), image.Rect(0, 0, 1, 16385)} {
		err := webp.Codificar(&bytes.Buffer{}, image.NewNRGBA(r))
		if !validation.Es(err, webp.CodigoDimensiones) {
			t.Errorf("%v: err = %v", r, err)
		}
	}
	// En el límite se admite.
	if err := webp.Codificar(&bytes.Buffer{}, image.NewNRGBA(image.Rect(0, 0, 16384, 1))); err != nil {
		t.Errorf("16384×1: %v", err)
	}
}

type escritorRoto struct{}

func (escritorRoto) Write([]byte) (int, error) { return 0, bytes.ErrTooLarge }

func TestErrorDeEscritura(t *testing.T) {
	if err := webp.Codificar(escritorRoto{}, imagenes()["1x1"]); err == nil {
		t.Fatal("un error de escritura no se propagó")
	}
}

// Imágenes aleatorias con paletas de 1 a 300 colores y zonas planas, para
// recorrer los códigos simples, los normales y las rachas.
func TestConformidadAleatoria(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 11))
	for caso := range 60 {
		an, al := 1+r.IntN(180), 1+r.IntN(120)
		colores := 1 + r.IntN(300)
		paleta := make([]color.NRGBA, colores)
		for i := range paleta {
			v := r.Uint32()
			paleta[i] = color.NRGBA{uint8(v), uint8(v >> 8), uint8(v >> 16), uint8(v >> 24)}
			if caso%3 == 0 {
				paleta[i].A = 255
			}
		}
		img := image.NewNRGBA(image.Rect(0, 0, an, al))
		actual := paleta[0]
		for i := range an * al {
			if r.IntN(8) == 0 {
				actual = paleta[r.IntN(colores)]
			}
			img.SetNRGBA(i%an, i/an, actual)
		}
		var b bytes.Buffer
		if err := webp.Codificar(&b, img); err != nil {
			t.Fatal(err)
		}
		igual(t, "aleatoria", img, decodificar(t, b.Bytes()))
	}
}
