package config

import (
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL        string
	Puerto             string
	TiempoEspera       time.Duration
	TiempoEsperaIA     time.Duration
	ClaveFirma         string
	OrigenesPermitidos []string
	HostPublicoMCP     string
	CabeceraIP         string
	ProxiesConfiables  []string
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

	config.Puerto = os.Getenv("PORT")
	if config.Puerto == "" {
		config.Puerto = os.Getenv("PUERTO")
	}
	if config.Puerto == "" {
		config.Puerto = "8083"
	}
	if puerto, err := strconv.ParseUint(config.Puerto, 10, 16); err != nil || puerto == 0 {
		return config, fmt.Errorf("PORT o PUERTO debe ser un puerto válido")
	}
	if err := config.cargarRed(); err != nil {
		return config, err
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
	if espera := os.Getenv("TIEMPO_IA_SEGUNDOS"); espera != "" {
		segundosIA, err := strconv.Atoi(espera)
		if err != nil || segundosIA < 1 || segundosIA > 10 {
			return config, fmt.Errorf("TIEMPO_IA_SEGUNDOS debe estar entre 1 y 10")
		}
		config.TiempoEsperaIA = time.Duration(segundosIA) * time.Second
		if config.TiempoEsperaIA+time.Second > config.TiempoEspera {
			return config, fmt.Errorf("TIEMPO_ESPERA_SEGUNDOS debe dejar al menos un segundo después de TIEMPO_IA_SEGUNDOS")
		}
	}
	return config, nil
}

const origenLocal = "http://localhost:5173"

var dominio = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$`)

func (c *Config) cargarRed() error {
	texto := strings.TrimSpace(os.Getenv("ORIGENES_PERMITIDOS"))
	if texto == "" {
		texto = origenLocal
	}
	for _, valor := range strings.Split(texto, ",") {
		origen := strings.TrimSpace(valor)
		u, err := url.Parse(origen)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || strings.Contains(u.Host, "*") || origen != u.Scheme+"://"+u.Host {
			return fmt.Errorf("ORIGENES_PERMITIDOS requiere orígenes HTTP o HTTPS sin ruta ni comodín")
		}
		c.OrigenesPermitidos = append(c.OrigenesPermitidos, origen)
	}
	c.HostPublicoMCP = strings.ToLower(strings.TrimSpace(os.Getenv("HOST_PUBLICO_MCP")))
	if c.HostPublicoMCP != "" && (len(c.HostPublicoMCP) > 253 || !dominio.MatchString(c.HostPublicoMCP)) {
		return fmt.Errorf("HOST_PUBLICO_MCP debe ser un dominio sin esquema, puerto ni ruta")
	}
	c.CabeceraIP = strings.TrimSpace(os.Getenv("CABECERA_IP"))
	if c.CabeceraIP == "" {
		return nil
	}
	if !strings.EqualFold(c.CabeceraIP, "CF-Connecting-IP") {
		return fmt.Errorf("CABECERA_IP admite CF-Connecting-IP")
	}
	for _, valor := range strings.Split(os.Getenv("PROXIES_CONFIABLES"), ",") {
		cidr := strings.TrimSpace(valor)
		p, err := netip.ParsePrefix(cidr)
		if err != nil || p.Bits() == 0 {
			return fmt.Errorf("PROXIES_CONFIABLES requiere los CIDR concretos del proxy")
		}
		c.ProxiesConfiables = append(c.ProxiesConfiables, cidr)
	}
	return nil
}
