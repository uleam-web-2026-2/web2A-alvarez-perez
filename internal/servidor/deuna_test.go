package servidor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"sistema-barberia/internal/pagos"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

func TestCriterio2_DeUnaSoloProfesionalConComprobante(t *testing.T) {
	db, crear, pedir := prepararCriterios89(t)
	id := crear()
	ruta := fmt.Sprintf("/turnos/%d/pago/deuna", id)
	pago := pedir(201, http.MethodPost, ruta, "ana", "")
	if pago.Referencia == nil || !strings.HasPrefix(*pago.Referencia, "DEUNA-") || pago.Estado != "pendiente" || pago.Medio != "deuna" {
		t.Fatalf("apertura DeUna: %+v", pago)
	}
	var turno turnos.Turno
	if err := db.First(&turno, id).Error; err != nil || turno.Estado != "finalizado" {
		t.Fatalf("estado antes de confirmar: %s, %v", turno.Estado, err)
	}
	confirmar := ruta + "/" + pago.ID + "/confirmar"
	pedir(403, http.MethodPost, confirmar, "ana", `{"comprobante":"SIM-1001"}`)
	pedir(422, http.MethodPost, confirmar, "luis", `{"comprobante":" "}`)
	pedir(404, http.MethodPost, strings.Replace(confirmar, "/deuna/", "/efectivo/", 1), "luis", "")
	got := pedir(200, http.MethodPost, confirmar, "luis", `{"comprobante":"SIM-1001"}`)
	if got.Estado != "aprobado" {
		t.Fatalf("confirmación: %+v", got)
	}
	var comprobante string
	if err := db.Table(pago.TableName()).Select("comprobante").Where("id = ?", pago.ID).Scan(&comprobante).Error; err != nil || comprobante != "SIM-1001" {
		t.Fatalf("comprobante: %q, %v", comprobante, err)
	}

	repo := turnos.NuevoRepositorio(db)
	hoy := time.Now().In(time.FixedZone("Ecuador", -5*3600)).Format(time.DateOnly)
	reportes, err := turnos.NuevoServicio(repo).TurnosPorMedioPago(context.Background(), turnos.Quien{UsuarioID: 1, Administra: true}, hoy, hoy)
	if err != nil {
		t.Fatal(err)
	}
	for _, fila := range reportes {
		if fila.Medio == "deuna" && fila.Cantidad > 0 {
			return
		}
	}
	t.Fatalf("el reporte debe distinguir DeUna: %+v", reportes)
}

func TestCriterio4_DeUnaAprobadaBloqueaTodosLosMedios(t *testing.T) {
	_, crear, pedir := prepararCriterios89(t)
	base := fmt.Sprintf("/turnos/%d/pago", crear())
	intento := pedir(201, http.MethodPost, base+"/deuna", "ana", "")
	pedir(409, http.MethodPost, base+"/efectivo", "ana", "")
	pedir(409, http.MethodPost, base, "ana", `{"metodo_prueba":"aprobacion"}`)
	pedir(200, http.MethodPost, base+"/deuna/"+intento.ID+"/confirmar", "luis", `{"comprobante":"SIM-4001"}`)
	pedir(409, http.MethodPost, base+"/deuna", "ana", "")
	pedir(409, http.MethodPost, base+"/efectivo", "ana", "")
	pedir(409, http.MethodPost, base, "ana", `{"metodo_prueba":"aprobacion"}`)
}

