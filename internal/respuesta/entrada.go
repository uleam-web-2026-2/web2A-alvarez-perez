package respuesta

import (
	"encoding/json"
	"io"
	"net/http"
)

// LeerJSON rechaza campos desconocidos y cuerpos con más de un valor JSON.
func LeerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	return leerJSON(w, r, destino, true)
}

// LeerJSONPermisivo ignora propiedades ajenas al DTO, sin aceptar varios valores.
func LeerJSONPermisivo(w http.ResponseWriter, r *http.Request, destino any) bool {
	return leerJSON(w, r, destino, false)
}

func leerJSON(w http.ResponseWriter, r *http.Request, destino any, estricto bool) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if estricto {
		d.DisallowUnknownFields()
	}
	if err := d.Decode(destino); err != nil {
		Error(w, http.StatusBadRequest, "json_invalido", "El cuerpo debe ser un JSON válido con los campos de esta operación")
		return false
	}
	if err := d.Decode(new(any)); err != io.EOF {
		Error(w, http.StatusBadRequest, "json_invalido", "El cuerpo debe contener un solo objeto JSON")
		return false
	}
	return true
}
