package history

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/storage"
)

// T034 · Medición de D-002-1: coste del deshacer persistente con contenidos
// completos deduplicados. Solo corre con DIAGRAMAS_MEDIR=1.
func TestMedirDeshacer(t *testing.T) {
	if os.Getenv("DIAGRAMAS_MEDIR") == "" {
		t.Skip("medición: DIAGRAMAS_MEDIR=1")
	}
	for _, tam := range []int{64 << 10, 1 << 20, 4 << 20} {
		ctx := t.Context()
		ruta := filepath.Join(t.TempDir(), "historial.db")
		b, err := storage.Abrir(ctx, ruta, storage.MigracionesHistorial)
		if err != nil {
			t.Fatal(err)
		}
		h := Nuevo(b.DB(), clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)), LimitesIniciales())
		var sb strings.Builder
		for i := 0; sb.Len() < tam; i++ {
			fmt.Fprintf(&sb, "Table tabla_%d {\n  id integer [pk]\n  nombre varchar\n  creado timestamp\n}\n\n", i)
		}
		texto := []byte(sb.String())
		if err = h.IniciarDeshacer(ctx, "d1", AmbitoDocumento, texto); err != nil {
			t.Fatal(err)
		}
		inicio := time.Now()
		for g := range GruposDeshacerMedidos {
			// Cada grupo cambia una línea distinta: contenidos casi iguales.
			pos := (g * 997) % (len(texto) - 8)
			copy(texto[pos:], fmt.Sprintf("%08d", g))
			if err = h.RegistrarEstado(ctx, EntradaDeshacer{DocumentoID: "d1", Grupo: fmt.Sprintf("g%d", g), Origen: "codigo", Ambito: AmbitoDocumento, Datos: texto}); err != nil {
				t.Fatal(err)
			}
		}
		registrar := time.Since(inicio)
		inicio = time.Now()
		for range 50 {
			if _, err = h.Deshacer(ctx, "d1", AmbitoDocumento); err != nil {
				t.Fatal(err)
			}
		}
		deshacer := time.Since(inicio) / 50
		c, err := h.Consumo(ctx)
		if err != nil {
			t.Fatal(err)
		}
		_ = b.Cerrar()
		info, _ := os.Stat(ruta)
		var disco int64
		if info != nil {
			disco = info.Size()
		}
		t.Logf("MEDIDA deshacer tamano=%dKiB grupos=%d registrar_medio=%s deshacer_medio=%s bytes_contenido=%d disco=%d",
			tam>>10, GruposDeshacerMedidos, registrar/GruposDeshacerMedidos, deshacer, c.Bytes, disco)
	}
}

// GruposDeshacerMedidos es el tope de D-002-1.
const GruposDeshacerMedidos = 500
