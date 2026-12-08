// Monta run-results.json: junta as saídas dos avaliadores (results-runs.json)
// com os resultados da tool gm_score_ambiguity (tool-raw.json — array na ordem
// IT-01..IT-15 das calls) por índice→item_id do modo B.
// Uso: node assemble.mjs results-runs.json tool-raw.json run-results.json
import { readFileSync, writeFileSync } from 'node:fs';

const [, , runsPath, rawPath, outPath] = process.argv;
const runs = JSON.parse(readFileSync(runsPath, 'utf8'));
const raw = JSON.parse(readFileSync(rawPath, 'utf8'));

const tool_results = runs.mode_b.map((r, i) => {
  const t = raw[i];
  if (!t || !t.ok) {
    return { item_id: r.item_id, result: null, transport_error: t?.transport_error ?? 'sem resposta' };
  }
  if (t.isError) {
    return { item_id: r.item_id, result: null, tool_error: String(t.result) };
  }
  return { item_id: r.item_id, result: t.result };
});

writeFileSync(outPath, JSON.stringify({ ...runs, tool_results }, null, 2));
console.log(`run-results.json: ${runs.mode_a.length} modo A, ${runs.mode_b.length} modo B, ${tool_results.filter((t) => t.result).length} resultados da tool`);
