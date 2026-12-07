package modelos

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClienteGeminiPrefiereHTTP1YNoReenviaLaClave(t *testing.T) {
	redireccionada := false
	destino := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { redireccionada = true }))
	defer destino.Close()
	origen := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 1 {
			t.Errorf("protocolo inesperado: %s", r.Proto)
		}
		http.Redirect(w, r, destino.URL, http.StatusTemporaryRedirect)
	}))
	origen.EnableHTTP2 = true
	origen.StartTLS()
	defer origen.Close()
	cliente := nuevoClienteGemini()
	cliente.Transport.(*http.Transport).TLSClientConfig.RootCAs = origen.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	req, err := http.NewRequest(http.MethodPost, origen.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("x-goog-api-key", "clave-ficticia")
	res, err := cliente.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusTemporaryRedirect || redireccionada {
		t.Fatal("se siguió la redirección del proveedor")
	}
}
