# Semana 11 · las seis peticiones del hito 2

Evidencias ejecutadas el 12 de noviembre de 2026 en el equipo Windows de Erick, con ayuda de Codex. Los datos son de demostración. No se incluyen claves ni tokens.

| Petición | Con go run | En el contenedor | Con Compose |
| --- | --- | --- | --- |
| 1 sin token | 401 | 401 | 401 |
| 2 login | 200 | 200 | 200 |
| 3 con token | 200 | 200 | 200 |
| 4 rol sin permiso | 403 | 403 | 403 |
| 5 cambio permitido | 200 | 200 | 200 |
| 6 transición prohibida | 422 | 422 | 422 |

Cada colección ejecutó además la preparación (201), que crea un turno nuevo para la petición 5. Las seis peticiones conservaron los códigos esperados. Los informes JSON de Bruno omiten cuerpos y cabeceras para no guardar credenciales. Las respuestas completas del GET autenticado se capturaron a continuación de cada colección, repitiendo la petición 3.

## Petición 3: go_run (respuesta completa)

```json
{
  "datos": [
    {
      "id": 1,
      "profesional_id": 1,
      "cliente_id": 1,
      "cliente": "Cliente de prueba 1",
      "servicio": "Corte fade",
      "estado": "en_cola",
      "canal": "app",
      "hora_solicitud": "2026-11-12T20:27:59.669238-05:00",
      "avisado_en": null
    },
    {
      "id": 2,
      "profesional_id": 1,
      "cliente_id": 2,
      "cliente": "Cliente de prueba 2",
      "servicio": "Barba",
      "estado": "solicitado",
      "canal": "presencial",
      "hora_solicitud": "2026-11-12T20:32:59.669238-05:00",
      "avisado_en": null
    },
    {
      "id": 3,
      "profesional_id": 1,
      "cliente_id": null,
      "cliente": "Respaldo Hito 2",
      "servicio": "Hito 2 - registro cerrado",
      "estado": "finalizado",
      "canal": "presencial",
      "hora_solicitud": "2026-11-12T20:38:02.576351-05:00",
      "avisado_en": "2026-11-12T20:38:02.597718-05:00"
    },
    {
      "id": 4,
      "profesional_id": 1,
      "cliente_id": null,
      "cliente": "Visitante Hito 2",
      "servicio": "Corte de demostración",
      "estado": "en_cola",
      "canal": "presencial",
      "hora_solicitud": "2026-11-12T20:38:02.641772-05:00",
      "avisado_en": null
    }
  ],
  "ok": true
}
```

## Petición 3: contenedor (respuesta completa)

```json
{
  "datos": [
    {
      "id": 1,
      "profesional_id": 1,
      "cliente_id": 1,
      "cliente": "Cliente de prueba 1",
      "servicio": "Corte fade",
      "estado": "en_cola",
      "canal": "app",
      "hora_solicitud": "2026-11-13T01:27:59.669238Z",
      "avisado_en": null
    },
    {
      "id": 2,
      "profesional_id": 1,
      "cliente_id": 2,
      "cliente": "Cliente de prueba 2",
      "servicio": "Barba",
      "estado": "solicitado",
      "canal": "presencial",
      "hora_solicitud": "2026-11-13T01:32:59.669238Z",
      "avisado_en": null
    },
    {
      "id": 3,
      "profesional_id": 1,
      "cliente_id": null,
      "cliente": "Respaldo Hito 2",
      "servicio": "Hito 2 - registro cerrado",
      "estado": "finalizado",
      "canal": "presencial",
      "hora_solicitud": "2026-11-13T01:38:02.576351Z",
      "avisado_en": "2026-11-13T01:38:02.597718Z"
    },
    {
      "id": 4,
      "profesional_id": 1,
      "cliente_id": null,
      "cliente": "Visitante Hito 2",
      "servicio": "Corte de demostración",
      "estado": "en_cola",
      "canal": "presencial",
      "hora_solicitud": "2026-11-13T01:38:02.641772Z",
      "avisado_en": null
    },
    {
      "id": 5,
      "profesional_id": 1,
      "cliente_id": null,
      "cliente": "Visitante Hito 2",
      "servicio": "Corte de demostración",
      "estado": "en_cola",
      "canal": "presencial",
      "hora_solicitud": "2026-11-13T01:39:26.026735Z",
      "avisado_en": null
    }
  ],
  "ok": true
}
```

## Petición 3: compose (respuesta completa)

```json
{
  "datos": [
    {
      "id": 1,
      "profesional_id": 1,
      "cliente_id": 1,
      "cliente": "Cliente de prueba 1",
      "servicio": "Corte fade",
      "estado": "en_cola",
      "canal": "app",
      "hora_solicitud": "2026-11-13T01:34:05.624062Z",
      "avisado_en": null
    },
    {
      "id": 2,
      "profesional_id": 1,
      "cliente_id": 2,
      "cliente": "Cliente de prueba 2",
      "servicio": "Barba",
      "estado": "solicitado",
      "canal": "presencial",
      "hora_solicitud": "2026-11-13T01:39:05.624062Z",
      "avisado_en": null
    },
    {
      "id": 3,
      "profesional_id": 1,
      "cliente_id": null,
      "cliente": "Respaldo Hito 2",
      "servicio": "Hito 2 - registro cerrado",
      "estado": "finalizado",
      "canal": "presencial",
      "hora_solicitud": "2026-11-13T01:44:08.730885Z",
      "avisado_en": "2026-11-13T01:44:08.750278Z"
    },
    {
      "id": 4,
      "profesional_id": 1,
      "cliente_id": null,
      "cliente": "Visitante Hito 2",
      "servicio": "Corte de demostración",
      "estado": "en_cola",
      "canal": "presencial",
      "hora_solicitud": "2026-11-13T01:44:08.789239Z",
      "avisado_en": null
    }
  ],
  "ok": true
}
```
