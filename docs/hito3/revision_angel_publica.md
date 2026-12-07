# Revisión de la API pública · 6 de diciembre de 2026

La web y la API respondieron HTTP 200. Se creó una cuenta técnica de prueba en la base pública, sin datos personales, para comprobar las rutas. No se guarda la contraseña ni el token en este documento.

- Registro: HTTP 201. Inicio de sesión: correcto.
- `POST /turnos/interpretar` con «Quiero un corte de cabello»: HTTP 200 en 820 ms; `servicio_codigo` fue `corte` y `profesional_id` fue `null`.
- Creación manual por API: HTTP 201; turno de prueba **2**, servicio Corte, estado `solicitado`.
- Estas peticiones no prueban el funcionamiento visual del navegador. No se tomaron capturas de pantalla: el control automatizado de navegador estaba deshabilitado en el entorno de revisión.
- En esta primera revisión no se comprobaron los reportes ni los avisos. La comprobación posterior mediante API y WebSocket se detalla más abajo; la revisión visual continúa pendiente.
- La página pública incluye metadatos Open Graph y referencia `/og.svg`; falta comprobar cómo se presenta la tarjeta al compartirla en la plataforma elegida. La ruta de privacidad requiere revisión visual y de contenido.
- La rúbrica de analítica no estaba disponible. No se seleccionó ni instaló un proveedor, y no se registraron visitas reales procedentes de redes.

La referencia de despliegue informada en el seguimiento es `origin/hito3-despliegue-erick` en `2deec8e`. La rama `hito3-integracion` es anterior: no debe usarse su falta de `/graphql` como diagnóstico de la API pública. Coordinar con Erick el turno y la cuenta de prueba creados en la base pública.

## Comprobación posterior con la cuenta profesional

Se comprobó el inicio de sesión de `luis` y la respuesta de `/sesion` con rol profesional. Mediante GraphQL, el periodo del 1 al 31 de diciembre de 2026 devolvió dos grupos de estado y un grupo por fecha; ambos reportes sumaron dos turnos en el momento de la consulta. El periodo del 1 al 31 de enero de 2100 devolvió listas vacías. Los datos pueden cambiar con nuevos turnos.

Se creó una segunda cuenta técnica y el turno de prueba **3** en la base pública. El profesional lo cambió de `solicitado` a `en_cola` y la conexión WebSocket del cliente recibió `estado_cambiado` con el mismo ID y estado. Son comprobaciones de API y WebSocket; sigue pendiente observar los reportes y el aviso en la interfaz sin recargar y guardar capturas. Coordinar con el equipo la limpieza de los datos de prueba.

El seguimiento actualizado indica que Cloudflare Web Analytics aún no está activo. Para habilitarlo hace falta configurar el token del sitio en Render y volver a compilar, y comprobar después la recepción en Cloudflare. No se han realizado esas acciones ni registrado datos de una campaña.
