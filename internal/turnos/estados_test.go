package turnos

import "testing"

func TestTransiciones(t *testing.T) {
	casos := []struct {
		nombre, de, a string
		permitida     bool
	}{
		{"solicitud aceptada", "solicitado", "en_cola", true},
		{"aviso", "en_cola", "avisado", true},
		{"iniciar atención", "avisado", "en_atencion", true},
		{"finalizar", "en_atencion", "finalizado", true},
		{"cancelar solicitud", "solicitado", "cancelado", true},
		{"cancelar cola", "en_cola", "cancelado", true},
		{"cancelar aviso", "avisado", "cancelado", true},
		{"prohibido reabrir finalizado", "finalizado", "en_cola", false},
		{"prohibido saltar atención", "solicitado", "finalizado", false},
		{"prohibido reactivar cancelado", "cancelado", "solicitado", false},
		{"prohibido cancelar atención iniciada", "en_atencion", "cancelado", false},
		{"no repetir transición", "en_cola", "en_cola", false},
		{"no repetir estado final", "finalizado", "finalizado", false},
		{"estado desconocido", "inventado", "inventado", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := transicionPermitida(c.de, c.a); got != c.permitida {
				t.Fatalf("%s -> %s: obtuvo %t", c.de, c.a, got)
			}
		})
	}
}
