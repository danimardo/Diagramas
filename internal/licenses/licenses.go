// Package licenses genera el inventario de licencias de terceros que se
// distribuyen con Diagramas (D-016-2, T016, RF-077) y decide si cada licencia
// es compatible con distribuir el producto bajo Apache-2.0 (ASM-008, CON-015).
//
// Herramienta elegida por delegación (20-12-2026, docs/versiones.md): un
// generador propio sin dependencias nuevas que lee el grafo de módulos que se
// enlaza en el binario (`go list -deps` con GOOS=windows) y los archivos de
// bloqueo de npm (`frontend/package-lock.json` y `motores/js/package-lock.json`)
// con los textos de licencia de la caché de módulos y de node_modules. Funciona
// sin red. La salida alimenta «Acerca de» (UI-SCR-025) y el archivo de avisos
// que acompaña a NOTICE.
package licenses

import (
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Desconocida marca una licencia que no se pudo identificar.
const Desconocida = "desconocida"

// Componente de terceros.
type Componente struct {
	Nombre     string `json:"nombre"`
	Version    string `json:"version"`
	Ecosistema string `json:"ecosistema"`
	Licencia   string `json:"licencia"`
	Texto      string `json:"texto"`
}

// Inventario es el archivo generado.
type Inventario struct {
	Formato     int          `json:"formato"`
	Componentes []Componente `json:"componentes"`
}

// Ordenar deja el inventario en un orden estable.
func (inv *Inventario) Ordenar() {
	sort.Slice(inv.Componentes, func(i, j int) bool {
		a, b := inv.Componentes[i], inv.Componentes[j]
		if a.Ecosistema != b.Ecosistema {
			return a.Ecosistema < b.Ecosistema
		}
		if a.Nombre != b.Nombre {
			return a.Nombre < b.Nombre
		}
		return a.Version < b.Version
	})
}

//go:embed all:generados
var generados embed.FS

// ErrNoGenerado: falta ejecutar `wails3 task licencias`.
var ErrNoGenerado = errors.New("inventario de licencias no generado: ejecute `wails3 task licencias`")

// ArchivoInventario es el nombre del inventario dentro de generados/.
const ArchivoInventario = "terceros.json"

// Leer devuelve el inventario incrustado en el binario.
func Leer() ([]byte, error) {
	b, err := fs.ReadFile(generados, "generados/"+ArchivoInventario)
	if err != nil || len(b) == 0 {
		return nil, ErrNoGenerado
	}
	return b, nil
}

// ClasificarTexto identifica la licencia por su texto. MPL-2.0 y EPL-2.0 se
// reconocen primero porque su texto cita las GNU como licencias secundarias;
// después, las copyleft fuertes antes que las permisivas, para que un texto
// que las mencione nunca pase por permisivo.
func ClasificarTexto(texto string) string {
	t := strings.ToLower(strings.Join(strings.Fields(texto), " "))
	switch {
	case strings.Contains(t, "mozilla public license") && strings.Contains(t, "2.0"):
		return "MPL-2.0"
	case strings.Contains(t, "eclipse public license") && strings.Contains(t, "2.0"):
		return "EPL-2.0"
	case strings.Contains(t, "gnu affero general public license"):
		return "AGPL-3.0"
	case strings.Contains(t, "gnu lesser general public license"), strings.Contains(t, "gnu library general public license"):
		return "LGPL"
	case strings.Contains(t, "gnu general public license"):
		if strings.Contains(t, "version 2") && !strings.Contains(t, "version 3") {
			return "GPL-2.0"
		}
		return "GPL-3.0"
	case strings.Contains(t, "sqlite is public domain"), strings.Contains(t, "the author disclaims copyright to this source code"):
		return "blessing"
	case strings.Contains(t, "apache license") && strings.Contains(t, "version 2.0"):
		return "Apache-2.0"
	case strings.Contains(t, "sil open font license"):
		return "OFL-1.1"
	case strings.Contains(t, "permission is hereby granted, free of charge, to any person obtaining a copy"):
		return "MIT"
	case strings.Contains(t, "permission to use, copy, modify, and/or distribute this software for any purpose with or without fee is hereby granted"),
		strings.Contains(t, "permission to use, copy, modify, and distribute this software for any purpose with or without fee is hereby granted"):
		if strings.Contains(t, "copyright notice and this permission notice appear in all copies") || strings.Contains(t, "above copyright notice") {
			return "ISC"
		}
		return "0BSD"
	case strings.Contains(t, "redistribution and use in source and binary forms"):
		if strings.Contains(t, "neither the name") || strings.Contains(t, "names of its contributors") || strings.Contains(t, "name of the copyright holder") {
			return "BSD-3-Clause"
		}
		return "BSD-2-Clause"
	case strings.Contains(t, "this is free and unencumbered software released into the public domain"):
		return "Unlicense"
	case strings.Contains(t, "creative commons legal code") && strings.Contains(t, "cc0 1.0"):
		return "CC0-1.0"
	}
	return Desconocida
}

// compatibles son las licencias que permiten distribuir el producto bajo
// Apache-2.0 conservando sus avisos. MPL-2.0 y EPL-2.0 son copyleft débil por
// archivo: admitidas mientras Diagramas no modifique esos archivos (EPL-2.0
// para elkjs: decisión del promotor del 19-12-2026, NOTICE).
var compatibles = []string{
	"MIT", "MIT-0", "BSD-2-Clause", "BSD-3-Clause", "ISC", "0BSD", "Apache-2.0", "Zlib",
	"Unlicense", "CC0-1.0", "BlueOak-1.0.0", "OFL-1.1", "Python-2.0", "CC-BY-4.0",
	"MPL-2.0", "EPL-2.0", "blessing",
}

var reSeparador = regexp.MustCompile(`\s+(OR|AND)\s+`)

// Compatible evalúa una expresión SPDX sencilla: con OR basta una opción
// compatible; con AND hacen falta todas. Devuelve también el motivo.
func Compatible(expr string) (bool, string) {
	e := strings.TrimSpace(strings.NewReplacer("(", " ", ")", " ").Replace(expr))
	if e == "" || e == Desconocida {
		return false, "licencia no identificada"
	}
	ops := reSeparador.FindAllStringSubmatch(e, -1)
	partes := reSeparador.Split(e, -1)
	if len(ops) == 0 {
		if slices.Contains(compatibles, strings.TrimSpace(e)) {
			return true, ""
		}
		return false, "licencia no admitida: " + e
	}
	hayOR := false
	for _, op := range ops {
		if op[1] == "OR" {
			hayOR = true
		}
	}
	algun, todos := false, true
	for _, p := range partes {
		if slices.Contains(compatibles, strings.TrimSpace(p)) {
			algun = true
		} else {
			todos = false
		}
	}
	if (hayOR && algun) || (!hayOR && todos) {
		return true, ""
	}
	return false, "expresión no admitida: " + expr
}

// Codificar serializa el inventario ordenado.
func Codificar(inv Inventario) ([]byte, error) {
	inv.Formato = 1
	inv.Ordenar()
	return json.MarshalIndent(inv, "", "  ")
}

// Avisos devuelve el texto plano de avisos de terceros que acompaña a NOTICE.
func Avisos(inv Inventario) string {
	inv.Ordenar()
	var b strings.Builder
	b.WriteString("Diagramas · Avisos de componentes de terceros\n")
	b.WriteString("Archivo generado por `wails3 task licencias` (internal/licenses). No editar a mano.\n")
	for _, c := range inv.Componentes {
		b.WriteString("\n================================================================\n")
		b.WriteString(c.Nombre + " " + c.Version + " (" + c.Ecosistema + ") · " + c.Licencia + "\n")
		b.WriteString("----------------------------------------------------------------\n")
		b.WriteString(strings.TrimSpace(c.Texto) + "\n")
	}
	return b.String()
}

// Comprobar devuelve un problema por cada componente con una licencia no
// compatible con Apache-2.0 o sin texto de aviso.
func Comprobar(inv Inventario) []string {
	var p []string
	for _, c := range inv.Componentes {
		id := c.Ecosistema + " " + c.Nombre + "@" + c.Version
		if ok, motivo := Compatible(c.Licencia); !ok {
			p = append(p, id+": "+motivo)
		}
		if strings.TrimSpace(c.Texto) == "" {
			p = append(p, id+": falta el texto de la licencia (aviso)")
		}
	}
	return p
}
