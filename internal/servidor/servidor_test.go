package servidor

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Integra el router real con sus guardias. Si se desprotege cualquier ruta, falla.
func TestIntegracionRutasExigenToken(t *testing.T) {
	r := Nuevo(nil, "secreto-de-prueba")
	for _, ruta := range []struct{ metodo, url string }{
		{"GET", "/turnos"}, {"POST", "/turnos"}, {"GET", "/turnos/1"},
		{"PUT", "/turnos/1"}, {"PATCH", "/turnos/1"}, {"DELETE", "/turnos/1"},
	} {
		t.Run(ruta.metodo+" "+ruta.url, func(t *testing.T) {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(ruta.metodo, ruta.url, nil))
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("esperaba 401, llegó %d: %s", w.Code, w.Body.String())
			}
		})
	}
}
