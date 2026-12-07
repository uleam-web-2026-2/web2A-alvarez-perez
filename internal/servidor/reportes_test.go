package servidor

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

const firmaReportes = "credencial-ficticia-para-test-graphql"

func tokenReporte(t *testing.T, rol string) string {
	t.Helper()
	token, err := sesion.NuevosTokens(firmaReportes).Emitir(sesion.Usuario{ID: 1, Nombre: "demo", Rol: rol})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func consultarGQL(t *testing.T, router http.Handler, token, consulta, desde, hasta string) *httptest.ResponseRecorder {
	t.Helper()
	cuerpo, err := json.Marshal(map[string]any{"query": consulta, "variables": map[string]string{"desde": desde, "hasta": hasta}})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(string(cuerpo)))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestGraphQLRechazaSinSesionOtroRolYProfundidadExcesiva(t *testing.T) {
	router := NuevoConRepositorio(nil, firmaReportes, nil)
	const sencilla = `{ __typename }`
	if w := consultarGQL(t, router, "", sencilla, "", ""); w.Code != 401 {
		t.Fatalf("sin token: %d", w.Code)
	}
	if w := consultarGQL(t, router, tokenReporte(t, sesion.RolCliente), sencilla, "", ""); w.Code != 403 {
		t.Fatalf("rol cliente: %d", w.Code)
	}
	profesional := tokenReporte(t, sesion.RolProfesional)
	corta := consultarGQL(t, router, profesional, `{ __type(name:"Query") { fields { type { name } } } }`, "", "")
	if corta.Code != 200 || strings.Contains(corta.Body.String(), `"errors"`) {
		t.Fatal(corta.Body.String())
	}
	larga := consultarGQL(t, router, profesional, `{ __type(name:"Query") { fields { type { ofType { ofType { ofType { name } } } } } } }`, "", "")
	if larga.Code != 200 || !strings.Contains(strings.ToLower(larga.Body.String()), "depth") || strings.Contains(larga.Body.String(), `"data":{`) {
		t.Fatal(larga.Body.String())
	}
}

func TestGraphQLAgregaTurnosPorEstadoYFechaLocalEnPostgres(t *testing.T) {
	db := basePrueba(t)
	var profesional turnos.Profesional
	if err := db.First(&profesional).Error; err != nil {
		t.Fatal(err)
	}
	for _, fila := range []struct{ instante, estado string }{
		{"2001-12-05T04:59:59Z", "cancelado"}, // 4 de diciembre local: fuera.
		{"2001-12-05T05:00:00Z", "solicitado"},
		{"2001-12-06T04:59:59Z", "solicitado"},
		{"2001-12-06T05:00:00Z", "finalizado"},
		{"2001-12-07T05:00:00Z", "cancelado"}, // 7 de diciembre local: fuera.
	} {
		fecha, err := time.Parse(time.RFC3339, fila.instante)
		if err != nil {
			t.Fatal(err)
		}
		turno := turnos.Turno{ProfesionalID: profesional.ID, Cliente: "Persona de prueba", Servicio: "Corte", Canal: "app", Estado: fila.estado, HoraSolicitud: fecha}
		if err := db.Create(&turno).Error; err != nil {
			t.Fatal(err)
		}
	}
	repo, err := turnos.NuevoRepositorioSQLC(db)
	if err != nil {
		t.Fatal(err)
	}
	router := NuevoConRepositorio(db, firmaReportes, repo)
	token := tokenReporte(t, sesion.RolProfesional)
	const ambos = `query($desde:String!,$hasta:String!) {
  turnosPorEstado(desde:$desde,hasta:$hasta){estado cantidad}
  turnosPorFecha(desde:$desde,hasta:$hasta){fecha cantidad}
 }`
	w := consultarGQL(t, router, token, ambos, "2001-12-05", "2001-12-06")
	var res struct {
		Data struct {
			TurnosPorEstado []turnos.TotalPorEstado
			TurnosPorFecha  []turnos.TotalPorFecha
		}
		Errors []json.RawMessage
	}
	if w.Code != 200 {
		t.Fatalf("HTTP %d: %s", w.Code, w.Body.String())
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || len(res.Errors) > 0 {
		t.Fatal(w.Body.String())
	}
	if !reflect.DeepEqual(res.Data.TurnosPorEstado, []turnos.TotalPorEstado{{Estado: "finalizado", Cantidad: 1}, {Estado: "solicitado", Cantidad: 2}}) {
		t.Fatal(w.Body.String())
	}
	if !reflect.DeepEqual(res.Data.TurnosPorFecha, []turnos.TotalPorFecha{{Fecha: "2001-12-05", Cantidad: 2}, {Fecha: "2001-12-06", Cantidad: 1}}) {
		t.Fatal(w.Body.String())
	}
	vacio := consultarGQL(t, router, token, ambos, "2010-01-01", "2010-01-01")
	if !strings.Contains(vacio.Body.String(), `"turnosPorEstado":[],"turnosPorFecha":[]`) {
		t.Fatal(vacio.Body.String())
	}
	invalido := consultarGQL(t, router, token, ambos, "2001-12-06", "2001-12-05")
	if !strings.Contains(invalido.Body.String(), "periodo válido") {
		t.Fatal(invalido.Body.String())
	}
}
