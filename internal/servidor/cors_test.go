package servidor

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSPreflightSinToken(t *testing.T) {
	router := Nuevo(nil, "secreto-de-prueba")
	for _, metodo := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
		for _, origen := range []string{"http://localhost:5173", "http://malo.example", "http://127.0.0.1:5173"} {
			t.Run(metodo+" "+origen, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodOptions, "/turnos/1", nil)
				req.Header.Set("Origin", origen)
				req.Header.Set("Access-Control-Request-Method", metodo)
				req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				if w.Code != http.StatusOK {
					t.Fatalf("preflight: %d", w.Code)
				}
				permitido := w.Header().Get("Access-Control-Allow-Origin")
				if origen == "http://localhost:5173" {
					if permitido != origen || w.Header().Get("Access-Control-Allow-Methods") != metodo {
						t.Fatalf("falta permiso explícito: %v", w.Header())
					}
				} else if permitido != "" {
					t.Fatalf("origen ajeno autorizado: %v", w.Header())
				}
			})
		}
	}
	// Recibir permiso CORS no elimina la autenticación de la petición real.
	req := httptest.NewRequest(http.MethodGet, "/turnos", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized || w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("CORS debe conservar el guardia: %d, %v", w.Code, w.Header())
	}
}
