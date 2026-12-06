package turnos

import (
	"context"
	"errors"
	"testing"
)

type repoNuevo struct {
	Repositorio
	falla bool
}

func (r *repoNuevo) Profesional(context.Context, uint) (Profesional, error) {
	return Profesional{ID: 1}, nil
}
func (r *repoNuevo) Crear(_ context.Context, turno *Turno) error {
	if r.falla {
		return errors.New("fallo al guardar")
	}
	turno.ID = 42
	return nil
}

type avisosNuevos struct {
	avisoFalso
	nuevos []Aviso
}

func (a *avisosNuevos) AvisarNuevo(_ uint, v Aviso) { a.nuevos = append(a.nuevos, v) }

func TestRetoAvisaSoloDespuesDeCrear(t *testing.T) {
	for _, falla := range []bool{false, true} {
		r := &repoNuevo{falla: falla}
		a := &avisosNuevos{}
		s := NuevoServicio(r)
		s.AvisarCon(a)
		_, err := s.Crear(context.Background(), Turno{ProfesionalID: 1, Cliente: "Ana", Servicio: "Corte"})
		if falla {
			if err == nil || len(a.nuevos) != 0 {
				t.Fatalf("fallo debe impedir aviso: %v %+v", err, a.nuevos)
			}
		} else if err != nil || len(a.nuevos) != 1 || a.nuevos[0].ID != 42 || a.nuevos[0].Tipo != "turno_nuevo" {
			t.Fatalf("aviso no coincide: %v %+v", err, a.nuevos)
		}
	}
}
