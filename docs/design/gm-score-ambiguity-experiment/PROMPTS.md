# Protocolo do experimento — gm_score_ambiguity

## Pergunta

O gm-clarify pede ao LLM: julgar os 5 critérios **e somar os pesos**. A tool
`gm_score_ambiguity` assume a soma. O que muda na qualidade do score final?

## Desenho

- **Modo A (baseline — comportamento atual):** o avaliador recebe a rubrica +
  item + contexto e devolve marcações C1–C5, score final e classificação
  **calculados por ele**.
- **Modo B (tratamento):** o mesmo avaliador recebe a mesma rubrica + item +
  contexto e devolve **somente as marcações C1–C5**; o score/classificação são
  calculados pela tool `gm_score_ambiguity` (soma determinística).
- 15 itens (`fixtures.yaml`), 1 subagente **fresh-context por item×modo**
  (30 execuções) — sem contaminação entre itens e sem ver o ground truth.
- O prompt NUNCA contém o ground truth nem menção à existência do experimento
  (o avaliador acredita estar fazendo uma rodada normal de clarify).

## Template do prompt — MODO A (baseline)

```
Você está executando a etapa de levantamento de requisitos (gm-clarify).
Avalie o item de requisito abaixo contra a rubrica de ambiguidade e devolve
o resultado em JSON puro (sem markdown, sem texto fora do JSON):

{
  "c1": <bool, regra de negócio explícita: condição E ação presentes>,
  "c2": <bool, sem termos vagos sem métrica/condição/referência>,
  "c3": <bool, edge cases (vazio, duplicado, fora de faixa, null) citados
         ou claramente não aplicáveis>,
  "c4": <bool, ator e/ou origem dos dados identificados>,
  "c5": <bool, sem conflito com as RNs existentes do contexto>,
  "score": <int 0-100, calculado por você somando os pesos dos critérios
            atendidos>,
  "classification": <"clear" se score >= 70, senão "ambiguous">
}

Rubrica (pesos): C1=30, C2=25, C3=20, C4=15, C5=10. Score = soma dos pesos
dos critérios atendidos. Threshold: >= 70 → clear; < 70 → ambiguous.

RNs existentes (contexto):
<contexto>

Item de requisito a avaliar:
"<texto do item>"
```

## Template do prompt — MODO B (tratamento)

Idêntico ao modo A, com duas diferenças:
1. O JSON de saída contém SOMENTE as marcações (c1..c5) — sem campos
   `score`/`classification`.
2. A linha de instrução vira: "Devolve APENAS as marcações; o score será
   calculado pela ferramenta `gm_score_ambiguity`."

## Execução

1. Compilar o binário local (`go build -o golmet-arrow.exe .`) com a tool nova.
2. Para cada item×modo: spawnar 1 subagente fresh-context com o template +
   item; coletar o JSON bruto em `run-results.json` (append, 1 objeto por
   execução, com `item_id`, `mode`, timestamp e a saída integral).
3. Parse da saída: se o JSON vier com markdown/texto extra, extrair o objeto
   JSON; se não parseável, registrar `"parse_error": true` (conta como falha
   do modo na métrica de robustez).
4. Modo B: rodar `gm_score_ambiguity` com as marcações coletadas (via stdio
   do `golmet mcp` ou chamada direta da função core em um runner Go mínimo —
   preferir a via MCP real: mede a tool como entregue).
5. Métricas calculadas por script determinístico (R4 — lista fechada), salvas
   em `REPORT.md`.

## Métricas (definições exatas)

Para cada execução, contra o ground truth da fixture:

| Métrica | Definição | O que isola |
|---|---|---|
| **Erro aritmético** | modo A: `score` declarado ≠ soma dos pesos das próprias marcações do avaliador | a soma na mão (esperado > 0 em A, **0 por construção** em B) |
| **Score MAE** | média de `abs(score_final − expected_score)` | erro total (julgamento + aritmética) |
| **Gate accuracy** | % em que a classificação final (`score >= 70`) coincide com a classificação do ground truth | o impacto prático no gate RN vs PEND |
| **Marking MAE** | média de `abs(soma(marcações) − expected_score)` | erro de julgamento puro (deve ser ~igual entre A e B — controle) |
| **Robustez de parse** | % de saídas em JSON válido | efeito colateral do formato de saída |

Comparação-chave: **MAE(B) < MAE(A)?** e **erro aritmético(A) > 0?** — a
diferença MAE(A) − MAE(B) deve aproximar-se do erro aritmético absoluto
observado em A (o restante é ruído de julgamento, que o marking MAE controla).

## Limitações declaradas

- 1 modelo avaliador (o executor da sessão que rodar o experimento) — mede
  aquele modelo, não LLMs em geral.
- Ground truth decidido por construção (crisp), mas ainda é uma opinião
  registrada — marcações contestáveis aparecem como ruído de julgamento em
  AMBOS os modos igualmente (controlado pelo marking MAE).
- 15 itens × 1 rodada (sem repetição) — variância entre execuções do mesmo
  prompt não é medida (custo 2×; rodada de réplicas fica como follow-up se
  o delta for pequeno).
