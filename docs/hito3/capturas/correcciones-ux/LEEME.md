# Verificación en navegador de las correcciones

Sesión técnica del equipo, 6 de diciembre de 2026. No corresponde a las sesiones P1–P5 ni genera métricas de campaña.

La versión anterior se comprobó en `https://barbershift-web.onrender.com`, desplegada desde `2deec8e`. La versión corregida se comprobó en `http://localhost:5173`, con la API real local en el puerto 18083, PostgreSQL y Groq. Las capturas del después son de la rama `codex/hito3-correcciones-ux`; no acreditan un despliegue público.

| Comprobación | Resultado | Capturas |
| --- | --- | --- |
| Sesión iniciada, volver a inicio y pulsar Solicitar un turno | Antes: lleva al registro. Después: conserva la sesión y abre el formulario. | `antes-portada-sesion.jpg`, `despues-portada-sesion.jpg` |
| Sesión iniciada, pulsar Empezar ahora | Antes: lleva al registro. Después: abre el formulario. | `antes-empezar-ahora.jpg`, `despues-empezar-ahora.jpg` |
| Botón superior del panel | Antes: no abre el formulario. Después: lo abre. Se retiró el flotante inferior. | `antes-boton-superior.jpg`, `despues-boton-superior.jpg` |
| Registro con usuario que contiene mayúsculas | En la versión pública la cuenta se crea, pero falla el acceso automático y muestra un mensaje de sesión terminada. En la versión corregida entra automáticamente al panel como cliente. | `antes-registro-mayusculas.jpg`, `despues-registro-mayusculas.jpg` |
| Sugerencia IA | La frase «Quiero un corte de cabello» selecciona Corte. Se eligió profesional y se creó el turno. | `sugerencia-ia.jpg`, `turno-creado-ia.jpg` |
| Solicitud manual y catálogo de demostración | Se creó un Corte a tijera con Valeria (demostración), por USD 10. El catálogo también ofrece Flequillo y Tinte de demostración. | `catalogo-ampliado.jpg`, `turno-manual-creado.jpg` |
| Aviso en vivo | Al aceptar el turno local 6 desde la sesión profesional, el cliente mostró En cola y el aviso sin recargar. | `aviso-en-vivo.jpg` |
| Bandeja de avisos | El aviso del turno 6 aparece en la bandeja y sigue allí después de recargar. Guarda hasta 100 avisos en este navegador mientras el panel esté abierto. | `bandeja-avisos.jpg`, `bandeja-tras-recarga.jpg` |

Para publicar la corrección urgente de los botones, desplegar el cliente de esta rama en el servicio estático de Render manteniendo sus variables de entorno. Esa corrección no necesita migrar la API. Para añadir la especialista de demostración a la base publicada y normalizar también el login en el servidor, integrar la API y ejecutar su migración de forma coordinada. No se desplegó ni se modificó la base pública durante estas verificaciones; se creó únicamente una cuenta técnica pública para reproducir el problema de registro.
