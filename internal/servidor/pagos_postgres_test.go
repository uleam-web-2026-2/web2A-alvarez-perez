package servidor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"sistema-barberia/internal/migracion"
	"sistema-barberia/internal/pagos"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

type avisosPagoPrueba []turnos.Aviso

func (a *avisosPagoPrueba) Enviar(_ uint, aviso turnos.Aviso) { *a = append(*a, aviso) }

func TestPagosPostgresCuponReintentoYCobroUnico(t *testing.T) {
	adminURL := os.Getenv("TEST_PAGOS_DATABASE_URL")
	if adminURL == "" {
		t.Skip("define TEST_PAGOS_DATABASE_URL para una base desechable")
	}
	apiURL, workerURL := os.Getenv("TEST_PAGOS_API_URL"), os.Getenv("TEST_PAGOS_WORKER_URL")
	if apiURL == "" || workerURL == "" {
		t.Fatal("faltan las dos conexiones restringidas de pagos")
	}
	// Esta prueba usa una base desechable y reinicia sus tablas.
	if err := migracion.Ejecutar(adminURL, "ana-prueba", "luis-prueba", "eva-prueba", true, true, true); err != nil {
		t.Fatal(err)
	}
	abrir := func(dsn string) *gorm.DB {
		db, e := gorm.Open(postgres.Open(dsn))
		if e != nil {
			t.Fatal(e)
		}
		sqlDB, e := db.DB()
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { sqlDB.Close() })
		return db
	}
	admin, api, worker := abrir(adminURL), abrir(apiURL), abrir(workerURL)
	if err := admin.Model(&sesion.Usuario{}).Where("nombre = ?", "ana").Update("origen", "instagram").Error; err != nil {
		t.Fatal(err)
	}
	cargarUsuario := func(nombre string) sesion.Usuario {
		var u sesion.Usuario
		if err := admin.First(&u, "nombre = ?", nombre).Error; err != nil {
			t.Fatal(err)
		}
		return u
	}
	ana, eva, luis := cargarUsuario("ana"), cargarUsuario("eva"), cargarUsuario("luis")
	crear := func(u sesion.Usuario, servicio, estado string) turnos.Turno {
		turno := turnos.Turno{UsuarioID: &u.ID, ProfesionalID: 1, Cliente: u.Nombre, Servicio: servicio, Estado: estado, HoraSolicitud: time.Now()}
		if err := admin.Create(&turno).Error; err != nil {
			t.Fatal(err)
		}
		return turno
	}
	base := crear(ana, "Corte y barba", "finalizado")
	otro := crear(ana, "Corte", "finalizado")
	deEva := crear(eva, "Barba", "finalizado")
	abierto := crear(eva, "Barba", "avisado")
	ambiguo := crear(ana, "Corte especial", "finalizado")
	hoy := time.Now().In(time.FixedZone("Ecuador", -5*3600))
	campana, e := pagos.NuevaCampana("instagram", hoy.Format(time.DateOnly))
	if e != nil {
		t.Fatal(e)
	}
	s := pagos.Nuevo(api, campana)
	r := NuevoConOpciones(api, "firma-pagos-prueba", turnos.NuevoRepositorio(api), Opciones{Pagos: s})
	tokens := sesion.NuevosTokens("firma-pagos-prueba")
	type respuesta struct {
		Datos pagos.Respuesta
		Error struct{ Codigo string }
	}
	llamar := func(metodo string, turno uint, u sesion.Usuario, clave, cuerpo string) (int, respuesta, error) {
		req := httptest.NewRequest(metodo, fmt.Sprintf("/turnos/%d/pago", turno), bytes.NewBufferString(cuerpo))
		if u.ID != 0 {
			token, e := tokens.Emitir(u)
			if e != nil {
				return 0, respuesta{}, e
			}
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set("Idempotency-Key", clave)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var got respuesta
		e := json.Unmarshal(w.Body.Bytes(), &got)
		return w.Code, got, e
	}
	pedir := func(want int, metodo string, turno uint, u sesion.Usuario, clave, cuerpo string) respuesta {
		t.Helper()
		code, got, e := llamar(metodo, turno, u, clave, cuerpo)
		if e != nil || code != want {
			t.Fatalf("%s pago %d: HTTP %d, esperado %d, %+v, %v", metodo, turno, code, want, got, e)
		}
		return got
	}
	clave := func(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }
	const conRechazo = `{"metodo_prueba":"rechazo","cupon":"BIENVENIDA10"}`
	const conAprobacion = `{"metodo_prueba":"aprobacion","cupon":"BIENVENIDA10"}`
	const sinCupon = `{"metodo_prueba":"aprobacion"}`
	pedir(401, http.MethodGet, base.ID, sesion.Usuario{}, "", "")
	pedir(403, http.MethodGet, base.ID, eva, "", "")
	pedir(403, http.MethodGet, base.ID, luis, "", "")
	pedir(404, http.MethodGet, base.ID+100, ana, "", "")
	pedir(409, http.MethodPost, abierto.ID, eva, clave(1), sinCupon)
	pedir(422, http.MethodGet, ambiguo.ID, ana, "", "")
	pedir(422, http.MethodPost, deEva.ID, eva, clave(2), conAprobacion)
	pedir(400, http.MethodPost, base.ID, ana, "", conAprobacion)
	inicio := pedir(200, http.MethodGet, base.ID, ana, "", "").Datos
	if !inicio.PuedeConfirmar || inicio.Resumen == nil || inicio.Resumen.Total != 450 || inicio.Resumen.Cupon == nil || inicio.Intento != nil {
		t.Fatalf("cupón no disponible antes de confirmar: %+v", inicio)
	}

	type respuestaConcurrente struct {
		code   int
		cuerpo respuesta
		err    error
	}
	respuestas := make(chan respuestaConcurrente, 2)
	arranque := make(chan struct{})
	for range 2 {
		go func() {
			<-arranque
			codigo, cuerpo, err := llamar(http.MethodPost, base.ID, ana, clave(3), conRechazo)
			respuestas <- respuestaConcurrente{codigo, cuerpo, err}
		}()
	}
	close(arranque)
	primera, segunda := <-respuestas, <-respuestas
	if primera.code == 200 {
		primera, segunda = segunda, primera
	}
	if primera.err != nil || segunda.err != nil || primera.code != 202 || segunda.code != 200 ||
		primera.cuerpo.Datos.Intento == nil || segunda.cuerpo.Datos.Intento == nil ||
		primera.cuerpo.Datos.Intento.ID != segunda.cuerpo.Datos.Intento.ID {
		t.Fatalf("doble clic no idempotente: %+v %+v", primera, segunda)
	}
	idRechazo := primera.cuerpo.Datos.Intento.ID
	if got := pedir(200, http.MethodGet, base.ID, ana, "", "").Datos; got.PuedeConfirmar || got.Intento.Estado != "pendiente" || got.EstadoTurno != "finalizado" {
		t.Fatalf("la solicitud no quedó en cola con el procesador apagado: %+v", got)
	}
	if got := pedir(409, http.MethodPost, base.ID, ana, clave(3), conAprobacion); got.Error.Codigo != "idempotencia_en_conflicto" {
		t.Fatal(got.Error)
	}
	if got := pedir(409, http.MethodPost, base.ID, ana, clave(4), conAprobacion); got.Error.Codigo != "pago_pendiente" {
		t.Fatal(got.Error)
	}
	if got := pedir(422, http.MethodPost, otro.ID, ana, clave(5), conAprobacion); got.Error.Codigo != "cupon_no_aplicable" {
		t.Fatal(got.Error)
	}

	ctx := context.Background()
	var avisos avisosPagoPrueba
	aplicar := func(want bool) {
		t.Helper()
		hecho, e := s.AplicarResultado(ctx, &avisos)
		if e != nil || hecho != want {
			t.Fatalf("aplicación del resultado: %v %v", hecho, e)
		}
	}
	procesar := func(want bool) {
		t.Helper()
		hecho, e := pagos.ProcesarSolicitud(ctx, worker)
		if e != nil || hecho != want {
			t.Fatalf("consumo de solicitud: %v %v", hecho, e)
		}
	}
	aplicar(false)
	procesar(true)
	aplicar(true)
	rechazo := pedir(200, http.MethodGet, base.ID, ana, "", "").Datos
	if !rechazo.PuedeConfirmar || rechazo.EstadoTurno != "finalizado" || rechazo.Intento.Estado != "rechazado" || rechazo.Intento.Motivo == nil ||
		rechazo.Resumen.Cupon == nil || rechazo.Resumen.Total != 450 {
		t.Fatalf("rechazo o liberación de cupón incorrectos: %+v", rechazo)
	}
	reintento := pedir(202, http.MethodPost, base.ID, ana, clave(6), conAprobacion).Datos.Intento
	if reintento.ID == idRechazo || reintento.Total != 450 {
		t.Fatalf("reintento incorrecto: %+v", reintento)
	}
	procesar(true)
	aplicar(true)
	final := pedir(200, http.MethodGet, base.ID, ana, "", "").Datos
	if final.PuedeConfirmar || final.EstadoTurno != "pagado" || final.Intento.Estado != "aprobado" || final.Intento.Total != 450 {
		t.Fatalf("resultado de aprobación incorrecto: %+v", final)
	}
	pedir(200, http.MethodPost, base.ID, ana, clave(6), conAprobacion)
	pedir(409, http.MethodPost, base.ID, ana, clave(7), sinCupon)
	pedir(422, http.MethodPost, otro.ID, ana, clave(8), conAprobacion)

	// Recrea una entrega duplicada en las dos direcciones sin reenviar la petición HTTP.
	if e := admin.Exec("UPDATE mensajeria.solicitudes_pago SET procesado_en = NULL WHERE intento_id = ?", reintento.ID).Error; e != nil {
		t.Fatal(e)
	}
	procesar(true)
	if e := admin.Exec("UPDATE mensajeria.resultados_pago SET aplicado_en = NULL WHERE intento_id = ?", reintento.ID).Error; e != nil {
		t.Fatal(e)
	}
	aplicar(true)
	procesar(false)
	aplicar(false)
	var cobros int64
	if e := admin.Raw("SELECT count(*) FROM pagos.procesamientos WHERE cuerpo->>'estado' = 'aprobado'").Scan(&cobros).Error; e != nil || cobros != 1 {
		t.Fatalf("cobros aprobados: %d, %v", cobros, e)
	}
	if len(avisos) != 2 || avisos[0].Estado != "rechazado" || avisos[1].Estado != "aprobado" || avisos[1].IntentoID != reintento.ID {
		t.Fatalf("avisos: %+v", avisos)
	}
	expirada, e := pagos.NuevaCampana("instagram", hoy.AddDate(0, 0, -7).Format(time.DateOnly))
	if e != nil {
		t.Fatal(e)
	}
	r = NuevoConOpciones(api, "firma-pagos-prueba", turnos.NuevoRepositorio(api), Opciones{Pagos: pagos.Nuevo(api, expirada)})
	// Otra cuenta de la campaña, sin historial, comprueba el vencimiento.
	if e := admin.Model(&sesion.Usuario{}).Where("id = ?", eva.ID).Update("origen", "instagram").Error; e != nil {
		t.Fatal(e)
	}
	if got := pedir(422, http.MethodPost, deEva.ID, eva, clave(9), conAprobacion); got.Error.Codigo != "cupon_no_aplicable" {
		t.Fatal(got.Error)
	}
	if got := pedir(200, http.MethodGet, deEva.ID, eva, "", "").Datos; got.Resumen.Cupon != nil || got.Resumen.Total != 300 {
		t.Fatalf("precio vencido: %+v", got)
	}
	// El rol del procesador solo puede leer su cola y su propio registro.
	if e := worker.Exec("SELECT id FROM public.turnos LIMIT 1").Error; e == nil || !strings.Contains(e.Error(), "permission denied") {
		t.Fatalf("aislamiento del procesador: %v", e)
	}
}
