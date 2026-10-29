# Barbershift · Hito 2 · Web II A

Álvarez Montero Ángel Ronny · Cevallos Pérez Erick Josue · API: `http://localhost:8083`

## 1 · Usuarios de ejemplo

| Usuario | Rol | Contraseña de ejemplo |
|---|---|---|
| ana | cliente | ana-2026 |
| luis | profesional | luis-2026 |

## 2 · Las seis peticiones

| # | Petición | Con qué credencial | Debe responder |
|---|---|---|---|
| 1 | `GET /turnos` | Ninguna | 401 |
| 2 | `POST /login` con Ana | Ninguna | 200 y `token` |
| 3 | `GET /turnos` | Token de Ana | 200 |
| 4 | `PATCH /turnos/{{turnoId}}` → `en_cola` | Ana, cliente | 403 |
| 5 | Misma petición que 4 | Luis, profesional | 200 |
| 6 | `PATCH /turnos/{{idProhibido}}` → `en_cola`, estando `finalizado` | Luis, profesional | 422 |

**Antes del turno:** ejecutar 0 en Bruno (entorno Local). Renueva el token de Luis, prepara/reutiliza el registro finalizado y crea una solicitud nueva. Guarda los IDs y tokens en memoria; 4 y 5 comparten `turnoId`. La petición 2 renueva a Ana en vivo. No se editan archivos durante la exposición.

## 3 · Matriz ruta × rol

| Ruta implementada | Sin sesión | Cliente | Profesional |
|---|---|---|---|
| `POST /login` | Sí | Sí | Sí |
| `GET /profesionales` | Sí | Sí | Sí |
| `GET /turnos` | No (401) | Sí | Sí |
| `POST /turnos` | No (401) | Sí | Sí |
| `GET /turnos/{id}` | No (401) | Sí | Sí |
| `PUT /turnos/{id}` | No (401) | Sí | Sí |
| `PATCH /turnos/{id}` | No (401) | No (403) | Sí |
| `DELETE /turnos/{id}` | No (401) | Sí | Sí |

PUT solo corrige antes de atender; DELETE solo solicitado/cancelado. Son permisos por rol, sin propiedad individual. Login devuelve `{token}` y sus guardias `{error: texto}`; negocio usa `{ok, datos/error}`. Rutas «(plan)» no implementadas.

## 4 · Recuadro de cumplimiento

☑ Structs y tablas de las entidades · ☑ Contrato sin errores ni avisos · ☑ Colección 0–6 en orden · ☑ Respuestas coinciden con la hoja · ☑ `go test ./...` en verde, con integración PostgreSQL · ☑ Capas y «Semana 8 · estructura» documentadas · ☑ Capturas de respaldo verificadas.

Validación técnica: 28-10-2026. Antes de entregar: ambos revisan y ensayan; realizan sus commits con declaración de IA y el push al repositorio de la organización antes del 29-10, 23:59. Demostración: 30-10, 09:00. No se da por realizado el ensayo ni el push.