func TestCriterio5_DeUnaVenceYLiberaElTurno(t *testing.T) {
	db, crear, pedir := prepararCriterios89(t)
	base := fmt.Sprintf("/turnos/%d/pago", crear())
	ruta := base + "/deuna"
	primero := pedir(201, http.MethodPost, ruta, "ana", "")
	if vigencia := time.Until(primero.VenceEn); vigencia < 23*time.Hour+59*time.Minute || vigencia > 24*time.Hour {
		t.Fatalf("vigencia DeUna: %s", vigencia)
	}
	if err := db.Model(&primero).Update("vence_en", time.Now().Add(-time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	pedir(409, http.MethodPost, ruta+"/"+primero.ID+"/confirmar", "luis", `{"comprobante":"SIM-5001"}`)
	segundo := pedir(201, http.MethodPost, ruta, "ana", "")
	if segundo.Referencia == nil || primero.Referencia == nil || *segundo.Referencia == *primero.Referencia {
		t.Fatal("el reintento debe tener otra referencia")
	}
	if err := db.Model(&segundo).Update("vence_en", time.Now().Add(-time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	pedir(202, http.MethodPost, base, "ana", `{"metodo_prueba":"aprobacion"}`)
}

func TestDeUnaCanceladaNoSeConfirma(t *testing.T) {
	db, crear, pedir := prepararCriterios89(t)
	turno := fmt.Sprintf("/turnos/%d", crear())
	ruta := turno + "/pago/deuna"
	pago := pedir(201, http.MethodPost, ruta, "ana", "")
	pedir(200, http.MethodPatch, turno, "luis", `{"estado":"cancelado"}`)
	pedir(409, http.MethodPost, ruta+"/"+pago.ID+"/confirmar", "luis", `{"comprobante":"SIM-9001"}`)
	var actual pagoPresencial
	if err := db.First(&actual, "id = ?", pago.ID).Error; err != nil || actual.Estado != "anulado" {
		t.Fatalf("estado al cancelar: %s, %v", actual.Estado, err)
	}
}

func TestDeUnaConfirmadaAvisaYApareceEnGraphQL(t *testing.T) {
	db, crear, pedir := prepararCriterios89(t)
	id := crear()
	ruta := fmt.Sprintf("/turnos/%d/pago/deuna", id)
	pago := pedir(201, http.MethodPost, ruta, "ana", "")
	const secreto = "firma-demo-deuna"
	tokens := sesion.NuevosTokens(secreto)
	token := func(nombre string) string {
		t.Helper()
		var u sesion.Usuario
		if err := db.First(&u, "nombre = ?", nombre).Error; err != nil {
			t.Fatal(err)
		}
		valor, err := tokens.Emitir(u)
		if err != nil {
			t.Fatal(err)
		}
		return valor
	}
	handler := NuevoConOpciones(db, secreto, turnos.NuevoRepositorio(db), Opciones{Pagos: pagos.Nuevo(db, pagos.Campana{})})
	srv := httptest.NewServer(handler)
	defer srv.Close()
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws?token="+token("ana"), &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origenFront}}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	profesional := token("luis")
	post := func(ruta, cuerpo string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, ruta, strings.NewReader(cuerpo))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+profesional)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", ruta, w.Code, w.Body.String())
		}
		return w
	}
	post(ruta+"/"+pago.ID+"/confirmar", `{"comprobante":"SIM-DEMO"}`)
	var aviso turnos.Aviso
	if err := wsjson.Read(ctx, conn, &aviso); err != nil || aviso.Tipo != "pago_actualizado" || aviso.ID != id || aviso.IntentoID != pago.ID {
		t.Fatalf("aviso DeUna: %+v, %v", aviso, err)
	}
	fecha := time.Now().In(time.FixedZone("Ecuador", -5*3600)).Format(time.DateOnly)
	cuerpo, err := json.Marshal(map[string]string{"query": fmt.Sprintf("{ turnosPorMedioPago(desde: %q, hasta: %q) { medio cantidad } }", fecha, fecha)})
	if err != nil {
		t.Fatal(err)
	}
	var reporte struct {
		Data   struct{ TurnosPorMedioPago []turnos.TotalPorMedioPago }
		Errors []struct{ Message string }
	}
	if err := json.Unmarshal(post("/graphql", string(cuerpo)).Body.Bytes(), &reporte); err != nil || len(reporte.Errors) != 0 {
		t.Fatalf("GraphQL: %+v, %v", reporte, err)
	}
	for _, fila := range reporte.Data.TurnosPorMedioPago {
		if fila.Medio == "deuna" && fila.Cantidad > 0 {
			return
		}
	}
	t.Fatalf("GraphQL no incluyó DeUna: %+v", reporte)
}
