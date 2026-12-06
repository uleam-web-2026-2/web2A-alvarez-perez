# Punto 2 — CORS

Pruebas reales del 19 de noviembre de 2026, equipo de Erick con Codex. Go run en 18083 contra la base aislada de la línea de base, después del reto y antes del límite de login. No se cambiaron los permisos de negocio.

Comandos ejecutados con curl.exe (salidas íntegras en cors_permitido.txt y cors_no_permitido.txt):

```powershell
curl.exe -sS -i -X OPTIONS http://127.0.0.1:18083/turnos/1 -H "Origin: http://localhost:5173" -H "Access-Control-Request-Method: PATCH" -H "Access-Control-Request-Headers: authorization,content-type"
curl.exe -sS -i -X OPTIONS http://127.0.0.1:18083/turnos/1 -H "Origin: http://malo.example" -H "Access-Control-Request-Method: PATCH" -H "Access-Control-Request-Headers: authorization,content-type"
```

Luego se inició sesión como Luis y se creó un turno nuevo. Se ejecutó un PATCH sobre su ID, con Origin http://malo.example, el token profesional en Authorization y `--data-binary @docs/taller12/cambio_estado.json`. cors_curl_ejecuta.txt conserva el 200 y el turno en_cola sin cabecera de permiso CORS. El JWT se mantuvo en memoria; el registro de preparación está en logs_cors.txt.

La prueba automática TestCORSPreflightSinToken cubre los cinco métodos, dos orígenes ajenos y la conservación del 401 de una petición real sin token.
