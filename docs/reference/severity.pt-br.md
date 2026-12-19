<p align="center"><a href="../../README.md">English</a> | <a href="../../README.pt-br.md">Português (Brasil)</a> | <a href="severity.md">versão base deste doc</a></p>

# O contrato de severidade (error | warning | info)

Todo finding determinístico do kit — `golmet validate`, `golmet lint`,
`golmet doctor` e os espelhos MCP (`gm_validate`, `gm_lint`, `gm_doctor`)
— carrega UMA de três severidades, sempre em lowercase:

| Severidade | Semântica | Veredito |
|---|---|---|
| `error` | quebra o contrato ou o render | **muda o veredito em modo strict** — `golmet validate` sai 1; `golmet lint` sai 2 (e também sai 2 em `warning` quando `--strict` está ativo) |
| `warning` | drift de qualidade/estado que não quebra o fluxo | **advisory + worklist** — reportado, nunca bloqueia por default; `lint --strict` promove warnings a bloqueantes (opt-in) |
| `info` | observação puramente informativa | **nunca muda o veredito** — existe para o agente anexar contexto sem virar ruído de polícia |

O vocabulário é do kit inteiro: todos os outputs JSON do core emitem
exatamente `"error"`, `"warning"` ou `"info"` (nunca `Error`, `WARNING`,
`critical`, emojis de severidade). Componentes skill-side que
classificam findings (`gm-decision-audit`, `gm-drift-detector`, ...) DEVEM
adotar o mesmo vocabulário lowercase nos seus outputs — este documento é o
contrato que eles seguem; o core não os obriga (rodam na camada do engine).

## Aliases de compatibilidade (1 release)

Consumers que recebem findings de fontes terceiras ou legadas podem
normalizar labels com `core.NormalizeSeverity` (interno do kit) ou pela
tabela abaixo. O kit nunca EMITE nada além de lowercase; os aliases
existem para que filtros continuem funcionando na transição e são
removidos após 1 ciclo de release:

| Label recebido | Canônico |
|---|---|
| `error`, `Error`, `ERROR`, `err` | `error` |
| `warning`, `Warning`, `WARNING`, `warn` | `warning` |
| `info`, `Info`, `INFO`, `inf` | `info` |
| emojis de severidade (🟢/🟡/🔴 — prosa skill-side) | sem alias — as skills devem migrar para o vocabulário lowercase |

Label desconhecido normaliza para vazio — o caller decide o default;
severidade nunca é inventada.

## As flags de veredito

- `golmet validate` — **strict por default**: qualquer `error` → exit 1.
  `--tolerant` degrada H4/H7 para `warning` (sufixo de worklist na
  mensagem). `--tolerant` e `--strict` explícito são mutuamente
  exclusivos.
- `golmet lint` — tolerante por default: só `error` bloqueia (exit 2);
  warnings são advisory. `--strict` (opt-in) faz `warning` bloquear
  também. O CI do próprio kit consome o lint como dado e grepa por
  errors — mesma semântica.
- `golmet doctor` — checklist read-only; tudo que ele traz do motor
  validate chega como warning (roda o scan em modo tolerant); `doctor`
  nunca bloqueia.
- Tools MCP não têm exit code: `gm_validate.ok = (0 errors)`;
  `gm_lint.ok = (0 errors)` — warnings são contagens consultivas.

## validate — a gramática do §9 (H1–H10 hard · S1–S6 soft · C1 container)

| Regra | Severidade | Enunciado | Emitido por |
|---|---|---|---|
| H1 | error | PEND nunca ancora Feature (`anchor: PEND-XXX`) | validate |
| H2 | error | IDs únicos e imutáveis (duplicado / renomeado com ID) | validate |
| H3 | error | Feature `ready`/`done` exige anchor RN `active` | validate |
| H4 | error → **warning** sob `--tolerant` | RN `active` exige ≥1 evidência parseável | validate |
| H5 | error | front matter obrigatório presente e parseável (Charter, Feature, `golmet.yaml`) | validate |
| H6 | error (gramática) / **warning** (índice ilegível ou falha de escrita — cache, a prosa é canônica) | estados no vocabulário; só transições legais | validate |
| H7 | error → **warning** sob `--tolerant` | evidência parseável; o hash resolve em exatamente 1 repo do charter | validate |
| H8 | error | ADR aceito é imutável (hash de seção ≠ índice) | validate |
| H9 | error | Spec `stale` exige `reason: CR-XXX` | validate |
| H10 | error | referências cruzadas resolvem — todo `RN/PEND/CR/ADR/CAND/IMP` citado existe | validate |
| S1 | warning | CR `implemented` com Spec `stale` (propagação devedora) | validate · doctor |
| S2 | warning | hash de evidência ≠ HEAD do repo (worklist de refresh) | validate · doctor |
| S3 | warning | `requires` de skill não satisfeitas pelo engine detectado | validate |
| S4 | warning | evidência legada sem hash | validate |
| S5 | warning | capacidade do kit (`kit.jev`/`kit.graph`) declarada e ausente | validate |
| S6 | warning | `PROPAGATION_STATUS.md` com entradas de propagação pendentes — reconciliar com o gm-cr-propagation-guard | validate |
| C1 | error | container: produto declarado em `products:` sem dir no disco | validate (só contexto container) |

