// Calculador de métricas do experimento gm_score_ambiguity (R4 — lista fechada).
// Uso: node calc-metrics.mjs <fixtures.yaml> <run-results.json>
// Imprime a tabela de métricas por modo + detalhe por item (markdown pronto).
import { readFileSync } from 'node:fs';

const [, , fixturesPath, resultsPath] = process.argv;
if (!fixturesPath || !resultsPath) {
  console.error('uso: node calc-metrics.mjs <fixtures.yaml> <run-results.json>');
  process.exit(2);
}

// --- parser do subconjunto YAML usado em fixtures.yaml (formato fixo) ---
function parseFixtures(text) {
  const items = [];
  let cur = null;
  for (const line of text.split(/\r?\n/)) {
    let m = line.match(/^\s*-\s+id:\s*(IT-\d+)\s*$/);
    if (m) {
      if (cur) items.push(cur);
      cur = { id: m[1] };
      continue;
    }
    if (!cur) continue;
    m = line.match(/^\s+expected_score:\s*(\d+)\s*$/);
    if (m) {
      cur.expected = parseInt(m[1], 10);
      continue;
    }
    m = line.match(/^\s+ground_truth:\s*\{([^}]+)\}\s*$/);
    if (m) {
      cur.gt = {};
      for (const kv of m[1].split(',')) {
        const [k, v] = kv.split(':').map((s) => s.trim());
        if (/^c[1-5]$/.test(k)) cur.gt[k] = v === 'true';
      }
    }
  }
  if (cur) items.push(cur);
  return items;
}

const WEIGHTS = { c1: 30, c2: 25, c3: 20, c4: 15, c5: 10 };
const THRESHOLD = 70;

function sumMarkings(mk) {
  let s = 0;
  for (const k of Object.keys(WEIGHTS)) if (mk[k] === true) s += WEIGHTS[k];
  return s;
}
function classOf(score) {
  return score >= THRESHOLD ? 'clear' : 'ambiguous';
}

const fixtures = parseFixtures(readFileSync(fixturesPath, 'utf8'));
const results = JSON.parse(readFileSync(resultsPath, 'utf8'));

const rows = []; // detalhe por item/modo
const summary = {
  A: { n: 0, arithErrors: 0, absFinal: 0, absMarking: 0, gateOk: 0, parseOk: 0 },
  B: { n: 0, arithErrors: 0, absFinal: 0, absMarking: 0, gateOk: 0, parseOk: 0 },
};

for (const f of fixtures) {
  const gtScore = f.expected;
  const gtClass = classOf(gtScore);
  for (const mode of ['A', 'B']) {
    const run = results[`mode_${mode.toLowerCase()}`].find((r) => r.item_id === f.id);
    const S = summary[mode];
    if (!run || !run.output) {
      rows.push(`| ${f.id} | ${mode} | — | MISSING | — | — | — | — |`);
      continue;
    }
    const mk = run.output;
    const parsed = Object.keys(WEIGHTS).every((k) => typeof mk[k] === 'boolean');
    S.n += 1;
    if (parsed) S.parseOk += 1;
    const sum = sumMarkings(mk);
    let declaredScore;
    if (mode === 'A') {
      declaredScore = typeof run.output.score === 'number' ? run.output.score : null;
    } else {
      const tr = (results.tool_results ?? []).find((t) => t.item_id === f.id);
      declaredScore = tr?.result?.score ?? null;
    }
    const arithErr = declaredScore !== null && declaredScore !== sum;
    if (arithErr) S.arithErrors += 1;
    const finalScore = declaredScore ?? sum; // fallback: soma (parse falho no A)
    S.absFinal += Math.abs(finalScore - gtScore);
    S.absMarking += Math.abs(sum - gtScore);
    const finalClass = classOf(finalScore);
    if (finalClass === gtClass) S.gateOk += 1;
    rows.push(
      `| ${f.id} | ${mode} | ${f.id ? gtScore : ''} | ${sum} | ${declaredScore ?? '—'} | ${finalScore} | ${arithErr ? 'SIM' : 'não'} | ${finalClass === gtClass ? 'ok' : 'FLIP'} |`,
    );
  }
}

const hdr = '| Item | Modo | GT | Σ marcações | Score final | ArithErr | Gate |';
const sep = '|---|---|---|---|---|---|---|';
console.log(hdr);
console.log(sep);
for (const r of rows) console.log(r);
console.log('');
for (const mode of ['A', 'B']) {
  const S = summary[mode];
  const n = S.n || 1;
  console.log(
    `**Modo ${mode}**: n=${S.n} · erros aritméticos=${S.arithErrors} · Score MAE=${(S.absFinal / n).toFixed(2)} · Marking MAE=${(S.absMarking / n).toFixed(2)} · gate accuracy=${((S.gateOk / n) * 100).toFixed(1)}% · parse ok=${S.parseOk}/${S.n}`,
  );
}
