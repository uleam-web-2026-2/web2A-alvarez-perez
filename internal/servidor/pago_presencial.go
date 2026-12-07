package servidor

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"sistema-barberia/internal/respuesta"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

type pagoPresencial struct {
	ID         string    `json:"intento_id" gorm:"default:gen_random_uuid();primaryKey"`
	TurnoID    uint      `json:"turno_id"`
	Estado     string    `json:"estado"`
	VenceEn    time.Time `json:"vence_en"`
	Medio      string    `json:"medio"`
	Referencia *string   `json:"referencia,omitempty"`
}

func (pagoPresencial) TableName() string { return "public.pagos_presenciales" }

type pagosPresenciales struct {
	db     *gorm.DB
	avisos turnos.Avisador
}

func (p pagosPresenciales) atender(medio string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { p.gestionar(w, r, medio) }
}

func (p pagosPresenciales) gestionar(w http.ResponseWriter, r *http.Request, medio string) {
	usuario, ok := sesion.De(r)
	intentoID := chi.URLParam(r, "intento")
	confirmar := intentoID != ""
	if !ok || (usuario.Rol != sesion.RolCliente && usuario.Rol != sesion.RolProfesional) ||
		(confirmar && usuario.Rol != sesion.RolProfesional) {
		respuesta.Error(w, 403, "sin_permiso", "Solo el profesional confirma el pago presencial")
		return
	}
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 63)
	if err != nil || id == 0 {
		respuesta.Error(w, 404, "turno_no_encontrado", "El turno no existe")
		return
	}

	horas := 2
	var comprobante *string
	if medio == "deuna" {
		horas = 24
		if confirmar {
			var entrada struct {
				Comprobante string `json:"comprobante"`
			}
			if !respuesta.LeerJSON(w, r, &entrada) {
				return
			}
			valor := strings.TrimSpace(entrada.Comprobante)
			if valor == "" || utf8.RuneCountInString(valor) > 80 {
				respuesta.Error(w, 422, "comprobante_invalido", "Indica un número de comprobante de hasta 80 caracteres")
				return
			}
			comprobante = &valor
		}
	}

	var turno turnos.Turno
	var intento pagoPresencial
	var rechazo int
	err = p.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		e := tx.Table("public.turnos").Clauses(clause.Locking{Strength: "UPDATE"}).First(&turno, id).Error
		if errors.Is(e, gorm.ErrRecordNotFound) {
			rechazo = 404
			return nil
		}
		if e != nil {
			return e
		}
		if usuario.Rol == sesion.RolCliente && (turno.UsuarioID == nil || *turno.UsuarioID != usuario.UsuarioID) {
			rechazo = 403
			return nil
		}
		if e = tx.Exec("UPDATE public.pagos_presenciales SET estado = 'vencido' WHERE turno_id = ? AND estado = 'pendiente' AND vence_en <= clock_timestamp()", id).Error; e != nil {
			return e
		}
		if turno.Estado != "finalizado" {
			rechazo = 409
			return nil
		}
		if confirmar {
			e = tx.Where("turno_id = ? AND id::text = ? AND medio = ?", id, intentoID, medio).Take(&intento).Error
			if errors.Is(e, gorm.ErrRecordNotFound) {
				rechazo = 404
				return nil
			}
			if e != nil {
				return e
			}
			if intento.Estado != "pendiente" {
				rechazo = 409
				return nil
			}
			resultado := tx.Model(&intento).Where("vence_en > clock_timestamp()").Updates(map[string]any{"estado": "aprobado", "comprobante": comprobante})
			if resultado.Error != nil {
				return resultado.Error
			}
			if resultado.RowsAffected == 0 {
				rechazo = 409
				return tx.Model(&intento).Update("estado", "vencido").Error
			}
			intento.Estado = "aprobado"
			return tx.Table("public.turnos").Where("id = ?", id).Update("estado", "pagado").Error
		}
		var activo bool
		e = tx.Raw(`SELECT EXISTS (
			SELECT 1 FROM public.intentos_pago WHERE turno_id = ? AND estado IN ('pendiente', 'aprobado')
			UNION ALL
			SELECT 1 FROM public.pagos_presenciales WHERE turno_id = ? AND estado IN ('pendiente', 'aprobado')
		)`, id, id).Scan(&activo).Error
		if e != nil {
			return e
		}
		if activo {
			rechazo = 409
			return nil
		}
		return tx.Raw(`INSERT INTO public.pagos_presenciales (turno_id, estado, medio, vence_en)
			VALUES (?, 'pendiente', ?, clock_timestamp() + (? * interval '1 hour'))
			RETURNING id, turno_id, estado, medio, referencia, vence_en`, id, medio, horas).Scan(&intento).Error
	})
	switch {
	case err != nil:
		respuesta.Error(w, 500, "pago_presencial_error", "No se pudo procesar el pago presencial")
	case rechazo == 403:
		respuesta.Error(w, 403, "sin_permiso", "El turno pertenece a otro cliente")
	case rechazo == 404:
		respuesta.Error(w, 404, "pago_no_encontrado", "No se encontró el turno o el intento")
	case rechazo == 409:
		respuesta.Error(w, 409, "pago_no_disponible", "El turno o el intento no admite esta operación")
	case confirmar:
		if turno.UsuarioID != nil {
			p.avisos.Enviar(*turno.UsuarioID, turnos.Aviso{Tipo: "pago_actualizado", ID: turno.ID, Estado: intento.Estado, IntentoID: intento.ID})
		}
		respuesta.Exito(w, 200, intento)
	default:
		respuesta.Exito(w, 201, intento)
	}
}

func (p pagosPresenciales) validarTarjeta(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		usuario, ok := sesion.De(r)
		id, idErr := strconv.ParseUint(chi.URLParam(r, "id"), 10, 63)
		if r.Method == http.MethodPost && ok && usuario.Rol == sesion.RolCliente && idErr == nil && id != 0 {
			var conflicto bool
			err := p.db.WithContext(r.Context()).Raw(`SELECT EXISTS (
				SELECT 1 FROM public.turnos t WHERE t.id = ? AND t.usuario_id = ?
					AND (t.estado = 'cancelado' OR EXISTS (
						SELECT 1 FROM public.pagos_presenciales p WHERE p.turno_id = t.id
							AND p.estado = 'pendiente' AND p.vence_en > clock_timestamp()
					))
			)`, id, usuario.UsuarioID).Scan(&conflicto).Error
			if err != nil {
				respuesta.Error(w, 500, "pago_error", "No se pudo comprobar el turno")
				return
			}
			if conflicto {
				respuesta.Error(w, 409, "pago_no_disponible", "El turno ya no admite esta operación")
				return
			}
		}
		siguiente.ServeHTTP(w, r)
	})
}
