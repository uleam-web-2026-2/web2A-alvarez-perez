// Package asistente contiene la sugerencia de profesional y servicio sin acoplar
// el negocio a HTTP ni a un proveedor de modelos.
package asistente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

var (
	ErrFraseInvalida = errors.New("la frase debe tener entre 1 y 300 caracteres")
	ErrNoEntendio    = errors.New("no se pudo interpretar la elección")
	ErrNoDisponible  = errors.New("la sugerencia no está disponible")
)

type Modelo interface {
	Completar(ctx context.Context, instrucciones, texto string) (string, error)
}

type Profesional struct {
	ID     uint   `json:"id"`
	Nombre string `json:"nombre"`
}

type ServicioCatalogo struct {
	Codigo string `json:"codigo"`
	Nombre string `json:"nombre"`
}

type Catalogo interface {
	Profesionales(context.Context) ([]Profesional, error)
	Servicios(context.Context) ([]ServicioCatalogo, error)
}

type Sugerencia struct {
	ProfesionalID  *uint   `json:"profesional_id"`
	ServicioCodigo *string `json:"servicio_codigo"`
}

type Servicio struct {
	modelo   Modelo
	catalogo Catalogo
	espera   time.Duration
	reloj    func() time.Time
}

func Nuevo(modelo Modelo, catalogo Catalogo, espera time.Duration) *Servicio {
	if espera <= 0 {
		espera = 4 * time.Second
	}
	espera = min(espera, 10*time.Second)
	return &Servicio{modelo: modelo, catalogo: catalogo, espera: espera, reloj: time.Now}
}

func (s *Servicio) Interpretar(ctx context.Context, frase string) (Sugerencia, error) {
	frase = strings.TrimSpace(frase)
	if frase == "" || len([]rune(frase)) > 300 {
		return Sugerencia{}, ErrFraseInvalida
	}
	if s.modelo == nil {
		return Sugerencia{}, ErrNoDisponible
	}
	profesionales, err := s.catalogo.Profesionales(ctx)
	if err != nil {
		return Sugerencia{}, fmt.Errorf("%w: catálogo de profesionales", ErrNoDisponible)
	}
	servicios, err := s.catalogo.Servicios(ctx)
	if err != nil {
		return Sugerencia{}, fmt.Errorf("%w: catálogo de servicios", ErrNoDisponible)
	}

	ctx, cancelar := context.WithTimeout(ctx, s.espera)
	defer cancelar()

	ecuador := time.FixedZone("Ecuador", -5*60*60)
	inst, err := instrucciones(profesionales, servicios, s.reloj().In(ecuador))
	if err != nil {
		return Sugerencia{}, fmt.Errorf("%w: catálogo inválido", ErrNoDisponible)
	}
	texto, err := s.modelo.Completar(ctx, inst, frase)
	if err != nil {
		return Sugerencia{}, fmt.Errorf("%w: %w", ErrNoDisponible, err)
	}
	var r Sugerencia
	dec := json.NewDecoder(strings.NewReader(texto))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return Sugerencia{}, ErrNoEntendio
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return Sugerencia{}, ErrNoEntendio
	}
	if r.ProfesionalID == nil && r.ServicioCodigo == nil {
		return r, nil
	}
	if r.ProfesionalID != nil {
		valido := false
		for _, p := range profesionales {
			if p.ID == *r.ProfesionalID && p.ID > 0 {
				valido = true
				break
			}
		}
		if !valido {
			return Sugerencia{}, ErrNoEntendio
		}
	}
	if r.ServicioCodigo != nil {
		valido := false
		for _, c := range servicios {
			if c.Codigo == *r.ServicioCodigo && c.Codigo != "" {
				valido = true
				break
			}
		}
		if !valido {
			return Sugerencia{}, ErrNoEntendio
		}
	}
	return r, nil
}

func instrucciones(profesionales []Profesional, servicios []ServicioCatalogo, ahora time.Time) (string, error) {
	p, err := json.Marshal(profesionales)
	if err != nil {
		return "", err
	}
	c, err := json.Marshal(servicios)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`Devuelve exclusivamente un objeto JSON con este formato: {"profesional_id": numero_o_null, "servicio_codigo": texto_o_null}.
Ayuda a elegir un profesional y un servicio para una barbería. No propongas citas, fechas, horas, precios, estados ni turnos. Si la frase no permite determinar una elección, devuelve null para ese campo. Elige únicamente elementos de estos catálogos.
Fecha actual en Ecuador: %s.
Profesionales: %s
Servicios: %s`, ahora.Format("2006-01-02"), p, c), nil
}
