# Revisión de la API pública · 6 de diciembre de 2026

La web y la API respondieron HTTP 200. Se creó una cuenta técnica de prueba en la base pública, sin datos personales, para comprobar las rutas. No se guarda la contraseña ni el token en este documento.

- Registro: HTTP 201. Inicio de sesión: correcto.
- `POST /turnos/interpretar` con «Quiero un corte de cabello»: HTTP 200 en 820 ms; `servicio_codigo` fue `corte` y `profesional_id` fue `null`.
- Creación manual por API: HTTP 201; turno de prueba **2**, servicio Corte, estado `solicitado`.
- Estas peticiones no prueban el funcionamiento visual del navegador. No se tomaron capturas de pantalla: el control automatizado de navegador estaba deshabilitado en el entorno de revisión.
- Reportes por estado, por fecha y sin datos, además de avisos visibles sin recargar, requieren una cuenta profesional de evaluación y comprobación en la web. No se realizaron aquí.
- La página pública incluye metadatos Open Graph y referencia `/og.svg`; falta comprobar cómo se presenta la tarjeta al compartirla en la plataforma elegida. La ruta de privacidad requiere revisión visual y de contenido.
- La rúbrica de analítica no estaba disponible. No se seleccionó ni instaló un proveedor, y no se registraron visitas reales procedentes de redes.

La referencia de despliegue informada en el seguimiento es `origin/hito3-despliegue-erick` en `2deec8e`. La rama `hito3-integracion` es anterior: no debe usarse su falta de `/graphql` como diagnóstico de la API pública. Coordinar con Erick el turno y la cuenta de prueba creados en la base pública.
