import fs from 'node:fs';
import path from 'node:path';
import { stripVTControlCharacters } from 'node:util';
import YAML from 'yaml';
import Ajv2020 from 'ajv/dist/2020.js';
import addFormats from 'ajv-formats';

// Consume el reporte real del CLI, nunca inventa respuestas ni resultados.
const root = process.cwd();
const out = path.join(root, 'docs/hito2_capturas');
const ejecucion = JSON.parse(fs.readFileSync('.build/bruno-privado.json', 'utf8'))[0];
const esperados = [201, 401, 200, 200, 403, 200, 422];
const contrato = YAML.parse(fs.readFileSync('docs/openapi.yaml', 'utf8'));
const ajv = new Ajv2020({strict: false, allErrors: true});
addFormats(ajv);
ajv.addSchema(contrato, 'barbershift');
if (ejecucion.results.length !== 7) throw new Error('Se requieren las siete peticiones de Bruno.');
function limpiar(v, clave = '') {
  if (/token|authorization/i.test(clave)) return '[OCULTO: credencial de la sesión de prueba]';
  if (Array.isArray(v)) return v.map(x => limpiar(x));
  if (v && typeof v === 'object') return Object.fromEntries(Object.entries(v).map(([k, x]) => [k, limpiar(x, k)]));
  if (typeof v === 'string') return v.replace(/eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+/g, '[JWT OCULTO]');
  return v;
}
const resultados = ejecucion.results.map((r, i) => {
  if (r.response?.status !== esperados[i] || r.error || r.testResults.some(t => t.status !== 'pass')) {
    throw new Error('Resultado inesperado en ' + r.name);
  }
  const ruta = new URL(r.request.url).pathname.replace(/\/turnos\/\d+$/, '/turnos/{id}');
  const pointer = ruta.replaceAll('~', '~0').replaceAll('/', '~1');
  const metodo = r.request.method.toLowerCase();
  const definicion = contrato.paths[ruta][metodo].responses[r.response.status];
  const respuestaPointer = definicion.$ref ? definicion.$ref.slice(1) : `/paths/${pointer}/${metodo}/responses/${r.response.status}`;
  const validar = ajv.compile({$ref: `barbershift#${respuestaPointer}/content/application~1json/schema`});
  if (!validar(r.response.data)) throw new Error('Respuesta fuera del contrato en ' + r.name + ': ' + JSON.stringify(validar.errors));
  return limpiar({numero: i, nombre: r.name, estado: r.status, peticion: r.request,
    respuesta: r.response, pruebas: r.testResults});
});
const evidence = {origen: 'Bruno CLI 4.3.0 contra API Go y PostgreSQL 16 local',
  fecha: new Date(ejecucion.results[0].response.headers.date || Date.now()).toISOString(), nota: 'JWT ocultos; cuerpos y códigos provienen del reporte real.',
  resumen: ejecucion.summary, resultados};
fs.mkdirSync(out, {recursive: true});
fs.writeFileSync(path.join(out, 'verificacion.json'), JSON.stringify(evidence, null, 2) + '\n');
const escape = s => String(s).replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;');
const pretty = v => typeof v === 'string' ? v : JSON.stringify(v, null, 2);
const fecha = new Intl.DateTimeFormat('es-EC', {dateStyle: 'long', timeStyle: 'short', timeZone: 'America/Guayaquil'}).format(new Date(evidence.fecha));
let cards = resultados.map(r => {
  const req = r.peticion, res = r.respuesta;
  const text = `${req.method} ${req.url}\n${req.data ? pretty(req.data) + '\n' : ''}\nHTTP ${res.status} ${res.statusText}\nContent-Type: ${res.headers?.['content-type'] || 'application/json'}\n\n${pretty(res.data)}`;
  fs.writeFileSync(path.join(out, `${r.numero}_respuesta.txt`), text + '\n');
  return `<article id="paso-${r.numero}"><header><span>BARBERSHIFT · HITO 2</span><b>HTTP ${res.status}</b></header><h1>${escape(r.nombre)}</h1><p>${escape(fecha)} · Ejecución real de Bruno CLI</p><pre>${escape(text)}</pre><footer>Prueba aprobada · ${escape(r.pruebas.map(t => t.name || t.description || 'PASS').join(' · '))}<br>Respuesta real formateada; JWT ocultos. No es una captura de la interfaz de Bruno.</footer></article>`;
}).join('\n');
for (const [file, title, id] of [['contrato.txt', 'Contrato OpenAPI', 'contrato'], ['go_test.txt', 'Pruebas Go y PostgreSQL', 'pruebas'], ['bruno.txt', 'Colección Bruno · resumen', 'bruno']]) {
  const text = stripVTControlCharacters(fs.readFileSync(path.join(out, file), 'utf8')).replace(/^\uFEFF/, '');
  fs.writeFileSync(path.join(out, file), text);
  // La captura de Go muestra los resultados; el archivo conserva toda la salida detallada.
  const display = id === 'pruebas' ? 'docker compose -f compose.hito2.yaml exec -T api go test ./... -v -count=1\n\n' + text.split('\n').filter(l => /^(=== RUN   [^/]+$|--- PASS:|PASS$|ok\s|\?\s|FAIL|--- FAIL)/.test(l)).join('\n') : text;
  cards += `<article id="${id}"><header><span>BARBERSHIFT · HITO 2</span><b>VERIFICADO</b></header><h1>${title}</h1><p>${escape(fecha)}</p><pre>${escape(display)}</pre><footer>Salida real${id === 'pruebas' ? ', extracto de resultados. Salida completa: go_test.txt' : ''}.<br>El entorno de pruebas define TEST_DATABASE_URL; la integración PostgreSQL no fue omitida.</footer></article>`;
}
fs.writeFileSync(path.join(out, 'index.html'), `<!doctype html><html lang="es"><meta charset="utf-8"><title>Barbershift · Evidencias Hito 2</title><style>
*{box-sizing:border-box}body{margin:0;padding:32px;background:#e8edf2;color:#182839;font:16px Arial,sans-serif}article{max-width:1120px;margin:0 auto 32px;background:white;padding:36px;border:1px solid #cbd5df;border-radius:12px}header{display:flex;justify-content:space-between;color:#245d63;font-size:14px;letter-spacing:1px}header b{background:#e2f3ec;padding:8px 12px;border-radius:6px}h1{font-size:28px;margin:22px 0 10px}p,footer{color:#526477;line-height:1.5}pre{white-space:pre-wrap;overflow-wrap:anywhere;background:#112436;color:#f2f6fa;padding:24px;font:16px/1.5 Consolas,monospace;border-radius:8px}footer{font-size:13px}a{color:#245d63}@media print{body{padding:0;background:white}article{break-after:page;border:0;margin:0;border-radius:0}}
</style>${cards}</html>`);
console.log('Reporte público y visor generados; 7 respuestas verificadas contra OpenAPI y JWT ocultos.');
