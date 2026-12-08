# PLANO — Port upstream das melhorias de paralelização (Tier 1 + Tier 2)

> Criado em 2026-12-07 pelo gm-doc (sessão de documentação), para execução por
> sessão de kit dev (gm-dev). Fonte dos deltas: engine config
> `~/.config/opencode/` (aplicado e validado — IMP-028..031 engine + IMP-154..159
> kit log, PR #34 merged). Alvo: `coredata/` deste repo + release.

## 0. Estado e pré-requisitos

- **PR #34 merged** (f2b5292): kit log já contém IMP-154..159 em
  `docs/design/workflow-improvements.pt-br.md` (+ índice EN).
- **Engine = fonte da verdade dos diffs**: os componentes do engine
  (`~/.config/opencode/agents/*.md`, `~/.config/opencode/skills/*/SKILL.md`)
  têm os deltas aplicados e health-checked. Este repo (`coredata/`) ainda NÃO
  os tem.
- **Divergência conhecida engine × coredata**: o `gm-taskspec` do engine é a
  edição FULL, divergente do coredata em outras regiões (drift de outras
  sessões). O port deve extrair SÓ o delta our-side, hunk a hunk — nunca
  copiar o arquivo inteiro.
- **Atenção à sessão paralela**: o checkout deste repo está na branch
  `feature/mcp-tools-annotations-errors` (outra lane). Executar o port em
  **worktree próprio** (`IMP-083` — 1 worktree por task), não no checkout
  compartilhado.
- `main` local divergiu de `origin/main` (47c68ce vs f2b5292) — alinhar a
  branch do worktree a partir de `origin/main`.

## 1. Inventário de deltas (Fase 1 — gerar e separar "nosso" de drift)

Para cada par engine→coredata abaixo, gerar `diff engine coredata` e marcar
os hunks que correspondem aos IMPs listados. Hunks fora dessa lista = drift
de outra sessão → NÃO portar (declarar no relatório do port).

| # | Engine (fonte) | Coredata (alvo) | IMPs do delta | Observações |
|---|----------------|-----------------|---------------|-------------|
| 1 | `agents/gm-dev-orchestrator.md` | `coredata/full/gm-dev-orchestrator.md` | 028 (bullet waves fan-out + Reads T1), 158 (bullet cross-repo + célula da tabela Domain skills) | 4 hunks |
| 2 | `agents/gm-dev.md` | `coredata/full/gm-dev.md` | 156 (nota Integration worktree), 158 (nota Cross-repo batches), + seção `## Reads (upstream)` NOVA | gm-dev não tinha Reads — criar como no engine |
| 3 | `agents/gm-dev-reviewer.md` | `coredata/full/gm-dev-reviewer.md` | 029 (bullet receipts = TRIAGE input only), 159 (review PER BRANCH em pr-mode) | 2 hunks de 1 linha/bullet |
| 4 | `agents/gm-next.md` | `coredata/full/gm-next.md` | 030 (nota Parallel read sweep entre Steps 2-3 + Reads T1) | |
| 5 | `agents/gm-doc.md` | `coredata/full/gm-doc.md` | 031 (blockquote Runtime visual capture — ∥ como padrão + mitigação single-writer de CANDIDATES.md + seção Reads T1 nova) | primary sem Reads no coredata — criar |
| 6 | `skills/gm-dev-waves/SKILL.md` | `coredata/full/gm-dev-waves.md` | 028 (Step 7 paralelo + Reads v1.1.0), 029 (veredicto 2 fases), 154 (Step 8 linha concurrency × cost), 155 (Step 6 item 3 contract gate), 156 (Step 6 itens 1/4 + parágrafo Integrator spawn), 157 (Step 4.5 Best-of-N), 158 (Step 3.5 + edge case reescrito), 159 (Step 6 item 5 pr-mode) | MAIOR delta — 8 IMPs no mesmo arquivo; aplicar na ordem do log; preservar as strings das fixtures (ver §4) |
| 7 | `skills/gm-stack-dotnet-csharp/SKILL.md` | `coredata/full/gm-stack-dotnet-csharp/SKILL.md` (verificar twin em `minimum/`) | 155 (seção Contract gate + Reads T1) | |
| 8 | `skills/gm-stack-java-quarkus/SKILL.md` | `coredata/full/gm-stack-java-quarkus/SKILL.md` (idem) | 155 | |
| 9 | `skills/gm-stack-rust/SKILL.md` | `coredata/full/gm-stack-rust/SKILL.md` (idem) | 155 | |
| 10 | `skills/gm-stack-angular/SKILL.md` | `coredata/full/gm-stack-angular/SKILL.md` (idem) | 155 | |
| 11 | `skills/gm-taskspec/SKILL.md` | `coredata/full/gm-taskspec.md` **E** `coredata/minimum/gm-taskspec/SKILL.md` | 159 (pr-mode no front matter canônico + exemplo Header + checkpoint H5 + Reads T1) | TWIN: decidir por twin — o front matter canônico existe nos DOIS; aplicar `pr-mode` onde o template do Feature.md existir; NO ENGINE o gm-taskspec é a edição FULL divergente — extrair hunk a hunk |

## 2. Aplicação (Fase 2 — ordem do log)

Ordem: 154 (instrumentação) → 155 (contract gate + playbooks) → 156
(integrador) → 157 (best-of-N) → 158 (cross-repo) → 159 (pr-mode) → Tier 1
(028 → 029 → 030 → 031). Dentro do `gm-dev-waves` (item 6): 8 IMPs no mesmo
arquivo, edits ESTRITAMENTE sequenciais, um por commit-hunk, oldString único
validado contra o estado anterior (norma `prompt-prefix-stability` — ordem
dos blocos estáveis preservada, front matter intocado).

Linhas duras que os diffs já respeitam — verificar de novo pós-aplicação:
IMP-015 (Bolt 0, Step 3 intocado) · IMP-083 (worktrees, estendido sem quebrar)
· IMP-043/R3 · rota canônica de PR (gm-gh-pr-creator) · "NEVER production" ·
IDs P-01..P-08/AP-01..AP-06 da base T1 sem renumeração · strings das fixtures
preservadas ("Bolt 0 — verified skeleton", "end-to-end SMOKE",
"review-each-task", "continue-waves", "bolt 0:", "IMP-015").

## 3. Goldens e embed (Fase 3)

- `internal/core/content/testdata/golden-opencode/skills/gm-dev-waves/SKILL.md`
  e `golden-opencode/skills/gm-taskspec/SKILL.md` (e quaisquer goldens dos
  outros alvos) refletem o conteúdo ANTERIOR — regenerar/atualizar conforme o
  processo de golden do repo, senão os testes de embed quebram.
- Rodar `go test ./...` após os goldens: matriz verde é o gate da Fase 3.

## 4. Evals e docs (Fase 4)

- `evals/` deste repo NÃO tem fixture de gm-dev-waves (a fixture 001 existe
  só no engine) — opcional: aportar a fixture engine para o kit (com o
  baseline já realinhado EN), mantendo o formato `evals/<skill>/fixture-N/`.
- `internal/cli/docs_sync_test.go`: nenhum command/tool novo → deve passar
  sem toque.
- Lint L6 vigia menções `gm-*`: os diffs citam só componentes existentes → OK.
- `evals/COVERAGE.md`: atualizar só se a fixture for aportada.

## 5. Versionamento e CHANGELOG (Fase 5)

- Seguir `docs/reference/versioning.md` (o repo tem 2 modelos de
  versionamento — o que rege o conteúdo do workflow) para o bump.
- `CHANGELOG.md`: nova onda `M<next>` no formato do arquivo (ver último `M`
  no topo), título tipo: "paralelização do pipeline dev — contract gate
  semântico, integrador dedicado, best-of-N, waves cross-repo, per-task PR e
  instrumentação de ondas" com a motivação real (evidências 2026: benchmark
  `stale` arXiv 2609.25396, ParallACT arXiv 2611.00314, Potapov integrator
  17/24, Large Language Monkeys/CodeMonkeys/OpenDeepThink, METR — correlação
  declarada).
