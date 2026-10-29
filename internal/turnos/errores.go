package turnos

import "errors"

var ErrNoEncontrado = errors.New("registro no encontrado")

// ErrorRegla describe un rechazo del negocio sin elegir un código HTTP.
type ErrorRegla struct{ Codigo, Mensaje string }

func (e *ErrorRegla) Error() string { return e.Mensaje }

func regla(codigo, mensaje string) error { return &ErrorRegla{Codigo: codigo, Mensaje: mensaje} }
