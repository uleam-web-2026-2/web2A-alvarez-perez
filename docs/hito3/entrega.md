# Hoja del Hito 3 · Barbershift

La web, la API y el procesador de pagos están activos en Render desde `hito3-pagos-web-erick`, commit `a510576`, con PostgreSQL en Neon. La analítica y el proveedor de IA se configuran en Render. [Commit desplegado](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/commit/a5105761a68576530da158be46c1a18ca1b130e1) · [Despliegue web](https://dashboard.render.com/static/srv-dcavn067bikc73dv1ddg/deploys/dep-dcb3hjgu01pc73f2o49g) · [Despliegue API](https://dashboard.render.com/web/srv-dcarhg59el5s73afqnng/deploys/dep-dcb3h30jo6nc73d9k1pg) · [Despliegue procesador](https://dashboard.render.com/web/srv-dcb3g62vcj2c73bto4i0/deploys/dep-dcb3g6qvcj2c73bto6n0)

## 1. Direcciones y acceso

| Componente | Prueba local | Entrega |
| --- | --- | --- |
| API | `http://127.0.0.1:18086` | [API](https://barbershift-api.onrender.com) · [GET /salud](https://barbershift-api.onrender.com/salud), HTTP 200 |
| Cliente web | `http://localhost:5173` | [Barbershift](https://barbershift-web.onrender.com), HTTP 200 |
| MCP | `http://127.0.0.1:18086/mcp` | [MCP HTTPS](https://barbershift-api.onrender.com/mcp), autenticación Bearer requerida. Consulta autenticada comprobada previamente |
| GraphQL | `POST /graphql` | [GraphQL HTTPS](https://barbershift-api.onrender.com/graphql), verificado con la pantalla Reportes y sesión profesional |
| Contrato | `docs/openapi.yaml` y `docs/api.html` | [Documentación pública](https://barbershift-api.onrender.com/api.html), HTTP 200. Lint final pendiente |
| Pagos | Flujo público verificado en Render (`a510576`) con el turno ficticio n.º 10. | Cupón, cola, rechazo, reintento, aprobación y cobro único simulado verificados. |

Registro en [Crear cuenta](https://barbershift-web.onrender.com/registro) y [aviso de privacidad](https://barbershift-web.onrender.com/privacidad). Se verificaron la cuenta profesional `luis` y una cuenta técnica cliente en el despliegue. Se verificó el ingreso de las dos cuentas técnicas cliente y de la cuenta profesional en el despliegue. Compartir credenciales de prueba por privado.

- Petición de cambio: `PATCH /turnos/{id}` con `{"estado":"en_cola"}` desde un turno `solicitado`, usando un JWT profesional.
- Petición de control: `GET /clientes` sin JWT debe devolver 401 y con un JWT cliente debe devolver 403.

## 2. El cliente

Web en React, TypeScript y Vite, en `cliente/`. Para probar localmente, instalar con `npm --prefix cliente ci`, apuntar `VITE_API_URL` a la API y ejecutar `npm --prefix cliente run dev -- --host localhost`. Ángel publicó la [guía de ejecución del cliente](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/blob/8b6bd1fb7e89d02b6428ac402eb6d3aa730f76f7/cliente/LEEME.md).

| Pantalla | Rol | Rutas principales | Carga y vacío observados |
| --- | --- | --- | --- |
| Portada `/` | Visitante | `GET /profesionales`, `GET /servicios` | «Cargando servicios…» y «Estamos preparando el catálogo» |
| Registro e ingreso | Visitante | `POST /registro`, `POST /login`, `GET /sesion` | «Un momento…» al enviar. Son formularios, sin lista vacía. |
| Panel · Turnos | Cliente y profesional | `GET /turnos`, altas y acciones según el rol, WebSocket | «Cargando turnos…» y «Todavía no hay turnos» |
| Panel · Clientes | Profesional | `GET /clientes` | «Cargando clientes…» y «Aún no hay clientes registrados» |
| Panel · Horarios | Profesional | `GET /profesionales`, `GET /profesionales/{id}/horarios` | «Cargando horarios…» y «No hay franjas publicadas» |
| Panel · Reportes | Profesional | `POST /graphql` | «Preparando reportes…» y «No hay turnos en este periodo» |
| Aviso de privacidad `/privacidad` | Visitante | Página informativa | Sin petición de datos |

Se cargó a **Valeria** como profesional ficticia en Neon con seis franjas, de lunes a sábado de 10:00 a 18:00. Se verificó su selección en **Solicitar un turno** desde la web pública con sesión cliente. Desde `fdf37c4`, el selector y el catálogo muestran los nombres sin el sufijo «(demostración)». [Captura de la verificación inicial](capturas/entrega/valeria-selector-render.jpg)

Pendiente: verificar rutas de navegación y textos exactos para cada error. Ejemplos existentes: «No pudimos conectar con Barbershift. Revisa tu conexión e inténtalo otra vez.» para error de red y «No pudimos cargar los reportes para este periodo.» si falla GraphQL. Confirmar si todas las rutas de la matriz se usan desde alguna pantalla, incluida la consulta individual `GET /turnos/{id}`.

**Correcciones de usabilidad verificadas en Render:** el registro técnico con mayúsculas abrió automáticamente el panel. Con esa sesión, **Solicitar un turno** y **Empezar ahora** en la portada, y **Solicitar turno** en el panel, abrieron el formulario con los selectores de profesional y servicio. La validación fue una prueba del equipo. [Captura en la web pública](capturas/entrega/solicitar-turno-sesion-activa-render.jpg) · [Evidencia de Ángel antes y después](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/tree/857b472dfec5048eefc91d2fb1ac84b3cb1e023f/docs/hito3/capturas/correcciones-ux)

## 3. Matriz rol × ruta

| Ruta | Visitante | Cliente | Profesional |
| --- | --- | --- | --- |
| `GET /salud`, `GET /profesionales`, `GET /servicios` | Sí | Sí | Sí |
| `POST /registro`, `POST /login` | Sí | Sí | Sí |
| `GET /sesion` | No | Sí | Sí |
| `POST /turnos` | No | Sí, a su nombre | Sí |
| `GET /turnos`, `GET /turnos/{id}`, `PUT /turnos/{id}`, `DELETE /turnos/{id}` | No | Turnos propios | Sí, sujeto a las reglas de estado |
| `PATCH /turnos/{id}`, `GET /clientes`, `POST /graphql` | No | No | Sí |
| `GET /profesionales/{id}/horarios`, `POST /turnos/interpretar` | No | Sí | Sí |
| `GET /ws`, conexión MCP en `/mcp` | No | Información autorizada | Información autorizada |
| `GET /turnos/{id}/pago`, `POST /turnos/{id}/pago` | No | Solo el cliente dueño | No |

La validación pública confirmó HTTP 401 sin sesión en Clientes, GraphQL y Pago. Las dos cuentas cliente iniciaron sesión y obtuvieron 200 en Sesión y Turnos. Ambas obtuvieron 403 en Clientes, GraphQL y al consultar un pago ajeno. El profesional obtuvo 200 en Clientes, Horarios y GraphQL, y 403 en Pago. El flujo del cliente dueño se verificó con el turno n.º 10.

La revisión local de OpenAPI incorpora Salud, Sugerir y Pagos, además del estado `pagado`. Redocly validó el YAML y generó el HTML. El lint terminó sin avisos activos. Las dos excepciones de alcance están en `.redocly.lint-ignore.yaml` y corresponden a los GET públicos `/salud` y `/servicios`, que carecen de respuestas 4xx propias. La documentación publicada corresponde al despliegue anterior a estos ajustes locales. La web llama a `/eventos/llegada` y esa ruta sigue pendiente.

## 4. Los mensajes de pagos

El backend simulado está en `hito3-pagos-erick`, commit `a27ce5e`. El cliente dueño confirma el pago de un turno finalizado con `POST /turnos/{id}/pago` e `Idempotency-Key`. Consulta el resultado por `GET /turnos/{id}/pago`. La API guarda el intento y el mensaje `pago.solicitado.v1` en una transacción. El procesador publica `pago.resuelto.v1` y la API aplica el resultado y emite `pago_actualizado`. [Contrato de pagos](contrato_pagos.md) · [Guía del backend](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/blob/a27ce5ec7ff49766a28ce7b64ea1dc79647636ca/docs/hito3/pagos_backend.md)

| Prueba local | Resultado |
| --- | --- |
| Cupón `BIENVENIDA10` | Corte y barba pasó de $5,00 a $4,50 con el cupón vigente. Una cuenta sin el origen requerido o con el cupón vencido recibió HTTP 422 al intentar aplicarlo. |
| Rechazo y reintento | El rechazo mantuvo el turno en `finalizado` y liberó el cupón. Una nueva confirmación generó otro intento. Al aprobarse, el turno pasó a `pagado`. |
| Cobro único | Dos confirmaciones simultáneas con la misma clave devolvieron el mismo intento. Una clave nueva mientras estaba pendiente se rechazó. La entrega repetida de ambos mensajes conservó un único procesamiento aprobado. |
| Recuperación con el procesador apagado | La API devolvió HTTP 202 y dejó el intento en `pendiente`. Al arrancar el procesador como proceso separado, ese mismo intento quedó aprobado en **2,41 segundos** sin reenviar la petición. |

Pasó `go test ./...` con la prueba `TestPagosPostgresCuponReintentoYCobroUnico` habilitada contra PostgreSQL 16 local. En GitHub Actions, el job del push no arrancó por un aviso de facturación o límite de gasto. [Ejecución de GitHub Actions](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/actions/runs/47732847254)

**Prueba integrada en la web pública — 6 de diciembre de 2026, hora de Ecuador.** Una cuenta ficticia registrada desde el enlace de TikTok solicitó el turno n.º 10 de Corte y barba. Se preparó la finalización de ese turno en Neon para probar el pago desde la web. El cupón `BIENVENIDA10` redujo el total de USD 5,00 a USD 4,50. El doble clic dejó un solo intento pendiente, que pasó a rechazado sin recargar. El cliente reaplicó el cupón, reintentó con aprobación y recibió el comprobante en pantalla. Neon confirmó un intento rechazado, uno aprobado, cero pendientes, dos solicitudes procesadas y dos resultados aplicados. El turno quedó `pagado` con un solo cobro simulado de USD 4,50. El procesador usa un rol de Neon limitado a la cola. [Web de la campaña](https://barbershift-web.onrender.com/?ref=tiktok) · [Salud del procesador](https://barbershift-pagos.onrender.com/salud)

**Prueba integrada en la web local.** La rama `hito3-pagos-web-erick` (`2998f37`) incorpora el backend y el formulario de pago. Con un turno ficticio finalizado de Corte y barba, la web mostró el descuento de USD 0,50 y el total de USD 4,50. Con el procesador apagado, el doble clic dejó un solo intento pendiente. Al arrancar el procesador, apareció el aviso de rechazo sin recargar ni reenviar la solicitud. El cliente reaplicó el cupón, reintentó con aprobación y la web mostró el comprobante. PostgreSQL confirmó un intento rechazado y uno aprobado, un solo cobro simulado y el turno en estado `pagado`.

[Cupón en la web](capturas/entrega/pago-cupon-local.jpg) · [Pendiente con el procesador apagado](capturas/entrega/pago-pendiente-local.jpg) · [Rechazo y reintento](capturas/entrega/pago-rechazado-local.jpg) · [Comprobante simulado](capturas/entrega/pago-aprobado-local.jpg)

El cupón se verificó en Render con origen `tiktok` y vigencia de siete días calendario desde el 6 de diciembre de 2026.

## 5. Los avisos del WebSocket

La web pública se conecta por `wss://` a `/ws?token=<JWT>`. Cada aviso incluye `tipo` e `id`.

| Tipo | Cuándo | Destinatario |
| --- | --- | --- |
| `turno_nuevo` | Tras guardar un turno | Profesionales conectados, excepto quien lo creó |
| `estado_cambiado` | Tras confirmar el cambio de estado | Usuario dueño del turno |

Verificado en dos sesiones de la web pública. El cliente solicitó un Corte, el profesional aceptó el turno y pulsó **Avisar al cliente**. La sesión cliente mostró «Hay novedades en tu turno» y «Te estamos esperando» sin recargar. [Captura del aviso en vivo](capturas/entrega/aviso-sin-recargar.jpg)

## 6. Los reportes de GraphQL

`POST /graphql`, solo para profesionales. Las fechas son inclusivas en Ecuador continental. Ambas consultas aparecen en `cliente/src/App.tsx` y el esquema está en `docs/esquema.graphql`. Variables de ejemplo: `{"desde":"2026-12-01","hasta":"2026-12-06"}`.

En la web pública, ambos reportes sumaron tres turnos para el rango del 1 al 6 de diciembre. Al consultar del 1 al 5 de diciembre, ambas vistas mostraron el estado vacío. [Reportes con datos](capturas/entrega/reportes-con-datos.jpg) · [Reportes sin datos](capturas/entrega/reportes-sin-datos.jpg)

```graphql
query TurnosPorEstado($desde: String!, $hasta: String!) {
  turnosPorEstado(desde: $desde, hasta: $hasta) { estado cantidad }
}
```

```graphql
query TurnosPorFecha($desde: String!, $hasta: String!) {
  turnosPorFecha(desde: $desde, hasta: $hasta) { fecha cantidad }
}
```

El límite de profundidad es 6. Consulta de introspección rechazada por superar el límite:

```graphql
{ __type(name:"Query") { fields { type { ofType { ofType { ofType { name } } } } } } }
```

## 7. La IA

`POST /turnos/interpretar` con `{"texto":"Quiero un corte de cabello"}`. Devuelve un profesional o un código de servicio del catálogo, o ambos. Render usa **Groq** con `openai/gpt-oss-20b`. En la web pública, **Sugerir** obtuvo HTTP 200 y seleccionó «Corte». También se creó un turno eligiendo los campos manualmente. Límite de 10 solicitudes por usuario en una hora.

| Herramienta MCP | Argumentos de ejemplo | Permiso |
| --- | --- | --- |
| `mis_turnos` | `{}` o `{"estado":"solicitado"}` | Cliente ve los propios. Profesional ve todos. |
| `ver_turno` | `{"id":9}` | Cliente solo si es dueño. Profesional autorizado. |
| `crear_turno` | `{"profesional_id":1,"cliente":"Ana","servicio":"Corte"}` | Cuenta autenticada. Crea el turno a nombre de su usuario. |
| `cambiar_estado` | `{"id":9,"estado":"en_cola"}` | Solo profesional. Valida la transición y emite el aviso. |

La captura local de Copilot muestra la consulta `mis_turnos` para el turno #9, creado en la web tras una sugerencia de Gemini, en estado `solicitado`.

**Prueba pública del 6 de diciembre de 2026.** Se creó el turno técnico #5 de Barba desde la web pública. GitHub Copilot en VS Code identificó el turno con `mis_turnos` y ejecutó `cambiar_estado` con `{"id":5,"estado":"en_cola"}` en el MCP público. La pestaña del cliente permaneció abierta y, sin recargar, mostró «En cola» y el aviso «Hay novedades en tu turno». [Llamada a MCP desde Copilot](capturas/entrega/copilot-mcp-cambiar-estado.jpg) · [Aviso recibido en el navegador](capturas/entrega/aviso-desde-copilot-mcp.jpg)

## 8. El embudo

Cloudflare Web Analytics está activo y el panel registró **1 visita y 3 vistas de página** después de la prueba. Esta es la línea de base previa a difusión. El video está publicado en [TikTok · @barbershift](https://www.tiktok.com/@barbershift) y el perfil muestra el [enlace con origen tiktok](https://barbershift-web.onrender.com/?ref=tiktok). Faltan capturar las métricas de la campaña y acreditar el embudo con tráfico real. El registro de llegada en la API sigue pendiente. El turno ficticio n.º 10 verificó el cupón y queda fuera del embudo.

## Evidencia de evaluación con usuarios

Ángel subió la transcripción de las cinco sesiones P1–P5 en el commit `8b6bd1f`. Registra consentimiento, tiempos y respuestas SUS. El promedio es **70/100**. P1, P2 y P4 necesitaron ayuda en la segunda tarea. La elegibilidad de P3 y las fechas y horas se aclaran en el anexo. [Resultados del Anexo B](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/blob/8b6bd1fb7e89d02b6428ac402eb6d3aa730f76f7/docs/hito3/pruebas/resultados_anexo_b.md) · [Guion](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/blob/8b6bd1fb7e89d02b6428ac402eb6d3aa730f76f7/docs/hito3/guion_pruebas_angel.md) · [Revisión técnica de Ángel](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/blob/8b6bd1fb7e89d02b6428ac402eb6d3aa730f76f7/docs/hito3/revision_angel_publica.md)

| Hallazgo de las sesiones | Corrección y evidencia |
| --- | --- |
| La portada pedía iniciar sesión de nuevo y el botón superior del panel no abría la solicitud | Corrección de sesión y navegación desplegada. [Comparación antes y después](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/tree/857b472dfec5048eefc91d2fb1ac84b3cb1e023f/docs/hito3/capturas/correcciones-ux) |
| Faltaban corte a tijera, flequillo y tinte | Catálogo ampliado y nombres mostrados sin el sufijo «(demostración)». [Evidencia del catálogo](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/blob/857b472dfec5048eefc91d2fb1ac84b3cb1e023f/docs/hito3/capturas/correcciones-ux/catalogo-ampliado.jpg) |
| No se podía volver a consultar el aviso | Bandeja de avisos guardados en el navegador. [Bandeja tras recargar](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/blob/857b472dfec5048eefc91d2fb1ac84b3cb1e023f/docs/hito3/capturas/correcciones-ux/bandeja-tras-recarga.jpg) |

Las capturas acreditan verificaciones técnicas del equipo. Los formularios originales quedan como respaldo privado. Los turnos de prueba del equipo quedan fuera de las sesiones.

## 9. El cambio anunciado

[PR #4 · Cambio del cliente](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/pull/4), abierto desde `cambio-del-cliente` hacia `main` el **7 de diciembre de 2026 a las 13:48, hora de Ecuador**. El PR permanece abierto.

La rama parte de `02ec95c`. La referencia de la rúbrica para las 08:00 del domingo 6 es `3e2f658`. El primer push publicó únicamente la predicción (`894674b`). Los criterios 8 y 9 se implementaron en `c762719`, con el marcador `docs/hito3/listos-8-9.md` en el commit separado `905c29f`. DeUna y el reporte por medio de pago se incorporaron después, en `da4e986`.

### Archivos predichos y tocados en los criterios 8 y 9

| Archivo predicho | Tocado de verdad hasta `905c29f` | Cambio |
| --- | --- | --- |
| `internal/servidor/pago_presencial.go` | Sí, nuevo | Inicio y confirmación de efectivo. Controla el vencimiento, el rol profesional y los conflictos de estado. |
| `internal/servidor/servidor.go` | Sí, modificado | Registra las rutas de efectivo y conecta los avisos y la protección de pagos con la API. |
| `internal/migracion/pagos_presenciales.sql` | Sí, nuevo | Guarda los intentos y sus vencimientos. Anula los pendientes al cancelar y coordina los medios de pago. |
| `internal/migracion/migracion.go` | Sí, modificado | Ejecuta la migración de pagos presenciales. |
| `internal/turnos/estado.go` | Sí, modificado | Identifica la transición de finalizado a cancelado para aplicar la regla de pago pendiente. |
| `internal/turnos/servicio.go` | Sí, modificado | Aplica la regla de cancelación y conserva el aviso al cliente. |
| `internal/servidor/criterios_8_9_test.go` | Sí, nuevo | Prueba el rol, el vencimiento, el reintento, el cobro único y el HTTP 409 después de cancelar. |
| `docs/openapi.yaml` | Sí, modificado | Documenta las rutas y respuestas de efectivo. Se excluye del cálculo por estar en `docs/`. |

En el tramo de implementación hasta el marcador coincidieron **7 de 7 archivos contables**. El marcador también se excluye del conteo. Para el ajuste de la rúbrica respecto a las 08:00, los archivos de ese tramo que ya tenían cambios entre `3e2f658` y `02ec95c` son `internal/migracion/migracion.go`, `internal/servidor/servidor.go` e `internal/turnos/estado.go`.

Las pruebas locales con PostgreSQL pasaron. En el PR, `da4e986` pasó la integración continua. En el intento posterior sobre `b7f192d`, `govulncheck` v1.1.4 se interrumpió durante el análisis. La versión v1.10.0 completó el análisis local con Go 1.27.4 en Windows y Linux sin encontrar vulnerabilidades alcanzables. El workflow del PR ahora usa esa versión. [Ejecución anterior en verde](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/actions/runs/47895040595/attempts/3) · [Ejecución posterior](https://github.com/uleam-web-2026-2/web2A-alvarez-perez/actions/runs/47973797439/attempts/2)

## 10. Recuadro de cumplimiento

- [x] Web y API por HTTPS y documentación pública del contrato.
- [x] Lint del contrato completado con dos excepciones explícitas para GET públicos sin respuestas 4xx propias.
- [x] Acceso de las dos cuentas cliente y la cuenta profesional, y restricciones de Clientes, GraphQL y Pago verificadas en la API pública.
- [ ] Completar la revisión visual final de pantallas de ambos roles.
- [x] Cinco sesiones P1–P5, resultados SUS y correcciones documentadas.
- [ ] Embudo con analítica y evidencia de las tres fuentes.
- [x] Backend de pagos por cola, cupón, reintento, recuperación e idempotencia comprobados con PostgreSQL local.
- [x] Pantalla de pagos integrada y flujo completo comprobado en la web local con capturas.
- [x] Rama de pagos publicada en GitHub y tablas de la cola verificadas en Neon.
- [x] Procesador, API y web desplegados en Render. Flujo público de pagos verificado con el turno ficticio n.º 10.
- [x] Aviso WebSocket visible sin recarga en la web pública.
- [x] Ambos reportes GraphQL con datos y estado vacío en la web pública. Autorización y límite comprobados en local.
- [x] `govulncheck` local con Go 1.27.4 y `golang.org/x/text` v0.41.0. Reportó cero vulnerabilidades alcanzables. Identificó 20 avisos en módulos requeridos sin llamadas detectadas a los símbolos afectados.
- [ ] Confirmar la ejecución remota de `govulncheck` en el PR.
- [x] Sugerencia con Groq desde la web pública y consulta MCP de Copilot comprobada en local.
- [x] Acción MCP autorizada desde Copilot y aviso en la web pública sin recargar, con capturas.
- [x] PR #4 del cambio abierto con predicción, marcador de los criterios 8 y 9 y tabla de archivos.
- [ ] Integración continua verde en el commit de entrega.

Los checks locales no acreditan los requisitos de despliegue. Antes de subir la hoja, adjuntar solo evidencia real, sin claves ni datos de participantes.
