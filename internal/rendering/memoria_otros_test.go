//go:build !windows

package rendering_test

import "errors"

// picoMemoriaMB solo está implementado en Windows (DEC-022).
func picoMemoriaMB(int) (float64, error) {
	return 0, errors.New("medición de memoria solo en Windows")
}
