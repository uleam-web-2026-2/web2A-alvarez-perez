# MCP de Barbershift

El servidor ofrece Streamable HTTP en /mcp y una comprobación HTTP en GET /salud.
MCP comparte el servicio de turnos y las conexiones WebSocket con la API.

1. Inicia la API con su configuración local habitual.
2. Obtén un JWT con POST /login usando una cuenta de prueba.
3. Apunta un cliente MCP compatible con Streamable HTTP a la URL de la API más /mcp.
   Envía Authorization: Bearer con el JWT en cada petición. Para clientes de
   demostración sin cabeceras, se acepta ?token= como alternativa. Usa un token
   temporal y evita compartir o guardar esa URL.
4. Lista las herramientas y prueba con una cuenta cliente y otra profesional.

| Herramienta | Argumentos | Efecto |
| --- | --- | --- |
| mis_turnos | estado opcional | Consulta turnos propios o todos para profesionales. |
| ver_turno | id | Consulta un turno con los permisos de la sesión. |
| crear_turno | profesional_id, cliente, servicio | Crea un turno solicitado por el usuario autenticado. |
| cambiar_estado | id, estado | Permite al profesional aplicar una transición válida y avisa al propietario. |

Un JWT inválido, vencido o ausente devuelve HTTP 401. Los errores de negocio
viajan como resultados MCP con isError y un código en el mensaje. El registro JSON
identifica herramienta, usuario y resultado sin guardar tokens ni argumentos.

La ruta conserva la protección local del SDK. Si el proxy del despliegue entrega
peticiones por loopback con Host público, valida esa configuración y prueba la
URL publicada antes de la entrega.

Pruebas locales con el SDK oficial y el router real: go test ./... y go vet ./....
Las pruebas MCP usan repositorios de prueba. Queda por probar el cliente del
asistente de la demo y el despliegue público.

Codex asistió en la implementación, las pruebas y la documentación.
