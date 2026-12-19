// Paquete de prueba del adaptador diagrams.Motor (003 T011): devuelve un
// ResultadoEscena con un elemento cuya etiqueta es la fuente.
globalThis.escena = (s) => ({
  estado: "terminada",
  escena: {
    documentoId: s.documentoId,
    revision: s.revision,
    estado: "vigente",
    motor: { nombre: "prueba", version: "1" },
    elementos: [{ id: "nodo:a", tipo: "nodo", geometria: { x: 0, y: 0, ancho: 10, alto: 10 }, etiqueta: s.fuente }],
    relaciones: [],
    limites: { x: 0, y: 0, ancho: 10, alto: 10 },
  },
  diagnosticos: [],
});
