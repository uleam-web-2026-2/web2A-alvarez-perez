package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL  string
	Puerto       string
	TiempoEspera time.Duration
	ClaveFirma   string
}

func Cargar() (Config, error) {
	_ = godotenv.Load()

	var config Config

	config.DatabaseURL = os.Getenv("DATABASE_URL")
	if config.DatabaseURL == "" {
		return config, fmt.Errorf(
			"falta DATABASE_URL (copie .env.example a .env y complete la contraseña)",
		)
	}

	config.ClaveFirma = os.Getenv("CLAVE_FIRMA")
	if config.ClaveFirma == "" {
		return config, fmt.Errorf(
			"falta CLAVE_FIRMA (copie .env.example a .env y defina un secreto)",
		)
	}

	config.Puerto = os.Getenv("PUERTO")
	if config.Puerto == "" {
		config.Puerto = "8083"
	}

	segundos := os.Getenv("TIEMPO_ESPERA_SEGUNDOS")
	if segundos == "" {
		segundos = "5"
	}

	numero, err := strconv.Atoi(segundos)
	if err != nil || numero <= 0 {
		return config, fmt.Errorf(
			"TIEMPO_ESPERA_SEGUNDOS debe ser un entero mayor que cero, llegó %q",
			segundos,
		)
	}

	config.TiempoEspera = time.Duration(numero) * time.Second
	return config, nil
}
