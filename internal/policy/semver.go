package policy

import (
	"errors"
	"strconv"
	"strings"
)

// ErrVersion indica una versión que no sigue SemVer 2.0.0.
var ErrVersion = errors.New("versión no válida según SemVer")

// Version es una versión SemVer 2.0.0. Los metadatos de compilación (+...) se
// descartan porque no intervienen en la precedencia.
type Version struct {
	Mayor, Menor, Parche uint64
	Pre                  []string
}

// ParsearVersion interpreta «1.2.3», «1.2.3-beta.1» o «v1.2.3+build».
func ParsearVersion(s string) (Version, error) {
	s = strings.TrimPrefix(s, "v")
	s, _, _ = strings.Cut(s, "+")
	nucleo, pre, conPre := strings.Cut(s, "-")
	partes := strings.Split(nucleo, ".")
	if len(partes) != 3 {
		return Version{}, ErrVersion
	}
	var nums [3]uint64
	for i, p := range partes {
		n, err := numero(p)
		if err != nil {
			return Version{}, err
		}
		nums[i] = n
	}
	v := Version{Mayor: nums[0], Menor: nums[1], Parche: nums[2]}
	if conPre {
		if pre == "" {
			return Version{}, ErrVersion
		}
		for id := range strings.SplitSeq(pre, ".") {
			if id == "" || !identificador(id) {
				return Version{}, ErrVersion
			}
			if esNumero(id) && len(id) > 1 && id[0] == '0' {
				return Version{}, ErrVersion
			}
			v.Pre = append(v.Pre, id)
		}
	}
	return v, nil
}

func numero(p string) (uint64, error) {
	if p == "" || !esNumero(p) || (len(p) > 1 && p[0] == '0') {
		return 0, ErrVersion
	}
	n, err := strconv.ParseUint(p, 10, 64)
	if err != nil {
		return 0, ErrVersion
	}
	return n, nil
}

func esNumero(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return s != ""
}

func identificador(s string) bool {
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && c != '-' {
			return false
		}
	}
	return true
}

// Comparar devuelve -1, 0 o 1 según la precedencia SemVer de a frente a b:
// 1.2.0-beta es inferior a 1.2.0 (RF-131).
func Comparar(a, b string) (int, error) {
	va, err := ParsearVersion(a)
	if err != nil {
		return 0, err
	}
	vb, err := ParsearVersion(b)
	if err != nil {
		return 0, err
	}
	return va.Comparar(vb), nil
}

// Comparar devuelve -1, 0 o 1 según la precedencia SemVer.
func (v Version) Comparar(o Version) int {
	for _, par := range [][2]uint64{{v.Mayor, o.Mayor}, {v.Menor, o.Menor}, {v.Parche, o.Parche}} {
		if par[0] != par[1] {
			if par[0] < par[1] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(v.Pre) == 0 && len(o.Pre) == 0:
		return 0
	case len(v.Pre) == 0:
		return 1
	case len(o.Pre) == 0:
		return -1
	}
	for i := 0; i < len(v.Pre) && i < len(o.Pre); i++ {
		if c := compararID(v.Pre[i], o.Pre[i]); c != 0 {
			return c
		}
	}
	switch {
	case len(v.Pre) < len(o.Pre):
		return -1
	case len(v.Pre) > len(o.Pre):
		return 1
	}
	return 0
}

func compararID(a, b string) int {
	na, nb := esNumero(a), esNumero(b)
	switch {
	case na && nb:
		x, _ := strconv.ParseUint(a, 10, 64)
		y, _ := strconv.ParseUint(b, 10, 64)
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	case na:
		return -1
	case nb:
		return 1
	}
	return strings.Compare(a, b)
}

// Inferior indica si la versión instalada es inferior a la mínima. Una
// mínima vacía no restringe. Una versión instalada no interpretable se trata
// como inferior (falla cerrado); una mínima no interpretable nunca llega
// aquí porque Verificar la rechaza.
func Inferior(instalada, minima string) bool {
	if minima == "" {
		return false
	}
	c, err := Comparar(instalada, minima)
	if err != nil {
		return true
	}
	return c < 0
}

// mayor devuelve la mayor de dos mínimas válidas; una vacía cede.
func mayor(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	if c, err := Comparar(a, b); err == nil && c < 0 {
		return b
	}
	return a
}
