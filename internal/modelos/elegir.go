package modelos

import (
	"fmt"
	"os"
	"strings"

	"sistema-barberia/internal/asistente"
)

// Elegir configura el proveedor desde el entorno. Las claves y los modelos no
// tienen valores de respaldo: cada despliegue declara explícitamente su modelo.
func Elegir() (asistente.Modelo, error) {
	proveedor := strings.ToLower(strings.TrimSpace(os.Getenv("PROVEEDOR_IA")))
	if proveedor == "" {
		proveedor = "gemini"
	}
	switch proveedor {
	case "gemini":
		return Gemini{Clave: os.Getenv("GEMINI_API_KEY"), Modelo: os.Getenv("GEMINI_MODELO"), URL: os.Getenv("GEMINI_URL")}, configurar("GEMINI_API_KEY", "GEMINI_MODELO")
	case "groq":
		return Groq{Clave: os.Getenv("GROQ_API_KEY"), Modelo: os.Getenv("GROQ_MODELO"), URL: os.Getenv("GROQ_URL")}, configurar("GROQ_API_KEY", "GROQ_MODELO")
	default:
		return nil, fmt.Errorf("PROVEEDOR_IA debe ser gemini o groq")
	}
}

func configurar(nombres ...string) error {
	for _, nombre := range nombres {
		if strings.TrimSpace(os.Getenv(nombre)) == "" {
			return fmt.Errorf("falta %s", nombre)
		}
	}
	return nil
}
