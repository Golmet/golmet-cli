---
name: gm-dev-waves
description: >-
   Executa features multi-task em waves paralelas: análise de dependência (arquivo/contrato/migration), agrupamento em waves independentes, um worktree por task, spawn de executores em paralelo (limite configurável), gate de integração por wave com Bolt 0 serial (primeira wave verificada end-to-end — IMP-015) e QA/review no integrado. Use quando o gm-dev-orchestrator rotear feature com 2+ tasks independentes, ou quando o operador pedir "waves", "paralelo", "executar tasks em paralelo" ou "paralelizar a feature".
requires: [file, glob, grep, shell, subagent, ask]
degrades: [graph]
---

# gm-dev-waves — Wave scheduling para features multi-task

Agenda N tasks de uma feature em waves paralelas com isolamento por
worktree, seguindo a base canônica `parallel-agent-execution` (P-01..P-08
mandam sobre interpretação local). O scheduler COORDENA — nunca implementa
(P-02): execução é dos executores existentes (`gm-dev-backend`,
`gm-dev-frontend`), QA é do `gm-dev-qa` sobre o integrado, revisão do
`gm-dev-reviewer`.

## Diferenciação

| Componente | Faz | Diferença |
|-----------|-----|-----------|
| Ciclo sequencial do `gm-dev-orchestrator` | Uma task por vez: executor → QA → reviewer → PR | Modo default para feature de 1 task ou cadeia de dependência pura |
| `gm-dev-backend` / `gm-dev-frontend` | Executores com playbook de stack | São o MOTOR da wave — esta skill decide quem roda, onde (worktree) e quando |
| `gm-dev-qa` / `gm-dev-reviewer` | QA independente e revisão formal | Em modo waves, rodam sobre a feature INTEGRADA (não por task) |
| `gm-quick-task` | Fast-path ad-hoc sem task aprovada | Waves pressupõem tasks aprovadas (RN-NNN-M) no delivery |

## Lê (upstream)

- `packs/<pack-ativo>/domains/parallel-agent-execution/KNOWLEDGE.md` — fonte
  canônica dos critérios de wave-splitting, isolamento, severidade e
  quality fan-out (T1, v1.1.0)
- `delivery/**/RN-NNN — <título> — Feature.md` + status no front matter —
  inventário de tasks pendentes da feature
- `analysis/RN-NNN — <título>/RN-NNN — Analise-Tecnica.md` — arquivos
  declarados por task (base da análise de dependência)
- Grafo de código (`codegraph trace_path`) — dependência de contrato quando
  a spec não declara; fallback grep/glob (nunca bloqueia por falta de grafo)
- `specs/API_CONTRACTS.md` — endpoints expostos/consumidos por task

## Gera (downstream)

- Worktrees por task (`worktree_create` — branch `feature/<task-slug>` a
  partir da `branch-base`)
- Spawns dos executores com boundary completa (Passo 4)
- Merges sequenciais das branches + gate de integração por wave
- Relatório de waves (formato abaixo) para o `gm-dev`

## Nunca edita

- Código-fonte das aplicações (scheduler não implementa — P-02)
- Specs do módulo (`delivery/`, `analysis/`, `specs/`) — mudança de escopo
  é do `gm-req`/`gm-doc`
- Remoto: push/PR só sob pedido explícito do operador (rota canônica
  mantida: `gm-gh-pr-creator` cria o PR da feature integrada)
- Histórico git (nenhum reset/rebase em branches alheias)

## Tools

- `glob`/`read`/`grep` — inventário de tasks, specs e arquivos declarados
- `graph` — dependência de contrato quando a spec não declara (fallback
  grep — task nunca falha por falta do grafo)
- `worktree_create`/`worktree_list`/`worktree_remove` (capacidade nativa do
  engine) — isolamento por task; INDISPONÍVEL → fallback: modo sequencial
  do ciclo normal (sem waves) com declaração explícita de degradação
- `subagent` — spawn dos executores (N calls em uma message, ≤ limite)
- `shell` — merge sequencial, gate de integração (build/test conjunto),
  `git worktree remove` pós-merge
- `ask` — conflito de merge não-resolvível, dependência ambígua

