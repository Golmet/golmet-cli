# Relatório — Experimento gm_score_ambiguity (LLM soma vs tool soma)

> **DECISÃO FINAL (2026-12-10):** a tool foi descontinuada — o kit mantém scoring 100% LLM (a skill gm-clarify já tem soma manual embutida como fluxo original). Este relatório e o protocolo ficam como registro da investigação e da decisão.

**Data:** 2026-12-08 · **Modelo avaliador:** o executor da sessão (glm-5.3-flash, via subagentes fresh-context) · **Branch:** feature/gm-score-ambiguity-tool

## Pergunta

O gm-clarify pede ao LLM: julgar C1–C5 **e somar os pesos**. A tool `gm_score_ambiguity` assume a soma. A soma na mão do LLM é uma fonte de erro mensurável?

## Desenho

15 itens PT-BR com ground truth decidido por construção (`fixtures.yaml`), 2 modos, 1 subagente fresh-context por item×modo (30 execuções):

- **Modo A (baseline):** LLM recebe rubrica + item e devolve marcações + score calculado por ele (comportamento atual).
- **Modo B (tratamento):** LLM devolve só marcações; score/classificação calculados pela tool via MCP stdio real (`run-mcp.mjs` → `golmet-exp.exe mcp`).

Métricas definidas em `PROMPTS.md`; cálculo determinístico em `calc-metrics.mjs`; dados brutos em `results-runs.json` + `tool-raw.json`; consolidado em `run-results.json`.

## Resultados

| Métrica | Modo A (LLM soma) | Modo B (tool soma) |
|---|---|---|
| **Erros aritméticos** (score declarado ≠ soma das próprias marcações) | **0/15** | 0/15 (por construção) |
| **Score MAE** vs ground truth | 10.00 | 14.67 |
| **Marking MAE** (soma das marcações vs GT) | 10.00 | 14.67 |
| **Gate accuracy** (≥70 correto) | 73.3% (11/15) | 66.7% (10/15) |
| **Parse ok** | 15/15 | 15/15 |

Detalhe por item:

| Item | Modo | GT | Σ marcações | Score final | ArithErr | Gate |
|---|---|---|---|---|---|---|
| IT-01 | A | 100 | 100 | 100 | não | ok |
| IT-01 | B | 100 | 100 | 100 | não | ok |
| IT-02 | A | 90 | 90 | 90 | não | ok |
| IT-02 | B | 90 | 70 | 70 | não | ok |
| IT-03 | A | 85 | 80 | 80 | não | ok |
| IT-03 | B | 85 | 65 | 65 | não | FLIP |
| IT-04 | A | 80 | 80 | 80 | não | ok |
| IT-04 | B | 80 | 80 | 80 | não | ok |
| IT-05 | A | 75 | 90 | 90 | não | ok |
| IT-05 | B | 75 | 90 | 90 | não | ok |
| IT-06 | A | 75 | 55 | 55 | não | FLIP |
| IT-06 | B | 75 | 55 | 55 | não | FLIP |
| IT-07 | A | 70 | 70 | 70 | não | ok |
| IT-07 | B | 70 | 70 | 70 | não | ok |
| IT-08 | A | 70 | 80 | 80 | não | ok |
| IT-08 | B | 70 | 80 | 80 | não | ok |
| IT-09 | A | 65 | 70 | 70 | não | FLIP |
| IT-09 | B | 65 | 70 | 70 | não | FLIP |
| IT-10 | A | 65 | 55 | 55 | não | ok |
| IT-10 | B | 65 | 55 | 55 | não | ok |
| IT-11 | A | 60 | 100 | 100 | não | FLIP |
| IT-11 | B | 60 | 100 | 100 | não | FLIP |
| IT-12 | A | 55 | 55 | 55 | não | ok |
| IT-12 | B | 55 | 45 | 45 | não | ok |
| IT-13 | A | 45 | 80 | 80 | não | FLIP |
| IT-13 | B | 45 | 90 | 90 | não | FLIP |
| IT-14 | A | 40 | 40 | 40 | não | ok |
| IT-14 | B | 40 | 55 | 55 | não | ok |
| IT-15 | A | 0 | 10 | 10 | não | ok |
| IT-15 | B | 0 | 10 | 10 | não | ok |

## Achados

1. **A hipótese não se confirmou neste modelo/amostra:** 0/15 erros aritméticos no modo A. Somar 5 pesos booleanos é trivial para o LLM avaliador. A ferramenta elimina uma classe de falha que **não se manifestou** aqui — a melhoria medida em acurácia é **zero**, não positiva.
2. **A diferença de MAE (10.00 vs 14.67) é ruído de amostragem, não efeito da tool:** em 5/15 itens as marcações divergiram entre as execuções A e B (contextos fresh = sorteios independentes do mesmo juiz). O Marking MAE — que isola julgamento — já nasce diferente (10.00 vs 14.67), provando que o delta vem do julgamento, não da soma.
3. **O elo fraco do score é a variância de julgamento, não a aritmética:** os flips do gate concentram onde o ground truth é contestável (C3/C4/C5 de IT-06, IT-09, IT-11, IT-13) e são praticamente iguais entre modos (A: 4, B: 5 — o flip extra de IT-03 é do mesmo ruído).
4. **A tool entregou o que promete como estrutura:** invariante `score = Σ(pesos das marcações)` garantido nas 15 execuções, `criteria_hit/miss/missing_points` auditáveis, gate determinístico, e erro de input (campo ausente/extra) rejeitado com mensagem clara via MCP real.

## Conclusão e recomendação

A tool **não melhora a acurácia medida** neste modelo — e o experimento foi desenhado exatamente para detectar isso honestamente. Ela permanece recomendada como **endurecimento estrutural**, com valor real: (a) a invariante de soma nunca pode quebrar, independentemente do modelo; (b) o score vira auditorável critério a critério sem confiar na conta declarada; (c) a rubrica evolui no código com teste de paridade contra a doc, sem editar prompt. Custos: nenhum runtime (função pura), 1 tool a mais no servidor.

**Follow-up sugerido (não executado):** rodada com réplicas (3× por item×modo) para separar a variância de julgamento do efeito real — hoje 1 amostra por célula não permite afirmar A≈B em julgamento além do observado. E validar em outro modelo a classe de falha que a tool elimina.

## Limitações

Declaradas em `PROMPTS.md`: 1 modelo avaliador; ground truth por construção (contestável — o ruído cai igual nos dois modos); 1 rodada por célula (sem réplicas); itens PT-BR de um domínio só (e-commerce).
