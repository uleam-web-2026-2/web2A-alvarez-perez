# Peticiones — Semana 12

Evidencias ejecutadas el 19 de noviembre de 2026 en el equipo de Erick, con ayuda de Codex, sobre datos ficticios y una base aislada. La colección original de `docs/hito2_bruno` se ejecutó con `baseUrl=http://127.0.0.1:18083` sin modificarla. Incluye una preparación adicional (201) y las seis peticiones evaluadas.

| Petición | Antes (taller 11) | Con las defensas | Con el usuario de la API (reto) |
|---|---:|---:|---:|
| 1. Sin token | 401 | 401 | 401 |
| 2. Login Ana | 200 | 200 | 200 |
| 3. Con token | 200 | 200 | 200 |
| 4. Rol cliente | 403 | 403 | 403 |
| 5. Rol profesional | 200 | 200 | 200 |
| 6. Transición prohibida | 422 | 422 | 422 |

Línea de base: `go run .`, usuario migrador en PostgreSQL, antes de modificar el router o separar las migraciones. Salidas auténticas: `bruno_antes.txt`, `bruno_antes.json`, `logs_antes.txt`, `go_test_antes.txt` y `go_build_antes.txt` (vacío porque build fue correcto y silencioso). Los reportes de Bruno omiten cuerpos y cabeceras para no guardar tokens. Los datos y claves de demostración de la colección son ficticios.

Reto antes de integrar los puntos 2 y 3: `bruno_reto.*` y `logs_reto.txt` registran la misma colección ejecutada contra Compose con barbershift_api. `reto_permisos.txt` confirma rol, propietarios y concesiones; `reto_drop.txt` registra el rechazo del DROP. `reto_crud.json` comprueba además alta, edición y borrado de un turno ficticio. `reto_compose.txt` muestra arranque desde volumen nuevo y reinicio sin pérdida de registros. La versión final completa las defensas y repite la colección contra la cuenta restringida, como se detalla a continuación.

Con defensas: `go run .` reiniciado después de la ráfaga, contra la misma base de la línea de base. `bruno_defensas.txt`, `bruno_defensas.json` y `logs_seis.txt` conservan los resultados reales. La ráfaga aislada produjo cinco 401 y dos 429, ambos con Retry-After: 60 (`rafaga.txt`, `logs_rafaga.txt`).

Conjunto final: `compose_desde_cero.txt` registra down -v únicamente sobre el volumen descartable de esta tarea y up -d --build con todos los cambios. `bruno_final.*` y `logs_final.txt` repiten 7/7 con la API conectada como barbershift_api; `reto_final.txt` confirma de nuevo el rechazo del DROP. `cors_compose.txt` confirma CORS en esa imagen. `go_test_race.txt` registra go test -race -v ./... -count=1, incluida PostgreSQL, sin pruebas omitidas. El contrato OpenAPI pasó el lint y se regeneró docs/api.html.

Las fechas HTTP y Docker están en UTC: 20 de noviembre a las 02:xx UTC corresponde al 19 de noviembre a las 21:xx en Ecuador. Todas las pruebas adjuntas se ejecutaron en el equipo de Erick; aún no son verificaciones del compañero. Al terminar se detuvieron los contenedores de esta tarea, conservando la última base de pruebas.