## Modo de erro

`strict` — reprovação de wave bloqueia o merge (overlap detectado →
re-agrupamento antes de spawn); gate de integração vermelho bloqueia a
próxima wave; erro crítico de isolamento (branch dupla, executor fora do
worktree) aborta a wave inteira com relatório.

## Formato de commit

Scheduler não comita código. Merges de integração usam:

```
chore(integration): merge wave <N> da feature RN-XXX (<tasks>)
```

## Algoritmo (ou Workflow)

### Passo 0 — Gate de elegibilidade (P-04, P-07)

- Feature com **1 task** ou cadeia puramente sequencial → ENCERRE:
  recomende o ciclo sequencial normal (sem wave).
- **2+ tasks** com potencial de independência → continue.
- Limite de simultâneos: **3** (parâmetro `max-parallel`, default 3 —
  operador pode ajustar por feature).

### Passo 1 — Inventário de tasks

Liste as tasks pendentes da feature (front matter `status` em
`delivery/**/RN-NNN — *`). Para cada task extraia da Analise-Tecnica:
arquivos declarados, endpoints expostos (novos) e endpoints consumidos,
migrations. Spec sem arquivos declarados → resolve pelo grafo
(`trace_path` do endpoint/RN) → fallback grep.

### Passo 2 — Análise de dependência (P-01)

Para cada par de tasks (A, B) marque dependência se:

1. **Overlap de arquivo** — algum arquivo declarado em ambos;
2. **Dependência de contrato** — B consome endpoint/DTO/tipo que A expõe;
3. **Migration** — task com migration depende de toda task anterior e
   vira a PRIMEIRA da primeira wave (schema é gargalo serial).

Arquivo/contrato compartilhado de LEITURA não é dependência.

**Desempate calibrado (Jev):** quando o consumo/exposição de contrato entre
A e B não for determinável pela spec nem conclusivo no grafo, classifique
com `gm_jev_classify` (questions inline abaixo):

```json
{ "dependente": {"type": "noul", "criteria": {"false": "task B nao consome nenhum contrato que task A expoe e os arquivos declarados nao se sobrepõem", "true": "task B consome endpoint/DTO/tipo que task A expõe, ou os arquivos declarados se sobrepõem"}},
  "complexidade": {"type": "score", "criteria": ["trivial - mudança mecânica em 1 arquivo", "simples - 2-3 arquivos de um único domínio", "média - múltiplos domínios ou integração entre módulos", "complexa - decisão de arquitetura ou multi-repo"]} }
```

- P(dependente) ≥ 0.7 → dependente (waves separadas)
- P(dependente) ≤ 0.3 → independente (mesma wave)
- Zona cinza (entre os limiares) → `ask` ao operador ANTES do spawn
- Score de complexidade alto em task única → reforça o ciclo sequencial (P-04)

Sem Jev na sessão (offline/ausente): julgamento manual com incerteza
declarada no relatório de waves e preferência conservadora (trate como
dependente — nunca spawn com dependência incerta).

### Passo 3 — Agrupamento em waves

- **Bolt 0 — verified skeleton (obrigatório — IMP-015):** a primeira wave é
  sempre SERIAL e sozinha — build + test + end-to-end smoke aprovados nela
  antes de QUALQUER spawn paralelo. Bolt 0 = primeira task do grafo
  topológico (migration/contratos/bootstrap quando houver; senão a task com
  menos dependências — o slice que as demais consomem). Dispensado apenas
  quando o grafo é vazio E smoke não faz sentido (ex.: telas independentes),
  COM justificativa explícita no relatório de waves — nunca silencioso.
- Wave = conjunto maximal sem dependências mútuas (grafo de dependências →
  níveis topológicos). Migration task → wave 1 sozinha (ou com as que não
  tocam schema).
- Overlap descoberto DENTRO da wave montada → re-agrupe (tasks conflitantes
  em waves separadas). Reprovação de wave nunca gera spawn (AP-03 da base
  é Crítico).
- Waves encadeadas: wave N+1 pode consumir o que a wave N expôs (contratos
  já mergeados).

### Passo 3.5 — Cross-repo waves (opt-in — API ∥ FE ∥ CORE)

