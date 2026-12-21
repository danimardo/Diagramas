// Package claves genera y comprueba las claves de firma del producto (016
// T001 y T027). Son dos pares Ed25519 separados: el de la política firmada y
// el del actualizador. Lo ejecuta el promotor, no un agente: la clave privada
// no se imprime, no se registra y no sale de la carpeta que indique.
package claves

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Nombres de los archivos que se crean en la carpeta elegida.
const (
	ArchivoPoliticaPrivada    = "politica.key"
	ArchivoPoliticaPublica    = "politica.pub"
	ArchivoActualizadorPriv   = "actualizador.key"
	ArchivoActualizadorPublic = "actualizador.pub"
)

// Errores estables.
var (
	ErrEnRepositorio = errors.New("la carpeta está dentro de un repositorio Git: una clave privada nunca va a Git")
	ErrYaExisten     = errors.New("ya hay claves en la carpeta: no se sobrescriben")
	ErrCarpeta       = errors.New("carpeta no válida")
	ErrIDNoValido    = errors.New("el identificador de la clave de política no es válido")
	ErrClavePrueba   = errors.New("clave de prueba: no puede entrar en un binario de producción")
	ErrMismaClave    = errors.New("la política y el actualizador deben usar claves distintas")
	ErrClaveNoValida = errors.New("clave pública Ed25519 no válida")
)

