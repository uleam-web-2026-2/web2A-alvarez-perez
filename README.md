# Barbershift

Aplicación para barberías de Manta: perfiles, especialidades, horarios y cola por profesional. Modelo comercial: suscripción mensual por establecimiento, con precio pendiente de validación.

**Aplicaciones Web II A**

Álvarez Montero Ángel Ronny · Cevallos Pérez Erick Josue

## Entrega Hito 1

- [Ficha del negocio](docs/hito1_ficha_del_negocio.md)
- [Addendum técnico y evidencias](docs/hito1_addendum.md)
- [Presentación PDF](docs/hito1_presentacion.pdf)
- [Presentación editable](docs/hito1_presentacion.pptx)
- [Guion de exposición](docs/hito1_guion.md)

El PDF contiene exactamente cinco páginas. Los pies muestran las direcciones completas de la ficha, los diagramas y el addendum, con enlaces clicables. Los enlaces a Starter Story y Vaniday están en los títulos de sus bloques. El PDF conserva los renders como imágenes para mantener el diseño de la plantilla. El PPTX permite editar textos, tablas y notas del orador. El repositorio requiere iniciar sesión con una cuenta que tenga acceso.

## Ejecutar la demostración

Con Docker Desktop activo, desde esta carpeta:

```powershell
docker compose -f compose.hito1.yaml up -d
docker compose -f compose.hito1.yaml exec -T api go test ./...
curl.exe -i http://localhost:8083/profesionales
curl.exe -i http://localhost:8083/turnos
```

La demo usa Go 1.25 y PostgreSQL 16 con datos ficticios en una base independiente. Las credenciales del Compose son solo de demostración. La primera ejecución descarga imágenes y dependencias. La API escucha en `127.0.0.1:8083`.

Con Go y PostgreSQL propios: copiar `.env.example` a `.env`, completar `DATABASE_URL` y cambiar `CLAVE_FIRMA` por un secreto largo y aleatorio antes de ejecutar `go run .`. No subir `.env`. La opción `-reset` elimina tablas: no usarla con información que se quiera conservar.

## Servidor implementado

Rutas principales: `POST /login`, `GET /profesionales`, `POST /turnos`, `GET /turnos`, `GET /turnos/{id}`, `PATCH /turnos/{id}`, `PUT /turnos/{id}` y `DELETE /turnos/{id}`. El listado admite filtros `profesional_id` y `estado`.

El turno avanza por solicitado, en_cola, avisado, en_atencion y finalizado; puede cancelarse antes de empezar. El servidor valida transiciones en `PATCH` y datos, genera la hora inicial y registra la hora del aviso. Solo el rol profesional puede cambiar el estado. Las demás rutas de turnos requieren sesión JWT y el inicio de sesión entrega usuarios de demostración `ana` y `luis`. Solo permite borrar solicitudes o cancelados. Usa la [envoltura JSON del proyecto](docs/contrato_respuestas.md).

**Alcance:** las pantallas son bocetos. Los roles están diseñados, pero aún no hay autenticación ni autorización. El profesional revisa disponibilidad, presencia y comunica el aviso manualmente. No hay notificaciones automáticas, cobro integrado ni reserva a una hora exacta. La API local utiliza datos ficticios.

Las evidencias registran 20 casos Go y 20 comprobaciones HTTP aprobados. El addendum explica su alcance.

## Trabajo y declaración de IA

Se utilizó ChatGPT/Codex para investigación, redacción, revisión del servidor, pruebas y materiales del hito. Cada integrante debe revisar lo que entrega, comprenderlo y realizar sus propios commits con la declaración de IA en el cuerpo. No se atribuyen automáticamente cambios a ninguno de los estudiantes.