Quando a feature cruza repos do produto (convenção de repos por camada —
ex.: `<produto>-API`, `<produto>-FE`, `<produto>-CORE`), a análise de
waves sobe para o grafo de dependência INTER-REPO via contratos:

- **Pré-condição de congelamento (dura):** `specs/API_CONTRACTS.md`
  APROVADO antes de QUALQUER spawn paralelo — a mensagem que reconcilia
  patches paralelos é escrita ANTES deles (forma forte da lição do
  benchmark stale: a mensagem de mudança concorrente recuperou 82% dos
  pares quebrados, mas só porque descrevia uma mudança ACORDADA).
- Ondas topológicas ENTRE repos: API ∥ CORE na wave 1; FE encadeada na
  wave 2 consumindo os contratos JÁ MERGEADOS. Cada repo mantém seus
  worktrees, regras de branch e cap (IMP-083 intocado).
- Contract gate cross-repo: mesma máquina do item 3 do Passo 6 — consumido
  (HTTP services da FE) vs exportado (rotas da API) comparados contra o
  `specs/API_CONTRACTS.md` CONGELADO.
- Drift de contrato no meio da wave → a branch dependente ABORTA e
  re-planeja via CR (`gm-req`) — NUNCA ajuste improvisado para casar com
  irmão divergente (P-16: contrato antes de comunicação).
- Features single-repo seguem no fluxo atual (Passos 1-8 inalterados).

### Passo 4 — Execução da wave (spawn com boundary completa — P-03)

Leia o front matter `autonomy` do Feature.md (IMP-018 — default
`review-each-task`): `review-each-task` → antes de spawnar CADA task
(exceto a primeira da feature), `ask` ao operador com o receipt da task
anterior (relatório do executor + evidência de commit); `continue-waves` →
spawne as tasks da wave sem pausa e acumule receipts no relatório de waves
(Passo 8) para a review consolidada do operador ao fim da wave. Em NENHUM
modo os gates automáticos são pulados (QA independente, review pré-PR,
security audit, PR só sob pedido explícito — linhas duras intocadas).

Para cada task da wave (batch ≤ `max-parallel`):

1. `worktree_create` → path exclusivo, branch `feature/<task-slug>` a
   partir da `branch-base` confirmada (uma branch por worktree — P-05).
2. Spawn do executor (`gm-dev-backend` ou `gm-dev-frontend`, pela stack) —
   prompt com boundary COMPLETA:
   - `task:` RN-NNN-M + título · `worktree:` <path> ·
     `branch-base:` + `branch-feature:` · `arquivos:` lista declarada ·
     `RN:` afetadas · formato de relatório (formato canônico do executor)
3. Todos os spawns da wave em UMA message (paralelo real — R3).

### Passo 4.5 — Best-of-N para UMA task difícil (opt-in — gate TRIPLA, todas TRUE)

(a) a task está marcada `hard` no Feature.md **OU** já queimou ≥2 ciclos
de correction wave; (b) um verificador DETERMINÍSTICO cobre o aceite da
task (a suíte da stack roda por branch e decide); (c) o operador aprovou o
custo explícito de N× tokens (P-07). Faltou QUALQUER uma → execução normal
do Passo 4 (breadth sem verificador é o failure mode documentado — AP-08).

Fluxo: N worktrees (≤ `max-parallel`), MESMA boundary (task, branch-base,
arquivos, RNs — P-03), tentativas independentes → seleção DETERMINÍSTICA:
suíte por branch decide (verificador exato); mais de uma branch passa →
desempate: votação strict/relaxed (CodeMonkeys) ou agregação
(OpenDeepThink, sem vencedor exato) ou menor-diff (KISS) — NUNCA seleção
por gosto de LLM sem ground truth (P-10; AP-08/AP-09). A vencedora mescla
VIA INTEGRADOR (Passo 6); perdedoras: `worktree remove`. O relatório de
waves registra N, o critério de seleção e a evidência.

### Passo 5 — Collect com spot-check (P-08)

