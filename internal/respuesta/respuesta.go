// Paquete respuesta: la envoltura de respuestas del curso.
//
//	Éxito: {"ok": true,  "datos": ...}
//	Error: {"ok": false, "error": {"codigo": "...", "mensaje": "..."}}
//
// Todas las rutas del curso responden con una de estas dos formas.
package respuesta

import (
	"encoding/json"
	"net/http"
)

// Exito responde con un código 2xx y los datos dentro de la envoltura.
func Exito(w http.ResponseWriter, codigo int, datos any) {
	escribir(w, codigo, map[string]any{"ok": true, "datos": datos})
}

// Error responde con un código de error, una clave estable y un mensaje
// para la persona. La clave no cambia aunque se reescriba el mensaje.
func Error(w http.ResponseWriter, codigo int, clave, mensaje string) {
	escribir(w, codigo, map[string]any{
		"ok": false,
		"error": map[string]string{
			"codigo":  clave,
			"mensaje": mensaje,
		},
	})
}

func escribir(w http.ResponseWriter, codigo int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(cuerpo)
}
