//go:build !windows

package oficial

import "context"

// contener no limita la memoria fuera de Windows: el producto solo se
// distribuye para Windows 11 x64; el tiempo máximo sigue aplicándose.
func contener(context.Context, int) (func(), error) { return func() {}, nil }
