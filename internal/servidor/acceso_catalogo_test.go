package servidor

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sistema-barberia/internal/turnos"
)

func TestRegistroConMayusculasEInicioDeSesion(t *testing.T) {
	db := basePrueba(t)
	router := Nuevo(db, "secreto-test")
	call := func(path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	registro := call("/registro", `{"usuario":"ClienteNuevo","clave":"clave-larga"}`)
	if registro.Code != http.StatusCreated {
		t.Fatalf("registro: %d %s", registro.Code, registro.Body.String())
	}
	login := call("/login", `{"usuario":" ClienteNuevo ","clave":"clave-larga"}`)
	if login.Code != http.StatusOK {
		t.Fatalf("login: %d %s", login.Code, login.Body.String())
	}
	var respuesta struct{ Token string }
	if err := json.Unmarshal(login.Body.Bytes(), &respuesta); err != nil || respuesta.Token == "" {
		t.Fatal("login sin token")
	}
}

func TestEspecialistaDemoEnCatalogoExistenteSinDuplicados(t *testing.T) {
	db := basePrueba(t)
	if err := turnos.SembrarCatalogo(db); err != nil {
		t.Fatal(err)
	}
	if err := turnos.SembrarCatalogo(db); err != nil {
		t.Fatal(err)
	}
	var profesionales []turnos.Profesional
	if err := db.Where("nombre = ?", "Valeria (demostración)").Find(&profesionales).Error; err != nil {
		t.Fatal(err)
	}
	if len(profesionales) != 1 {
		t.Fatalf("especialistas encontradas: %d", len(profesionales))
	}
	var horarios int64
	if err := db.Model(&turnos.Horario{}).Where("profesional_id = ?", profesionales[0].ID).Count(&horarios).Error; err != nil || horarios != 6 {
		t.Fatalf("horarios: %d; error: %v", horarios, err)
	}
}
