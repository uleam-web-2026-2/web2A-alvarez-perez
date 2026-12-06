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

const groqURL = "https://api.groq.com/openai/v1/chat/completions"

type Groq struct {
	Clave  string
	Modelo string
	URL    string
	HTTP   *http.Client
}

func (g Groq) Completar(ctx context.Context, instrucciones, texto string) (string, error) {
	endpoint := g.URL
	if endpoint == "" {
		endpoint = groqURL
	}
	if strings.TrimSpace(g.Modelo) == "" || strings.TrimSpace(g.Clave) == "" {
		return "", fmt.Errorf("proveedor Groq sin configurar")
	}
	pedido := struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
		ResponseFormat struct {
			Type string `json:"type"`
		} `json:"response_format"`
		Temperature int `json:"temperature"`
	}{Model: g.Modelo, Temperature: 0}
	pedido.Messages = []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}{
		{Role: "system", Content: instrucciones + " Responde JSON."},
		{Role: "user", Content: texto},
	}
	pedido.ResponseFormat.Type = "json_object"
	cuerpo, err := json.Marshal(pedido)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(cuerpo))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+g.Clave)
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
		return "", fmt.Errorf("Groq respondió HTTP %d", resp.StatusCode)
	}
	var salida struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(contenido, &salida); err != nil || len(salida.Choices) == 0 {
		return "", fmt.Errorf("respuesta Groq inválida")
	}
	return salida.Choices[0].Message.Content, nil
}
