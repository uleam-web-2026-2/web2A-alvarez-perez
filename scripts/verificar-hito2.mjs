import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { spawnSync } from 'node:child_process';
import { stripVTControlCharacters } from 'node:util';
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
process.chdir(root);
// Oculta solo el anuncio comercial de actualización, no los avisos del validador.
process.env.REDOCLY_SUPPRESS_UPDATE_NOTICE = 'true';
const salida = path.join(root, 'docs/hito2_capturas');
fs.mkdirSync(salida, {recursive: true}); fs.mkdirSync('.build', {recursive: true});
function ejecutar(cmd, args, archivo, cwd = root) {
  const r = spawnSync(cmd, args, {cwd, encoding: 'utf8', windowsHide: true, maxBuffer: 10 * 1024 * 1024});
  const texto = stripVTControlCharacters((r.stdout || '') + (r.stderr || ''));
  if (archivo) fs.writeFileSync(path.join(salida, archivo), texto);
  process.stdout.write(texto);
  if (r.error || r.status !== 0) throw new Error(`${cmd} falló: ${r.error || r.status}`);
}
if (!process.argv.includes('--sin-arrancar')) ejecutar('docker', ['compose', '-f', 'compose.hito2.yaml', 'up', '-d']);
let listo = false;
for (let i = 0; i < 45; i++) {
  try { if ((await fetch('http://localhost:8083/profesionales', {signal: AbortSignal.timeout(1000)})).ok) { listo = true; break; } } catch {}
  await new Promise(r => setTimeout(r, 1000));
}
if (!listo) throw new Error('La API no está lista en localhost:8083');
ejecutar(process.execPath, ['node_modules/@redocly/cli/bin/cli.js', 'lint', 'docs/openapi.yaml', '--format=stylish'], 'contrato.txt');
ejecutar('docker', ['compose', '-f', 'compose.hito2.yaml', 'exec', '-T', 'api', 'go', 'test', './...', '-v', '-count=1'], 'go_test.txt');
ejecutar(process.execPath, ['../../node_modules/@usebruno/cli/bin/bru.js', 'run', '--env', 'Local', '--reporter-json', '../../.build/bruno-privado.json', '--reporter-skip-headers', 'Authorization'], 'bruno.txt', path.join(root, 'docs/hito2_bruno'));
ejecutar(process.execPath, ['scripts/evidencias.mjs']);
console.log('Verificación terminada. Las capturas PNG deben actualizarse desde el visor si cambió la evidencia.');
