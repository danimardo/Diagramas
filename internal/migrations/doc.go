// Package migrations genera migraciones de esquema sin ejecutarlas (015).
//
// Es un paquete puro: ordena operaciones, resuelve ciclos y evalúa riesgo a
// partir de datos ya leídos. No importa conectores, conexiones, credenciales
// ni Wails y nunca ejecuta SQL (CON-012; prueba en frontera_test.go).
package migrations
