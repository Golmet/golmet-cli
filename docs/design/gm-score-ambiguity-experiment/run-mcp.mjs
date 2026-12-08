// Driver MCP stdio do experimento gm_score_ambiguity.
// Uso: node run-mcp.mjs <caminho-do-exe-golmet> <calls.json>
// calls.json: [{ "name": "gm_score_ambiguity", "arguments": { "c1": true, ... } }, ...]
// Saída: JSON array [{ name, ok, isError, result, rawError? }] — 1 entrada por call.
import { spawn } from 'node:child_process';
import { readFileSync } from 'node:fs';

const [, , exe, callsPath] = process.argv;
if (!exe || !callsPath) {
  console.error('uso: node run-mcp.mjs <exe> <calls.json>');
  process.exit(2);
}
const calls = JSON.parse(readFileSync(callsPath, 'utf8'));

const child = spawn(exe, ['mcp'], { stdio: ['pipe', 'pipe', 'pipe'] });
let buf = '';
const byId = new Map();
const pending = [];

function send(obj) {
  child.stdin.write(JSON.stringify(obj) + '\n');
}

child.stdout.on('data', (d) => {
  buf += d.toString();
  let idx;
  while ((idx = buf.indexOf('\n')) >= 0) {
    const line = buf.slice(0, idx).trim();
    buf = buf.slice(idx + 1);
    if (!line) continue;
    let msg;
    try {
      msg = JSON.parse(line);
    } catch {
      continue; // linha não-JSON (log) — ignorada
    }
    if (msg.id !== undefined) byId.set(msg.id, msg);
  }
});
child.stderr.on('data', () => {}); // logs do server — ignorados

const INIT_TIMEOUT = 10_000;
const CALL_TIMEOUT = 30_000;

function waitFor(id, timeout) {
  return new Promise((resolve, reject) => {
    const started = Date.now();
    const t = setInterval(() => {
      if (byId.has(id)) {
        clearInterval(t);
        resolve(byId.get(id));
      } else if (Date.now() - started > timeout) {
        clearInterval(t);
        reject(new Error(`timeout aguardando resposta id=${id}`));
      }
    }, 50);
    pending.push(t);
  });
}

const out = [];
try {
  send({
    jsonrpc: '2.0',
    id: 1,
    method: 'initialize',
    params: {
      protocolVersion: '2024-11-05',
      capabilities: {},
      clientInfo: { name: 'gm-score-experiment', version: '0.1.0' },
    },
  });
  await waitFor(1, INIT_TIMEOUT);
  send({ jsonrpc: '2.0', method: 'notifications/initialized' });

  for (let i = 0; i < calls.length; i++) {
    const id = i + 2;
    send({ jsonrpc: '2.0', id, method: 'tools/call', params: calls[i] });
    let msg;
    try {
      msg = await waitFor(id, CALL_TIMEOUT);
    } catch (e) {
      out.push({ ...calls[i], ok: false, transport_error: String(e) });
      continue;
    }
    if (msg.error) {
      out.push({ ...calls[i], ok: false, rawError: msg.error });
      continue;
    }
    const r = msg.result ?? {};
    let result = r.structuredContent ?? null;
    if (result === null && Array.isArray(r.content)) {
      const text = r.content.find((c) => c.type === 'text')?.text;
      if (text !== undefined) {
        try {
          result = JSON.parse(text);
        } catch {
          result = text;
        }
      }
    }
    out.push({ ...calls[i], ok: true, isError: r.isError === true, result });
  }
} finally {
  for (const t of pending) clearInterval(t);
  child.kill();
}
console.log(JSON.stringify(out, null, 2));
