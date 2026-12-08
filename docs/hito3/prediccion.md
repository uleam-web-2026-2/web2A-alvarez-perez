# Predicción del cambio del cliente

Alcance de esta predicción: criterios 8 y 9. La base de trabajo es el commit `02ec95c`. La referencia de la rúbrica para las 08:00 del domingo es `3e2f658`.

| Archivo previsto | Por qué se tocaría |
| --- | --- |
| `internal/servidor/pago_presencial.go` | Agregar a la API principal las operaciones de inicio y confirmación de efectivo. Validar que solo el profesional confirme, sin comprobante, y que un intento vencido o anulado no pueda confirmarse. |
| `internal/servidor/servidor.go` | Registrar las rutas de efectivo con la autenticación de la API y reutilizar los avisos del servidor al confirmar. |
| `internal/migracion/pagos_presenciales.sql` | Persistir vencimientos de dos horas y coordinar, dentro de la transacción del turno, la exclusión entre medios y la anulación de intentos pendientes al cancelar. |
| `internal/migracion/migracion.go` | Incluir la migración del pago presencial en la inicialización de la API. |
| `internal/turnos/estado.go` | Permitir el paso pertinente de finalizado a cancelado bajo la regla de pago pendiente. |
| `internal/turnos/servicio.go` | Aplicar la regla de cancelación sin permitir la transición para un turno ya pagado y reutilizar el flujo de avisos. |
| `internal/servidor/criterios_8_9_test.go` | Agregar pruebas nuevas del rol profesional, vencimiento sin espera, reintento, cobro único y cancelación con respuesta 409 al confirmar después. |
| `docs/openapi.yaml` | Documentar las operaciones de efectivo, el vencimiento, los permisos y los conflictos de estado. |

Espero reutilizar el turno y la cola actual. La cancelación y la confirmación deben coordinarse sobre el mismo turno para que un resultado tardío no revierta una cancelación. El procesador separado y las pruebas existentes se mantienen.