Por executor: relatório no formato canônico recebido? **E** evidência
determinística: commit presente na branch do worktree
(`git log worktree-branch`). Sem sinal de completude → verifique estado,
não espere cego (AP-06). Executor com `not-verified`/`quality-gate: FAIL`
→ rota de volta ao próprio executor (com o relatório) antes do merge.

### Passo 6 — Gate de integração POR WAVE (P-06 — bloqueante)

1. Merge sequencial das branches da wave no tree principal (ordem:
   migrations primeiro, depois por ID de task). Conflito de merge → spawn
   de INTEGRADOR DEDICADO (parágrafo abaixo) — nunca resolvido na mão pelo
   scheduler (P-02); não-resolvível nem pelo integrador → `ask` ao
   operador.
2. Build/test **do conjunto** (comando do playbook da stack). No Bolt 0,
   o gate inclui end-to-end SMOKE do slice (rota mínima executável) além
   do build/test.
3. **Contract gate (semântico — base P-12; determinístico, zero tokens
   LLM):** extraia a superfície exportada da árvore mergeada com o comando
   de contract gate do playbook da stack (backend: rotas/DTOs/assinaturas
   públicas; Angular: endpoints consumidos dos HTTP services) e (a) diff vs
   `specs/API_CONTRACTS.md`; (b) checagem cruzada intra-wave nos pares
   (A, B) onde B consome símbolo que A alterou — grep-level, lista fechada,
   R4. Divergência não-declarada → VERMELHO (bloqueia como falha de build).
   Evolução deliberada de contrato → rota de CR (`gm-req`) — nunca ajuste
   improvisado dentro da wave. Playbook da stack sem o comando → gate roda
   só build/test, degradação declarada no relatório de waves.
4. VERMELHO → bloqueia a próxima wave; isole (bisect simples das branches
   da wave); falha de build/test → roteie a correção ao executor da task
   culpada; conflito de merge ou divergência de contract gate → spawn de
   INTEGRADOR (abaixo); re-execute o gate.
5. VERDE → PR conforme o `pr-mode` da feature (IMP-159): `per-task`
   (opt-in) → cada branch GREEN abre o PR próprio pela rota CANÔNICA
   (`gm-gh-pr-creator` — executor inalterado; review POR BRANCH com
   contexto limpo, P-11; merges mantêm a ordem deste passo — migrations
   primeiro; conflito entre PRs abertos → integrador) · `per-feature`
   (default) → sem PR por task; próxima wave / QA+review do integrado
   (Passo 7). DEPOIS `worktree remove` dos worktrees da wave (limpos) —
   em `per-task`, worktree com PR ainda aberto é REUSADO na retomada
   (regra de cleanup do `gm-dev`), nunca removido antes do merge.

**Integrator spawn (conflito de merge ou divergência de contract gate —
base P-14; política determinística vence resolução ad-hoc):** o scheduler
spawna um executor FRESCO da stack (mesmo playbook) em worktree de
integração dedicado `<repo>.wt-integration` (irmão do repo — regras e cap
do IMP-083 valem) com boundary R1 COMPLETA: as branches conflitantes
(ordenadas — migrations primeiro), o excerpt de specs/RNs da wave,
`specs/API_CONTRACTS.md`, a regra de decisão por classe de conflito
(semântica da spec > contrato > preferência local do executor) e as
proibições duras: nunca tocar branches de outras waves, nunca abrir PR
(rota canônica de PR operator-gated), nunca redesenhar (pedido de redesign
→ aborta e `ask` ao operador). O integrador comita `chore(integration)` e
retorna o relatório; o scheduler RE-RODA o gate (build/test + contract
gate) sobre o resultado da integração. O integrador é executor DELEGADO —
P-02 preservado (o scheduler segue coordenando, não implementando). O
cleanup segue o das tasks (remove pós-merge/review).

### Passo 7 — QA independente + review no integrado

