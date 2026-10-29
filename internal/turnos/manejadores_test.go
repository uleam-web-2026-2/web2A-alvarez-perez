package turnos

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"sistema-barberia/internal/sesion"
)

func enrutador() http.Handler {
	r := chi.NewRouter()
	tokens := sesion.NuevosTokens("secreto-de-prueba")
	(&Manejador{Servicio: NuevoServicio(nil)}).Rutas(r, tokens)
	token, err := tokens.Emitir(sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolCliente})
	if err != nil {
		panic(err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)
	})
}

func TestCrear(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
		codigo int
	}{
		{
			nombre: "JSON inválido",
			cuerpo: `{"cliente":"Ana"`,
			codigo: http.StatusBadRequest,
		},
		{
			nombre: "estado inválido",
			cuerpo: `{"cliente":"Ana","servicio":"Corte","estado":"urgente","profesional_id":1}`,
			codigo: http.StatusUnprocessableEntity,
		},
		{
			nombre: "profesional obligatorio",
			cuerpo: `{"cliente":"Ana","servicio":"Corte","estado":"solicitado"}`,
			codigo: http.StatusUnprocessableEntity,
		},
		{
			nombre: "cliente obligatorio",
			cuerpo: `{"cliente":"","servicio":"Corte","estado":"solicitado","profesional_id":1}`,
			codigo: http.StatusUnprocessableEntity,
		},
		{
			nombre: "servicio obligatorio",
			cuerpo: `{"cliente":"Ana","servicio":"","estado":"solicitado","profesional_id":1}`,
			codigo: http.StatusUnprocessableEntity,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			peticion := httptest.NewRequest(
				http.MethodPost,
				"/turnos",
				strings.NewReader(caso.cuerpo),
			)
			grabadora := httptest.NewRecorder()

			enrutador().ServeHTTP(grabadora, peticion)

			if grabadora.Code != caso.codigo {
				t.Fatalf(
					"se esperaba %d y llegó %d con cuerpo %s",
					caso.codigo,
					grabadora.Code,
					grabadora.Body.String(),
				)
			}
		})
	}
}

func TestVerUnoIDInvalido(t *testing.T) {
	peticion := httptest.NewRequest(http.MethodGet, "/turnos/abc", nil)
	grabadora := httptest.NewRecorder()

	enrutador().ServeHTTP(grabadora, peticion)

	if grabadora.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400 y llegó %d", grabadora.Code)
	}
}
