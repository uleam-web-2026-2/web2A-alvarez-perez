package modelos

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGeminiAdaptador(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models/modelo:generateContent" {
			t.Errorf("ruta inesperada: %s", r.URL.Path)
		}
		if r.Header.Get("x-goog-api-key") != "clave-falsa" {
			t.Error("falta la clave de prueba")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["systemInstruction"] == nil || body["contents"] == nil {
			t.Errorf("cuerpo inesperado: %#v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"{\"profesional_id\":null,\"servicio_codigo\":\"corte\"}"}]}}]}`))
	}))
	defer servidor.Close()
	m := Gemini{Clave: "clave-falsa", Modelo: "modelo", URL: servidor.URL + "/models", HTTP: servidor.Client()}
	got, err := m.Completar(context.Background(), "instrucciones", "corte")
	if err != nil || !strings.Contains(got, `"servicio_codigo":"corte"`) {
		t.Fatalf("got=%q err=%v", got, err)
	}
}

func TestGroqAdaptador(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("ruta inesperada: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer clave-falsa" {
			t.Error("falta autenticación de prueba")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["response_format"].(map[string]any)["type"] != "json_object" {
			t.Errorf("modo JSON no solicitado: %#v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"profesional_id\":null,\"servicio_codigo\":null}"}}]}`))
	}))
	defer servidor.Close()
	m := Groq{Clave: "clave-falsa", Modelo: "modelo", URL: servidor.URL + "/chat/completions", HTTP: servidor.Client()}
	got, err := m.Completar(context.Background(), "instrucciones", "frase")
	if err != nil || !strings.Contains(got, `"servicio_codigo":null`) {
		t.Fatalf("got=%q err=%v", got, err)
	}
}

func TestProveedoresNoDevuelvenCuerpoDeErrorDelProveedor(t *testing.T) {
	for nombre, crear := range map[string]func(string) func(context.Context, string, string) (string, error){
		"gemini": func(url string) func(context.Context, string, string) (string, error) {
			m := Gemini{Clave: "x", Modelo: "m", URL: url}
			return m.Completar
		},
		"groq": func(url string) func(context.Context, string, string) (string, error) {
			m := Groq{Clave: "x", Modelo: "m", URL: url}
			return m.Completar
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "secreto-interno", http.StatusUnauthorized)
			}))
			defer srv.Close()
			_, err := crear(srv.URL)(context.Background(), "i", "t")
			if err == nil || strings.Contains(err.Error(), "secreto-interno") {
				t.Fatalf("error del proveedor expuesto: %v", err)
			}
		})
	}
}
