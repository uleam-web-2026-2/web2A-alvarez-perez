package turnos

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"sistema-barberia/internal/sesion"
)

func TestListarServicios(t *testing.T) {
	r := chi.NewRouter()
	tokens := sesion.NuevosTokens("secreto-de-prueba")
	(&Manejador{Servicio: NuevoServicio(nil)}).Rutas(r, tokens)

	grabadora := httptest.NewRecorder()
	r.ServeHTTP(grabadora, httptest.NewRequest(http.MethodGet, "/servicios", nil))

	if grabadora.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 y llegó %d: %s", grabadora.Code, grabadora.Body.String())
	}
	var respuesta struct {
		OK    bool               `json:"ok"`
		Datos []ServicioCatalogo `json:"datos"`
	}
	if err := json.Unmarshal(grabadora.Body.Bytes(), &respuesta); err != nil {
		t.Fatalf("respuesta JSON inválida: %v", err)
	}
	if !respuesta.OK || len(respuesta.Datos) != 6 {
		t.Fatalf("respuesta de catálogo inesperada: %+v", respuesta)
	}
	if respuesta.Datos[0] != (ServicioCatalogo{Codigo: "corte", Nombre: "Corte", MontoCentavos: 1000}) {
		t.Fatalf("primer servicio inesperado: %+v", respuesta.Datos[0])
	}
}
