// Package reportes expone consultas de solo lectura del servicio de turnos.
package reportes

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/graph-gophers/graphql-go"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

//go:embed esquema.graphql
var esquema string

const (
	profundidadMaxima  = 6
	longitudMaxima     = 4096
	operacionesMaximas = 8
)

type claveConsulta struct{}
type consulta struct {
	quien       turnos.Quien
	operaciones atomic.Int32
}

func Nuevo(servicio *turnos.Servicio) http.Handler {
	schema := graphql.MustParseSchema(esquema, &resolutor{servicio},
		graphql.UseStringDescriptions(), graphql.UseFieldResolvers(),
		graphql.MaxDepth(profundidadMaxima), graphql.MaxQueryLength(longitudMaxima), graphql.MaxParallelism(2),
	)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		usuario, ok := sesion.De(r)
		if !ok || usuario.UsuarioID == 0 {
			responder(w, http.StatusUnauthorized, "Inicia sesión para consultar reportes")
			return
		}
		if usuario.Rol != sesion.RolProfesional {
			responder(w, http.StatusForbidden, "Tu cuenta no tiene permiso para consultar reportes")
			return
		}
		var entrada struct {
			Query         string         `json:"query"`
			OperationName string         `json:"operationName"`
			Variables     map[string]any `json:"variables"`
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
		if err := d.Decode(&entrada); err != nil {
			responderEntrada(w, err)
			return
		}
		if err := d.Decode(new(any)); err != io.EOF {
			responderEntrada(w, err)
			return
		}
		if strings.TrimSpace(entrada.Query) == "" {
			responder(w, http.StatusBadRequest, "Envía una consulta GraphQL")
			return
		}
		ctx, cancelar := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancelar()
		datos := &consulta{quien: turnos.Quien{UsuarioID: usuario.UsuarioID, Administra: true}}
		ctx = context.WithValue(ctx, claveConsulta{}, datos)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(schema.Exec(ctx, entrada.Query, entrada.OperationName, entrada.Variables))
	})
}

func responderEntrada(w http.ResponseWriter, err error) {
	var maximo *http.MaxBytesError
	if errors.As(err, &maximo) {
		responder(w, http.StatusRequestEntityTooLarge, "La solicitud excede el tamaño permitido")
		return
	}
	responder(w, http.StatusBadRequest, "Envía un solo objeto JSON de consulta")
}

func responder(w http.ResponseWriter, codigo int, mensaje string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]string{{"message": mensaje}}})
}

type resolutor struct{ servicio *turnos.Servicio }
type periodo struct{ Desde, Hasta string }

func quienConsulta(ctx context.Context) (turnos.Quien, error) {
	datos, ok := ctx.Value(claveConsulta{}).(*consulta)
	if !ok {
		return turnos.Quien{}, turnos.ErrSinPermiso
	}
	// Acota el acceso a PostgreSQL incluso con alias de la misma consulta.
	if datos.operaciones.Add(1) > operacionesMaximas {
		return turnos.Quien{}, errors.New("La consulta contiene demasiados reportes")
	}
	return datos.quien, nil
}

func (r *resolutor) TurnosPorEstado(ctx context.Context, p periodo) ([]turnos.TotalPorEstado, error) {
	q, err := quienConsulta(ctx)
	if err != nil {
		return nil, err
	}
	filas, err := r.servicio.TurnosPorEstado(ctx, q, p.Desde, p.Hasta)
	return filas, errorReporte(err)
}

func (r *resolutor) TurnosPorFecha(ctx context.Context, p periodo) ([]turnos.TotalPorFecha, error) {
	q, err := quienConsulta(ctx)
	if err != nil {
		return nil, err
	}
	filas, err := r.servicio.TurnosPorFecha(ctx, q, p.Desde, p.Hasta)
	return filas, errorReporte(err)
}

func (r *resolutor) TurnosPorMedioPago(ctx context.Context, p periodo) ([]turnos.TotalPorMedioPago, error) {
	q, err := quienConsulta(ctx)
	if err != nil {
		return nil, err
	}
	filas, err := r.servicio.TurnosPorMedioPago(ctx, q, p.Desde, p.Hasta)
	return filas, errorReporte(err)
}

func errorReporte(err error) error {
	if err == nil {
		return nil
	}
	var regla *turnos.ErrorRegla
	if errors.As(err, &regla) {
		return regla
	}
	return errors.New("No pudimos cargar el reporte para este periodo")
}
