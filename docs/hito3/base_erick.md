# Base de integración de Erick

Rama hito3-base-erick desde main 3e2f658. No incluye pagos, precios ni momento del cobro.

- POST /registro: usuario (3–40 letras minúsculas, dígitos o _), clave (8–72 bytes),
  origen opcional (máximo 50 bytes), acepta_contacto opcional (false por defecto).
  Solo crea cliente. 201 con datos {id,usuario,rol}; duplicado 409; inválido 422.
  Campos desconocidos se rechazan 400. No inicia sesión automáticamente.
- POST /login conserva {token}. GET /sesion requiere Bearer y responde
  {ok:true,datos:{id,usuario,rol}}. Origen/consentimiento no se exponen en DTO.
- GET /clientes: solo profesional. GET /profesionales/{id}/horarios: autenticado.
- Cliente lista/consulta/edita/borra solo turnos cuyo UsuarioID es el suyo;
  profesional conserva gestión global. Cliente no puede asociar cliente_id ajeno.
  Los históricos sin propietario no se muestran a clientes. PATCH solo profesional.
- La comprobación de propiedad para escritura ocurre dentro del bloqueo de la
  transacción existente. Las reglas de estado y avisos posteriores al commit se mantienen.
- /registro tiene límite independiente de cinco intentos por minuto por IP.

Antes de ejecutar sobre una base existente debe correrse la migración normal,
sin -reset, para añadir origen y acepta_contacto a usuarios y conceder INSERT
y uso de su secuencia al rol API. No se conceden UPDATE/DELETE sobre usuarios.
El origen guardado no constituye todavía un embudo: visita_id/eventos quedan pendientes.
Precios, catálogo de servicios, IA, GraphQL, MCP y publicación siguen pendientes.

Asistencia: Codex implementó este bloque en el equipo de Erick. Las pruebas nuevas
incluyen permisos con repositorio falso y registro/sesión/catálogos con PostgreSQL.
No atribuir una prueba con base real a una ejecución que la haya omitido por falta
de TEST_DATABASE_URL. La separación completa del paquete de sesión y sus capas
requiere revisión antes de la entrega final del Hito 3.

Validación realizada: go test ./..., go vet ./..., OpenAPI lint y HTML; suite completa con PostgreSQL y go test -race -v ./... -count=1 (pruebas_base_erick.txt); registro/login/sesión/listado vacío usando barbershift_api; siete peticiones Bruno correctas. Se detuvieron los contenedores de prueba conservando sus datos. No se ejecutaron cambios en servicios publicados.
