// Package equivalencias incrusta las tablas de equivalencias de tipos y de
// capacidad transaccional de 015 (D-015-1). Son datos: corregirlas no exige
// tocar código. Las lee internal/migrations.
package equivalencias

import "embed"

// Archivos son los CSV de esta carpeta.
//
//go:embed pares.csv transaccional.csv
var Archivos embed.FS
