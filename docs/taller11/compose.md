# Semana 11: ejecutar con Compose

Esta configuración usa la imagen compilada por `Dockerfile` y una base propia del proyecto `barbershift-taller11`. Los Compose de Hito 1 y Hito 2 siguen siendo independientes.

## Preparación local

1. Iniciar Docker Desktop en modo Linux.
2. Si no existe `.env`, copiar `.env.example` a `.env`. Si ya existe, añadir solo las variables ausentes; no reemplazar sus valores habituales.
3. Completar `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `CLAVE_FIRMA`, `CLAVE_DEMO_ANA` y `CLAVE_DEMO_LUIS`. Para la contraseña PostgreSQL, usar un secreto alfanumérico aleatorio sin espacios; así no requiere escapes adicionales en la cadena de conexión. Conservar `PUERTO=8083` para la colección actual de Bruno.
4. Las peticiones de demostración de Bruno usan `ana-2026` y `luis-2026`. En una base de demostración recién creada, las claves iniciales deben coincidir con la colección; si se usan otras, hay que adaptar las peticiones localmente. Cambiar las variables no modifica las cuentas ya sembradas. No reutilizar estas claves de demostración fuera de este ejercicio.

Las variables se leen desde `.env`; no se copia ese archivo a la imagen. El `DATABASE_URL` del `.env` de `go run` se conserva: Compose define su propia conexión a `db:5432`.

## Arranque y comprobación

```powershell
docker compose up -d --build
docker compose ps
npm run demo:test
docker compose logs api
```

Si faltan las herramientas de Bruno, instalar las dependencias declaradas con `npm ci` antes de `npm run demo:test`. La preparación incluida en la colección crea un turno nuevo antes de cada ejecución.

La API espera el estado saludable de PostgreSQL. La base no publica puertos; la API se publica solo en la máquina local, en `127.0.0.1:8083`. Para consultar la base, sustituir los nombres por los de la configuración local:

```powershell
docker compose exec db psql -U USUARIO -d BASE
```

## Datos y evidencias

`docker compose down` detiene el proyecto y conserva el volumen. `docker compose down -v` borra los datos de este proyecto: usarlo solo al repetir las pruebas desde cero sobre una base de demostración descartable, verificando antes el nombre del proyecto. No aplicarlo a Hito 1/Hito 2 ni a bases con datos que deban conservarse.

Las evidencias de esta entrega fueron obtenidas por Codex en el equipo de Erick el 12 de noviembre de 2026: tres arranques consecutivos desde un volumen nuevo, siete peticiones Bruno correctas, y un turno marcador conservado después de `down` sin `-v`. Están en `arranques_limpios.txt`, `compose.txt`, `bruno_compose.*` y `persistencia.txt`. No son ejecuciones realizadas en el equipo del compañero. Si se repiten, guardar las nuevas salidas reales y su procedencia.

Las pruebas se terminaron con los servicios detenidos y el volumen conservado. `compose_validacion.txt` está vacío porque `docker compose config --quiet` terminó correctamente sin escribir salida. Las decisiones D5–D9 se encuentran en `docs/decisiones.md`.
