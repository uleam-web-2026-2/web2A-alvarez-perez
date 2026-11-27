package servidor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

// Cada ejecución usa un esquema propio, nunca borra las tablas de la aplicación.
func basePrueba(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("PostgreSQL: ejecutar con TEST_DATABASE_URL o dentro de compose.hito2.yaml")
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin := stdlib.OpenDB(*cfg)
	esquema := fmt.Sprintf("hito2_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE SCHEMA " + esquema); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	cfg.RuntimeParams["search_path"] = esquema
	conexion := stdlib.OpenDB(*cfg)
	t.Cleanup(func() {
		conexion.Close()
		if _, err := admin.Exec("DROP SCHEMA " + esquema + " CASCADE"); err != nil {
			t.Errorf("limpieza: %v", err)
		}
		admin.Close()
	})
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: conexion}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&turnos.Profesional{}, &turnos.Cliente{}, &turnos.Horario{}, &turnos.Turno{}, &sesion.Usuario{}); err != nil {
		t.Fatal(err)
	}
	if err := turnos.Sembrar(db); err != nil {
		t.Fatal(err)
	}
	if err := sesion.Sembrar(db, "ana"+"-2026", "luis"+"-2026", "eva"+"-2026"); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestIntegracionPostgres(t *testing.T) {
	db := basePrueba(t)
	repo, err := turnos.NuevoRepositorioSQLC(db)
	if err != nil {
		t.Fatal(err)
	}
	r := NuevoConRepositorio(db, "secreto-local-de-integracion", repo)
	peticion := func(metodo, ruta, token, cuerpo string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	comprobar := func(metodo, ruta, token, cuerpo string, codigo int) *httptest.ResponseRecorder {
		t.Helper()
		w := peticion(metodo, ruta, token, cuerpo)
		if w.Code != codigo {
			t.Fatalf("%s %s: esperaba %d, llegó %d: %s", metodo, ruta, codigo, w.Code, w.Body.String())
		}
		return w
	}
	login := func(usuario string) string {
		t.Helper()
		w := comprobar("POST", "/login", "", fmt.Sprintf(`{"usuario":%q,"clave":%q}`, usuario, usuario+"-2026"), 200)
		var v struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || v.Token == "" {
			t.Fatalf("sin token: %s", w.Body.String())
		}
		return v.Token
	}
	turno := func(w *httptest.ResponseRecorder) turnos.TurnoRespuesta {
		t.Helper()
		var v struct {
			Datos turnos.TurnoRespuesta `json:"datos"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		return v.Datos
	}
	comprobar("GET", "/profesionales", "", "", 200)
	comprobar("GET", "/profesionales?estado=en_cola", "", "", 400)
	comprobar("GET", "/turnos", "", "", 401)
	comprobar("POST", "/login", "", `{"usuario":"ana","clave":"incorrecta"}`, 401)
	ana, luis := login("ana"), login("luis")
	comprobar("GET", "/turnos", ana, "", 200)
	comprobar("GET", "/turnos", ana+"alterado", "", 401)
	antes := time.Now().UTC()
	nuevo := turno(comprobar("POST", "/turnos", ana, `{"profesional_id":1,"cliente":" Ana ","servicio":" Corte ","id":999,"usuario_id":999,"estado":"finalizado","hora_solicitud":"2000-01-01T00:00:00Z"}`, 201))
	if nuevo.ID == 999 || nuevo.Estado != "solicitado" || nuevo.Cliente != "Ana" || nuevo.AvisadoEn != nil || nuevo.HoraSolicitud.Before(antes) {
		t.Fatalf("alta incorrecta: %+v", nuevo)
	}
	var cuentaAna sesion.Usuario
	if err := db.Where("nombre = ?", "ana").First(&cuentaAna).Error; err != nil {
		t.Fatal(err)
	}
	guardado, err := repo.Obtener(context.Background(), nuevo.ID)
	if err != nil || guardado.UsuarioID == nil || *guardado.UsuarioID != cuentaAna.ID {
		t.Fatalf("el dueño debe venir de la sesión: %+v, %v", guardado, err)
	}
	ruta := fmt.Sprintf("/turnos/%d", nuevo.ID)
	comprobar("PATCH", ruta, ana, `{"estado":"en_cola"}`, 403)
	if turno(comprobar("GET", ruta, ana, "", 200)).Estado != "solicitado" {
		t.Fatal("403 modificó el turno")
	}
	comprobar("PUT", ruta, ana, `{"cliente":"Ana","servicio":"Barba"}`, 200)
	comprobar("PUT", ruta, ana, `{"cliente":"Ana","servicio":"Barba","estado":"finalizado"}`, 400)
	comprobar("POST", "/turnos", ana, `{"profesional_id":1,"cliente":"Ana","servicio":"Corte"} {}`, 400)
	comprobar("POST", "/turnos", ana, `{"profesional_id":99999,"cliente":"Ana","servicio":"Corte"}`, 422)
	// La validación HTTP rechaza el ataque y el repositorio también lo trata como dato.
	ataque := "' OR 1=1 --"
	comprobar("GET", "/turnos?estado="+url.QueryEscape(ataque), ana, "", 422)
	comprobar("GET", "/turnos/1%20OR%201=1", ana, "", 400)
	normales, err := repo.Listar(context.Background(), turnos.Filtro{Estado: "solicitado"})
	if err != nil || len(normales) == 0 {
		t.Fatalf("filtro de control sin registros: %v, %v", normales, err)
	}
	infiltrados, err := repo.Listar(context.Background(), turnos.Filtro{Estado: ataque})
	if err != nil || len(infiltrados) != 0 {
		t.Fatalf("el filtro debe tratar el ataque como un valor literal: %v, %v", infiltrados, err)
	}
	comprobar("GET", "/turnos?estado=inventado", ana, "", 422)
	comprobar("GET", "/turnos?profesional_id=abc", ana, "", 400)
	comprobar("GET", "/turnos/99999", ana, "", 404)
	// Dos aceptaciones simultáneas: una confirma, la otra lee en_cola y se rechaza.
	var wg sync.WaitGroup
	codigos := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); codigos <- peticion("PATCH", ruta, luis, `{"estado":"en_cola"}`).Code }()
	}
	wg.Wait()
	close(codigos)
	cuenta := map[int]int{}
	for c := range codigos {
		cuenta[c]++
	}
	if cuenta[200] != 1 || cuenta[422] != 1 {
		t.Fatalf("aceptación concurrente: %v", cuenta)
	}
	comprobar("PATCH", ruta, luis, `{"estado":"finalizado"}`, 422)
	if turno(comprobar("GET", ruta, ana, "", 200)).Estado != "en_cola" {
		t.Fatal("422 modificó el turno")
	}
	comprobar("DELETE", ruta, ana, "", 422)
	aviso := turno(comprobar("PATCH", ruta, luis, `{"estado":"avisado"}`, 200))
	if aviso.AvisadoEn == nil {
		t.Fatal("falta fecha de aviso")
	}
	comprobar("PATCH", ruta, luis, `{"estado":"en_atencion"}`, 200)
	comprobar("PUT", ruta, ana, `{"cliente":"Ana","servicio":"Otro"}`, 422)
	comprobar("PATCH", ruta, luis, `{"estado":"cancelado"}`, 422)
	comprobar("PATCH", ruta, luis, `{"estado":"finalizado"}`, 200)
	comprobar("PATCH", ruta, luis, `{"estado":"en_cola"}`, 422)
	comprobar("PUT", ruta, ana, `{"cliente":"Ana","servicio":"Otro"}`, 422)
	otro := turno(comprobar("POST", "/turnos", luis, `{"profesional_id":1,"cliente":"Visitante","servicio":"Corte","canal":"presencial"}`, 201))
	rutaOtro := fmt.Sprintf("/turnos/%d", otro.ID)
	comprobar("PATCH", rutaOtro, luis, `{"estado":"cancelado"}`, 200)
	comprobar("DELETE", rutaOtro, luis, "", 200)
	comprobar("GET", rutaOtro, ana, "", 404)
	comprobar("GET", "/no-existe", "", "", 404)
	comprobar("POST", "/profesionales", "", "", 405)
	// Sembrar de nuevo no reinicia credenciales ni roles de una cuenta existente.
	var u sesion.Usuario
	if err := db.Where("nombre = ?", "ana").First(&u).Error; err != nil {
		t.Fatal(err)
	}
	hash := u.ClaveHash
	if err := sesion.Sembrar(db, "ana"+"-2026", "luis"+"-2026", "eva"+"-2026"); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&u, u.ID).Error; err != nil {
		t.Fatal(err)
	}
	if u.ClaveHash != hash {
		t.Fatal("semilla sobrescribió la cuenta")
	}
}
