# Contrato de respuestas del curso

Todas las rutas responden con una de estas dos formas. No hay una tercera,
y tampoco hay respuestas sin cuerpo.

## Cuando sale bien

```json
{ "ok": true, "datos": ... }
```

`datos` es lo que corresponda: un objeto, una lista, o una lista vacía.
Una lista vacía **no es un error**: es un 200 con `"datos": []`.

## Cuando sale mal

```json
{ "ok": false, "error": { "codigo": "estado_invalido", "mensaje": "El estado debe ser abierto, en_proceso o resuelto" } }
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
