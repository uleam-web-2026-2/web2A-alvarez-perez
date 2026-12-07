package servidor

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"sistema-barberia/internal/sesion"
	"strings"
	"testing"
)

func TestRegistroSesionYCatalogos(t *testing.T) {
	db := basePrueba(t)
	router := Nuevo(db, "secreto-local")
	call := func(method, path, body, token string) (int, []byte) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w.Code, w.Body.Bytes()
	}
	if c, _ := call("POST", "/registro", `{"usuario":"nueva","clave":"clave-larga","rol":"profesional"}`, ""); c != 400 {
		t.Fatalf("rol del cuerpo: %d", c)
	}
	if c, b := call("POST", "/registro", `{"usuario":"nueva","clave":"clave-larga","origen":"instagram","acepta_contacto":true}`, ""); c != 201 {
		t.Fatalf("registro %d %s", c, b)
	}
	if c, _ := call("POST", "/registro", `{"usuario":"nueva","clave":"clave-larga"}`, ""); c != 409 {
		t.Fatalf("duplicado %d", c)
	}
	c, b := call("POST", "/login", `{"usuario":"nueva","clave":"clave-larga"}`, "")
	if c != 200 {
		t.Fatalf("login %d %s", c, b)
	}
	var login struct{ Token string }
	json.Unmarshal(b, &login)
	if c, b := call("GET", "/sesion", "", login.Token); c != 200 || !strings.Contains(string(b), `"cliente"`) {
		t.Fatalf("sesion %d %s", c, b)
	}
	if c, _ := call("GET", "/clientes", "", login.Token); c != 403 {
		t.Fatalf("catalogo privado %d", c)
	}
	pro, _ := sesion.NuevosTokens("secreto-local").Emitir(sesion.Usuario{ID: 900, Nombre: "gestor", Rol: sesion.RolProfesional})
	if c, b := call("GET", "/clientes", "", pro); c != 200 {
		t.Fatalf("clientes %d %s", c, b)
	}
	var profesionalID uint
	db.Raw("SELECT id FROM profesionals ORDER BY id LIMIT 1").Scan(&profesionalID)
	if c, b := call("GET", fmt.Sprintf("/profesionales/%d/horarios", profesionalID), "", login.Token); c != 200 {
		t.Fatalf("horarios %d %s", c, b)
	}
	if c, _ := call("GET", "/sesion", "", ""); c != 401 {
		t.Fatalf("anonimo %d", c)
	}
}
