package modelos

import "testing"

func TestErrorHTTPGeminiSoloExponeCategoriasConocidas(t *testing.T) {
	estado, motivo := errorHTTPGemini([]byte(`{"error":{"status":"PERMISSION_DENIED","message":"dato privado","details":[{"reason":"API_KEY_SERVICE_BLOCKED"}]}}`))
	if estado != "PERMISSION_DENIED" || motivo != "API_KEY_SERVICE_BLOCKED" {
		t.Fatalf("categorías: %s %s", estado, motivo)
	}
	estado, motivo = errorHTTPGemini([]byte(`{"error":{"status":"secreto","message":"clave","details":[{"reason":"frase privada"}]}}`))
	if estado != "desconocido" || motivo != "sin_detalle_conocido" {
		t.Fatal("salió una categoría no permitida")
	}
}