Waves esgotadas → rota canônica do `gm-dev-orchestrator`. O quality
fan-out sobre a feature INTEGRADA (uma vez) é leitura-only PARALELO — UMA
message, N calls (R3; base P-09): `gm-dev-qa` + `gm-dev-reviewer` + painéis
opcionais (`gm-security-audit` modo diff; eixo COMPLIANCE quando a feature
toca dado pessoal; `gm-design-system-check`/`gm-ui-audit` quando o diff tem
UI) leem o MESMO diff integrado independentemente. **Veredicto em duas
fases (base P-11 — reviewer com contexto limpo):** o VEREDICTO sai do diff
integrado + specs + RNs em escopo APENAS; os receipts dos executores e o
relatório de waves chegam DEPOIS do veredicto, para TRIAGE apenas
(identificar a branch culpada) — nunca como insumo de julgamento (linha de
delegação: "julgue primeiro; receipts chegam depois"). O orquestrador
CONSOLIDA como integrador (base P-14 — map-reduce-and-manage: dedupe de
achados, atribuição à branch culpada via relatório de waves + receipts).
REPROVADA/request-changes → rota ao executor da task específica. Linhas
duras intocadas: security audit e review pré-PR seguem obrigatórios; PR só
sob pedido explícito do operador.

### Passo 8 — Relatório de waves

```text
=== gm-dev-waves — <feature RN-XXX> ===
tasks: <N total> · waves: <M> · paralelismo: ≤<max-parallel>
bolt 0: <task — build/test/smoke GREEN | dispensado — <justificativa>> · autonomy: <review-each-task | continue-waves> · receipts: <acumulados (continue-waves) | review por task>
wave 1: [RN-XXX-1, RN-XXX-2, RN-XXX-3] → commits <hashes> → gate: VERDE
wave 2: [RN-XXX-4] (dependia de -1) → commit <hash> → gate: VERDE
conflitos: <nenhum | resolvidos — quais>
worktrees: <N criados, N removidos> · degradação: <nenhuma | sequencial>
QA/review: <roteados ao integrado — pendentes | aprovados>
concurrency × cost: <tokens + wall-clock por nível de concorrência — CORRELAÇÃO declarada, NUNCA causalidade (método METR)>
pendências: <lista ou "nenhuma">
```

**Instrumentação (P-17 — plano de orquestração explícito e auditável):**
preencha `concurrency × cost` com tokens e wall-clock por nível de
concorrência executado (fonte: dados de custo do runtime pelo contrato do
perf-auditor; indisponível → declare `N/A`, nunca falsifique — IMP-099).
CORRELAÇÃO declarada (METR 2026-02-17 — causalidade não estabelecida).
Insumo para a futura calibração data-driven do `max-parallel` (hoje 3 por
convenção — P-07: meça custo e throughput por task aceita antes de
aumentar).

## Template de saída (se aplicável)

Bloco de boundary do executor (modelo do prompt de spawn):

```text
task: RN-012-2 — CRUD de produtos
worktree: <path exclusivo>
branch-base: main (confirmada pelo operador)
branch-feature: feature/rn-012-2-crud-produtos
arquivos: src/products/**, tests/products.spec.ts
RN: RN-012, RN-013
formato de retorno: relatório canônico gm-dev-backend
```

## Casos de Borda

- **Feature de 1 task**: sem wave — ciclo sequencial (P-04).
- **Todas as tasks interdependentes**: sem wave — sequencial com ordem de
  dependência; reporte por que o paralelismo não se aplica (P-01).
- **`worktree_create` indisponível na sessão**: degrade para o ciclo
  sequencial com declaração explícita no relatório (`degradação: sequencial`)
  — nunca paralelize no mesmo tree (AP-04 é Crítico).
- **Spec não declara arquivos**: grafo → grep; ambíguo → `ask` antes do
  spawn (nunca spawn com boundary incompleta).
- **Executor falha no meio da wave**: os outros executores da wave
  terminam; a task falha NÃO mergeia — gate roda sobre o que mergeou,
  task culpada volta ao executor em wave de correção.
- **Operador pede PR no meio (task pronta antes da feature)**: permitido —
  PR da task específica pelo roteamento canônico; a wave continua sem a
  branch PRada (merge dela vira pull no tree).
- **Duas FEATURES em waves simultâneas**: fora de escopo — uma skill por
  FEATURE por vez (conflito de merge entre features é domínio do
  operador); cross-repo DENTRO de uma feature é coberto pelo Passo 3.5
  (opt-in).
