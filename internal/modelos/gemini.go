// Package modelos contiene adaptadores HTTP para los proveedores de texto.
package modelos

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const geminiURL = "https://generativelanguage.googleapis.com/v1beta/models/"

// Usa un transporte propio para que la configuración de Gemini no afecte otras rutas.
var clienteGemini = nuevoClienteGemini()

func nuevoClienteGemini() *http.Client {
	transporte := http.DefaultTransport.(*http.Transport).Clone()
	// Render agotaba el tiempo después de enviar la solicitud. Conserva TLS
	// y fuerza HTTP/1.1 solo en el tráfico saliente hacia Gemini.
	transporte.Protocols = new(http.Protocols)
	transporte.Protocols.SetHTTP1(true)
	transporte.ForceAttemptHTTP2 = false
	transporte.TLSClientConfig = &tls.Config{NextProtos: []string{"http/1.1"}}
	return &http.Client{Transport: transporte, CheckRedirect: func(*http.Request, []*http.Request) error {
		// Una redirección no debe reenviar x-goog-api-key a otro destino.
		return http.ErrUseLastResponse
	}}
}

type Gemini struct {
	Clave  string
	Modelo string
	URL    string
	HTTP   *http.Client
}

func (g Gemini) Completar(ctx context.Context, instrucciones, texto string) (string, error) {
	base := g.URL
	if base == "" {
		base = geminiURL
	}
	modelo := strings.TrimSpace(g.Modelo)
	if modelo == "" || strings.TrimSpace(g.Clave) == "" {
		return "", fmt.Errorf("proveedor Gemini sin configurar")
	}
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	pedido := struct {
		SystemInstruction struct {
			Parts []map[string]string `json:"parts"`
		} `json:"systemInstruction"`
		Contents []struct {
			Role  string              `json:"role"`
			Parts []map[string]string `json:"parts"`
		} `json:"contents"`
		GenerationConfig map[string]string `json:"generationConfig"`
	}{}
	pedido.SystemInstruction.Parts = []map[string]string{{"text": instrucciones}}
	pedido.Contents = []struct {
		Role  string              `json:"role"`
		Parts []map[string]string `json:"parts"`
	}{{Role: "user", Parts: []map[string]string{{"text": texto}}}}
	pedido.GenerationConfig = map[string]string{"responseMimeType": "application/json"}
	cuerpo, err := json.Marshal(pedido)
	if err != nil {
		return "", err
	}
	inicio := time.Now()
	ctx, fase := trazarGemini(ctx)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+modelo+":generateContent", bytes.NewReader(cuerpo))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.Clave)
	cliente := g.HTTP
	if cliente == nil {
		cliente = clienteGemini
	}
	resp, err := cliente.Do(req)
	if err != nil {
		registrarFalloGemini(inicio, fase, motivoTransporteGemini(err))
		return "", err
	}
	defer resp.Body.Close()
	contenido, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		registrarFalloGemini(inicio, fase, motivoTransporteGemini(err), "http_proveedor", resp.StatusCode)
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		estado, motivo := errorHTTPGemini(contenido)
		registrarFalloGemini(inicio, fase, motivo, "http_proveedor", resp.StatusCode, "estado_google", estado)
		return "", fmt.Errorf("Gemini respondió HTTP %d", resp.StatusCode)
	}
	var salida struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(contenido, &salida); err != nil || len(salida.Candidates) == 0 || len(salida.Candidates[0].Content.Parts) == 0 {
		registrarFalloGemini(inicio, fase, "respuesta_invalida", "http_proveedor", resp.StatusCode)
		return "", fmt.Errorf("respuesta Gemini inválida")
	}
	return salida.Candidates[0].Content.Parts[0].Text, nil
}
