//go:build ignore

// Genera los proyectos sintéticos y los paquetes hostiles de CA-097 (002 T002).
// Uso desde la raíz: go run tests/fixtures/proyectos/generar.go
// Es determinista: los archivos ZIP llevan fechas fijas.
package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"
)

const dir = "tests/fixtures/proyectos"

var fecha = time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)

const manifiestoVentas = `{
  "formato": 1,
  "producto": "0.1.0",
  "proyecto": { "id": "5f0c7a52-3f7e-4c1e-9a55-0c6f4d2a9b11", "nombre": "Ventas" },
  "documentos": [
    { "id": "8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c222", "ruta": "modelos/ventas.dbml", "tipo": "dbml", "vinculado": false }
  ],
  "vistas": [
    { "id": "c3e19f40-2a6b-4d8e-8f17-5b2c6a7d8333", "documento": "8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c222", "ruta": "vistas/ventas-resumen.json" }
  ],
  "extensionFutura": { "conservar": true }
}
`

const dbmlVentas = `Table clientes {
  id integer [pk]
  nombre varchar
}

Table pedidos {
  id integer [pk]
  cliente_id integer [ref: > clientes.id]
}
`

type entrada struct {
	nombre string
	datos  []byte
	modo   fs.FileMode
}

func escribirZip(nombre string, entradas []entrada) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, e := range entradas {
		h := &zip.FileHeader{Name: e.nombre, Method: zip.Deflate, Modified: fecha}
		if e.modo != 0 {
			h.SetMode(e.modo)
		}
		f, err := w.CreateHeader(h)
		if err != nil {
			log.Fatal(err)
		}
		if _, err := f.Write(e.datos); err != nil {
			log.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		log.Fatal(err)
	}
	ruta := filepath.Join(dir, "hostiles", nombre)
	if err := os.WriteFile(ruta, buf.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("escrito", ruta, buf.Len(), "bytes")
}

func escribir(ruta, contenido string) {
	ruta = filepath.Join(dir, ruta)
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
		log.Fatal(err)
	}
}

func main() {
	// Proyecto sintético en carpeta, con una propiedad desconocida (VAL-002).
	escribir("ventas/manifest.json", manifiestoVentas)
	escribir("ventas/modelos/ventas.dbml", dbmlVentas)
	escribir("ventas/vistas/ventas-resumen.json", "{\"formato\":1,\"posiciones\":{}}\n")

	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, "hostiles", "x")), 0o755); err != nil {
		log.Fatal(err)
	}
	base := []entrada{
		{nombre: "manifest.json", datos: []byte(manifiestoVentas)},
		{nombre: "modelos/ventas.dbml", datos: []byte(dbmlVentas)},
	}
	con := func(extra entrada) []entrada { return append(append([]entrada{}, base...), extra) }

	// Paquete válido de referencia, con el mismo manifiesto que la carpeta.
	escribirZip("valido.diagramas", base)
	// CA-097: los cinco paquetes hostiles.
	escribirZip("ruta-relativa-fuera.diagramas", con(entrada{nombre: "../fuera.txt", datos: []byte("fuera")}))
	escribirZip("ruta-absoluta.diagramas", con(entrada{nombre: "C:/Windows/Temp/absoluta.txt", datos: []byte("absoluta")}))
	escribirZip("enlace-simbolico.diagramas", con(entrada{nombre: "modelos/enlace.dbml", datos: []byte("../../../secreto.txt"), modo: fs.ModeSymlink | 0o777}))
	escribirZip("mayusculas-duplicadas.diagramas", con(entrada{nombre: "MODELOS/VENTAS.dbml", datos: []byte(dbmlVentas)}))
	// 10 MiB de ceros: relación de compresión muy superior a 100:1 (R-004).
	escribirZip("entrada-excesiva.diagramas", con(entrada{nombre: "modelos/enorme.dbml", datos: make([]byte, 10<<20)}))
	// 002 T036 (R1-16): nombres que Windows interpreta de otra forma.
	escribirZip("flujo-alternativo.diagramas", con(entrada{nombre: "modelos/ventas.dbml:oculto", datos: []byte("x")}))
	escribirZip("punto-final.diagramas", con(entrada{nombre: "modelos/ventas.dbml.", datos: []byte("x")}))
	escribirZip("nombre-reservado.diagramas", con(entrada{nombre: "modelos/con.txt", datos: []byte("x")}))
	escribirZip("nombre-corto.diagramas", con(entrada{nombre: "MODELO~1/ventas.dbml", datos: []byte("x")}))
	escribirZip("prefijo-extendido.diagramas", con(entrada{nombre: `\\?\C:\fuera.txt`, datos: []byte("x")}))
}
