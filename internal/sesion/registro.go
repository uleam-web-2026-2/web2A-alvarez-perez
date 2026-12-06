package sesion

import (
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"regexp"
	"sistema-barberia/internal/respuesta"
	"strings"
)

var usuarioValido = regexp.MustCompile(`^[a-z0-9_]{3,40}$`)

type RegistroPeticion struct {
	Usuario        string `json:"usuario"`
	Clave          string `json:"clave"`
	Origen         string `json:"origen"`
	AceptaContacto bool   `json:"acepta_contacto"`
}

func (m *Manejador) Registro(w http.ResponseWriter, r *http.Request) {
	var p RegistroPeticion
	if !respuesta.LeerJSON(w, r, &p) {
		return
	}
	p.Usuario = strings.ToLower(strings.TrimSpace(p.Usuario))
	p.Origen = strings.TrimSpace(p.Origen)
	if !usuarioValido.MatchString(p.Usuario) || len(p.Clave) < 8 || len(p.Clave) > 72 || len(p.Origen) > 50 {
		respuesta.Error(w, 422, "registro_invalido", "Use un usuario de 3 a 40 letras minúsculas, números o guion bajo y una contraseña de 8 a 72 bytes")
		return
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(p.Clave), bcrypt.DefaultCost)
	if e != nil {
		respuesta.Error(w, 500, "registro_error", "No se pudo crear la cuenta")
		return
	}
	u := Usuario{Nombre: p.Usuario, Rol: RolCliente, ClaveHash: string(hash), Origen: p.Origen, AceptaContacto: p.AceptaContacto}
	e = m.DB.WithContext(r.Context()).Create(&u).Error
	if e != nil {
		var pe *pgconn.PgError
		if errors.As(e, &pe) && pe.Code == "23505" {
			respuesta.Error(w, 409, "usuario_existente", "Ese usuario ya existe")
			return
		}
		respuesta.Error(w, 500, "registro_error", "No se pudo crear la cuenta")
		return
	}
	respuesta.Exito(w, 201, map[string]any{"id": u.ID, "usuario": u.Nombre, "rol": u.Rol})
}
func (m *Manejador) Actual(w http.ResponseWriter, r *http.Request) {
	s, ok := De(r)
	if !ok {
		respuesta.Error(w, 401, "sin_sesion", "Inicie sesión")
		return
	}
	respuesta.Exito(w, 200, map[string]any{"id": s.UsuarioID, "usuario": s.Nombre, "rol": s.Rol})
}
