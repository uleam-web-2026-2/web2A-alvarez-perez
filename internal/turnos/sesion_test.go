package turnos

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"sistema-barberia/internal/sesion"
)

func TestRutasProtegidasExigenSesionYRol(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-de-prueba")
	r := chi.NewRouter()
	(&Manejador{Servicio: NuevoServicio(nil)}).Rutas(r, tokens)

	sinToken := httptest.NewRecorder()
	r.ServeHTTP(sinToken, httptest.NewRequest(http.MethodPatch, "/turnos/1", nil))
	if sinToken.Code != http.StatusUnauthorized {
		t.Fatalf("sin token: se esperaba 401 y llegó %d", sinToken.Code)
	}

	token, err := tokens.Emitir(sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}
	conRolIncorrecto := httptest.NewRecorder()
	peticion := httptest.NewRequest(http.MethodPatch, "/turnos/1", nil)
	peticion.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(conRolIncorrecto, peticion)
	if conRolIncorrecto.Code != http.StatusForbidden {
		t.Fatalf("rol incorrecto: se esperaba 403 y llegó %d", conRolIncorrecto.Code)
	}
}
