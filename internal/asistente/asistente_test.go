package asistente

import (
	"context"
	"errors"
	"testing"
	"time"
)

type catalogoFalso struct {
	profesionales []Profesional
	servicios     []ServicioCatalogo
	err           error
}

func (c catalogoFalso) Profesionales(context.Context) ([]Profesional, error) {
	return c.profesionales, c.err
}
func (c catalogoFalso) Servicios(context.Context) ([]ServicioCatalogo, error) {
	return c.servicios, c.err
}

type modeloFalso struct {
	texto string
	err   error
	fn    func(context.Context, string, string) (string, error)
}

func (m modeloFalso) Completar(ctx context.Context, instrucciones, texto string) (string, error) {
	if m.fn != nil {
		return m.fn(ctx, instrucciones, texto)
	}
	return m.texto, m.err
}

func catalogoDePrueba() catalogoFalso {
	return catalogoFalso{
		profesionales: []Profesional{{ID: 3, Nombre: "Elena"}},
		servicios:     []ServicioCatalogo{{Codigo: "corte", Nombre: "Corte"}},
	}
}

func TestInterpretarValidaYDevuelveCatalogo(t *testing.T) {
	s := Nuevo(modeloFalso{texto: `{"profesional_id":3,"servicio_codigo":"corte"}`}, catalogoDePrueba(), time.Second)
	s.reloj = func() time.Time { return time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC) }
	r, err := s.Interpretar(context.Background(), "Quiero un corte con Elena")
	if err != nil {
		t.Fatal(err)
	}
	if r.ProfesionalID == nil || *r.ProfesionalID != 3 || r.ServicioCodigo == nil || *r.ServicioCodigo != "corte" {
		t.Fatalf("sugerencia inesperada: %#v", r)
	}
}

func TestInterpretarNoAceptaElementoInventado(t *testing.T) {
	casos := []string{`{"profesional_id":99,"servicio_codigo":"corte"}`, `{"profesional_id":3,"servicio_codigo":"uñas"}`, `no es JSON`, `{"profesional_id":3,"servicio_codigo":"corte"} resto`}
	for _, texto := range casos {
		t.Run(texto, func(t *testing.T) {
			s := Nuevo(modeloFalso{texto: texto}, catalogoDePrueba(), time.Second)
			if _, err := s.Interpretar(context.Background(), "Quiero corte"); !errors.Is(err, ErrNoEntendio) {
				t.Fatalf("se esperaba ErrNoEntendio, llegó %v", err)
			}
		})
	}
}

func TestInterpretarFraseVaciaYLarga(t *testing.T) {
	s := Nuevo(modeloFalso{}, catalogoDePrueba(), time.Second)
	for _, frase := range []string{"  ", string(make([]rune, 301))} {
		if _, err := s.Interpretar(context.Background(), frase); !errors.Is(err, ErrFraseInvalida) {
			t.Fatalf("frase de %d caracteres: %v", len([]rune(frase)), err)
		}
	}
}

func TestInterpretarErrorDelModeloYTimeout(t *testing.T) {
	catalogo := catalogoDePrueba()
	s := Nuevo(modeloFalso{err: errors.New("caída")}, catalogo, 20*time.Millisecond)
	if _, err := s.Interpretar(context.Background(), "corte"); !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("se esperaba ErrNoDisponible, llegó %v", err)
	}
	s = Nuevo(modeloFalso{fn: func(ctx context.Context, _, _ string) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	}}, catalogo, 20*time.Millisecond)
	inicio := time.Now()
	if _, err := s.Interpretar(context.Background(), "corte"); !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("se esperaba ErrNoDisponible, llegó %v", err)
	}
	if time.Since(inicio) > time.Second {
		t.Fatal("la llamada excedió el tiempo límite")
	}
}

func TestInterpretarNoEnvíaDatosDeIdentidadAlModelo(t *testing.T) {
	modelo := modeloFalso{fn: func(_ context.Context, instrucciones, texto string) (string, error) {
		if texto != "barba" || instrucciones == "" {
			t.Fatalf("entrada inesperada: %q / %q", instrucciones, texto)
		}
		if contains(instrucciones, "correo") || contains(instrucciones, "telefono") {
			t.Fatalf("se envió información de identidad: %q", instrucciones)
		}
		return `{"profesional_id":null,"servicio_codigo":"barba"}`, nil
	}}
	c := catalogoFalso{servicios: []ServicioCatalogo{{Codigo: "barba", Nombre: "Barba"}}}
	s := Nuevo(modelo, c, time.Second)
	if _, err := s.Interpretar(context.Background(), "barba"); err != nil {
		t.Fatal(err)
	}
}

func contains(s, q string) bool { return len(s) >= len(q) && (s == q || index(s, q) >= 0) }
func index(s, q string) int {
	for i := 0; i+len(q) <= len(s); i++ {
		if s[i:i+len(q)] == q {
			return i
		}
	}
	return -1
}
