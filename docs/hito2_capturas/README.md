# Evidencias del Hito 2

Resultados reales del 28 de octubre de 2026: API Go y PostgreSQL 16 de
`compose.hito2.yaml`, contrato validado y colección ejecutada con Bruno CLI 4.3.0.

- `0_respuesta.png` a `6_respuesta.png`: preparación y seis respuestas.
- `contrato.png`: validador sin errores ni avisos de contrato.
- `pruebas.png`: resultados de Go, incluida la integración real con PostgreSQL.
- `bruno.png`: las siete peticiones y sus siete tests aprobados.
- [Visor completo](index.html), [reporte estructurado](verificacion.json) y archivos
  `.txt`: conservan los cuerpos y la salida para inspeccionar el detalle.

Las imágenes son capturas del visor de respuestas reales formateadas, **no de la
interfaz de Bruno**. No se inventaron respuestas ni resultados. Los tokens se ocultan
en el material público; el CLI comprobó el JWT recibido antes de ocultarlo. Los
códigos y cuerpos de las siete respuestas se validaron contra OpenAPI con JSON Schema.
La captura de Go resume resultados; `go_test.txt` conserva la salida completa.

Para actualizar: `powershell -ExecutionPolicy Bypass -File scripts/verificar-hito2.ps1`.
Después abrir el visor y renovar las capturas PNG (o capturar directamente Bruno).
La verificación crea solicitudes ficticias nuevas y reutiliza el turno finalizado;
no elimina turnos de la aplicación. No confundir estas evidencias con las del Hito 1.

El respaldo no equivale a haber ensayado con ambos integrantes ni a haber hecho push.