- Opcional: append de 1 linha nas entradas IMP-154..159 do log
  ("upstream entregue no release <v>") — fecha a pendência declarada nelas.

## 6. PR e release (Fase 6)

- Branch do worktree: `feature/upstream-parallelization-tier1-2`, base
  `origin/main` (f2b5292).
- PR para `main` do Golmet/golmet-cli (proteção: só via PR — GH013). Corpo:
  tabela dos 11 alvos + contagem de hunks portados + hunks de drift
  DESCARTADOS declarados.
- CI: matriz de testes (3 SO) + lint + docs sync — verde antes do merge.
- Pós-merge: release conforme `versioning.md`; `gm_update`/`gm_upgrade`
  propaga para engines; os edits engine-side deixam de ser "customização
  gerida" quando o kit upstream alcançar o mesmo texto (doctor para de
  sinalizar divergence).

## 7. Checklist de aceite

- [ ] 11 alvos portados, hunks de drift descartados declarados (Fase 1-2)
- [ ] Twins verificados e decididos (gm-taskspec minimum+full; stacks)
- [ ] `go test ./...` verde com goldens atualizados (Fase 3)
- [ ] Fixtures/evals consistentes (Fase 4)
- [ ] Bump + CHANGELOG `M<next>` + opcional touch-up das entradas IMP (Fase 5)
- [ ] PR aberto, CI verde, merge e release (Fase 6)
- [ ] Pós-release: `gm_doctor` em um engine confirma que engine × coredata
      convergem (customizações sinalizadas como alinhadas)
