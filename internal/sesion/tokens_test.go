package sesion

import (
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"testing"
	"time"
)

func TestTokensFirmaCaducidadYAlgoritmo(t *testing.T) {
	tokens := NuevosTokens("clave-de-prueba")
	texto, err := tokens.Emitir(Usuario{ID: 1, Nombre: "ana", Rol: RolCliente})
	if err != nil {
		t.Fatal(err)
	}
	s, err := tokens.Leer(texto)
	if err != nil || s.UsuarioID != 1 || s.Rol != RolCliente {
		t.Fatalf("sesión: %+v %v", s, err)
	}
	if _, err := NuevosTokens("otra-clave").Leer(texto); err == nil {
		t.Fatal("aceptó firma incorrecta")
	}
	for _, c := range []struct {
		nombre  string
		metodo  jwt.SigningMethod
		vence   *jwt.NumericDate
		vencido bool
	}{
		{"vencido", jwt.SigningMethodHS256, jwt.NewNumericDate(time.Now().Add(-time.Minute)), true},
		{"sin caducidad", jwt.SigningMethodHS256, nil, false},
		{"otro algoritmo", jwt.SigningMethodHS384, jwt.NewNumericDate(time.Now().Add(time.Hour)), false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			v, err := jwt.NewWithClaims(c.metodo, datos{Rol: RolProfesional, RegisteredClaims: jwt.RegisteredClaims{Subject: "1", ExpiresAt: c.vence}}).SignedString([]byte("clave-de-prueba"))
			if err != nil {
				t.Fatal(err)
			}
			_, err = tokens.Leer(v)
			if err == nil {
				t.Fatal("aceptó token inválido")
			}
			if c.vencido && !errors.Is(err, ErrVencido) {
				t.Fatalf("esperaba ErrVencido: %v", err)
			}
		})
	}
}
