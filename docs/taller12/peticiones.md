# Peticiones — Semana 12

Evidencias ejecutadas el 19 de noviembre de 2026 en el equipo de Erick, con ayuda de Codex, sobre datos ficticios y una base aislada. La colección original de `docs/hito2_bruno` se ejecutó con `baseUrl=http://127.0.0.1:18083` sin modificarla. Incluye una preparación adicional (201) y las seis peticiones evaluadas.

| Petición | Antes (taller 11) | Con las defensas | Con el usuario de la API (reto) |
|---|---:|---:|---:|
| 1. Sin token | 401 | Pendiente | 401 |
| 2. Login Ana | 200 | Pendiente | 200 |
| 3. Con token | 200 | Pendiente | 200 |
| 4. Rol cliente | 403 | Pendiente | 403 |
| 5. Rol profesional | 200 | Pendiente | 200 |
| 6. Transición prohibida | 422 | Pendiente | 422 |

Línea de base: `go run .`, usuario migrador en PostgreSQL, antes de modificar el router o separar las migraciones. Salidas auténticas: `bruno_antes.txt`, `bruno_antes.json`, `logs_antes.txt`, `go_test_antes.txt` y `go_build_antes.txt` (vacío porque build fue correcto y silencioso). Los reportes de Bruno omiten cuerpos y cabeceras para no guardar tokens. Los datos y claves de demostración de la colección son ficticios.

Reto antes de integrar los puntos 2 y 3: `bruno_reto.*` y `logs_reto.txt` registran la misma colección ejecutada contra Compose con barbershift_api. `reto_permisos.txt` confirma rol, propietarios y concesiones; `reto_drop.txt` registra el rechazo del DROP. `reto_crud.json` comprueba además alta, edición y borrado de un turno ficticio. `reto_compose.txt` muestra arranque desde volumen nuevo y reinicio sin pérdida de registros. La columna de defensas se completará con el paquete del compañero, que también verificará el conjunto final.
