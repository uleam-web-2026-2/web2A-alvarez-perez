package asistente

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestInterpretarAplicaMargenConfiguradoYConservaLaCausa(t *testing.T) {
	servicio := Nuevo(modeloFalso{fn: func(ctx context.Context, _, _ string) (string, error) {
		vence, ok := ctx.Deadline()
		if !ok || time.Until(vence) <= 4*time.Second || time.Until(vence) > 9*time.Second {
			t.Error("el contexto no tiene el margen configurado para el proveedor")
		}
		return "", context.DeadlineExceeded
	}}, catalogoDePrueba(), 9*time.Second)
	_, err := servicio.Interpretar(context.Background(), "Quiero un corte")
	if !errors.Is(err, ErrNoDisponible) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("debe conservar el error de negocio y la causa: %v", err)
	}
}
