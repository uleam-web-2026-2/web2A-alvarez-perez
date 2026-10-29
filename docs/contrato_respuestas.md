# Contrato de respuestas del curso

Las operaciones de negocio responden con una de estas dos formas. El login y las
guardias conservan el formato de sesión del taller de semana 7, descrito al final.

## Cuando sale bien

```json
{ "ok": true, "datos": ... }
```

`datos` es lo que corresponda: un objeto, una lista, o una lista vacía.
Una lista vacía **no es un error**: es un 200 con `"datos": []`.

## Cuando sale mal

```json
{ "ok": false, "error": { "codigo": "estado_invalido", "mensaje": "Estado no válido" } }
```

- `codigo` es una clave estable, en minúsculas y con guion bajo. Es para el
  programa que consume la API: no cambia aunque se reescriba el mensaje.
- `mensaje` es para la persona. Puede cambiar, puede traducirse.

## Qué código usar

| Código | Cuándo |
| --- | --- |
| 200 | Salió bien (listar, ver, actualizar, borrar). |
| 201 | Se creó algo nuevo. |
| 400 | No se pudo leer lo que llegó: JSON roto, id que no es número. |
| 404 | La ruta no existe, o el id pedido no existe. |
| 405 | La ruta existe pero no acepta ese método. |
| 422 | Se leyó bien, pero un dato rompe una regla del negocio. |
| 500 | Falló el servidor, no quien pidió. |

La diferencia entre 400 y 422 es la que más cuesta: **400 es «no te entiendo»,
422 es «te entiendo y no»**.

## Sesión (semana 7 y Hito 2)

`POST /login` devuelve `200 {"token":"JWT"}`. Sus errores y los rechazos de las
guardias devuelven `{"error":"mensaje"}`. Sin token, con firma inválida o caducado:
401. Con token válido de un rol que no puede ejecutar PATCH: 403. Ambos formatos
están declarados en OpenAPI (`Error` y `ErrorSesion`); no deben confundirse al
consumir la API. Esta excepción mantiene la compatibilidad con el taller.

`PUT /turnos/{id}` acepta únicamente `cliente` y `servicio`. Enviar `estado` u otro
campo no admitido responde 400. Las reglas de negocio (por ejemplo, corregir una
atención ya iniciada o reabrir una visita finalizada) responden 422.