## lint — as camadas estruturais (L1–L15)

| Check | Severidade | Enunciado |
|---|---|---|
| L1 | error | referência morta: path citado em backtick/link que não existe em raiz conhecida |
| L3 | warning | órfãos: arquivos de config sem procedência |
| L4 | error | entrada stale no manifest de conteúdo (arquivo não existe mais) |
| L4 | warning | `.golmet/manifest.json` ilegível (estado não checável) |
| L5 | warning | nomes estruturais fora do kebab-case ASCII |
| L6 | error em `coredata/full` / warning em docs & AGENTS.md | componente fantasma `gm-*` citado e fora do registry (contrato vivo vs prosa histórica) |
| L7 | error | estrutura de pastas fora da árvore canônica declarada |
| L7-size | warning | agregado unitário oversized (DATA_MODEL > 800 linhas; limiares dos próximos candidatos) — recomendação de split, sem gramática ainda |
| L8 | warning | definitivo perdeu o mínimo estrutural declarado vs o template do kit |
| L8 | error | template do kit ausente do embed do binário (erro de ambiente) |
| L9 | error | violação de schema do registry de stack-templates (materializado + registries in-pack) |
| L10 | error / warning | estado interno de state packs: working copy sem `pack.yaml` = error; norma sem gatilho, tipo de pattern fora da taxonomia EN, `domains/` sem INDEX/KNOWLEDGE = warning |
| L11 | warning | diagrama Mermaid quebrado/malformado (heurística, qualidade de render) |
| L12 | error | encoding/texto quebrado: UTF-8 inválido, U+FFFD, acentos duplo-encodeados, BOM UTF-16 |
| L12 | warning | BOM UTF-8 (IMP-096 — sem BOM) |
| L13 | warning | âncoras de idioma: doc PT-BR linkando destino EN quando a contraparte PT existe |
| L14 | error | reforço i18n: agents full sem os marcadores de obrigação de idioma/locale de artefato |
| L15 | error | front matter YAML não parseável (o padrão de valor `X: Y` sem aspas) |

## O envelope JSON (shape do report v1)

Os outputs JSON de validate e lint compartilham um envelope versionado:

```json
{
  "report": {
    "kind":    "validate | lint",
    "version": "1.0",
    "scope":   "<caminho absoluto do workspace>",
    "summary": { "...contadores por kind..." }
  },
  "findings": [ { "severity": "error|warning|info", "...": "..." } ]
}
```

- `kind` — `"validate"` (a gramática §9 sobre workspace/container) ou
  `"lint"` (a varredura estrutural). Um motor = um kind.
- `version` — a versão da shape do envelope+findings. Muda só quando um
  campo é removido ou retipado; mudança aditiva sobe o minor.
- `scope` — o path absoluto da raiz varrida.
- `summary` — contadores por kind (validate: context, files, contagens de
  entidades, errors/warnings/info; lint: errors/warnings/by_check).
- `findings` — todo finding com `severity` lowercase e `fix` acionável
  não-vazio (para `error`/`warning` — a suíte de consistência de fix
  obriga em CI; `info` pode omitir).

### Deprecação das shapes anteriores (removidas após 1 release)

| Superfície | Shape antiga (v0) | Agora | Consumers |
|---|---|---|---|
| `golmet validate --json` | **array** JSON flat de findings | envelope (`kind: validate`); findings achatados na ordem `errors → warnings` | migrar para `.findings`; o array antigo acabou |
| `golmet lint --json` | objeto de report flat (workspace/findings/errors/warnings/by_check na raiz) | envelope (`kind: lint`); os campos flat foram para `report.summary` | migrar para `.report.summary` + `.findings` |
| MCP `gm_validate` / `gm_lint` | shapes próprias de payload (`ok`, listas com cap, totais) | **campos legados mantidos** + campo `report` (envelope) aditivo | seguir lendo os campos legados — eles ficam; adotar `report` quando conveniente |

Os payloads MCP mantêm seus campos legados indefinidamente (o contrato
com o agente é estável); as flags CLI são a superfície versionada —
breaking change de shape lá só acontece com bump de `version` e nota de
deprecação aqui, nunca silenciosamente.
