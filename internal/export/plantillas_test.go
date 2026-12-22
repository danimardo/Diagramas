package export_test

import (
	"strings"
	"testing"

	"diagramas/internal/export"
	"diagramas/internal/validation"
)

func TestPlantillasIncluidas(t *testing.T) {
	ps, err := export.Plantillas()
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, p := range ps {
		ids = append(ids, p.ID)
		if p.Autor != "" || p.Logotipo != "" {
			t.Errorf("%s: una plantilla incluida no trae autor ni logotipo", p.ID)
		}
	}
	if strings.Join(ids, ",") != "pizarra,sobria,tecnica" {
		t.Errorf("plantillas = %v", ids)
	}
	if _, ok := export.PlantillaPorID("sobria"); !ok {
		t.Error("PlantillaPorID no encuentra sobria")
	}
	if _, ok := export.PlantillaPorID("../sobria"); ok {
		t.Error("PlantillaPorID acepta un id no válido")
	}
}

const base = `{"formato":"diagramas.plantilla","version":1,"id":"propia","nombre":"Propia",
"colores":{"primario":"#000000","acento":"#111111","texto":"#222222","fondo":"#ffffff"},
"tipografia":{"titulos":"Inter","texto":"Inter","codigo":"JetBrains Mono"},
"encabezado":{"izquierda":"{titulo}","centro":"","derecha":""},
"pie":{"izquierda":"{autor}","centro":"","derecha":"{pagina}"}`

func TestLeerPlantillaValida(t *testing.T) {
	p, err := export.LeerPlantilla([]byte(base + `,"logotipo":"recursos/logo.png","autor":"Equipo de datos"}`))
	if err != nil {
		t.Fatal(err)
	}
	if p.Logotipo != "recursos/logo.png" || p.Autor != "Equipo de datos" {
		t.Errorf("plantilla = %+v", p)
	}
}

func TestLeerPlantillaRechaza(t *testing.T) {
	casos := map[string]struct {
		json, codigo string
	}{
		"campo desconocido": {base + `,"editor":"visual"}`, validation.CodigoCampoDesconocido},
		"logotipo absoluto": {base + `,"logotipo":"C:/logos/a.png"}`, export.CodigoPlantillaNoValida},
		"logotipo raíz":     {base + `,"logotipo":"/etc/a.png"}`, export.CodigoPlantillaNoValida},
		"logotipo UNC":      {base + `,"logotipo":"\\\\servidor\\a.png"}`, export.CodigoPlantillaNoValida},
		"logotipo sube":     {base + `,"logotipo":"recursos/../../a.png"}`, export.CodigoPlantillaNoValida},
		"logotipo SVG":      {base + `,"logotipo":"logo.svg"}`, export.CodigoPlantillaNoValida},
		"logotipo remoto":   {base + `,"logotipo":"https://ejemplo.invalid/a.png"}`, export.CodigoPlantillaNoValida},
		"color":             {strings.Replace(base, `"#000000"`, `"red"`, 1) + `}`, export.CodigoPlantillaNoValida},
		"tipografía":        {strings.Replace(base, `"titulos":"Inter"`, `"titulos":"Comic Sans"`, 1) + `}`, export.CodigoPlantillaNoValida},
		"marcador":          {strings.Replace(base, `{titulo}`, `{usuario}`, 1) + `}`, export.CodigoPlantillaNoValida},
		"versión":           {strings.Replace(base, `"version":1`, `"version":2`, 1) + `}`, export.CodigoPlantillaNoValida},
		"formato":           {strings.Replace(base, `diagramas.plantilla`, `otro`, 1) + `}`, export.CodigoPlantillaNoValida},
		"id":                {strings.Replace(base, `"id":"propia"`, `"id":"Propia Mía"`, 1) + `}`, export.CodigoPlantillaNoValida},
		"autor largo":       {base + `,"autor":"` + strings.Repeat("a", 121) + `"}`, validation.CodigoTope},
	}
	for nombre, c := range casos {
		if _, err := export.LeerPlantilla([]byte(c.json)); !validation.Es(err, c.codigo) {
			t.Errorf("%s: err = %v, quiere %s", nombre, err, c.codigo)
		}
	}
}

func TestComponerEncabezado(t *testing.T) {
	p, _ := export.PlantillaPorID("pizarra")
	got := p.Pie.Componer(export.Valores{Titulo: "T", Autor: "Ana", Fecha: "20-12-2026", Pagina: 3, Paginas: 9})
	if got != [3]string{"Ana", "20-12-2026", "3 / 9"} {
		t.Errorf("pie = %q", got)
	}
}
