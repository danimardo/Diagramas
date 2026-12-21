//go:build !produccion

package js

// variableNodeAdmitida: en desarrollo y pruebas, DIAGRAMAS_NODE elige el Node
// que ejecuta el anfitrión (los arneses la usan para apuntar al Node del
// equipo). Las versiones publicadas se compilan con -tags produccion.
const variableNodeAdmitida = true
