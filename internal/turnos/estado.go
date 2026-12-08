package turnos

// Una sola tabla gobierna la API y las pruebas. No depende de HTTP ni de GORM.
var siguientes = map[string][]string{
	"solicitado":  {"en_cola", "cancelado"},
	"en_cola":     {"avisado", "cancelado"},
	"avisado":     {"en_atencion", "cancelado"},
	"en_atencion": {"finalizado"},
	"finalizado":  {}, "cancelado": {}, "pagado": {},
}

func estadoValido(estado string) bool { _, existe := siguientes[estado]; return existe }

func transicionPermitida(de, a string) bool {
	for _, destino := range siguientes[de] {
		if destino == a {
			return true
		}
	}
	return false
}

func cancelacionTrasAtencion(de, a string) bool { return de == "finalizado" && a == "cancelado" }
