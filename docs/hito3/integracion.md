# Integración local de Hito 3

Esta rama combina el frontend y la IA de codex/hito3-companero con el MCP de hito3-mcp-erick. El cliente puede utilizar la misma API para sesión, catálogos, turnos y sugerencias. Copilot conecta a /mcp en ese mismo servidor.

POST /turnos/interpretar usa el JWT de la API y comparte el catálogo de profesionales y servicios con la web. Para habilitar un proveedor real en el contenedor, define PROVEEDOR_IA y las variables GEMINI_API_KEY y GEMINI_MODELO, o GROQ_API_KEY y GROQ_MODELO, en el entorno local. Sin proveedor configurado la ruta devuelve 503 y la web permite elegir manualmente. No publiques claves.

Verificado en Chrome con PostgreSQL y el rol restringido de Compose. La portada cargó el catálogo. Una cuenta local inició sesión, se conectó a WebSocket, pidió una sugerencia con un proveedor HTTP simulado, creó un turno y encontró ese mismo turno por MCP con su JWT. También pasaron go test ./... y la compilación TypeScript/Vite. Falta validar Gemini o Groq con una credencial real.

Pagos quedan pendientes. La web ya no muestra controles para iniciar el cobro ni precios de demostración. El catálogo conserva su contrato anterior. Los reportes quedan fuera de esta verificación.

Integración y verificación con asistencia de Codex.
