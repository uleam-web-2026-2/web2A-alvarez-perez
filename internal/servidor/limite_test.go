package servidor

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestLimiteLoginPorConexion(t *testing.T) {
	db := basePrueba(t)
	router := Nuevo(db, "secreto-de-prueba")
	intentar := func(remota string, numero int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"usuario":"ana","clave":"incorrecta"}`))
		req.RemoteAddr = remota
		// Cambiar estas cabeceras no debe permitir evadir la cuota.
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("198.51.100.%d", numero))
		req.Header.Set("X-Real-IP", fmt.Sprintf("203.0.113.%d", numero))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	for i := 1; i <= 5; i++ {
		w := intentar(fmt.Sprintf("192.0.2.9:%d", 40000+i), i)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("intento %d: %d", i, w.Code)
		}
	}
	for i, remota := range []string{"[::ffff:192.0.2.9]:45000", "192.0.2.9:45001"} {
		w := intentar(remota, i+6)
		espera, err := strconv.Atoi(w.Header().Get("Retry-After"))
		if w.Code != http.StatusTooManyRequests || err != nil || espera <= 0 {
			t.Fatalf("no frenó misma IP/alias IPv6: %d, %v", w.Code, w.Header())
		}
	}
	if w := intentar("192.0.2.10:45000", 8); w.Code != http.StatusUnauthorized {
		t.Fatalf("una IP distinta debe tener cuota propia: %d", w.Code)
	}
	req := httptest.NewRequest(http.MethodGet, "/turnos", nil)
	req.RemoteAddr = "192.0.2.9:45002"
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("el límite invadió otra ruta: %d", w.Code)
	}
}
