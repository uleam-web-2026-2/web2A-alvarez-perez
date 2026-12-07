package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestConfiguracionDelProxyHTTPS(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://local")
	t.Setenv("CLAVE_FIRMA", "firma-de-prueba")
	t.Setenv("PORT", "10000")
	t.Setenv("PUERTO", "18086")
	t.Setenv("ORIGENES_PERMITIDOS", "https://web.example, http://localhost:5173")
	t.Setenv("HOST_PUBLICO_MCP", "api.example")
	t.Setenv("CABECERA_IP", "CF-Connecting-IP")
	t.Setenv("PROXIES_CONFIABLES", "127.0.0.1/32,::1/128")
	cfg, err := Cargar()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Puerto != "10000" || cfg.HostPublicoMCP != "api.example" || !reflect.DeepEqual(cfg.OrigenesPermitidos, []string{"https://web.example", "http://localhost:5173"}) || len(cfg.ProxiesConfiables) != 2 {
		t.Fatal("configuración de proxy incorrecta")
	}
	for _, caso := range []struct{ nombre, valor string }{
		{"PORT", "65536"},
		{"ORIGENES_PERMITIDOS", "https://*.example"},
		{"ORIGENES_PERMITIDOS", "https://web.example/ruta"},
		{"HOST_PUBLICO_MCP", "https://api.example"},
		{"CABECERA_IP", "X-Forwarded-For"},
		{"PROXIES_CONFIABLES", ""},
		{"PROXIES_CONFIABLES", "0.0.0.0/0"},
	} {
		t.Run(caso.nombre+caso.valor, func(t *testing.T) {
			t.Setenv(caso.nombre, caso.valor)
			if _, err := Cargar(); err == nil || !strings.Contains(err.Error(), caso.nombre) {
				t.Fatalf("error esperado para %s: %v", caso.nombre, err)
			}
		})
	}
}
