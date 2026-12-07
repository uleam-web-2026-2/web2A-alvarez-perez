package servidor

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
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

func prepararCriterios89(t *testing.T) (*gorm.DB, func() uint, func(int, string, string, string, string) pagoPresencial) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requiere PostgreSQL desechable mediante TEST_DATABASE_URL")
	}
	if err := migracion.Ejecutar(dsn, "ana-prueba", "luis-prueba", "eva-prueba", false, false, true); err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		t.Fatal(err)
	}
	conexion, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conexion.Close() })

	tokens := sesion.NuevosTokens("firma-criterios-efectivo")
	accesos := map[string]string{}
	var anaID uint
	for _, nombre := range []string{"ana", "luis", "eva"} {
		var usuario sesion.Usuario
		if err := db.First(&usuario, "nombre = ?", nombre).Error; err != nil {
			t.Fatal(err)
		}
		accesos[nombre], err = tokens.Emitir(usuario)
		if err != nil {
			t.Fatal(err)
		}
		if nombre == "ana" {
			anaID = usuario.ID
		}
	}
	repo, err := turnos.NuevoRepositorioSQLC(db)
	if err != nil {
		t.Fatal(err)
	}
	r := NuevoConOpciones(db, "firma-criterios-efectivo", repo, Opciones{Pagos: pagos.Nuevo(db, pagos.Campana{})})
	crear := func() uint {
		t.Helper()
		turno := turnos.Turno{ProfesionalID: 1, UsuarioID: &anaID, Cliente: "Prueba de efectivo", Servicio: "Corte", Estado: "finalizado", Canal: "presencial", HoraSolicitud: time.Now()}
		if err := db.Create(&turno).Error; err != nil {
			t.Fatal(err)
		}
		return turno.ID
	}
	pedir := func(esperado int, metodo, ruta, nombre, cuerpo string) pagoPresencial {
		t.Helper()
		req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+accesos[nombre])
		turnoID, _ := strconv.ParseUint(strings.Split(ruta, "/")[2], 10, 64)
		req.Header.Set("Idempotency-Key", fmt.Sprintf("89b6744d-e7d9-4a61-a00e-%012x", turnoID))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != esperado {
			t.Fatalf("%s %s como %s: HTTP %d, esperado %d. %s", metodo, ruta, nombre, w.Code, esperado, w.Body.String())
		}
		var datos struct{ Datos pagoPresencial }
		if err := json.Unmarshal(w.Body.Bytes(), &datos); err != nil {
			t.Fatal(err)
		}
		return datos.Datos
	}
	return db, crear, pedir
}

func TestCriterio8_EfectivoVenceSeReintentaYSeConfirma(t *testing.T) {
	db, crear, pedir := prepararCriterios89(t)
	id := crear()
	ruta := fmt.Sprintf("/turnos/%d/pago/efectivo", id)
	pedir(403, http.MethodPost, ruta, "eva", "")
	primero := pedir(201, http.MethodPost, ruta, "ana", "")
	if primero.Estado != "pendiente" || time.Until(primero.VenceEn) < 119*time.Minute || time.Until(primero.VenceEn) > 2*time.Hour {
		t.Fatalf("vigencia inicial incorrecta: %+v", primero)
	}
	confirmar := ruta + "/" + primero.ID + "/confirmar"
	pedir(403, http.MethodPost, confirmar, "ana", "")
	pedir(409, http.MethodPost, fmt.Sprintf("/turnos/%d/pago", id), "ana", `{"metodo_prueba":"aprobacion"}`)
	if err := db.Model(&primero).Update("vence_en", time.Now().Add(-time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	pedir(409, http.MethodPost, confirmar, "luis", "")
	var vencido pagoPresencial
	if err := db.First(&vencido, "id = ?", primero.ID).Error; err != nil || vencido.Estado != "vencido" {
		t.Fatalf("pago vencido: %+v, %v", vencido, err)
	}
	segundo := pedir(201, http.MethodPost, ruta, "ana", "")
	if segundo.ID == primero.ID {
		t.Fatal("el reintento debe crear otro pago")
	}
	if got := pedir(200, http.MethodPost, ruta+"/"+segundo.ID+"/confirmar", "luis", ""); got.Estado != "aprobado" {
		t.Fatalf("aprobación incorrecta: %+v", got)
	}
	pedir(409, http.MethodPost, ruta, "ana", "")
	pedir(409, http.MethodPost, fmt.Sprintf("/turnos/%d/pago", id), "ana", `{"metodo_prueba":"aprobacion"}`)
	var turno turnos.Turno
	if err := db.First(&turno, id).Error; err != nil || turno.Estado != "pagado" {
		t.Fatalf("turno aprobado: %+v, %v", turno, err)
	}
	idTarjeta := crear()
	rutaTarjeta := fmt.Sprintf("/turnos/%d/pago", idTarjeta)
	efectivo := pedir(201, http.MethodPost, rutaTarjeta+"/efectivo", "ana", "")
	if err := db.Model(&efectivo).Update("vence_en", time.Now().Add(-time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	pedir(202, http.MethodPost, rutaTarjeta, "ana", `{"metodo_prueba":"aprobacion"}`)

}

func TestCriterio9_CancelarAnulaEfectivoYTarjeta(t *testing.T) {
	db, crear, pedir := prepararCriterios89(t)
	for _, medio := range []string{"efectivo", "tarjeta"} {
		t.Run(medio, func(t *testing.T) {
			id := crear()
			turno := fmt.Sprintf("/turnos/%d", id)
			cuerpo := `{"metodo_prueba":"aprobacion"}`
			ruta := turno + "/pago"
			confirmar := ruta
			rol := "ana"
			tabla := "public.intentos_pago"
			if medio == "efectivo" {
				ruta += "/efectivo"
				tab := pedir(201, http.MethodPost, ruta, rol, "")
				confirmar = ruta + "/" + tab.ID + "/confirmar"
				tabla, rol, cuerpo = "public.pagos_presenciales", "luis", ""
			} else {
				pedir(202, http.MethodPost, ruta, rol, cuerpo)
			}
			pedir(200, http.MethodPatch, turno, "luis", `{"estado":"cancelado"}`)
			pedir(409, http.MethodPost, confirmar, rol, cuerpo)
			var estadoPago string
			if err := db.Table(tabla).Select("estado").Where("turno_id = ?", id).Scan(&estadoPago).Error; err != nil || estadoPago != "anulado" {
				t.Fatalf("pago %s: estado %s, %v", medio, estadoPago, err)
			}
			var registro turnos.Turno
			if err := db.First(&registro, id).Error; err != nil || registro.Estado != "cancelado" {
				t.Fatalf("turno cancelado: %+v, %v", registro, err)
			}
		})
	}
}
