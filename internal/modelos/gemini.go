// Package modelos contiene adaptadores HTTP para los proveedores de texto.
package modelos

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const geminiURL = "https://generativelanguage.googleapis.com/v1beta/models/"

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
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+modelo+":generateContent", bytes.NewReader(cuerpo))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.Clave)
	cliente := g.HTTP
	if cliente == nil {
		cliente = http.DefaultClient
	}
	resp, err := cliente.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	contenido, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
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
		return "", fmt.Errorf("respuesta Gemini inválida")
	}
	return salida.Candidates[0].Content.Parts[0].Text, nil
}
