package sesion

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	RolCliente     = "cliente"
	RolProfesional = "profesional"
)

type Usuario struct {
	Origen         string `json:"-"`
	AceptaContacto bool   `json:"-"`
	ID             uint   `json:"id"`
	Nombre         string `json:"nombre" gorm:"uniqueIndex"`
	Rol            string `json:"rol"`
	ClaveHash      string `json:"-"`
}

func Sembrar(db *gorm.DB, claveAna, claveLuis, claveEva string) error {
	ejemplos := []struct {
		nombre string
		rol    string
		clave  string
	}{
		{"ana", RolCliente, claveAna},
		{"luis", RolProfesional, claveLuis},
		{"eva", RolCliente, claveEva},
	}
	for _, e := range ejemplos {
		var existente Usuario
		err := db.Where("nombre = ?", e.nombre).First(&existente).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if e.clave == "" {
			return fmt.Errorf("falta la clave de demostración para %s", e.nombre)
		}
		resumen, err := bcrypt.GenerateFromPassword([]byte(e.clave), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u := Usuario{Nombre: e.nombre, Rol: e.rol, ClaveHash: string(resumen)}
		if err := db.Create(&u).Error; err != nil {
			return err
		}
	}
	return nil
}

type Manejador struct {
	DB     *gorm.DB
	Tokens *Tokens
}

func (m *Manejador) Login(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		Usuario string `json:"usuario"`
		Clave   string `json:"clave"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		responder(w, http.StatusBadRequest, "el cuerpo no es JSON válido")
		return
	}
	const noCoincide = "usuario o contraseña incorrectos"
	var u Usuario
	if err := m.DB.Where("nombre = ?", strings.ToLower(strings.TrimSpace(pedido.Usuario))).Limit(1).Find(&u).Error; err != nil {
		responder(w, http.StatusInternalServerError, "no se pudo leer")
		return
	}
	if u.ID == 0 || bcrypt.CompareHashAndPassword([]byte(u.ClaveHash), []byte(pedido.Clave)) != nil {
		responder(w, http.StatusUnauthorized, noCoincide)
		return
	}
	token, err := m.Tokens.Emitir(u)
	if err != nil {
		responder(w, http.StatusInternalServerError, "no se pudo emitir el token")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]string{"token": token})
}
