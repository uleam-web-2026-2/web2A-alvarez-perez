# Peticiones — Semana 12

Evidencias ejecutadas el 19 de noviembre de 2026 en el equipo de Erick, con ayuda de Codex, sobre datos ficticios y una base aislada. La colección original de `docs/hito2_bruno` se ejecutó con `baseUrl=http://127.0.0.1:18083` sin modificarla. Incluye una preparación adicional (201) y las seis peticiones evaluadas.

| Petición | Antes (taller 11) | Con las defensas | Con el usuario de la API (reto) |
|---|---:|---:|---:|
| 1. Sin token | 401 | Pendiente | Pendiente |
| 2. Login Ana | 200 | Pendiente | Pendiente |
| 3. Con token | 200 | Pendiente | Pendiente |
| 4. Rol cliente | 403 | Pendiente | Pendiente |
| 5. Rol profesional | 200 | Pendiente | Pendiente |
| 6. Transición prohibida | 422 | Pendiente | Pendiente |

Línea de base: `go run .`, usuario migrador en PostgreSQL, antes de modificar el router o separar las migraciones. Salidas auténticas: `bruno_antes.txt`, `bruno_antes.json`, `logs_antes.txt`, `go_test_antes.txt` y `go_build_antes.txt` (vacío porque build fue correcto y silencioso). Los reportes de Bruno omiten cuerpos y cabeceras para no guardar tokens. Los datos y claves de demostración de la colección son ficticios.
