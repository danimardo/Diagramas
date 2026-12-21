# Piloto del pintor · 011 T001 (D-011-1)

Desechable: se retira en 011 T025. Módulo Go anidado (`go.mod` propio) para no añadir tdewolff/canvas al módulo raíz antes de la decisión T002. No forma parte de ninguna puerta ni del binario.

```text
cd tests/piloto-pintor
DIAGRAMAS_PILOTO=1 go test -run TestPiloto -count=1 ./...
```

Necesita Node en el PATH y el paquete DBML generado (`wails3 task motores:js`). Dibuja escenas del corpus (`tests/corpus/dbml` y `tests/corpus/secuencias`) y la escala de D-003-1 a PDF, SVG y PNG con las fuentes de `internal/export/fuentes/`, y deja los archivos y `informe.txt` en `resultados/` (ignorado por Git). Informe y dictamen: [research.md R-007](../../specs/011-intercambio/research.md).
