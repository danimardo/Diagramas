package licenses

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClasificarTexto(t *testing.T) {
	casos := map[string]string{
		"Permission is hereby granted, free of charge, to any person obtaining a copy of this software":                                                                                                                     "MIT",
		"Redistribution and use in source and binary forms, with or without modification... Neither the name of Google Inc.":                                                                                                "BSD-3-Clause",
		"Redistribution and use in source and binary forms, with or without modification, are permitted provided":                                                                                                           "BSD-2-Clause",
		"Apache License\n Version 2.0, January 2004":                                                                                                                                                                        "Apache-2.0",
		"Permission to use, copy, modify, and/or distribute this software for any purpose with or without fee is hereby granted, provided that the above copyright notice and this permission notice appear in all copies.": "ISC",
		"Mozilla Public License Version 2.0":                 "MPL-2.0",
		"GNU GENERAL PUBLIC LICENSE Version 3, 29 June 2007": "GPL-3.0",
		"GNU AFFERO GENERAL PUBLIC LICENSE":                  "AGPL-3.0",
		"GNU LESSER GENERAL PUBLIC LICENSE":                  "LGPL",
		"SIL OPEN FONT LICENSE Version 1.1":                  "OFL-1.1",
		"texto propio sin licencia reconocible":              Desconocida,
	}
	for texto, want := range casos {
		if got := ClasificarTexto(texto); got != want {
			t.Errorf("%q → %s, quiero %s", texto, got, want)
		}
	}
}

func TestCompatibleConApache(t *testing.T) {
	si := []string{"MIT", "BSD-3-Clause", "Apache-2.0", "ISC", "0BSD", "OFL-1.1", "(MIT OR CC0-1.0)", "EPL-2.0 OR GPL-3.0-or-later", "MIT AND ISC", "BSD-2-Clause", "MPL-2.0"}
	no := []string{"GPL-3.0", "AGPL-3.0", "LGPL", "GPL-2.0-only", "MIT AND GPL-3.0", Desconocida, "", "UNLICENSED", "SEE LICENSE IN x"}
	for _, l := range si {
		if ok, _ := Compatible(l); !ok {
			t.Errorf("%s debería ser compatible", l)
		}
	}
	for _, l := range no {
		if ok, _ := Compatible(l); ok {
			t.Errorf("%s no debería ser compatible", l)
		}
	}
}

func TestLeerLockNpmSoloProduccionYIncluidosDeDesarrollo(t *testing.T) {
	dir := t.TempDir()
	lock := `{"lockfileVersion":3,"packages":{
		"":{"name":"x"},
		"node_modules/zod":{"version":"4.6.7","license":"MIT"},
		"node_modules/vitest":{"version":"5.1.2","license":"MIT","dev":true},
		"node_modules/svelte":{"version":"5.61.1","license":"MIT","dev":true,"dependencies":{"esm-env":"^1"}},
		"node_modules/esm-env":{"version":"1.2.2","license":"MIT","dev":true},
		"node_modules/a/node_modules/b":{"version":"1.0.0","license":"ISC"}
	}}`
	if err := os.WriteFile(filepath.Join(dir, "package-lock.json"), []byte(lock), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"zod", "svelte", "esm-env", filepath.Join("a", "node_modules", "b")} {
		d := filepath.Join(dir, "node_modules", p)
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "LICENSE"), []byte("Permission is hereby granted, free of charge, to any person obtaining a copy"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cs, err := LeerNpm(filepath.Join(dir, "package-lock.json"), []string{"svelte"})
	if err != nil {
		t.Fatal(err)
	}
	nombres := map[string]bool{}
	for _, c := range cs {
		nombres[c.Nombre] = true
		if c.Texto == "" || c.Ecosistema != "npm" {
			t.Errorf("componente %+v", c)
		}
	}
	if !nombres["zod"] || !nombres["svelte"] || !nombres["esm-env"] || !nombres["b"] || nombres["vitest"] {
		t.Fatalf("componentes %v", nombres)
	}
}

// MPL-2.0 cita las GNU como licencias secundarias: no debe pasar por GPL.
func TestClasificarMPLYDominioPublico(t *testing.T) {
	if got := ClasificarTexto(`Mozilla Public License 2.0 ... "Secondary License" means the GNU General Public License`); got != "MPL-2.0" {
		t.Fatalf("MPL: %s", got)
	}
	if got := ClasificarTexto("SQLite Is Public Domain"); got != "blessing" {
		t.Fatalf("SQLite: %s", got)
	}
}

func TestComprobarSenalaIncompatiblesYSinAviso(t *testing.T) {
	inv := Inventario{Componentes: []Componente{
		{Nombre: "ok", Version: "1", Ecosistema: "npm", Licencia: "MIT", Texto: "Permission is hereby granted"},
		{Nombre: "copyleft", Version: "1", Ecosistema: "go", Licencia: "GPL-3.0", Texto: "GNU GENERAL PUBLIC LICENSE"},
		{Nombre: "sinaviso", Version: "1", Ecosistema: "npm", Licencia: "MIT"},
	}}
	p := Comprobar(inv)
	if len(p) != 2 {
		t.Fatalf("problemas %v", p)
	}
}

// GOROOT puede llevar espacios (C:\Program Files\Go): cada valor es una línea.
func TestSalidaDeGoEnvConEspacios(t *testing.T) {
	raiz, version, err := leerEntornoGo("C:\\Program Files\\Go\r\ngo1.27.5\r\n")
	if err != nil || raiz != `C:\Program Files\Go` || version != "go1.27.5" {
		t.Fatalf("raiz=%q version=%q err=%v", raiz, version, err)
	}
	if _, _, err := leerEntornoGo("go1.27.5\n"); err == nil {
		t.Fatal("con un solo valor debe fallar")
	}
}
