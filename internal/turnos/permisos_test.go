package turnos

import (
	"context"
	"errors"
	"testing"
)

type repoPermisos struct {
	*repoAviso
	filtro  Filtro
	borrado bool
}

func (r *repoPermisos) Obtener(context.Context, uint) (Turno, error) { return r.turno, nil }
func (r *repoPermisos) Listar(_ context.Context, f Filtro) ([]Turno, error) {
	r.filtro = f
	return []Turno{}, nil
}
func (r *repoPermisos) Borrar(_ context.Context, _ uint, f func(Turno) error) error {
	if e := f(r.turno); e != nil {
		return e
	}
	r.borrado = true
	return nil
}
func TestPropiedadSeCompruebaDentroDeLaEscritura(t *testing.T) {
	id := uint(1)
	r := &repoPermisos{repoAviso: &repoAviso{turno: Turno{ID: 5, UsuarioID: &id, Estado: "solicitado", Cliente: "Ana", Servicio: "Corte"}}}
	s := NuevoServicio(r)
	ctx := context.Background()
	eva := Quien{UsuarioID: 2}
	if _, e := s.VerPara(ctx, eva, 5); !errors.Is(e, ErrSinPermiso) {
		t.Fatal(e)
	}
	if _, e := s.ActualizarPor(ctx, eva, 5, Correccion{"Eva", "Barba"}); !errors.Is(e, ErrSinPermiso) {
		t.Fatal(e)
	}
	if e := s.BorrarPor(ctx, eva, 5); !errors.Is(e, ErrSinPermiso) {
		t.Fatal(e)
	}
	if r.borrado || r.turno.Cliente != "Ana" {
		t.Fatal("se modificó un turno ajeno")
	}
	if _, e := s.CambiarEstadoPor(ctx, eva, 5, "en_cola"); !errors.Is(e, ErrSinPermiso) {
		t.Fatal(e)
	}
	if _, e := s.ActualizarPor(ctx, Quien{UsuarioID: 1}, 5, Correccion{"Ana", "Barba"}); e != nil {
		t.Fatal(e)
	}
	r.turno.UsuarioID = nil
	if _, e := s.VerPara(ctx, Quien{UsuarioID: 1}, 5); !errors.Is(e, ErrSinPermiso) {
		t.Fatal("histórico sin dueño visible")
	}
	if _, e := s.VerPara(ctx, Quien{UsuarioID: 3, Administra: true}, 5); e != nil {
		t.Fatal(e)
	}
}
func TestListadoFiltraPorIdentidad(t *testing.T) {
	r := &repoPermisos{repoAviso: &repoAviso{}}
	s := NuevoServicio(r)
	_, e := s.ListarPara(context.Background(), Quien{UsuarioID: 8}, Filtro{})
	if e != nil || r.filtro.UsuarioID == nil || *r.filtro.UsuarioID != 8 {
		t.Fatal("falta filtro de propietario", e)
	}
}
