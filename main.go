package main

import (
	"context"
	_ "embed"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"sistema-barberia/internal/config"
	"sistema-barberia/internal/migracion"
	"sistema-barberia/internal/pagos"
	"sistema-barberia/internal/servidor"
	"sistema-barberia/internal/turnos"
)

//go:embed docs/api.html
var contratoHTML []byte

func main() {
	migrar := flag.Bool("migrar", false, "crea/actualiza las tablas y siembra; no inicia la API")
	reset := flag.Bool("reset", false, "con -migrar: borra las tablas antes de crearlas")
	permisos := flag.Bool("permisos-api", false, "con -migrar: aplica los permisos del rol barbershift_api")
	sinTurnosDemo := flag.Bool("sin-turnos-demo", false, "con -migrar: carga profesionales y horarios sin clientes ni turnos ficticios")
	procesarPagos := flag.Bool("procesar-pagos", false, "ejecuta solo el procesador simulado de pagos")
	flag.Parse()
	if *procesarPagos || os.Getenv("PAGOS_MODO") == "procesador-render" {
		if *migrar || *reset || *permisos || *sinTurnosDemo {
			log.Fatal("-procesar-pagos no se combina con migraciones")
		}
		ejecutarProcesadorPagos()
		return
	}
	if (*reset || *permisos || *sinTurnosDemo) && !*migrar {
		log.Fatal("las opciones de migración requieren -migrar; la API no administra tablas")
	}
	if *migrar {
		_ = godotenv.Load()
		err := migracion.Ejecutar(os.Getenv("DATABASE_URL"), os.Getenv("CLAVE_DEMO_ANA"), os.Getenv("CLAVE_DEMO_LUIS"), os.Getenv("CLAVE_DEMO_EVA"), *reset, *permisos, *sinTurnosDemo)
		if err != nil {
			log.Fatal("migración: ", err)
		}
		log.Println("Migración y siembra terminadas")
		return
	}

	cfg, err := config.Cargar()
	if err != nil {
		log.Fatal("configuración: ", err)
	}
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL))
	if err != nil {
		log.Fatal(err)
	}
	// En ejecución normal no hay AutoMigrate, siembra ni concesión de permisos.
	repo, err := turnos.NuevoRepositorioSQLC(db)
	if err != nil {
		log.Fatal("conexión sqlc: ", err)
	}
	var servicioPagos *pagos.Servicio
	var contextoPagos context.Context
	if os.Getenv("PAGOS_HABILITADOS") == "true" {
		campana, err := pagos.NuevaCampana(os.Getenv("PAGOS_CAMPANA_ORIGEN"), os.Getenv("PAGOS_CAMPANA_INICIO"))
		if err != nil {
			log.Fatal("pagos: ", err)
		}
		servicioPagos = pagos.Nuevo(db, campana)
		if err := servicioPagos.ConfigurarDespertar(os.Getenv("PAGOS_DESPERTAR_URL")); err != nil {
			log.Fatal("pagos: ", err)
		}
		ctx, cancelar := context.WithCancel(context.Background())
		defer cancelar()
		contextoPagos = ctx
	}
	r := servidor.NuevoConOpciones(db, cfg.ClaveFirma, repo, servidor.Opciones{
		OrigenesPermitidos: cfg.OrigenesPermitidos,
		HostPublicoMCP:     cfg.HostPublicoMCP,
		CabeceraIP:         cfg.CabeceraIP,
		ProxiesConfiables:  cfg.ProxiesConfiables,
		ContratoHTML:       contratoHTML,
		TiempoEsperaIA:     cfg.TiempoEsperaIA,
		Pagos:              servicioPagos,
		ContextoPagos:      contextoPagos,
	})
	servidor := &http.Server{
		Addr:         ":" + cfg.Puerto,
		Handler:      r,
		ReadTimeout:  cfg.TiempoEspera,
		WriteTimeout: cfg.TiempoEspera,
	}
	log.Println("Servidor ejecutándose en http://localhost:" + cfg.Puerto)
	log.Fatal(servidor.ListenAndServe())
}

func ejecutarProcesadorPagos() {
	_ = godotenv.Load()
	dsn := os.Getenv("PAGOS_DATABASE_URL")
	if dsn == "" {
		log.Fatal("falta PAGOS_DATABASE_URL para el procesador")
	}
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		log.Fatal("no se pudo conectar el procesador de pagos")
	}
	conexion, err := db.DB()
	if err != nil {
		log.Fatal("no se pudo inicializar la conexión de pagos")
	}
	defer conexion.Close()
	ctx, cancelar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelar()
	consumir := func() {
		pagos.Consumir(ctx, "solicitudes", func(ctx context.Context) (bool, error) {
			return pagos.ProcesarSolicitud(ctx, db)
		})
	}
	if os.Getenv("PAGOS_MODO") != "procesador-render" {
		consumir()
		return
	}
	puerto := os.Getenv("PORT")
	numero, err := strconv.ParseUint(puerto, 10, 16)
	if err != nil || numero == 0 {
		log.Fatal("PORT inválido para el procesador")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	servidor := &http.Server{Addr: ":" + puerto, Handler: mux, ReadHeaderTimeout: 3 * time.Second}
	terminado := make(chan struct{})
	go func() { defer close(terminado); consumir() }()
	go func() {
		<-ctx.Done()
		limite, cerrar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cerrar()
		_ = servidor.Shutdown(limite)
	}()
	if err := servidor.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Print(err)
	}
	cancelar()
	<-terminado
}
