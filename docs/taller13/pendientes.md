# Evidencia del navegador completada

El 26 de noviembre de 2026, en el equipo de Erick, se repitió la demostración
con dos ventanas separadas de Google Chrome en http://localhost:5173 y la API
local en el puerto 18086. Ambas sesiones estaban conectadas. Ana recibió los
avisos `estado_cambiado` del turno 3 a `en_cola` (22:13:14) y `avisado`
(22:13:16); Eva no recibió ninguno. Horas de Ecuador (UTC-5).

Erick tomó la captura y la entregó mediante el portapapeles. Codex la guardó
sin editar ni componer su contenido como `aviso_navegador.png`. Sustituye la
captura anterior de paneles iframe. `logs_avisos.txt` es el registro real del
contenedor de esta ejecución, incluidos los dos PATCH del turno 3; Docker
usa UTC, por lo que esos cambios figuran el 27 de noviembre a las 03:13.
Las peticiones WebSocket de larga duración se registran al cerrar la conexión.
No se guardan tokens JWT en la captura ni en el registro.

La compilación y `go test -race ./... -count=1` con PostgreSQL terminaron
correctamente. Salidas de esta ejecución: `build_erick.txt`,
`build_pruebas_erick.txt`, `compose_erick.txt` y `pruebas_erick.txt`.
La regresión HTTP se registra en `bruno_navegador_erick.txt`.

Asistencia de IA: el paquete inicial fue preparado por Ángel con Codex.
En el equipo de Erick, Codex revisó e integró el paquete, ejecutó las pruebas
y documentó los resultados. La captura fue tomada manualmente por Erick.
