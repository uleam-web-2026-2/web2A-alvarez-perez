package transporte

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"sistema-barberia/internal/asistente"
	"sistema-barberia/internal/sesion"
)

type catalogoHandler struct{}

func (catalogoHandler) Profesionales(context.Context) ([]asistente.Profesional, error) {
	return []asistente.Profesional{{ID: 1, Nombre: "Ana"}}, nil
}
func (catalogoHandler) Servicios(context.Context) ([]asistente.ServicioCatalogo, error) {
	return []asistente.ServicioCatalogo{{Codigo: "corte", Nombre: "Corte"}}, nil
}

type modeloHandler struct{}

func (modeloHandler) Completar(context.Context, string, string) (string, error) {
	return `{"profesional_id":1,"servicio_codigo":"corte"}`, nil
}

func TestRutaAsistenteRequiereTokenYDevuelveSugerencia(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-de-prueba")
	servicio := asistente.Nuevo(modeloHandler{}, catalogoHandler{}, time.Second)
	r := chi.NewRouter()
	NuevoAsistente(servicio).Rutas(r, tokens)
	una := httptest.NewRecorder()
	r.ServeHTTP(una, httptest.NewRequest(http.MethodPost, "/turnos/interpretar", strings.NewReader(`{"texto":"quiero corte"}`)))
	if una.Code != http.StatusUnauthorized {
		t.Fatalf("sin token: %d", una.Code)
	}
	token, err := tokens.Emitir(sesion.Usuario{ID: 7, Nombre: "ana", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/turnos/interpretar", strings.NewReader(`{"texto":"quiero corte"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	con := httptest.NewRecorder()
	r.ServeHTTP(con, req)
	if con.Code != http.StatusOK || !strings.Contains(con.Body.String(), `"profesional_id":1`) {
		t.Fatalf("respuesta: %d %s", con.Code, con.Body.String())
	}
}

func TestLimitePorUsuarioEsDiezPorHora(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-de-prueba")
	r := chi.NewRouter()
	h := NuevoAsistente(asistente.Nuevo(modeloHandler{}, catalogoHandler{}, time.Second))
	h.Rutas(r, tokens)
	token, err := tokens.Emitir(sesion.Usuario{ID: 22, Nombre: "ana", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= limiteIA+1; i++ {
		req := httptest.NewRequest(http.MethodPost, "/turnos/interpretar", strings.NewReader(`{"texto":"corte"}`))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		want := http.StatusOK
		if i == limiteIA+1 {
			want = http.StatusTooManyRequests
		}
		if w.Code != want {
			t.Fatalf("llamada %d: quería %d, llegó %d (%s)", i, want, w.Code, w.Body.String())
		}
	}
}

func TestLimiteNoSeComparteEntreUsuariosNiDespuesDeUnaHora(t *testing.T) {
	h := NuevoAsistente(nil)
	hora := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	h.reloj = func() time.Time { return hora }
	for i := 0; i < limiteIA; i++ {
		if !h.permitir(1) {
			t.Fatal("se rechazó antes de la llamada 11")
		}
	}
	if h.permitir(1) {
		t.Fatal("se esperaba limitar al usuario 1")
	}
	if !h.permitir(2) {
		t.Fatal("el usuario 2 debe tener su propio límite")
	}
	hora = hora.Add(time.Hour + time.Second)
	if !h.permitir(1) {
		t.Fatal("la cuota debe renovarse después de una hora")
	}
}

func TestRutaInvalidaNoFiltraDetalles(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-de-prueba")
	r := chi.NewRouter()
	NuevoAsistente(asistente.Nuevo(modeloHandler{}, catalogoHandler{}, time.Second)).Rutas(r, tokens)
	token, err := tokens.Emitir(sesion.Usuario{ID: 2, Nombre: "ana", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}
	for _, texto := range []string{"", strings.Repeat("x", 301)} {
		req := httptest.NewRequest(http.MethodPost, "/turnos/interpretar", strings.NewReader(fmt.Sprintf(`{"texto":%q}`, texto)))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnprocessableEntity || strings.Contains(w.Body.String(), "stack") {
			t.Fatalf("respuesta insegura o inesperada: %d %s", w.Code, w.Body.String())
		}
	}
}
