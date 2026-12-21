//go:build windows

package claves

import "unsafe"

//nolint:gosec // puntero a un valor local para una llamada a la API de Windows
func unsafePointer(p *uint32) unsafe.Pointer { return unsafe.Pointer(p) }
