// Package herramientas adapta MCP al servicio de turnos, sin acceso al almacén.
package herramientas

import (
	"context"
	"errors"
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"log/slog"
	"os"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

type FiltroTurnos struct {
	Estado string `json:"estado,omitempty" jsonschema:"Filtro opcional: solicitado, en_cola, avisado, en_atencion, finalizado, pagado o cancelado"`
}
type ConID struct {
	ID uint `json:"id" jsonschema:"Identificador del turno"`
}
type NuevoTurno struct {
	ProfesionalID uint   `json:"profesional_id" jsonschema:"Identificador de un profesional existente del catálogo de la API"`
	Cliente       string `json:"cliente" jsonschema:"Nombre de la persona que recibirá la atención; no determina la propiedad del turno"`
	Servicio      string `json:"servicio" jsonschema:"Descripción del servicio solicitado, por ejemplo corte de cabello"`
}
type CambioEstado struct {
	ID     uint   `json:"id" jsonschema:"Identificador del turno"`
	Estado string `json:"estado" jsonschema:"Estado destino: en_cola, avisado, en_atencion, finalizado o cancelado; debe respetar la transición actual"`
}
type ListaTurnos struct {
	Turnos []turnos.TurnoRespuesta `json:"turnos"`
}

func respuesta(t turnos.Turno) turnos.TurnoRespuesta {
	return turnos.TurnoRespuesta{ID: t.ID, ProfesionalID: t.ProfesionalID, ClienteID: t.ClienteID, Cliente: t.Cliente, Servicio: t.Servicio, Estado: t.Estado, Canal: t.Canal, HoraSolicitud: t.HoraSolicitud, AvisadoEn: t.AvisadoEn}
}

func Nuevo(s *turnos.Servicio) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "barbershift", Version: "1.0.0"}, nil)
	mcp.AddTool(srv, &mcp.Tool{Name: "mis_turnos", Description: "Lista los turnos propios del cliente, o todos si es profesional. Permite filtrar por estado.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, req *mcp.CallToolRequest, in FiltroTurnos) (*mcp.CallToolResult, ListaTurnos, error) {
		q := quien(req)
		ts, err := s.ListarPara(ctx, q, turnos.Filtro{Estado: in.Estado})
		out := ListaTurnos{Turnos: []turnos.TurnoRespuesta{}}
		for _, t := range ts {
			out.Turnos = append(out.Turnos, respuesta(t))
		}
		return nil, out, registrar("mis_turnos", q, err)
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "ver_turno", Description: "Consulta un turno por ID, sujeto a los permisos de la persona autenticada.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, req *mcp.CallToolRequest, in ConID) (*mcp.CallToolResult, turnos.TurnoRespuesta, error) {
		q := quien(req)
		t, err := s.VerPara(ctx, q, in.ID)
		return nil, respuesta(t), registrar("ver_turno", q, err)
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "crear_turno", Description: "Crea un turno solicitado por la persona autenticada, canal app. Pide confirmación antes de crear; no cobra ni procesa pagos."}, func(ctx context.Context, req *mcp.CallToolRequest, in NuevoTurno) (*mcp.CallToolResult, turnos.TurnoRespuesta, error) {
		q := quien(req)
		t, err := s.CrearPor(ctx, q, turnos.Turno{ProfesionalID: in.ProfesionalID, Cliente: in.Cliente, Servicio: in.Servicio, Canal: "app"})
		return nil, respuesta(t), registrar("crear_turno", q, err)
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "cambiar_estado", Description: "Solo profesionales: cambia el estado respetando la máquina de estados del turno y avisa al propietario por WebSocket. Pide confirmación antes de modificar."}, func(ctx context.Context, req *mcp.CallToolRequest, in CambioEstado) (*mcp.CallToolResult, turnos.TurnoRespuesta, error) {
		q := quien(req)
		t, err := s.CambiarEstadoPor(ctx, q, in.ID, in.Estado)
		return nil, respuesta(t), registrar("cambiar_estado", q, err)
	})
	return srv
}

func quien(req *mcp.CallToolRequest) turnos.Quien {
	if req == nil || req.Extra == nil || req.Extra.TokenInfo == nil {
		return turnos.Quien{}
	}
	s, _ := req.Extra.TokenInfo.Extra["sesion"].(sesion.Sesion)
	return turnos.Quien{UsuarioID: s.UsuarioID, Administra: s.Rol == sesion.RolProfesional}
}

var auditoria = slog.New(slog.NewJSONHandler(os.Stderr, nil))

// No registra argumentos, JWT, nombres de clientes ni errores internos del almacén.
func registrar(nombre string, q turnos.Quien, err error) error {
	codigo := 200
	mensaje := "ok"
	var regla *turnos.ErrorRegla
	switch {
	case err == nil:
	case errors.Is(err, turnos.ErrSinPermiso):
		codigo = 403
		mensaje = "sin_permiso"
	case errors.Is(err, turnos.ErrNoEncontrado):
		codigo = 404
		mensaje = "no_encontrado"
	case errors.As(err, &regla):
		codigo = 422
		mensaje = regla.Codigo
	default:
		codigo = 500
		mensaje = "error_interno"
	}
	auditoria.Info("mcp", "herramienta", nombre, "usuario_id", q.UsuarioID, "codigo", codigo, "resultado", mensaje)
	if err == nil {
		return nil
	}
	return fmt.Errorf("%d: %s", codigo, mensaje)
}