var reID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,48}$`)

// Opciones de Generar.
type Opciones struct {
	// Carpeta donde se crean los cuatro archivos. Debe estar fuera de cualquier
	// repositorio Git.
	Carpeta string
	// IDPolitica identifica la clave de política en las claves incrustadas
	// (`id:base64`). Por defecto «politica-AAAA-MM».
	IDPolitica string
	// Ahora fija la fecha del identificador por defecto (pruebas).
	Ahora func() time.Time
	// Origen de los números aleatorios (pruebas). Por defecto crypto/rand.
	Aleatorio io.Reader
	// Prueba genera las claves deterministas de prueba, que ningún binario de
	// producción acepta (ComprobarProduccion). Solo para pruebas.
	Prueba bool
}

// Par es lo público de un par de claves.
type Par struct {
	// ID solo lo tiene la clave de política.
	ID string
	// Base64 es la clave pública Ed25519 de 32 bytes en base64, el formato que
	// se incrusta con -ldflags.
	Base64 string
	// ArchivoPrivado y ArchivoPublico son las rutas creadas. El contenido del
	// privado nunca se lee ni se devuelve.
	ArchivoPrivado string
	ArchivoPublico string
}

// Resultado de Generar: solo información pública.
type Resultado struct {
	Carpeta      string
	Politica     Par
	Actualizador Par
}

// ParDePrueba devuelve el par determinista de un rol. Cualquiera puede
// recalcularlo: por eso ComprobarProduccion lo rechaza.
func ParDePrueba(rol string) (ed25519.PublicKey, ed25519.PrivateKey) {
	semilla := sha256.Sum256([]byte("diagramas/claves-de-prueba/" + rol))
	priv := ed25519.NewKeyFromSeed(semilla[:])
	pub, _ := priv.Public().(ed25519.PublicKey) // siempre lo es
	return pub, priv
}

// Generar crea los dos pares en o.Carpeta. Se niega, sin escribir nada, si la
// carpeta está dentro de un repositorio Git o si ya hay claves. Los archivos
// privados se crean de forma exclusiva y con permisos solo para el usuario
// antes de escribir su contenido.
func Generar(o Opciones) (Resultado, error) {
	if strings.TrimSpace(o.Carpeta) == "" {
		return Resultado{}, ErrCarpeta
	}
	carpeta, err := filepath.Abs(o.Carpeta)
	if err != nil {
		return Resultado{}, ErrCarpeta
	}
	if en, errGit := dentroDeGit(carpeta); errGit != nil {
		return Resultado{}, errGit
	} else if en {
		return Resultado{}, ErrEnRepositorio
	}
	ahora := o.Ahora
	if ahora == nil {
		ahora = time.Now
	}
	id := o.IDPolitica
	if id == "" {
		id = "politica-" + ahora().UTC().Format("2006-01")
		if o.Prueba {
			id = IDPrefijoPrueba + "politica"
		}
	}
	if !reID.MatchString(id) {
		return Resultado{}, ErrIDNoValido
	}
	if o.Prueba && !strings.HasPrefix(id, IDPrefijoPrueba) {
		return Resultado{}, ErrIDNoValido
	}
	aleatorio := o.Aleatorio
	if aleatorio == nil {
		aleatorio = rand.Reader
	}

	nombres := []string{ArchivoPoliticaPrivada, ArchivoPoliticaPublica, ArchivoActualizadorPriv, ArchivoActualizadorPublic}
	if st, errStat := os.Stat(carpeta); errStat == nil {
		if !st.IsDir() {
			return Resultado{}, ErrCarpeta
		}
		for _, n := range nombres {
			if _, errN := os.Lstat(filepath.Join(carpeta, n)); errN == nil {
				return Resultado{}, fmt.Errorf("%w: %s", ErrYaExisten, n)
			}
		}
		if hay, _ := hayClavesEn(carpeta); hay {
			return Resultado{}, ErrYaExisten
		}
	} else if !errors.Is(errStat, os.ErrNotExist) {
		return Resultado{}, ErrCarpeta
	}

	var pubPol, pubAct ed25519.PublicKey
	var privPol, privAct ed25519.PrivateKey
	if o.Prueba {
		pubPol, privPol = ParDePrueba("politica")
		pubAct, privAct = ParDePrueba("actualizador")
	} else {
		if pubPol, privPol, err = ed25519.GenerateKey(aleatorio); err != nil {
			return Resultado{}, err
		}
		if pubAct, privAct, err = ed25519.GenerateKey(aleatorio); err != nil {
			return Resultado{}, err
		}
	}
	defer borrar(privPol)
	defer borrar(privAct)
	if pubPol.Equal(pubAct) {
		return Resultado{}, ErrMismaClave
	}
	pemPol, err := codificarPrivada(privPol)
	if err != nil {
		return Resultado{}, err
	}
	defer borrar(pemPol)
	pemAct, err := codificarPrivada(privAct)
	if err != nil {
		return Resultado{}, err
	}
	defer borrar(pemAct)
	pubPemPol, err := codificarPublica(pubPol)
	if err != nil {
		return Resultado{}, err
	}
	pubPemAct, err := codificarPublica(pubAct)
	if err != nil {
		return Resultado{}, err
	}

	if err = os.MkdirAll(carpeta, 0o700); err != nil {
		return Resultado{}, err
	}
	var creados []string
	deshacer := func() {
		for _, c := range creados {
			_ = os.Remove(c)
		}
	}
	escribir := func(nombre string, datos []byte, privado bool) error {
		ruta := filepath.Join(carpeta, nombre)
		modo := os.FileMode(0o644)
		if privado {
			modo = 0o600
		}
		f, errAbrir := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_EXCL, modo) //nolint:gosec // ruta bajo la carpeta elegida por el promotor
		if errAbrir != nil {
			if errors.Is(errAbrir, os.ErrExist) {
				return fmt.Errorf("%w: %s", ErrYaExisten, nombre)
			}
			return fmt.Errorf("no se pudo crear %s", nombre)
		}
		creados = append(creados, ruta)
		if privado {
			// Primero los permisos, después el contenido.
			if errACL := restringirAlUsuario(ruta); errACL != nil {
				_ = f.Close()
				return fmt.Errorf("no se pudieron restringir los permisos de %s: %w", nombre, errACL)
			}
		}
		_, errEsc := f.Write(datos)
		if errEsc == nil {
			errEsc = f.Sync()
		}
		if errCerrar := f.Close(); errEsc == nil {
			errEsc = errCerrar
		}
		if errEsc != nil {
			return fmt.Errorf("no se pudo escribir %s", nombre)
		}
		return nil
	}
	for _, e := range []struct {
		n       string
		d       []byte
		privado bool
	}{
		{ArchivoPoliticaPrivada, pemPol, true},
		{ArchivoActualizadorPriv, pemAct, true},
		{ArchivoPoliticaPublica, pubPemPol, false},
		{ArchivoActualizadorPublic, pubPemAct, false},
	} {
		if err = escribir(e.n, e.d, e.privado); err != nil {
			deshacer()
			return Resultado{}, err
		}
	}
	return Resultado{
		Carpeta: carpeta,
		Politica: Par{
			ID: id, Base64: base64.StdEncoding.EncodeToString(pubPol),
			ArchivoPrivado: filepath.Join(carpeta, ArchivoPoliticaPrivada), ArchivoPublico: filepath.Join(carpeta, ArchivoPoliticaPublica),
		},
		Actualizador: Par{
			Base64:         base64.StdEncoding.EncodeToString(pubAct),
			ArchivoPrivado: filepath.Join(carpeta, ArchivoActualizadorPriv), ArchivoPublico: filepath.Join(carpeta, ArchivoActualizadorPublic),
		},
	}, nil
}

func borrar(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

func codificarPrivada(k ed25519.PrivateKey) ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		return nil, err
	}
	defer borrar(der)
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

func codificarPublica(k ed25519.PublicKey) ([]byte, error) {
	der, err := x509.MarshalPKIXPublicKey(k)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), nil
}

// hayClavesEn dice si la carpeta ya tiene algún archivo de clave, aunque no se
// llame como los nuestros.
func hayClavesEn(carpeta string) (bool, error) {
	ents, err := os.ReadDir(carpeta)
	if err != nil {
		return false, err
	}
	for _, e := range ents {
		n := strings.ToLower(e.Name())
		if strings.HasSuffix(n, ".key") || strings.HasSuffix(n, ".pub") || strings.HasSuffix(n, ".pem") {
			return true, nil
		}
	}
	return false, nil
}

// dentroDeGit dice si la carpeta, o cualquiera de sus ancestros, contiene un
// `.git` (directorio o archivo, como en las copias de trabajo). Se resuelve el
// ancestro existente más cercano, también con su ruta real, para que un
// enlace no lo esconda.
func dentroDeGit(carpeta string) (bool, error) {
	actual := carpeta
	for {
		if _, err := os.Lstat(actual); err == nil {
			break
		} else if !errors.Is(err, os.ErrNotExist) {
			return false, ErrCarpeta
		}
		padre := filepath.Dir(actual)
		if padre == actual {
			return false, ErrCarpeta
		}
		actual = padre
	}
	real, err := filepath.EvalSymlinks(actual)
	if err != nil {
		return false, ErrCarpeta
	}
	for _, p := range []string{real, actual} {
		for d := p; ; {
			if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
				return true, nil
			}
			padre := filepath.Dir(d)
			if padre == d {
				break
			}
			d = padre
		}
	}
	return false, nil
}
