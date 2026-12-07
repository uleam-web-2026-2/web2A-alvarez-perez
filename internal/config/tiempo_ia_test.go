package config

import (
	"strings"
	"testing"
	"time"
)

func TestConfigTiempoIA(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://local")
	t.Setenv("CLAVE_FIRMA", "firma-ficticia")
	t.Setenv("TIEMPO_ESPERA_SEGUNDOS", "12")
	t.Setenv("TIEMPO_IA_SEGUNDOS", "9")
	c, err := Cargar()
	if err != nil || c.TiempoEsperaIA != 9*time.Second || c.TiempoEspera != 12*time.Second {
		t.Fatalf("configuración de tiempos: %v", err)
	}
	t.Setenv("TIEMPO_ESPERA_SEGUNDOS", "9")
	if _, err := Cargar(); err == nil || !strings.Contains(err.Error(), "TIEMPO_ESPERA_SEGUNDOS") {
		t.Fatalf("debe rechazar un tiempo HTTP sin margen: %v", err)
	}
	t.Setenv("TIEMPO_IA_SEGUNDOS", "11")
	if _, err := Cargar(); err == nil || !strings.Contains(err.Error(), "TIEMPO_IA_SEGUNDOS") {
		t.Fatalf("debe rechazar un tiempo de IA excesivo: %v", err)
	}
}
