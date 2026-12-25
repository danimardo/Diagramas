package reverse

import (
	"bytes"
	"encoding/json"
	"path"
	"strings"

	"diagramas/internal/validation"
)

// SinDefinicionesAlCompartir prepara un archivo del proyecto que va a salir de
// él (014 RF-058): a las referencias de importación les quita las definiciones
// SQL completas y conserva lo demás, incluidos los campos que no conoce; los
// temporales de una escritura interrumpida se omiten. datos nil y omitir false
// indican que el archivo se copia tal cual. Una referencia que no se puede
// interpretar es un error: no se puede asegurar que no lleve definiciones.
func SinDefinicionesAlCompartir(rel string, leer func() ([]byte, error)) (datos []byte, omitir bool, err error) {
	carpeta, nombre := path.Split(strings.ToLower(rel))
	if carpeta != carpetaReferencias+"/" {
		return nil, false, nil
	}
	if strings.HasPrefix(nombre, ".") && strings.HasSuffix(nombre, ".tmp") {
		return nil, true, nil
	}
	if !strings.HasSuffix(nombre, ".json") {
		return nil, false, nil
	}
	original, err := leer()
	if err != nil {
		return nil, false, err
	}
	var a map[string]any
	d := json.NewDecoder(bytes.NewReader(original))
	d.UseNumber()
	if len(original) > maxReferencia || d.Decode(&a) != nil || d.More() {
		return nil, false, validation.Nuevo(CodigoReferenciaIlegible, nil)
	}
	if a["formato"] != formatoReferencia {
		return nil, false, nil
	}
	// El paquete se lee sin distinguir mayúsculas en los nombres de campo.
	for clave, v := range a {
		imp, ok := v.(map[string]any)
		if !ok || !strings.EqualFold(clave, "importacion") {
			continue
		}
		for k := range imp {
			if strings.EqualFold(k, "definiciones") || strings.EqualFold(k, "definicionesConservadas") {
				delete(imp, k)
			}
		}
		imp["definicionesConservadas"] = false
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err = enc.Encode(a); err != nil {
		return nil, false, err
	}
	return b.Bytes(), false, nil
}
