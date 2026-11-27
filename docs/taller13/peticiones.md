# Semana 13 · Peticiones

Línea de base: ejecución de Bruno sobre la imagen del taller 12, con PostgreSQL
aislado en esta máquina y puerto 18085. La colección incluye la preparación 0.
La salida real se guarda en `bruno_antes.txt`.

| Petición | Antes (taller 12) | Con el WebSocket | Con el reto |
| --- | --- | --- | --- |
| 1 sin token | 401 | 401 | Pendiente |
| 2 login | 200 | 200 | Pendiente |
| 3 con token | 200 | 200 | Pendiente |
| 4 rol sin permiso | 403 | 403 | Pendiente |
| 5 cambio permitido | 200 | 200 | Pendiente |
| 6 transición prohibida | 422 | 422 | Pendiente |

Con WebSocket se repitió Bruno sobre la API en Compose; la salida está en
`bruno_websocket.txt`. `prueba_integracion_ws.txt` muestra la entrega al dueño
y la ausencia de mensajes para la otra clienta conectada.
