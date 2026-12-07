package modelos

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http/httptrace"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

type faseGemini uint32

const (
	faseInicio faseGemini = iota
	faseDNS
	faseConexion
	faseTLS
	faseEnvio
	faseEsperaRespuesta
	faseLectura
)

var nombresFase = [...]string{"inicio", "dns", "conexion", "tls", "envio", "espera_respuesta", "lectura"}

func trazarGemini(ctx context.Context) (context.Context, *atomic.Uint32) {
	fase := new(atomic.Uint32)
	marcar := func(f faseGemini) { fase.Store(uint32(f)) }
	return httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		DNSStart:          func(httptrace.DNSStartInfo) { marcar(faseDNS) },
		ConnectStart:      func(string, string) { marcar(faseConexion) },
		TLSHandshakeStart: func() { marcar(faseTLS) },
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			if err == nil {
				marcar(faseEnvio)
			}
		},
		GotConn: func(httptrace.GotConnInfo) { marcar(faseEnvio) },
		WroteRequest: func(i httptrace.WroteRequestInfo) {
			if i.Err == nil {
				marcar(faseEsperaRespuesta)
			}
		},
		GotFirstResponseByte: func() { marcar(faseLectura) },
	}), fase
}

func motivoTransporteGemini(err error) string {
	var dns *net.DNSError
	switch {
	case errors.As(err, &dns):
		return "dns"
	case errors.Is(err, context.DeadlineExceeded):
		return "tiempo_agotado"
	case errors.Is(err, context.Canceled):
		return "cancelado"
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return "tiempo_agotado"
	}
	detalle := strings.ToLower(err.Error())
	switch {
	case strings.Contains(detalle, "malformed http response") || strings.Contains(detalle, "malformed http status"):
		return "respuesta_http_malformada"
	case strings.Contains(detalle, "malformed http version"):
		return "version_http_malformada"
	case strings.Contains(detalle, "server gave http response to https client"):
		return "respuesta_sin_tls"
	case strings.Contains(detalle, "malformed mime header") || strings.Contains(detalle, "invalid header"):
		return "encabezado_http_invalido"
	case errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF):
		return "respuesta_interrumpida"
	case errors.Is(err, syscall.ECONNRESET):
		return "conexion_reiniciada"
	case strings.Contains(detalle, "http2"):
		return "protocolo_http2"
	}
	return "transporte"
}

// Solo se extraen categorías conocidas. Nunca se registra el mensaje libre de Google.
func errorHTTPGemini(cuerpo []byte) (estado, motivo string) {
	var respuesta struct {
		Error struct {
			Status  string `json:"status"`
			Message string `json:"message"`
			Details []struct {
				Reason string `json:"reason"`
			} `json:"details"`
		} `json:"error"`
	}
	if json.Unmarshal(cuerpo, &respuesta) != nil {
		return "desconocido", "respuesta_no_json"
	}
	switch respuesta.Error.Status {
	case "INVALID_ARGUMENT", "FAILED_PRECONDITION", "PERMISSION_DENIED", "UNAUTHENTICATED", "NOT_FOUND", "RESOURCE_EXHAUSTED", "UNAVAILABLE", "INTERNAL", "DEADLINE_EXCEEDED":
		estado = respuesta.Error.Status
	default:
		estado = "desconocido"
	}
	for _, d := range respuesta.Error.Details {
		switch d.Reason {
		case "API_KEY_INVALID", "API_KEY_SERVICE_BLOCKED", "API_KEY_IP_ADDRESS_BLOCKED", "API_KEY_HTTP_REFERRER_BLOCKED", "SERVICE_DISABLED", "RATE_LIMIT_EXCEEDED", "BILLING_DISABLED", "CONSUMER_SUSPENDED", "LOCATION_NOT_SUPPORTED":
			return estado, d.Reason
		}
	}
	if strings.Contains(strings.ToLower(respuesta.Error.Message), "user location is not supported") {
		return estado, "LOCATION_NOT_SUPPORTED"
	}
	return estado, "sin_detalle_conocido"
}

func registrarFalloGemini(inicio time.Time, fase *atomic.Uint32, motivo string, campos ...any) {
	base := []any{"fase", nombresFase[fase.Load()], "motivo", motivo, "duracion_ms", time.Since(inicio).Milliseconds()}
	slog.Warn("llamada Gemini falló", append(base, campos...)...)
}
