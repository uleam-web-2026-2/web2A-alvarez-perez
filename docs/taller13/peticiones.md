# Semana 13 · Peticiones

Línea de base: ejecución de Bruno sobre la imagen del taller 12, con PostgreSQL
aislado en esta máquina y puerto 18085. La colección incluye la preparación 0.
La salida real se guarda en `bruno_antes.txt`.

| Petición | Antes (taller 12) | Con el WebSocket | Con el reto |
| --- | --- | --- | --- |
| 1 sin token | 401 | 401 | 401 |
| 2 login | 200 | 200 | 200 |
| 3 con token | 200 | 200 | 200 |
| 4 rol sin permiso | 403 | 403 | 403 |
| 5 cambio permitido | 200 | 200 | 200 |
| 6 transición prohibida | 422 | 422 | 422 |

Con WebSocket se repitió Bruno sobre la API en Compose; la salida está en
`bruno_websocket.txt`. `prueba_integracion_ws.txt` muestra la entrega al dueño
y la ausencia de mensajes para la otra clienta conectada.

Con el reto se repitió la colección en la máquina de Ángel con Codex sobre una
base de demostración aislada (`bruno_reto.txt`). `prueba_reto.txt` contiene las
pruebas Go; `prueba_reto_integracion.txt` muestra dos profesionales conectados
recibiendo el aviso y una clienta sin recibirlo. Para esta última prueba se creó
en la base temporal un segundo profesional ficticio, Mario.

Verificación adicional en el equipo de Erick, 26 de noviembre de 2026:
`bruno_navegador_erick.txt` y `bruno_reto_erick.txt` contienen la repetición
local de las siete peticiones (preparación 201 y 401/200/200/403/200/422).
Se utilizó Compose `barbershift-s13-erick`, PostgreSQL aislado y puerto 18086.
`pruebas_reto_erick.txt` contiene `go test -race -v ./... -count=1`, incluyendo
los tres TestReto: dos profesionales reciben el evento, el cliente y el
creador profesional quedan excluidos, y un error al guardar no genera aviso.
Los casos WebSocket se ejecutan contra un servidor HTTP de prueba real;
la salida de integración de Ángel se conserva con su procedencia original.
Compilación y validación OpenAPI correctas (`build_reto_erick.txt`,
`build_pruebas_reto_erick.txt`, `compose_reto_erick.txt`, `api_lint_erick.txt`).

Asistencia de IA: Ángel preparó el paquete con Codex; Erick lo integró con
Codex, que revisó el código, ejecutó las comprobaciones descritas y registró
sus salidas. La captura manual de Erick corresponde al punto 3.
